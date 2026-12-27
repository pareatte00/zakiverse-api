package adminchange

import (
	"context"

	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) CreateOne(ctx context.Context, row modelx.AdminChange) error {
	stmt := AdminChange.INSERT(
		AdminChange.AccountID,
		AdminChange.Method,
		AdminChange.Route,
		AdminChange.Resource,
		AdminChange.ResourceID,
		AdminChange.ResourceName,
		AdminChange.Request,
		AdminChange.Before,
		AdminChange.After,
	).MODEL(row)

	_, err := stmt.ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
