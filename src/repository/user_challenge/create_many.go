package userchallenge

import (
	"context"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// CreateMany saves challenges as done and returns the ones that were not yet.
func (r *Repository) CreateMany(ctx context.Context, userID uuid.UUID, codes []string) (rows []modelx.UserChallenge, err error) {
	if len(codes) == 0 {
		return nil, nil
	}

	models := make([]model.UserChallenge, len(codes))
	for i, code := range codes {
		models[i] = model.UserChallenge{UserID: userID, Code: code}
	}
	stmt := UserChallenge.INSERT(UserChallenge.UserID, UserChallenge.Code).
		MODELS(models).
		ON_CONFLICT(UserChallenge.UserID, UserChallenge.Code).DO_NOTHING().
		RETURNING(UserChallenge.AllColumns)

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
