package challenge

import (
	"context"
	"slices"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/repository"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type TryPayload struct {
	IsSolved bool
	// Belong is how many of the chosen cards are in the set.
	Belong int
}

// TrySet solves a set with exactly its cards. A try costs nothing and uses up no
// card.
func (s *Service) TrySet(ctx context.Context, userID uuid.UUID, setCode string, cardIDs []uuid.UUID) (TryPayload, code.I) {
	set, codeErr := s.findOpenSet(ctx, userID, setCode)
	if !codeErr.OK() {
		return TryPayload{}, codeErr
	}
	picked, err := s.findOwnCards(ctx, userID, cardIDs)
	if err != nil {
		return TryPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	belong, codeErr := set.try(cardIDs, picked)
	if !codeErr.OK() {
		return TryPayload{}, codeErr
	}

	payload := TryPayload{IsSolved: belong == len(set.Cards), Belong: belong}
	if !payload.IsSolved {
		return payload, code.OK()
	}
	codeErr = s.repository.TxFuncCode(ctx, func(txRepo *repository.Repository) code.I {
		codes := []string{set.Code}
		if _, err := txRepo.UserChallenge.CreateMany(ctx, userID, codes); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		// What it gives can be worn right away, so nothing waits to be claimed.
		if _, err := txRepo.UserChallenge.ClaimMany(ctx, userID, codes); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		return code.OK()
	})
	return payload, codeErr
}

// try counts the chosen cards that belong. picked are those the player owns.
func (s Set) try(cardIDs []uuid.UUID, picked []Card) (belong int, codeErr code.I) {
	ids := slices.Clone(cardIDs)
	slices.SortFunc(ids, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })
	if len(slices.Compact(ids)) != len(cardIDs) || len(cardIDs) != len(s.Cards) {
		return 0, code.CombineWrongSize.Err()
	}
	if len(picked) != len(cardIDs) {
		return 0, code.CombineCardNotOwned.Err()
	}
	if slices.ContainsFunc(picked, func(card Card) bool { return card.Event != "" }) {
		return 0, code.CombineEventCard.Err()
	}
	return s.countIn(normalCards(picked)), code.OK()
}
