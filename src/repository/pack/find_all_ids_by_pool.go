package pack

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) FindAllIdsByPool(ctx context.Context, poolID uuid.UUID) ([]uuid.UUID, error) {
	var rows []modelx.Pack
	stmt := postgres.SELECT(Pack.ID).
		FROM(Pack).
		WHERE(Pack.PoolID.EQ(postgres.UUID(poolID)))

	if err := stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}

	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	return ids, nil
}
