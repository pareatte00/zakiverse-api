package pack

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindOwned maps each of the pack's cards the user owns to its row.
func (s *Service) FindOwned(ctx context.Context, userID uuid.UUID, cards []CardDetail) (map[uuid.UUID]modelx.UserCard, code.I) {
	cardIDs := make([]uuid.UUID, len(cards))
	for i, card := range cards {
		cardIDs[i] = card.CardID
	}

	owned, err := s.repository.UserCard.FindAllByCards(ctx, userID, cardIDs)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return owned, code.OK()
}
