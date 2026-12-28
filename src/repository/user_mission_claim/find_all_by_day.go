package usermissionclaim

import (
	"context"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) FindAllByDay(ctx context.Context, userID uuid.UUID, day time.Time) (rows []modelx.UserMissionClaim, err error) {
	stmt := postgres.SELECT(UserMissionClaim.AllColumns).
		FROM(UserMissionClaim).
		WHERE(
			UserMissionClaim.UserID.EQ(postgres.UUID(userID)).
				AND(UserMissionClaim.ClaimedOn.EQ(postgres.DateT(day))),
		)

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
