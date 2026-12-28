package friend

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	pgerror "github.com/zakiverse/zakiverse-api/src/repository/pg_error"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// AddOne asks otherID to be friends, or accepts if they have asked already.
// Asking a friend or asking twice changes nothing.
func (s *Service) AddOne(ctx context.Context, userID, otherID uuid.UUID) code.I {
	if userID == otherID {
		return code.FriendSelf.Err()
	}

	accepted, err := s.repository.Friendship.AcceptOne(ctx, otherID, userID, time.Now())
	if err != nil {
		return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if accepted {
		return code.OK()
	}

	err = s.repository.Friendship.CreateOne(ctx, userID, otherID)
	switch {
	case pgerror.IsUniqueViolation(err):
		// The two may have asked each other at the same moment, which is a yes from both.
		if _, err := s.repository.Friendship.AcceptOne(ctx, otherID, userID, time.Now()); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		return code.OK()
	case pgerror.IsFKViolation(err):
		return code.ModelNotFound.Err().WithError(err)
	case err != nil:
		return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return code.OK()
}
