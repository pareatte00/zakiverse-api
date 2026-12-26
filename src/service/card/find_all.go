package card

import (
	"context"

	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/core/pagination"
	cardrepo "github.com/zakiverse/zakiverse-api/src/repository/card"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type FindAllParam = cardrepo.FindAllParam

type FindAllPayload struct {
	Data       []Detail
	Pagination pagination.Param
}

func (s *Service) FindAll(ctx context.Context, param FindAllParam) (FindAllPayload, code.I) {
	result, err := s.repository.Card.FindAll(ctx, param)
	if err != nil {
		return FindAllPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	return FindAllPayload{
		Data:       result.Data,
		Pagination: result.Pagination,
	}, code.OK()
}
