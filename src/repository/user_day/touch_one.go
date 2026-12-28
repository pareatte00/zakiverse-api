package userday

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// TouchOne notes that the player came by on a game day.
func (r *Repository) TouchOne(ctx context.Context, userID uuid.UUID, day time.Time) error {
	_, err := UserDay.INSERT(UserDay.UserID, UserDay.Day).
		MODEL(model.UserDay{UserID: userID, Day: day}).
		ON_CONFLICT(UserDay.UserID, UserDay.Day).DO_NOTHING().
		ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
