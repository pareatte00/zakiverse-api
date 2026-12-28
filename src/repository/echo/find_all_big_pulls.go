package echo

import (
	"context"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
)

// FindAllBigPulls returns the big pulls of the other players since then, newest
// first, also those that have ended.
func (r *Repository) FindAllBigPulls(ctx context.Context, userID uuid.UUID, since time.Time, limit int64) ([]Detail, error) {
	return r.findAllOfOthers(ctx, userID,
		Echo.IsBigPull.IS_TRUE().
			AND(Echo.DailyOn.IS_NULL()).
			AND(Echo.CreatedAt.GT(postgres.TimestampzT(since))),
		limit)
}
