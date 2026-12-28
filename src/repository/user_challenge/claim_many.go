package userchallenge

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// ClaimMany marks challenges that are done as paid and returns the ones that
// were not yet, so a double tap finds nothing left.
func (r *Repository) ClaimMany(ctx context.Context, userID uuid.UUID, codes []string) (rows []modelx.UserChallenge, err error) {
	if len(codes) == 0 {
		return nil, nil
	}

	stmt := UserChallenge.UPDATE(UserChallenge.ClaimedAt).
		SET(postgres.NOW()).
		WHERE(
			UserChallenge.UserID.EQ(postgres.UUID(userID)).
				AND(filter.InStrings(UserChallenge.Code, codes)).
				AND(UserChallenge.ClaimedAt.IS_NULL()),
		).
		RETURNING(UserChallenge.AllColumns)

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
