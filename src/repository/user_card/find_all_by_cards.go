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

// FindAllByCards maps each of cardIDs the user owns to its row; a card missing
// from the map is not owned.
func (r *Repository) FindAllByCards(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) (map[uuid.UUID]modelx.UserCard, error) {
	owned := make(map[uuid.UUID]modelx.UserCard, len(cardIDs))
	if len(cardIDs) == 0 {
		return owned, nil
	}

	var rows []modelx.UserCard
	stmt := postgres.SELECT(UserCard.AllColumns).
		FROM(UserCard).
		WHERE(
			UserCard.UserID.EQ(postgres.UUID(userID)).
				AND(filter.InUUIDs(UserCard.CardID, cardIDs)),
		)

	if err := stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	for _, row := range rows {
		owned[row.CardID] = row
	}
	return owned, nil
}
