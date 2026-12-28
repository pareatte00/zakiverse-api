package pack

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// CountOwned maps each of packIDs to how many of its cards the user owns.
func (s *Service) CountOwned(ctx context.Context, userID uuid.UUID, packIDs []uuid.UUID) (map[uuid.UUID]int64, code.I) {
	counts, err := s.repository.UserCard.CountByPacks(ctx, userID, packIDs)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return counts, code.OK()
}
