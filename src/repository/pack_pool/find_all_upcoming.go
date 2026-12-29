package packpool

import (
	"context"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAllUpcoming returns the pools that open, close or rotate some time after now.
func (r *Repository) FindAllUpcoming(ctx context.Context, now time.Time) (rows []modelx.PackPool, err error) {
	at := postgres.TimestampzT(now)
	stmt := postgres.SELECT(PackPool.AllColumns).
		FROM(PackPool).
		WHERE(
			PackPool.OpenAt.GT(at).
				OR(PackPool.CloseAt.GT(at)).
				OR(PackPool.NextRotationAt.GT(at)),
		)

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
