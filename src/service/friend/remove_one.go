package friend

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// RemoveOne ends a friendship, declines a request or takes one back.
func (s *Service) RemoveOne(ctx context.Context, userID, otherID uuid.UUID) code.I {
	if err := s.repository.Friendship.DeleteOne(ctx, userID, otherID); err != nil {
		return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return code.OK()
}
