package usercard

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// CountByPacks maps each of packIDs to how many of its cards the user owns; a
// pack with none is missing from the map.
func (r *Repository) CountByPacks(ctx context.Context, userID uuid.UUID, packIDs []uuid.UUID) (map[uuid.UUID]int64, error) {
	counts := make(map[uuid.UUID]int64, len(packIDs))
	if len(packIDs) == 0 {
		return counts, nil
	}

	var rows []struct {
		PackID uuid.UUID
		Owned  int64
	}
	stmt := postgres.SELECT(
		PackCard.PackID.AS("pack_id"),
		postgres.COUNT(UserCard.ID).AS("owned"),
	).
		FROM(PackCard.INNER_JOIN(UserCard,
			UserCard.CardID.EQ(PackCard.CardID).AND(UserCard.UserID.EQ(postgres.UUID(userID))),
		)).
		WHERE(filter.InUUIDs(PackCard.PackID, packIDs)).
		GROUP_BY(PackCard.PackID)

	if err := stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	for _, row := range rows {
		counts[row.PackID] = row.Owned
	}
	return counts, nil
}
