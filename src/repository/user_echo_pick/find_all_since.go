package userechopick

import (
	"context"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAllSince returns the user's picks of day and later.
func (r *Repository) FindAllSince(ctx context.Context, userID uuid.UUID, day time.Time) (rows []modelx.UserEchoPick, err error) {
	stmt := postgres.SELECT(UserEchoPick.AllColumns).
		FROM(UserEchoPick).
		WHERE(
			UserEchoPick.UserID.EQ(postgres.UUID(userID)).
				AND(UserEchoPick.PickedOn.GT_EQ(postgres.DateT(day))),
		)

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
