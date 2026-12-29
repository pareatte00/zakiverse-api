package packcard

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type PackRef struct {
	ID   uuid.UUID
	Name string
}

// FindPacksByCards maps each of cardIDs to the packs in an opened pool that hold it; a card
// in none is missing from the map.
func (r *Repository) FindPacksByCards(ctx context.Context, cardIDs []uuid.UUID) (map[uuid.UUID][]PackRef, error) {
	packs := make(map[uuid.UUID][]PackRef, len(cardIDs))
	if len(cardIDs) == 0 {
		return packs, nil
	}

	var rows []struct {
		CardID   uuid.UUID
		PackID   uuid.UUID
		PackName string
	}
	stmt := postgres.SELECT(
		PackCard.CardID.AS("card_id"),
		Pack.ID.AS("pack_id"),
		Pack.Name.AS("pack_name"),
	).
		FROM(PackCard.INNER_JOIN(Pack, Pack.ID.EQ(PackCard.PackID))).
		WHERE(filter.InUUIDs(PackCard.CardID, cardIDs).AND(filter.InOpenedPool())).
		ORDER_BY(Pack.SortOrder.ASC(), Pack.CreatedAt.DESC())

	if err := stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	for _, row := range rows {
		packs[row.CardID] = append(packs[row.CardID], PackRef{ID: row.PackID, Name: row.PackName})
	}
	return packs, nil
}
