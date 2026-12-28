package userbalance

import (
	"context"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// SetEchoTicket stores how many Echo tickets are left on a game day. Work out
// tickets from a balance this transaction has locked.
func (r *Repository) SetEchoTicket(ctx context.Context, userID uuid.UUID, tickets int32, day time.Time) error {
	stmt := UserBalance.UPDATE(UserBalance.EchoTicket, UserBalance.EchoTicketDay).
		SET(postgres.Int32(tickets), postgres.DateT(day)).
		WHERE(UserBalance.UserID.EQ(postgres.UUID(userID)))

	_, err := stmt.ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
