package checkinplan

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) DeleteOne(ctx context.Context, id uuid.UUID) (rowsAffected int64, err error) {
	stmt := CheckInPlan.DELETE().WHERE(CheckInPlan.ID.EQ(postgres.UUID(id)))

	res, err := stmt.ExecContext(ctx, r.db)
	if err != nil {
		return 0, trace.Wrap(err)
	}
	return res.RowsAffected()
}
