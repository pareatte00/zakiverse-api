package usercombinehint

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAllByUser returns the hints a player paid for, oldest first.
func (r *Repository) FindAllByUser(ctx context.Context, userID uuid.UUID) (rows []modelx.UserCombineHint, err error) {
	stmt := postgres.SELECT(UserCombineHint.AllColumns).
		FROM(UserCombineHint).
		WHERE(UserCombineHint.UserID.EQ(postgres.UUID(userID))).
		ORDER_BY(UserCombineHint.CreatedAt.ASC())

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
