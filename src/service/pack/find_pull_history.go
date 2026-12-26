package pack

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/core/pagination"
	userpullhistoryrepo "github.com/zakiverse/zakiverse-api/src/repository/user_pull_history"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type FindPullHistoryPayload struct {
	Data       []userpullhistoryrepo.Detail
	Pagination pagination.Param
}

func (s *Service) FindPullHistory(ctx context.Context, userID, packID uuid.UUID, page pagination.Param) (FindPullHistoryPayload, code.I) {
	result, err := s.repository.UserPullHistory.FindAll(ctx, userpullhistoryrepo.FindAllParam{
		Pagination: page,
		UserID:     &userID,
		PackID:     &packID,
	})
	if err != nil {
		return FindPullHistoryPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return FindPullHistoryPayload{Data: result.Data, Pagination: result.Pagination}, code.OK()
}
