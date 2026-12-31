package combineset

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// InSet is one card of a set.
type InSet struct {
	modelx.CombineSetCard

	CombineSet modelx.CombineSet
	Card       modelx.Card
	Anime      modelx.Anime
}

// FindAllActive returns every card of every set that is in the game, set by set. Of
// a card and its anime it reads only the names.
func (r *Repository) FindAllActive(ctx context.Context) (rows []InSet, err error) {
	stmt := postgres.SELECT(CombineSetCard.AllColumns, CombineSet.AllColumns, Card.ID, Card.Name, Anime.ID, Anime.Title).
		FROM(
			CombineSetCard.
				INNER_JOIN(CombineSet, CombineSet.ID.EQ(CombineSetCard.SetID)).
				INNER_JOIN(Card, Card.ID.EQ(CombineSetCard.CardID)).
				INNER_JOIN(Anime, Anime.ID.EQ(Card.AnimeID)),
		).
		WHERE(CombineSet.IsActive.IS_TRUE()).
		ORDER_BY(CombineSet.Sort, CombineSet.ID, CombineSetCard.Sort, CombineSetCard.ID)

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
