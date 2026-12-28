package pack

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// ClearAnnounced makes every pack that is not open news again for when it returns.
func (r *Repository) ClearAnnounced(ctx context.Context, openIDs []uuid.UUID) error {
	where := Pack.AnnouncedAt.IS_NOT_NULL()
	if len(openIDs) > 0 {
		where = where.AND(postgres.NOT(filter.InUUIDs(Pack.ID, openIDs)))
	}
	_, err := Pack.UPDATE(Pack.AnnouncedAt).
		SET(postgres.NULL).
		WHERE(where).
		ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
