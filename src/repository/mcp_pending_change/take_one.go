package mcppendingchange

import (
	"context"
	"errors"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/go-jet/jet/v2/qrm"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// TakeOne deletes the row and returns it, so two callers never both get it.
func (r *Repository) TakeOne(ctx context.Context, id, accountID uuid.UUID, now time.Time) (row modelx.McpPendingChange, found bool, err error) {
	stmt := McpPendingChange.DELETE().
		WHERE(postgres.AND(
			McpPendingChange.ID.EQ(postgres.UUID(id)),
			McpPendingChange.AccountID.EQ(postgres.UUID(accountID)),
			McpPendingChange.ExpiresAt.GT(postgres.TimestampzT(now)),
		)).
		RETURNING(McpPendingChange.AllColumns)

	if err = stmt.QueryContext(ctx, r.db, &row); err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return row, false, nil
		}
		return row, false, trace.Wrap(err)
	}
	return row, true, nil
}

func (r *Repository) DeleteExpired(ctx context.Context, now time.Time) error {
	_, err := McpPendingChange.DELETE().
		WHERE(McpPendingChange.ExpiresAt.LT_EQ(postgres.TimestampzT(now))).
		ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
