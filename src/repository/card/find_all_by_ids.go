package card

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) FindAllByIds(ctx context.Context, ids []uuid.UUID) (rows []modelx.Card, err error) {
	if len(ids) == 0 {
		return nil, nil
	}

	stmt := postgres.SELECT(Card.AllColumns).
		FROM(Card).
		WHERE(filter.InUUIDs(Card.ID, ids))

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
