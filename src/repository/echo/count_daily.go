package echo

import (
	"context"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// CountDaily counts the daily echoes the game day already has.
func (r *Repository) CountDaily(ctx context.Context, day time.Time) (int, error) {
	var out struct{ Count int64 }
	stmt := postgres.SELECT(postgres.COUNT(Echo.ID).AS("count")).
		FROM(Echo).
		WHERE(Echo.DailyOn.EQ(postgres.DateT(day)))

	if err := stmt.QueryContext(ctx, r.db, &out); err != nil {
		return 0, trace.Wrap(err)
	}
	return int(out.Count), nil
}
