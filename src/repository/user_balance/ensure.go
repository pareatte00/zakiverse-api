package userbalance

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// Ensure creates the user's balance at 0 when it does not exist yet.
func (r *Repository) Ensure(ctx context.Context, userID uuid.UUID) error {
	stmt := UserBalance.INSERT(UserBalance.UserID, UserBalance.Coin).
		MODEL(model.UserBalance{UserID: userID}).
		ON_CONFLICT(UserBalance.UserID).DO_NOTHING()

	_, err := stmt.ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
