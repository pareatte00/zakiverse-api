package friend

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindStatus says what another player is to the one who looks.
func (s *Service) FindStatus(ctx context.Context, userID, otherID uuid.UUID) (Status, code.I) {
	rows, err := s.repository.Friendship.FindAllByUser(ctx, userID)
	if err != nil {
		return StatusNone, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	for _, row := range rows {
		if row.Account.ID == otherID {
			return statusOf(row.Friendship, userID), code.OK()
		}
	}
	return StatusNone, code.OK()
}
