package usercard

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// WithCard is an owned card with everything that belongs to it.
type WithCard struct {
	modelx.UserCard

	Card    modelx.Card
	Anime   modelx.Anime
	CardTag modelx.CardTag
}

// FindAllCards returns every card a player owns.
func (r *Repository) FindAllCards(ctx context.Context, userID uuid.UUID) (rows []WithCard, err error) {
	stmt := postgres.SELECT(UserCard.AllColumns, Card.AllColumns, Anime.AllColumns.Except(Anime.Synopsis), CardTag.AllColumns).
		FROM(
			UserCard.
				INNER_JOIN(Card, Card.ID.EQ(UserCard.CardID)).
				INNER_JOIN(Anime, Anime.ID.EQ(Card.AnimeID)).
				INNER_JOIN(CardTag, CardTag.ID.EQ(Card.TagID)),
		).
		WHERE(UserCard.UserID.EQ(postgres.UUID(userID)))

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
