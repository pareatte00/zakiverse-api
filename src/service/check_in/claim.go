package checkin

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/src/repository"
	"github.com/zakiverse/zakiverse-api/util/gameday"
	opt "github.com/zakiverse/zakiverse-api/util/optional"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type ClaimPayload struct {
	Reward  modelx.CheckInReward
	Status  Status
	Balance modelx.UserBalance
}

// Claim checks the player in and pays the reward. The record is locked first
// and everything commits together, so a double tap cannot be paid twice and a
// reward that fails to pay does not use up the claim.
func (s *Service) Claim(ctx context.Context, userID, planID uuid.UUID) (ClaimPayload, code.I) {
	plan, found, err := s.repository.CheckInPlan.FindOneById(ctx, planID)
	if err != nil {
		return ClaimPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return ClaimPayload{}, code.ModelNotFound.Err()
	}
	if !isOpen(plan, time.Now()) {
		return ClaimPayload{}, code.CheckInPlanInactive.Err()
	}

	var payload ClaimPayload
	codeErr := s.repository.TxFuncCode(ctx, func(txRepo *repository.Repository) code.I {
		if err := txRepo.UserCheckIn.Ensure(ctx, userID, planID); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		record, found, err := txRepo.UserCheckIn.FindOneForUpdate(ctx, userID, planID)
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if !found {
			return code.ModelNotFound.Err()
		}

		// Read after the lock: a claim that waited for another one must be
		// judged by the time it got through.
		now := time.Now()
		if maxReached(plan, record) {
			return code.CheckInMaxReached.Err()
		}
		if !computeStatus(plan, record, now).CanClaim {
			return code.CheckInTooEarly.Err()
		}

		streak := nextStreak(plan, record, now)
		payload.Reward = determineReward(plan, streak, record.ClaimCount+1)

		if err := txRepo.UserBalance.Ensure(ctx, userID); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		balance, found, err := txRepo.UserBalance.AddCoin(ctx, userID, max(payload.Reward.Amount, 0))
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if !found {
			return code.ModelNotFound.Err()
		}
		payload.Balance = balance
		if bonus := payload.Reward.EchoTicket; bonus > 0 {
			today := gameday.Date(now)
			if err := txRepo.UserBalance.SetEchoTicket(ctx, userID, balance.EchoTicketsOn(today)+bonus, today); err != nil {
				return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
			}
		}

		updated, _, err := txRepo.UserCheckIn.UpdateOne(ctx, record.ID, modelx.UserCheckInPatch{
			ClaimCount:  opt.Defined(record.ClaimCount + 1),
			Streak:      opt.Defined(streak),
			LastClaimed: opt.Defined(&now),
		})
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if err := txRepo.UserDay.CheckInOne(ctx, userID, gameday.Date(now), now); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		payload.Status = computeStatus(plan, updated, now)
		return code.OK()
	})
	if !codeErr.OK() {
		return ClaimPayload{}, codeErr
	}
	return payload, code.OK()
}
