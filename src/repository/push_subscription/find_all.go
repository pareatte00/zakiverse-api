package pushsubscription

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAll returns every browser to notify, without those of exceptUserID.
func (r *Repository) FindAll(ctx context.Context, exceptUserID *uuid.UUID) (rows []modelx.PushSubscription, err error) {
	where := postgres.Bool(true)
	if exceptUserID != nil {
		where = PushSubscription.UserID.NOT_EQ(postgres.UUID(*exceptUserID))
	}
	stmt := postgres.SELECT(PushSubscription.AllColumns).FROM(PushSubscription).WHERE(where)

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
