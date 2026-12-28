package packpool

import (
	"context"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/enum"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAllDueRotation returns the pools whose next rotation has come, and the open
// random ones that never had a pick.
func (r *Repository) FindAllDueRotation(ctx context.Context, now time.Time) (rows []modelx.PackPool, err error) {
	stmt := postgres.SELECT(PackPool.AllColumns).
		FROM(PackPool).
		WHERE(
			PackPool.RotationType.NOT_EQ(enum.RotationType.None).
				AND(
					PackPool.NextRotationAt.LT_EQ(postgres.TimestampzT(now)).
						OR(
							PackPool.IsActive.IS_TRUE().
								AND(PackPool.RotationOrderMode.EQ(enum.RotationOrderMode.Random)).
								AND(PackPool.RoundStartedAt.IS_NULL()),
						),
				),
		)

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
