package inboxmessage

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) DeleteOne(ctx context.Context, id uuid.UUID) (found bool, err error) {
	result, err := InboxMessage.DELETE().
		WHERE(InboxMessage.ID.EQ(postgres.UUID(id))).
		ExecContext(ctx, r.db)
	if err != nil {
		return false, trace.Wrap(err)
	}
	count, err := result.RowsAffected()
	return count > 0, trace.Wrap(err)
}
