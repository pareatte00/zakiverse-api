package checkinplan

import (
	"context"

	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/core/pagination"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	checkinplanrepo "github.com/zakiverse/zakiverse-api/src/repository/check_in_plan"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type FindAllParam = checkinplanrepo.FindAllParam

type FindAllPayload struct {
	Data       []modelx.CheckInPlan
	Pagination pagination.Param
}

func (s *Service) FindAll(ctx context.Context, param FindAllParam) (FindAllPayload, code.I) {
	result, err := s.repository.CheckInPlan.FindAll(ctx, param)
	if err != nil {
		return FindAllPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	return FindAllPayload{
		Data:       result.Data,
		Pagination: result.Pagination,
	}, code.OK()
}
