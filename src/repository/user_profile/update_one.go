package userprofile

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) UpdateOne(ctx context.Context, userID uuid.UUID, patch modelx.UserProfilePatch) error {
	cols, vals := patch.SetClause()
	if len(cols) == 0 {
		return nil
	}

	_, err := UserProfile.UPDATE(cols).
		SET(vals[0], vals[1:]...).
		WHERE(UserProfile.UserID.EQ(postgres.UUID(userID))).
		ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
