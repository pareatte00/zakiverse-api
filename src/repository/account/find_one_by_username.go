package account

import (
	"context"
	"errors"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/go-jet/jet/v2/qrm"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindOneByUsername finds a player by name, whatever the case of the letters.
func (r *Repository) FindOneByUsername(ctx context.Context, username string) (row modelx.Account, found bool, err error) {
	stmt := postgres.SELECT(Account.AllColumns).
		FROM(Account).
		WHERE(postgres.LOWER(Account.Username).EQ(postgres.LOWER(postgres.String(username)))).
		LIMIT(1)

	if err = stmt.QueryContext(ctx, r.db, &row); err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return row, false, nil
		}
		return row, false, trace.Wrap(err)
	}
	return row, true, nil
}
