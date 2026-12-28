package friendship

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// Detail is a friendship with the account of the other player.
type Detail struct {
	modelx.Friendship

	Account modelx.Account
}

// FindAllByUser returns the friends of a player and the requests from and to them, by name.
func (r *Repository) FindAllByUser(ctx context.Context, userID uuid.UUID) (rows []Detail, err error) {
	me := postgres.UUID(userID)
	stmt := postgres.SELECT(Friendship.AllColumns, Account.AllColumns).
		FROM(Friendship.INNER_JOIN(Account,
			Friendship.RequesterID.EQ(me).AND(Account.ID.EQ(Friendship.AddresseeID)).
				OR(Friendship.AddresseeID.EQ(me).AND(Account.ID.EQ(Friendship.RequesterID))),
		)).
		ORDER_BY(postgres.LOWER(Account.Username).ASC(), Account.ID.ASC())

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
