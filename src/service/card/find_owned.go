package card

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindOwned reports which of cardIDs the user owns.
func (s *Service) FindOwned(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) (map[uuid.UUID]bool, code.I) {
	levels, err := s.repository.UserCard.FindLevels(ctx, userID, cardIDs)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	owned := make(map[uuid.UUID]bool, len(cardIDs))
	for _, id := range cardIDs {
		_, owned[id] = levels[id]
	}
	return owned, code.OK()
}
