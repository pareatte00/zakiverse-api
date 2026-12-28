package userinboxmessage

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// ReadMany notes that the player saw the messages. The first time counts.
func (r *Repository) ReadMany(ctx context.Context, userID uuid.UUID, messageIDs []uuid.UUID) error {
	if len(messageIDs) == 0 {
		return nil
	}

	rows := make([]model.UserInboxMessage, len(messageIDs))
	for i, id := range messageIDs {
		rows[i] = model.UserInboxMessage{UserID: userID, MessageID: id}
	}
	_, err := UserInboxMessage.INSERT(UserInboxMessage.UserID, UserInboxMessage.MessageID).
		MODELS(rows).
		ON_CONFLICT(UserInboxMessage.UserID, UserInboxMessage.MessageID).DO_NOTHING().
		ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
