package adminchange

import (
	"context"

	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/core/pagination"
	adminchangerepo "github.com/zakiverse/zakiverse-api/src/repository/admin_change"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type FindAllParam = adminchangerepo.FindAllParam

type FindAllPayload struct {
	Data       []adminchangerepo.Detail
	Pagination pagination.Param
}

func (s *Service) FindAll(ctx context.Context, param FindAllParam) (FindAllPayload, code.I) {
	result, err := s.repository.AdminChange.FindAll(ctx, param)
	if err != nil {
		return FindAllPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return FindAllPayload{Data: result.Data, Pagination: result.Pagination}, code.OK()
}
