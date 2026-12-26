package pack

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// UnassignFromPool takes every pack out of the pool except the ones in keep.
func (r *Repository) UnassignFromPool(ctx context.Context, poolID uuid.UUID, keep []uuid.UUID) error {
	stmt := Pack.UPDATE(Pack.PoolID).
		SET(postgres.NULL).
		WHERE(filter.And(
			Pack.PoolID.EQ(postgres.UUID(poolID)),
			filter.NotInUUIDs(Pack.ID, keep),
		))

	_, err := stmt.ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
