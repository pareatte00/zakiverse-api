package adminchange

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	adminchangerepo "github.com/zakiverse/zakiverse-api/src/repository/admin_change"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (s *Service) FindOneById(ctx context.Context, id uuid.UUID) (adminchangerepo.Detail, code.I) {
	row, found, err := s.repository.AdminChange.FindOneById(ctx, id)
	if err != nil {
		return row, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return row, code.ModelNotFound.Err()
	}
	return row, code.OK()
}
