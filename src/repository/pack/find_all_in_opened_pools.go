package pack

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAllInOpenedPools returns the packs players may know about, also those that
// still wait for their turn in a pool that rotates.
func (r *Repository) FindAllInOpenedPools(ctx context.Context) (rows []modelx.Pack, err error) {
	stmt := postgres.SELECT(Pack.AllColumns).
		FROM(Pack).
		WHERE(filter.InOpenedPool())

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
