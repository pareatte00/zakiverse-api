package account

import (
	"context"

	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CreateOneParam struct {
	FirebaseUID string
	Username    string
	Email       string
}

func (r *Repository) CreateOne(ctx context.Context, param CreateOneParam) (row modelx.Account, err error) {
	stmt := Account.INSERT(
		Account.FirebaseUID,
		Account.Username,
		Account.Email,
	).MODEL(model.Account{
		FirebaseUID: param.FirebaseUID,
		Username:    param.Username,
		Email:       param.Email,
	}).RETURNING(Account.AllColumns)

	if err := stmt.QueryContext(ctx, r.db, &row); err != nil {
		return row, trace.Wrap(err)
	}
	return row, nil
}
