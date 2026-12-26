package pack

import (
	"context"

	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/core/pagination"
	packrepo "github.com/zakiverse/zakiverse-api/src/repository/pack"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type FindAllParam = packrepo.FindAllParam

type FindAllPayload struct {
	Data       []packrepo.WithCardCount
	Pagination pagination.Param
}

func (s *Service) FindAll(ctx context.Context, param FindAllParam) (FindAllPayload, code.I) {
	result, err := s.repository.Pack.FindAll(ctx, param)
	if err != nil {
		return FindAllPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	return FindAllPayload{
		Data:       result.Data,
		Pagination: result.Pagination,
	}, code.OK()
}
