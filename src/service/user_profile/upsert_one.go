package userprofile

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	pgerror "github.com/zakiverse/zakiverse-api/src/repository/pg_error"
	userprofilerepo "github.com/zakiverse/zakiverse-api/src/repository/user_profile"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

const maxShowcaseCards = 6

type UpsertOneParam struct {
	UserID        uuid.UUID
	DisplayName   string
	Bio           string
	ShowcaseCards []uuid.UUID
}

func (s *Service) UpsertOne(ctx context.Context, param UpsertOneParam) (Detail, code.I) {
	if len(param.ShowcaseCards) > maxShowcaseCards {
		return Detail{}, code.ShowcaseTooMany.Err()
	}

	levels, err := s.repository.UserCard.FindLevels(ctx, param.UserID, param.ShowcaseCards)
	if err != nil {
		return Detail{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	for _, id := range param.ShowcaseCards {
		if _, owned := levels[id]; !owned {
			return Detail{}, code.ShowcaseCardNotOwned.Err()
		}
	}

	showcase, err := json.Marshal(append([]uuid.UUID{}, param.ShowcaseCards...))
	if err != nil {
		return Detail{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	profile, err := s.repository.UserProfile.UpsertOne(ctx, userprofilerepo.UpsertOneParam{
		UserID:        param.UserID,
		DisplayName:   param.DisplayName,
		Bio:           param.Bio,
		ShowcaseCards: string(showcase),
	})
	if pgerror.IsUniqueViolation(err) {
		return Detail{}, code.DisplayNameTaken.Err()
	}
	if err != nil {
		return Detail{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return s.detail(ctx, profile)
}
