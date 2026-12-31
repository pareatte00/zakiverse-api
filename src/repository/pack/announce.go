package pack

import (
	"context"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// Announce marks the open packs players have not been told about and returns
// them. Each pack comes back once, however many servers ask.
func (r *Repository) Announce(ctx context.Context, openIDs []uuid.UUID, now time.Time) (rows []modelx.Pack, err error) {
	if len(openIDs) == 0 {
		return nil, nil
	}

	stmt := Pack.UPDATE(Pack.AnnouncedAt, Pack.FirstAnnouncedAt).
		SET(postgres.TimestampzT(now), postgres.COALESCE(Pack.FirstAnnouncedAt, postgres.TimestampzT(now))).
		WHERE(filter.InUUIDs(Pack.ID, openIDs).AND(Pack.AnnouncedAt.IS_NULL())).
		RETURNING(Pack.AllColumns)

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
