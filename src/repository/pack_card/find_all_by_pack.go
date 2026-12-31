package packcard

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// Detail is a pack entry with the card it grants.
type Detail struct {
	modelx.PackCard

	Card    modelx.Card
	Anime   modelx.Anime
	CardTag modelx.CardTag
}

func (r *Repository) FindAllByPack(ctx context.Context, packID uuid.UUID) (rows []Detail, err error) {
	stmt := postgres.SELECT(PackCard.AllColumns, Card.AllColumns, Anime.AllColumns.Except(Anime.Synopsis), CardTag.AllColumns).
		FROM(
			PackCard.
				INNER_JOIN(Card, Card.ID.EQ(PackCard.CardID)).
				INNER_JOIN(Anime, Anime.ID.EQ(Card.AnimeID)).
				INNER_JOIN(CardTag, CardTag.ID.EQ(Card.TagID)),
		).
		WHERE(PackCard.PackID.EQ(postgres.UUID(packID))).
		ORDER_BY(Card.Rarity.ASC(), Card.Name.ASC(), PackCard.ID.ASC())

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
