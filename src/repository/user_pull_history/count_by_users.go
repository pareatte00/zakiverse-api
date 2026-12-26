package userpullhistory

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// CountByUsers maps each user to their row count; a user with none is missing.
func (r *Repository) CountByUsers(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]int64, error) {
	counts := make(map[uuid.UUID]int64, len(userIDs))
	if len(userIDs) == 0 {
		return counts, nil
	}

	var rows []struct {
		UserID uuid.UUID `alias:"count.user_id"`
		Count  int64     `alias:"count.count"`
	}
	stmt := postgres.SELECT(
		UserPullHistory.UserID.AS("count.user_id"),
		postgres.COUNT(postgres.STAR).AS("count.count"),
	).
		FROM(UserPullHistory).
		WHERE(filter.InUUIDs(UserPullHistory.UserID, userIDs)).
		GROUP_BY(UserPullHistory.UserID)

	if err := stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	for _, row := range rows {
		counts[row.UserID] = row.Count
	}
	return counts, nil
}
