package usercheckin

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) FindAllByUser(ctx context.Context, userID uuid.UUID) (rows []modelx.UserCheckIn, err error) {
	stmt := postgres.SELECT(UserCheckIn.AllColumns).
		FROM(UserCheckIn).
		WHERE(UserCheckIn.UserID.EQ(postgres.UUID(userID)))

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
