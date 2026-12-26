package userprofile

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type UpsertOneParam struct {
	UserID        uuid.UUID
	DisplayName   string
	Bio           string
	ShowcaseCards string
}

func (r *Repository) UpsertOne(ctx context.Context, param UpsertOneParam) (row modelx.UserProfile, err error) {
	stmt := UserProfile.INSERT(
		UserProfile.UserID,
		UserProfile.DisplayName,
		UserProfile.Bio,
		UserProfile.ShowcaseCards,
	).MODEL(model.UserProfile{
		UserID:        param.UserID,
		DisplayName:   param.DisplayName,
		Bio:           param.Bio,
		ShowcaseCards: param.ShowcaseCards,
	}).ON_CONFLICT(UserProfile.UserID).DO_UPDATE(postgres.SET(
		UserProfile.DisplayName.SET(UserProfile.EXCLUDED.DisplayName),
		UserProfile.Bio.SET(UserProfile.EXCLUDED.Bio),
		UserProfile.ShowcaseCards.SET(UserProfile.EXCLUDED.ShowcaseCards),
	)).RETURNING(UserProfile.AllColumns)

	if err := stmt.QueryContext(ctx, r.db, &row); err != nil {
		return row, trace.Wrap(err)
	}
	return row, nil
}
