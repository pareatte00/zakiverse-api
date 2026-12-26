package userbalance

import (
	"context"
	"errors"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/go-jet/jet/v2/qrm"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// AddCoin credits an existing balance; found is false when there is none.
func (r *Repository) AddCoin(ctx context.Context, userID uuid.UUID, amount int32) (row modelx.UserBalance, found bool, err error) {
	stmt := UserBalance.UPDATE(UserBalance.Coin).
		SET(UserBalance.Coin.ADD(postgres.Int32(amount))).
		WHERE(
			UserBalance.UserID.EQ(postgres.UUID(userID)),
		).
		RETURNING(UserBalance.AllColumns)

	if err = stmt.QueryContext(ctx, r.db, &row); err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return row, false, nil
		}
		return row, false, trace.Wrap(err)
	}
	return row, true, nil
}
