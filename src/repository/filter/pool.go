package filter

import (
	"github.com/go-jet/jet/v2/postgres"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
)

// InOpenedPool keeps the packs players may know about: those in a pool, unless
// it is closed and only opens later. A query that uses it must have Pack in it.
func InOpenedPool() postgres.BoolExpression {
	return postgres.EXISTS(
		postgres.SELECT(PackPool.ID).
			FROM(PackPool).
			WHERE(
				PackPool.ID.EQ(Pack.PoolID).
					AND(PackPool.IsActive.IS_TRUE().
						OR(PackPool.OpenAt.IS_NULL()).
						OR(PackPool.OpenAt.LT_EQ(postgres.NOW()))),
			),
	)
}
