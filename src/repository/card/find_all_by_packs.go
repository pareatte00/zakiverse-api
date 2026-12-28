package card

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// InPack is a card as one pack holds it.
type InPack struct {
	modelx.PackCard

	Card    modelx.Card
	Anime   modelx.Anime
	CardTag modelx.CardTag
}

// FindAllByPacks returns every card of the packs. A card in two of them comes twice.
func (r *Repository) FindAllByPacks(ctx context.Context, packIDs []uuid.UUID) (rows []InPack, err error) {
	if len(packIDs) == 0 {
		return nil, nil
	}

	stmt := postgres.SELECT(PackCard.AllColumns, detailColumns()).
		FROM(detailTables().INNER_JOIN(PackCard, PackCard.CardID.EQ(Card.ID))).
		WHERE(filter.InUUIDs(PackCard.PackID, packIDs))

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
