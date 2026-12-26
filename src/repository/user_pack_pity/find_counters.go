package userpackpity

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindCounters maps each rarity to the user's pulls in the pack since they last
// got it.
func (r *Repository) FindCounters(ctx context.Context, userID, packID uuid.UUID) (map[string]int32, error) {
	var rows []modelx.UserPackPity
	stmt := postgres.SELECT(UserPackPity.AllColumns).
		FROM(UserPackPity).
		WHERE(
			UserPackPity.UserID.EQ(postgres.UUID(userID)).
				AND(UserPackPity.PackID.EQ(postgres.UUID(packID))),
		)

	if err := stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}

	counters := make(map[string]int32, len(rows))
	for _, row := range rows {
		counters[row.Rarity.String()] = row.Counter
	}
	return counters, nil
}
