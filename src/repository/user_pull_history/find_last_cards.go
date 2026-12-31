package userpullhistory

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type FindLastCardsParam struct {
	UserID uuid.UUID
	PackID uuid.UUID
	Rarity model.CardRarity
	Limit  int
}

// FindLastCards returns the cards of a rarity the user pulled last from a pack,
// oldest first.
func (r *Repository) FindLastCards(ctx context.Context, param FindLastCardsParam) ([]uuid.UUID, error) {
	stmt := postgres.SELECT(UserPullHistory.CardID).
		FROM(UserPullHistory).
		WHERE(postgres.AND(
			UserPullHistory.UserID.EQ(postgres.UUID(param.UserID)),
			UserPullHistory.PackID.EQ(postgres.UUID(param.PackID)),
			UserPullHistory.Rarity.EQ(postgres.NewEnumValue(param.Rarity.String())),
		)).
		ORDER_BY(UserPullHistory.PulledAt.DESC(), UserPullHistory.ID.DESC()).
		LIMIT(int64(param.Limit))

	var rows []model.UserPullHistory
	if err := stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}

	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[len(rows)-1-i] = row.CardID
	}
	return ids, nil
}
