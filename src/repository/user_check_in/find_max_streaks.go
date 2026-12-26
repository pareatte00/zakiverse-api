package usercheckin

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindMaxStreaks maps each user to their longest current streak over all plans;
// a user who never checked in is missing.
func (r *Repository) FindMaxStreaks(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]int32, error) {
	streaks := make(map[uuid.UUID]int32, len(userIDs))
	if len(userIDs) == 0 {
		return streaks, nil
	}

	var rows []struct {
		UserID uuid.UUID `alias:"streak.user_id"`
		Streak int32     `alias:"streak.streak"`
	}
	stmt := postgres.SELECT(
		UserCheckIn.UserID.AS("streak.user_id"),
		postgres.MAXi(UserCheckIn.Streak).AS("streak.streak"),
	).
		FROM(UserCheckIn).
		WHERE(filter.InUUIDs(UserCheckIn.UserID, userIDs)).
		GROUP_BY(UserCheckIn.UserID)

	if err := stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	for _, row := range rows {
		streaks[row.UserID] = row.Streak
	}
	return streaks, nil
}
