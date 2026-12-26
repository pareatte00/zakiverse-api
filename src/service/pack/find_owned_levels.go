package pack

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindOwnedLevels maps each of the pack's cards the user owns to its level.
func (s *Service) FindOwnedLevels(ctx context.Context, userID uuid.UUID, cards []CardDetail) (map[uuid.UUID]int32, code.I) {
	cardIDs := make([]uuid.UUID, len(cards))
	for i, card := range cards {
		cardIDs[i] = card.CardID
	}

	levels, err := s.repository.UserCard.FindLevels(ctx, userID, cardIDs)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return levels, code.OK()
}
