package usercard

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) DeleteOneByUserAndCard(ctx context.Context, userID, cardID uuid.UUID) (rowsAffected int64, err error) {
	stmt := UserCard.DELETE().WHERE(
		UserCard.UserID.EQ(postgres.UUID(userID)).
			AND(UserCard.CardID.EQ(postgres.UUID(cardID))),
	)

	res, err := stmt.ExecContext(ctx, r.db)
	if err != nil {
		return 0, trace.Wrap(err)
	}
	return res.RowsAffected()
}
