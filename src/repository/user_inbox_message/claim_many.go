package userinboxmessage

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// ClaimMany marks messages the player has read as claimed and returns the ones
// that were not yet, so a double tap finds nothing left.
func (r *Repository) ClaimMany(ctx context.Context, userID uuid.UUID, messageIDs []uuid.UUID) (rows []modelx.UserInboxMessage, err error) {
	if len(messageIDs) == 0 {
		return nil, nil
	}

	stmt := UserInboxMessage.UPDATE(UserInboxMessage.ClaimedAt).
		SET(postgres.NOW()).
		WHERE(
			UserInboxMessage.UserID.EQ(postgres.UUID(userID)).
				AND(filter.InUUIDs(UserInboxMessage.MessageID, messageIDs)).
				AND(UserInboxMessage.ClaimedAt.IS_NULL()),
		).
		RETURNING(UserInboxMessage.AllColumns)

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
