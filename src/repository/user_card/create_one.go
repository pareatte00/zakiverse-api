package usercard

import (
	"context"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CreateOneParam struct {
	UserID uuid.UUID
	CardID uuid.UUID
}

func (r *Repository) CreateOne(ctx context.Context, param CreateOneParam) (row modelx.UserCard, err error) {
	stmt := UserCard.INSERT(
		UserCard.UserID,
		UserCard.CardID,
	).MODEL(model.UserCard{
		UserID: param.UserID,
		CardID: param.CardID,
	}).RETURNING(UserCard.AllColumns)

	if err := stmt.QueryContext(ctx, r.db, &row); err != nil {
		return row, trace.Wrap(err)
	}
	return row, nil
}
