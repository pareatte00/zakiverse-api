package mission

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/src/repository"
	pgerror "github.com/zakiverse/zakiverse-api/src/repository/pg_error"
	usermissionclaimrepo "github.com/zakiverse/zakiverse-api/src/repository/user_mission_claim"
	"github.com/zakiverse/zakiverse-api/util/gameday"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type ClaimPayload struct {
	Mission Status
	Balance modelx.UserBalance
}

// Claim pays a finished mission. The claim row and the coins commit together,
// and its unique constraint keeps a double tap from being paid twice.
func (s *Service) Claim(ctx context.Context, userID uuid.UUID, mission string) (ClaimPayload, code.I) {
	now := time.Now()

	list, codeErr := s.findAllAt(ctx, userID, now)
	if !codeErr.OK() {
		return ClaimPayload{}, codeErr
	}
	i := slices.IndexFunc(list.Missions, func(status Status) bool { return status.Code == mission })
	if i < 0 {
		return ClaimPayload{}, code.ModelNotFound.Err()
	}
	payload := ClaimPayload{Mission: list.Missions[i]}
	if !payload.Mission.isDone() {
		return ClaimPayload{}, code.MissionNotDone.Err()
	}

	codeErr = s.repository.TxFuncCode(ctx, func(txRepo *repository.Repository) code.I {
		err := txRepo.UserMissionClaim.CreateOne(ctx, usermissionclaimrepo.CreateOneParam{
			UserID:    userID,
			Mission:   mission,
			ClaimedOn: gameday.Date(now),
		})
		if pgerror.IsUniqueViolation(err) {
			return code.MissionAlreadyClaimed.Err()
		}
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}

		if err := txRepo.UserBalance.Ensure(ctx, userID); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		payload.Balance, _, err = txRepo.UserBalance.AddCoin(ctx, userID, payload.Mission.Reward)
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		return code.OK()
	})
	if !codeErr.OK() {
		return ClaimPayload{}, codeErr
	}
	payload.Mission.IsClaimed = true
	return payload, code.OK()
}
