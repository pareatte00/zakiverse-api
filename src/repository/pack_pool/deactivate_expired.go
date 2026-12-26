package packpool

import (
	"context"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) DeactivateExpired(ctx context.Context, now time.Time) (rows []modelx.PackPool, err error) {
	at := postgres.TimestampzT(now)
	stmt := PackPool.UPDATE(PackPool.IsActive).
		SET(postgres.Bool(false)).
		WHERE(
			PackPool.IsActive.IS_TRUE().
				AND(PackPool.CloseAt.LT_EQ(at)),
		).
		RETURNING(PackPool.AllColumns)

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
