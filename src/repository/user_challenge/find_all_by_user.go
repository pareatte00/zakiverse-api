package userchallenge

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAllByUser returns the challenges a player has done, oldest first.
func (r *Repository) FindAllByUser(ctx context.Context, userID uuid.UUID) (rows []modelx.UserChallenge, err error) {
	stmt := postgres.SELECT(UserChallenge.AllColumns).
		FROM(UserChallenge).
		WHERE(UserChallenge.UserID.EQ(postgres.UUID(userID))).
		ORDER_BY(UserChallenge.EarnedAt.ASC())

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
