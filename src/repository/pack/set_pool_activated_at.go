package pack

import (
	"context"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) SetPoolActivatedAt(ctx context.Context, ids []uuid.UUID, now time.Time) error {
	if len(ids) == 0 {
		return nil
	}

	stmt := Pack.UPDATE(Pack.LastPoolActivatedAt).
		SET(postgres.TimestampzT(now)).
		WHERE(filter.InUUIDs(Pack.ID, ids))

	_, err := stmt.ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
