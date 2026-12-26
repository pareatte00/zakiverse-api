package pack

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAllNextByPool returns the packs the next rotation activates: the ones
// activated longest ago (never-activated first), then by rotation_order.
func (r *Repository) FindAllNextByPool(ctx context.Context, poolID uuid.UUID, activeCount int32) (rows []modelx.Pack, err error) {
	stmt := postgres.SELECT(Pack.AllColumns).
		FROM(Pack).
		WHERE(Pack.PoolID.EQ(postgres.UUID(poolID))).
		ORDER_BY(
			Pack.LastPoolActivatedAt.ASC().NULLS_FIRST(),
			Pack.RotationOrder.ASC().NULLS_LAST(),
			Pack.SortOrder.ASC(),
			Pack.ID.ASC(),
		).
		LIMIT(int64(activeCount))

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
