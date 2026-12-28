package friendship

import (
	"context"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// AcceptOne makes friends of the two if requesterID has asked addresseeID, and
// tells whether there was such a request.
func (r *Repository) AcceptOne(ctx context.Context, requesterID, addresseeID uuid.UUID, now time.Time) (bool, error) {
	stmt := Friendship.UPDATE(Friendship.AcceptedAt).
		SET(postgres.TimestampzT(now)).
		WHERE(
			Friendship.RequesterID.EQ(postgres.UUID(requesterID)).
				AND(Friendship.AddresseeID.EQ(postgres.UUID(addresseeID))).
				AND(Friendship.AcceptedAt.IS_NULL()),
		)

	result, err := stmt.ExecContext(ctx, r.db)
	if err != nil {
		return false, trace.Wrap(err)
	}
	count, err := result.RowsAffected()
	return count > 0, trace.Wrap(err)
}
