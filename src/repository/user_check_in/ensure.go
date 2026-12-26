package usercheckin

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// Ensure creates the user's record for a plan when there is none yet.
func (r *Repository) Ensure(ctx context.Context, userID, planID uuid.UUID) error {
	stmt := UserCheckIn.INSERT(UserCheckIn.UserID, UserCheckIn.PlanID).
		MODEL(model.UserCheckIn{UserID: userID, PlanID: planID}).
		ON_CONFLICT(UserCheckIn.UserID, UserCheckIn.PlanID).DO_NOTHING()

	_, err := stmt.ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
