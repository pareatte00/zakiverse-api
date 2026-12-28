package challenge

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/repository"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type ClaimPayload struct {
	// Codes that were paid.
	Codes   []string
	Coin    int32
	Tickets int32
}

// Claim pays the rewards of challenges that are done. They are marked and paid
// together, so a double tap cannot be paid twice.
func (s *Service) Claim(ctx context.Context, userID uuid.UUID, codes []string) (ClaimPayload, code.I) {
	now := time.Now()

	statuses, _, err := s.findAllAt(ctx, userID, now)
	if err != nil {
		return ClaimPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	rewards := map[string]Definition{}
	var ready []string
	for _, status := range statuses {
		if status.IsEarned && !status.IsClaimed && slices.Contains(codes, status.Code) {
			rewards[status.Code] = status.Definition
			ready = append(ready, status.Code)
		}
	}
	if len(ready) == 0 {
		return ClaimPayload{}, code.ChallengeNothingToClaim.Err()
	}

	var payload ClaimPayload
	codeErr := s.repository.TxFuncCode(ctx, func(txRepo *repository.Repository) code.I {
		if _, err := txRepo.UserChallenge.CreateMany(ctx, userID, ready); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		claimed, err := txRepo.UserChallenge.ClaimMany(ctx, userID, ready)
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if len(claimed) == 0 {
			return code.ChallengeNothingToClaim.Err()
		}

		var coin, tickets int32
		for _, row := range claimed {
			payload.Codes = append(payload.Codes, row.Code)
			coin += rewards[row.Code].Coin
			tickets += rewards[row.Code].EchoTicket
		}
		payload.Coin, payload.Tickets, err = txRepo.PayReward(ctx, userID, coin, tickets, now)
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		return code.OK()
	})
	if !codeErr.OK() {
		return ClaimPayload{}, codeErr
	}
	return payload, code.OK()
}
