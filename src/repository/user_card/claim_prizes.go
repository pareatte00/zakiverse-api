package usercard

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// ClaimPrizes marks the prizes of cards as taken and returns the ones that were
// not yet, so a double tap finds nothing left.
func (r *Repository) ClaimPrizes(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) (rows []modelx.UserCard, err error) {
	if len(cardIDs) == 0 {
		return nil, nil
	}

	stmt := UserCard.UPDATE(UserCard.PrizeClaimedAt).
		SET(postgres.NOW()).
		WHERE(
			UserCard.UserID.EQ(postgres.UUID(userID)).
				AND(filter.InUUIDs(UserCard.CardID, cardIDs)).
				AND(UserCard.PrizeClaimedAt.IS_NULL()),
		).
		RETURNING(UserCard.AllColumns)

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
