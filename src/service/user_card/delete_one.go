package usercard

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (s *Service) DeleteOne(ctx context.Context, userID, cardID uuid.UUID) code.I {
	rowsAffected, err := s.repository.UserCard.DeleteOneByUserAndCard(ctx, userID, cardID)
	if err != nil {
		return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if rowsAffected == 0 {
		return code.ModelNotFound.Err()
	}
	return code.OK()
}
