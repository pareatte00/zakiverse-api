package inboxmessage

import (
	"context"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// Received is a message as one player sees it.
type Received struct {
	modelx.InboxMessage

	ReadAt    *time.Time
	ClaimedAt *time.Time
}

type FindAllByUserParam struct {
	UserID uuid.UUID
	// JoinedAt hides the news from before the player was here. Gifts and new
	// packs stay, so a new player also gets to see the packs that are open.
	JoinedAt time.Time
	Since    time.Time
	Now      time.Time
	Limit    int64
}

// FindAllByUser returns the messages to a player and to everybody, newest first.
// A gift nobody can claim any more is gone, unless the player did.
func (r *Repository) FindAllByUser(ctx context.Context, param FindAllByUserParam) (rows []Received, err error) {
	isGift := InboxMessage.Coin.GT(postgres.Int32(0)).OR(InboxMessage.EchoTicket.GT(postgres.Int32(0)))
	hasPacks := postgres.RawBool("inbox_message.pack_ids <> '[]'::jsonb")
	stmt := postgres.SELECT(
		InboxMessage.AllColumns,
		UserInboxMessage.ReadAt.AS("received.read_at"),
		UserInboxMessage.ClaimedAt.AS("received.claimed_at"),
	).
		FROM(InboxMessage.LEFT_JOIN(UserInboxMessage,
			UserInboxMessage.MessageID.EQ(InboxMessage.ID).
				AND(UserInboxMessage.UserID.EQ(postgres.UUID(param.UserID))),
		)).
		WHERE(
			InboxMessage.UserID.IS_NULL().OR(InboxMessage.UserID.EQ(postgres.UUID(param.UserID))).
				AND(InboxMessage.CreatedAt.GT(postgres.TimestampzT(param.Since))).
				AND(isGift.OR(hasPacks).OR(InboxMessage.CreatedAt.GT(postgres.TimestampzT(param.JoinedAt)))).
				AND(
					InboxMessage.ExpiresAt.IS_NULL().
						OR(InboxMessage.ExpiresAt.GT(postgres.TimestampzT(param.Now))).
						OR(UserInboxMessage.ClaimedAt.IS_NOT_NULL()),
				),
		).
		ORDER_BY(InboxMessage.ID.DESC()).
		LIMIT(param.Limit)

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
