package echo

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CardDetail struct {
	modelx.EchoCard

	Card    modelx.Card
	Anime   modelx.Anime
	CardTag modelx.CardTag
}

// FindCards maps each echo to its cards, in the order they came out of the pack.
func (r *Repository) FindCards(ctx context.Context, echoIDs []uuid.UUID) (map[uuid.UUID][]CardDetail, error) {
	cards := make(map[uuid.UUID][]CardDetail, len(echoIDs))
	if len(echoIDs) == 0 {
		return cards, nil
	}

	var rows []CardDetail
	stmt := postgres.SELECT(EchoCard.AllColumns, Card.AllColumns, Anime.AllColumns.Except(Anime.Synopsis), CardTag.AllColumns).
		FROM(
			EchoCard.
				INNER_JOIN(Card, Card.ID.EQ(EchoCard.CardID)).
				INNER_JOIN(Anime, Anime.ID.EQ(Card.AnimeID)).
				INNER_JOIN(CardTag, CardTag.ID.EQ(Card.TagID)),
		).
		WHERE(filter.InUUIDs(EchoCard.EchoID, echoIDs)).
		ORDER_BY(EchoCard.EchoID.ASC(), EchoCard.Position.ASC())

	if err := stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	for _, row := range rows {
		cards[row.EchoID] = append(cards[row.EchoID], row)
	}
	return cards, nil
}
