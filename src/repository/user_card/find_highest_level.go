package usercard

import (
	"context"
	"errors"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/go-jet/jet/v2/qrm"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// HighestLevel is a user's best card: highest level, then owned the longest.
type HighestLevel struct {
	modelx.UserCard

	Card modelx.Card
}

func (r *Repository) FindHighestLevel(ctx context.Context, userID uuid.UUID) (row HighestLevel, found bool, err error) {
	stmt := postgres.SELECT(UserCard.AllColumns, Card.AllColumns).
		FROM(UserCard.INNER_JOIN(Card, Card.ID.EQ(UserCard.CardID))).
		WHERE(UserCard.UserID.EQ(postgres.UUID(userID))).
		ORDER_BY(UserCard.Level.DESC(), UserCard.ObtainedAt.ASC(), UserCard.ID.ASC()).
		LIMIT(1)

	if err = stmt.QueryContext(ctx, r.db, &row); err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return row, false, nil
		}
		return row, false, trace.Wrap(err)
	}
	return row, true, nil
}
