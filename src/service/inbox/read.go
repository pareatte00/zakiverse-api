package inbox

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// Read notes that the player saw the messages. Ones they did not get are ignored.
func (s *Service) Read(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) code.I {
	received, err := s.findReceived(ctx, userID, time.Now())
	if err != nil {
		return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	var known []uuid.UUID
	for _, message := range received {
		if message.ReadAt == nil && slices.Contains(ids, message.ID) {
			known = append(known, message.ID)
		}
	}
	if err := s.repository.UserInboxMessage.ReadMany(ctx, userID, known); err != nil {
		return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return code.OK()
}
