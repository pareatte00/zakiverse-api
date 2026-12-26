package userprofile

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/core/pagination"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	userprofilerepo "github.com/zakiverse/zakiverse-api/src/repository/user_profile"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type FindAllParam = userprofilerepo.FindAllParam

type Summary struct {
	Profile     modelx.UserProfile
	TotalCards  int64
	LoginStreak int32
}

type FindAllPayload struct {
	Data       []Summary
	Pagination pagination.Param
}

func (s *Service) FindAll(ctx context.Context, param FindAllParam) (FindAllPayload, code.I) {
	result, err := s.repository.UserProfile.FindAll(ctx, param)
	if err != nil {
		return FindAllPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	userIDs := make([]uuid.UUID, len(result.Data))
	for i, profile := range result.Data {
		userIDs[i] = profile.UserID
	}
	cards, err := s.repository.UserCard.CountByUsers(ctx, userIDs)
	if err != nil {
		return FindAllPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	streaks, err := s.repository.UserCheckIn.FindMaxStreaks(ctx, userIDs)
	if err != nil {
		return FindAllPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	data := make([]Summary, len(result.Data))
	for i, profile := range result.Data {
		data[i] = Summary{Profile: profile, TotalCards: cards[profile.UserID], LoginStreak: streaks[profile.UserID]}
	}
	return FindAllPayload{Data: data, Pagination: result.Pagination}, code.OK()
}
