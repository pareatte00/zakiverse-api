package userpullhistory

import (
	"context"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// CountPacksSince counts the whole packs the user opened since a moment. History
// holds cards, so each pack's cards are divided by how many one opening gives.
func (r *Repository) CountPacksSince(ctx context.Context, userID uuid.UUID, since time.Time) (int32, error) {
	var rows []struct {
		Cards        int64 `alias:"cards"`
		CardsPerPull int32 `alias:"cards_per_pull"`
	}
	stmt := postgres.SELECT(
		postgres.COUNT(postgres.STAR).AS("cards"),
		Pack.CardsPerPull.AS("cards_per_pull"),
	).
		FROM(UserPullHistory.INNER_JOIN(Pack, Pack.ID.EQ(UserPullHistory.PackID))).
		WHERE(
			UserPullHistory.UserID.EQ(postgres.UUID(userID)).
				AND(UserPullHistory.PulledAt.GT_EQ(postgres.TimestampzT(since))),
		).
		GROUP_BY(Pack.ID)

	if err := stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return 0, trace.Wrap(err)
	}

	var packs int32
	for _, row := range rows {
		packs += int32(row.Cards) / max(row.CardsPerPull, 1)
	}
	return packs, nil
}
