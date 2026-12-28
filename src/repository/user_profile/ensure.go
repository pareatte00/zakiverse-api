package userprofile

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// Ensure creates an empty profile for a player who has none.
func (r *Repository) Ensure(ctx context.Context, userID uuid.UUID) error {
	_, err := UserProfile.INSERT(UserProfile.UserID).
		MODEL(model.UserProfile{UserID: userID}).
		ON_CONFLICT(UserProfile.UserID).DO_NOTHING().
		ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
