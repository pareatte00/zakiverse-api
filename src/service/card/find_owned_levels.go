package card

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindOwnedLevels maps each of cardIDs the user owns to its level.
func (s *Service) FindOwnedLevels(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) (map[uuid.UUID]int32, code.I) {
	levels, err := s.repository.UserCard.FindLevels(ctx, userID, cardIDs)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return levels, code.OK()
}
