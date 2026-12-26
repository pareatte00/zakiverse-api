package packpool

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) FindAllIdsByBannerType(ctx context.Context, bannerType model.BannerType) ([]uuid.UUID, error) {
	var rows []modelx.PackPool
	stmt := postgres.SELECT(PackPool.ID).
		FROM(PackPool).
		WHERE(PackPool.BannerType.EQ(postgres.NewEnumValue(bannerType.String())))

	if err := stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}

	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	return ids, nil
}
