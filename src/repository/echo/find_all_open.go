package echo

import (
	"context"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// Detail is an echo with the player who opened the pack, and the pack. The daily
// ones have an empty Account.
type Detail struct {
	modelx.Echo

	Account modelx.Account
	Pack    modelx.Pack
	// TotalCards is how many different cards the pack can give.
	TotalCards int64
}

// FindAllOpen returns the echoes that have not expired, the daily ones
// before the rest and newest first, without those userID made.
func (r *Repository) FindAllOpen(ctx context.Context, userID uuid.UUID, now time.Time, limit int64) (rows []Detail, err error) {
	return r.findAllOfOthers(ctx, userID, Echo.ExpiresAt.GT(postgres.TimestampzT(now)), limit)
}

func (r *Repository) findAllOfOthers(ctx context.Context, userID uuid.UUID, where postgres.BoolExpression, limit int64) (rows []Detail, err error) {
	totalCards := postgres.IntExp(
		postgres.SELECT(postgres.COUNT(PackCard.ID)).
			FROM(PackCard).
			WHERE(PackCard.PackID.EQ(Pack.ID)),
	)
	stmt := postgres.SELECT(Echo.AllColumns, Account.AllColumns, Pack.AllColumns, totalCards.AS("detail.total_cards")).
		FROM(
			Echo.
				LEFT_JOIN(Account, Account.ID.EQ(Echo.UserID)).
				INNER_JOIN(Pack, Pack.ID.EQ(Echo.PackID)),
		).
		WHERE(where.AND(Echo.UserID.IS_NULL().OR(Echo.UserID.NOT_EQ(postgres.UUID(userID))))).
		ORDER_BY(Echo.DailyOn.IS_NOT_NULL().DESC(), Echo.ID.DESC()).
		LIMIT(limit)

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
