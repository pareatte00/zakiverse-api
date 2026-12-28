package friendship

import (
	"context"

	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// CreateOne saves a request. It is a unique violation when the two already have a row.
func (r *Repository) CreateOne(ctx context.Context, requesterID, addresseeID uuid.UUID) error {
	_, err := Friendship.INSERT(Friendship.RequesterID, Friendship.AddresseeID).
		VALUES(requesterID, addresseeID).
		ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
