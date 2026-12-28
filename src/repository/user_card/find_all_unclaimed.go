package usercard

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAllUnclaimed returns the user's cards at the top level whose prize was not taken.
func (r *Repository) FindAllUnclaimed(ctx context.Context, userID uuid.UUID) (cards []modelx.Card, err error) {
	stmt := postgres.SELECT(Card.ID, Card.Rarity).
		FROM(UserCard.INNER_JOIN(Card, Card.ID.EQ(UserCard.CardID))).
		WHERE(
			UserCard.UserID.EQ(postgres.UUID(userID)).
				AND(UserCard.Level.EQ(postgres.Int32(MaxLevel))).
				AND(UserCard.PrizeClaimedAt.IS_NULL()),
		)

	if err = stmt.QueryContext(ctx, r.db, &cards); err != nil {
		return nil, trace.Wrap(err)
	}
	return cards, nil
}
