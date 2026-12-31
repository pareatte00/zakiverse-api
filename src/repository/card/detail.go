package card

import (
	"github.com/go-jet/jet/v2/postgres"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
)

// Detail is a card with the anime and tag it always belongs to.
type Detail struct {
	modelx.Card

	Anime   modelx.Anime
	CardTag modelx.CardTag
}

// The synopsis stays out: it is long, only the admin page of an anime shows it, and
// it would come again with every card.
func detailColumns() postgres.ProjectionList {
	return postgres.ProjectionList{Card.AllColumns, Anime.AllColumns.Except(Anime.Synopsis), CardTag.AllColumns}
}

func detailTables() postgres.ReadableTable {
	return Card.
		INNER_JOIN(Anime, Anime.ID.EQ(Card.AnimeID)).
		INNER_JOIN(CardTag, CardTag.ID.EQ(Card.TagID))
}
