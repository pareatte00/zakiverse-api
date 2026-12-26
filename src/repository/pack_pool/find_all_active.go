package packpool

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) FindAllActive(ctx context.Context) (rows []modelx.PackPool, err error) {
	stmt := postgres.SELECT(PackPool.AllColumns).
		FROM(PackPool).
		WHERE(PackPool.IsActive.IS_TRUE()).
		ORDER_BY(PackPool.SortOrder.ASC(), PackPool.CreatedAt.DESC())

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
