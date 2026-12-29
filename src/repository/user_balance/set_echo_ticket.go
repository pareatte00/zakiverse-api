package userbalance

import (
	"context"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// SetEchoTicket stores how many Echo tickets the player has, and since when the
// next free one is on its way. Work out both from a balance this transaction has
// locked.
func (r *Repository) SetEchoTicket(ctx context.Context, userID uuid.UUID, tickets int32, since time.Time) error {
	stmt := UserBalance.UPDATE(UserBalance.EchoTicket, UserBalance.EchoTicketAt).
		SET(postgres.Int32(tickets), postgres.TimestampzT(since)).
		WHERE(UserBalance.UserID.EQ(postgres.UUID(userID)))

	_, err := stmt.ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
