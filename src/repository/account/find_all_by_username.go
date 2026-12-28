package account

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAllByUsername returns the accounts with search in their name, without
// exceptID. The shortest names come first, as the closest to what was typed.
func (r *Repository) FindAllByUsername(ctx context.Context, search string, exceptID uuid.UUID, limit int64) (rows []modelx.Account, err error) {
	stmt := postgres.SELECT(Account.AllColumns).
		FROM(Account).
		WHERE(filter.And(
			filter.ILike(&search, Account.Username),
			Account.ID.NOT_EQ(postgres.UUID(exceptID)),
		)).
		ORDER_BY(postgres.LENGTH(Account.Username).ASC(), postgres.LOWER(Account.Username).ASC()).
		LIMIT(limit)

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
