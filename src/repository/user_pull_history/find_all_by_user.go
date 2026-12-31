package userpullhistory

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// Named is a pull with the name of its card.
type Named struct {
	modelx.UserPullHistory

	Card modelx.Card
}

// FindAllByUser returns every card a player ever pulled, in the order they came. The
// list only grows and is read often, so it has just what the challenges ask for.
func (r *Repository) FindAllByUser(ctx context.Context, userID uuid.UUID) (rows []Named, err error) {
	stmt := postgres.SELECT(
		UserPullHistory.ID,
		UserPullHistory.PackID,
		UserPullHistory.CardID,
		UserPullHistory.Rarity,
		UserPullHistory.IsPity,
		UserPullHistory.IsNew,
		UserPullHistory.PulledAt,
		Card.ID,
		Card.Name,
	).
		FROM(UserPullHistory.INNER_JOIN(Card, Card.ID.EQ(UserPullHistory.CardID))).
		WHERE(UserPullHistory.UserID.EQ(postgres.UUID(userID))).
		ORDER_BY(UserPullHistory.PulledAt.ASC(), UserPullHistory.ID.ASC())

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
