package usercard

import (
	"context"

	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/core/pagination"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	usercardrepo "github.com/zakiverse/zakiverse-api/src/repository/user_card"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type FindAllParam = usercardrepo.FindAllParam

type FindAllPayload struct {
	Data       []modelx.UserCard
	Pagination pagination.Param
}

func (s *Service) FindAll(ctx context.Context, param FindAllParam) (FindAllPayload, code.I) {
	result, err := s.repository.UserCard.FindAll(ctx, param)
	if err != nil {
		return FindAllPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	return FindAllPayload{
		Data:       result.Data,
		Pagination: result.Pagination,
	}, code.OK()
}
