package inboxmessage

import (
	"context"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/model"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// ExistsSince tells if everybody got a message with this title at or after since.
func (r *Repository) ExistsSince(ctx context.Context, title string, since time.Time) (bool, error) {
	var dest model.Count
	stmt := dest.SelectStmt().
		FROM(InboxMessage).
		WHERE(
			InboxMessage.UserID.IS_NULL().
				AND(InboxMessage.Title.EQ(postgres.String(title))).
				AND(InboxMessage.CreatedAt.GT_EQ(postgres.TimestampzT(since))),
		)

	if err := stmt.QueryContext(ctx, r.db, &dest); err != nil {
		return false, trace.Wrap(err)
	}
	return dest.Count > 0, nil
}
