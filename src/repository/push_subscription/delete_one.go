package pushsubscription

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) DeleteOne(ctx context.Context, endpoint string) error {
	_, err := PushSubscription.DELETE().
		WHERE(PushSubscription.Endpoint.EQ(postgres.String(endpoint))).
		ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
