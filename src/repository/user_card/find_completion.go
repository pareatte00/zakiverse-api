package usercard

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type Completion struct {
	Rarity string `alias:"completion.rarity"`
	Owned  int64  `alias:"completion.owned"`
	Total  int64  `alias:"completion.total"`
}

// FindCompletion counts, per rarity, the cards that exist and the ones the user owns.
func (r *Repository) FindCompletion(ctx context.Context, userID uuid.UUID) (rows []Completion, err error) {
	stmt := postgres.SELECT(
		Card.Rarity.AS("completion.rarity"),
		postgres.COUNT(UserCard.ID).AS("completion.owned"),
		postgres.COUNT(postgres.STAR).AS("completion.total"),
	).
		FROM(Card.LEFT_JOIN(UserCard,
			UserCard.CardID.EQ(Card.ID).AND(UserCard.UserID.EQ(postgres.UUID(userID))),
		)).
		GROUP_BY(Card.Rarity).
		ORDER_BY(Card.Rarity.ASC())

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
