package userday

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAllByUser returns every game day the player came by, oldest first.
func (r *Repository) FindAllByUser(ctx context.Context, userID uuid.UUID) (rows []modelx.UserDay, err error) {
	stmt := postgres.SELECT(UserDay.AllColumns).
		FROM(UserDay).
		WHERE(UserDay.UserID.EQ(postgres.UUID(userID))).
		ORDER_BY(UserDay.Day.ASC())

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
