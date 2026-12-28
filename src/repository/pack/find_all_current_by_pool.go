package pack

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAllCurrentByPool returns the packs a pool is offering now: the activeCount
// most recently activated ones, or every pack when activeCount is 0. Packs
// activated in the same rotation share a timestamp, so rotation_order decides
// between them.
func (r *Repository) FindAllCurrentByPool(ctx context.Context, poolID uuid.UUID, activeCount int32) (rows []WithCardCount, err error) {
	stmt := postgres.SELECT(
		Pack.AllColumns,
		postgres.COUNT(PackCard.ID).AS("with_card_count.total_cards"),
		mainEvent().AS("with_card_count.event"),
	).
		FROM(Pack.LEFT_JOIN(PackCard, PackCard.PackID.EQ(Pack.ID))).
		WHERE(Pack.PoolID.EQ(postgres.UUID(poolID))).
		GROUP_BY(Pack.ID).
		ORDER_BY(
			Pack.LastPoolActivatedAt.DESC().NULLS_LAST(),
			Pack.RotationOrder.ASC().NULLS_LAST(),
			Pack.SortOrder.ASC(),
			Pack.ID.ASC(),
		)

	if activeCount > 0 {
		stmt = stmt.LIMIT(int64(activeCount))
	}

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
