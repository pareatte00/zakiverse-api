package usercard

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAllBrief returns every card a player owns with only its level, name, rarity,
// anime and event. The challenges ask for this after nearly everything a player does.
func (r *Repository) FindAllBrief(ctx context.Context, userID uuid.UUID) (rows []WithCard, err error) {
	stmt := postgres.SELECT(UserCard.ID, UserCard.Level, Card.ID, Card.Name, Card.Rarity, Card.AnimeID, CardTag.ID, CardTag.Event).
		FROM(
			UserCard.
				INNER_JOIN(Card, Card.ID.EQ(UserCard.CardID)).
				INNER_JOIN(CardTag, CardTag.ID.EQ(Card.TagID)),
		).
		WHERE(UserCard.UserID.EQ(postgres.UUID(userID)))

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
