package inbox

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// DeleteOne takes a message out of every inbox. What was claimed stays with the players.
func (s *Service) DeleteOne(ctx context.Context, id uuid.UUID) code.I {
	found, err := s.repository.InboxMessage.DeleteOne(ctx, id)
	if err != nil {
		return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return code.ModelNotFound.Err()
	}
	return code.OK()
}
