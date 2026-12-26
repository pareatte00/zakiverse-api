package usercard

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindLevels maps each of cardIDs the user owns to its level; a card missing
// from the map is not owned.
func (r *Repository) FindLevels(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) (map[uuid.UUID]int32, error) {
	levels := make(map[uuid.UUID]int32, len(cardIDs))
	if len(cardIDs) == 0 {
		return levels, nil
	}

	var rows []modelx.UserCard
	stmt := postgres.SELECT(UserCard.ID, UserCard.CardID, UserCard.Level).
		FROM(UserCard).
		WHERE(
			UserCard.UserID.EQ(postgres.UUID(userID)).
				AND(filter.InUUIDs(UserCard.CardID, cardIDs)),
		)

	if err := stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	for _, row := range rows {
		levels[row.CardID] = row.Level
	}
	return levels, nil
}
