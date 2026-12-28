package userday

import (
	"context"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// CheckInOne keeps the first time the player took the daily reward on a game day.
func (r *Repository) CheckInOne(ctx context.Context, userID uuid.UUID, day, now time.Time) error {
	_, err := UserDay.INSERT(UserDay.UserID, UserDay.Day, UserDay.CheckedInAt).
		MODEL(model.UserDay{UserID: userID, Day: day, CheckedInAt: &now}).
		ON_CONFLICT(UserDay.UserID, UserDay.Day).DO_UPDATE(postgres.SET(
		UserDay.CheckedInAt.SET(postgres.TimestampzExp(postgres.COALESCE(UserDay.CheckedInAt, UserDay.EXCLUDED.CheckedInAt))),
	)).ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
