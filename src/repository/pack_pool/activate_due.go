package packpool

import (
	"context"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// ActivateDue opens every inactive pool whose open_at has come. A pool that has
// also passed its close_at stays closed.
func (r *Repository) ActivateDue(ctx context.Context, now time.Time) (rows []modelx.PackPool, err error) {
	at := postgres.TimestampzT(now)
	stmt := PackPool.UPDATE(PackPool.IsActive).
		SET(postgres.Bool(true)).
		WHERE(
			PackPool.IsActive.IS_FALSE().
				AND(PackPool.OpenAt.LT_EQ(at)).
				AND(PackPool.CloseAt.IS_NULL().OR(PackPool.CloseAt.GT(at))),
		).
		RETURNING(PackPool.AllColumns)

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
