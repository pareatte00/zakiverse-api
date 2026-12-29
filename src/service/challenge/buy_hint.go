package challenge

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/repository"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

const hintPrice = 50

type HintPayload struct {
	Hints   []string
	CanHint bool
	Coin    int32
}

// BuyHint names one more card of a set. It never names one that the player has
// picked, and the last card stays for them to find.
func (s *Service) BuyHint(ctx context.Context, userID uuid.UUID, setCode string, pickedIDs []uuid.UUID) (HintPayload, code.I) {
	set, codeErr := s.findOpenSet(ctx, userID, setCode)
	if !codeErr.OK() {
		return HintPayload{}, codeErr
	}
	if set.isSolved {
		return HintPayload{}, code.CombineNoHint.Err()
	}
	picked, err := s.findNormalCards(ctx, userID, append([]uuid.UUID{}, pickedIDs...))
	if err != nil {
		return HintPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	var payload HintPayload
	codeErr = s.repository.TxFuncCode(ctx, func(txRepo *repository.Repository) code.I {
		if err := txRepo.UserBalance.Ensure(ctx, userID); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		// Paying first locks the balance, so a double tap cannot buy the same
		// hint twice or one too many.
		balance, ok, err := txRepo.UserBalance.DeductCoin(ctx, userID, hintPrice)
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if !ok {
			return code.InsufficientCoins.Err()
		}
		known, err := (&Service{repository: txRepo}).findHints(ctx, userID)
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		card, ok := set.nextHint(known, picked)
		if !ok {
			return code.CombineNoHint.Err()
		}
		if err := txRepo.UserCombineHint.CreateOne(ctx, userID, card.ID); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		known[card.ID] = true
		payload.Hints = set.hints(known)
		payload.CanHint, payload.Coin = len(payload.Hints) < set.maxHints(), balance.Coin
		return code.OK()
	})
	if !codeErr.OK() {
		return HintPayload{}, codeErr
	}
	return payload, code.OK()
}
