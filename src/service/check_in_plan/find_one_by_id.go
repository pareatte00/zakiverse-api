package checkinplan

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (s *Service) FindOneById(ctx context.Context, id uuid.UUID) (modelx.CheckInPlan, code.I) {
	result, found, err := s.repository.CheckInPlan.FindOneById(ctx, id)
	if err != nil {
		return modelx.CheckInPlan{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return modelx.CheckInPlan{}, code.ModelNotFound.Err()
	}
	return result, code.OK()
}
