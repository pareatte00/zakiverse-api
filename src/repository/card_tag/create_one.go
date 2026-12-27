package cardtag

import (
	"context"

	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CreateOneParam struct {
	Name  string
	Event *model.CardEvent
}

func (r *Repository) CreateOne(ctx context.Context, param CreateOneParam) (row modelx.CardTag, err error) {
	stmt := CardTag.INSERT(
		CardTag.Name,
		CardTag.Event,
	).MODEL(model.CardTag{
		Name:  param.Name,
		Event: param.Event,
	}).RETURNING(CardTag.AllColumns)

	if err := stmt.QueryContext(ctx, r.db, &row); err != nil {
		return row, trace.Wrap(err)
	}
	return row, nil
}
