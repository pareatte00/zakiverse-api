package userechopick

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// Detail is a pick with the echo it came from and the card it gave.
type Detail struct {
	modelx.UserEchoPick

	Echo modelx.Echo
	Card modelx.Card
}

// FindAllByUser returns every pick of a player, oldest first.
func (r *Repository) FindAllByUser(ctx context.Context, userID uuid.UUID) ([]Detail, error) {
	return r.findAll(ctx, UserEchoPick.UserID.EQ(postgres.UUID(userID)))
}

// FindAllFromUser returns what others picked from a player's packs, oldest first.
func (r *Repository) FindAllFromUser(ctx context.Context, userID uuid.UUID) ([]Detail, error) {
	return r.findAll(ctx, Echo.UserID.EQ(postgres.UUID(userID)))
}

func (r *Repository) findAll(ctx context.Context, where postgres.BoolExpression) (rows []Detail, err error) {
	stmt := postgres.SELECT(UserEchoPick.AllColumns, Echo.AllColumns, Card.AllColumns).
		FROM(
			UserEchoPick.
				INNER_JOIN(Echo, Echo.ID.EQ(UserEchoPick.EchoID)).
				INNER_JOIN(Card, Card.ID.EQ(UserEchoPick.CardID)),
		).
		WHERE(where).
		ORDER_BY(UserEchoPick.CreatedAt.ASC(), UserEchoPick.ID.ASC())

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
