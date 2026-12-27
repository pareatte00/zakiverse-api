package mcppendingchange

import (
	"context"
	"time"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CreateOneParam struct {
	AccountID uuid.UUID
	Data      string
	ExpiresAt time.Time
}

func (r *Repository) CreateOne(ctx context.Context, param CreateOneParam) (row modelx.McpPendingChange, err error) {
	stmt := McpPendingChange.INSERT(
		McpPendingChange.AccountID,
		McpPendingChange.Data,
		McpPendingChange.ExpiresAt,
	).MODEL(param).RETURNING(McpPendingChange.AllColumns)

	if err := stmt.QueryContext(ctx, r.db, &row); err != nil {
		return row, trace.Wrap(err)
	}
	return row, nil
}
