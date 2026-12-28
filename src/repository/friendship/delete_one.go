package friendship

import (
	"context"

	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// DeleteOne ends whatever there is between the two: friends or a request.
func (r *Repository) DeleteOne(ctx context.Context, a, b uuid.UUID) error {
	_, err := Friendship.DELETE().WHERE(between(a, b)).ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
