package pack

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (s *Service) RemoveCards(ctx context.Context, packID uuid.UUID, cardIDs []uuid.UUID) code.I {
	if _, err := s.repository.PackCard.DeleteMany(ctx, packID, cardIDs); err != nil {
		return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return code.OK()
}
