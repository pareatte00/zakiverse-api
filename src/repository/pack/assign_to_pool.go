package pack

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// AssignToPool puts the listed packs in the pool and returns how many matched.
func (r *Repository) AssignToPool(ctx context.Context, poolID uuid.UUID, ids []uuid.UUID) (rowsAffected int64, err error) {
	if len(ids) == 0 {
		return 0, nil
	}

	stmt := Pack.UPDATE(Pack.PoolID).
		SET(postgres.UUID(poolID)).
		WHERE(filter.InUUIDs(Pack.ID, ids))

	res, err := stmt.ExecContext(ctx, r.db)
	if err != nil {
		return 0, trace.Wrap(err)
	}
	return res.RowsAffected()
}
