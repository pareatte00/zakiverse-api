package pack

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAllReleased returns the packs players have been able to open: the ones
// offered now, currentIDs and those announced, those a rotation activated before, and those somebody
// opened. Packs that are still to come or in no opened pool are not in it.
func (r *Repository) FindAllReleased(ctx context.Context, currentIDs []uuid.UUID) (rows []modelx.Pack, err error) {
	released := Pack.LastPoolActivatedAt.IS_NOT_NULL().
		OR(Pack.AnnouncedAt.IS_NOT_NULL()).
		OR(postgres.EXISTS(
			postgres.SELECT(UserPullHistory.ID).
				FROM(UserPullHistory).
				WHERE(UserPullHistory.PackID.EQ(Pack.ID)),
		))
	if len(currentIDs) > 0 {
		released = released.OR(filter.InUUIDs(Pack.ID, currentIDs))
	}

	stmt := postgres.SELECT(Pack.AllColumns).
		FROM(Pack).
		WHERE(filter.InOpenedPool().AND(released))

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
