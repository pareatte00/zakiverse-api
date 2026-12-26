package usercheckin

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

// FindOneForUpdate locks the record until the transaction ends, so two claims
// at once cannot both pass the interval check.
func (r *Repository) FindOneForUpdate(ctx context.Context, userID, planID uuid.UUID) (row modelx.UserCheckIn, found bool, err error) {
	stmt := postgres.SELECT(UserCheckIn.AllColumns).
		FROM(UserCheckIn).
		WHERE(
			UserCheckIn.UserID.EQ(postgres.UUID(userID)).
				AND(UserCheckIn.PlanID.EQ(postgres.UUID(planID))),
		).
		FOR(postgres.UPDATE())

	if err = stmt.QueryContext(ctx, r.db, &row); err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return row, false, nil
		}
		return row, false, trace.Wrap(err)
	}
	return row, true, nil
}
