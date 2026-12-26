package checkinplan

import (
	"context"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAllOpen returns the active plans whose time window contains now.
func (r *Repository) FindAllOpen(ctx context.Context, now time.Time) (rows []modelx.CheckInPlan, err error) {
	at := postgres.TimestampzT(now)
	stmt := postgres.SELECT(CheckInPlan.AllColumns).
		FROM(CheckInPlan).
		WHERE(
			CheckInPlan.IsActive.IS_TRUE().
				AND(CheckInPlan.StartsAt.IS_NULL().OR(CheckInPlan.StartsAt.LT_EQ(at))).
				AND(CheckInPlan.EndsAt.IS_NULL().OR(CheckInPlan.EndsAt.GT(at))),
		).
		ORDER_BY(CheckInPlan.SortOrder.ASC(), CheckInPlan.CreatedAt.DESC())

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
