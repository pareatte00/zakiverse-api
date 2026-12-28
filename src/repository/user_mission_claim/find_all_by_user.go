package usermissionclaim

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAllByUser returns every mission the player was ever paid for, oldest first.
func (r *Repository) FindAllByUser(ctx context.Context, userID uuid.UUID) (rows []modelx.UserMissionClaim, err error) {
	stmt := postgres.SELECT(UserMissionClaim.AllColumns).
		FROM(UserMissionClaim).
		WHERE(UserMissionClaim.UserID.EQ(postgres.UUID(userID))).
		ORDER_BY(UserMissionClaim.ClaimedOn.ASC())

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
