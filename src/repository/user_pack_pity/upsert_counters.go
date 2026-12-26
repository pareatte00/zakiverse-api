package userpackpity

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) UpsertCounters(ctx context.Context, userID, packID uuid.UUID, counters map[string]int32) error {
	if len(counters) == 0 {
		return nil
	}

	models := make([]model.UserPackPity, 0, len(counters))
	for rarity, counter := range counters {
		models = append(models, model.UserPackPity{
			UserID:  userID,
			PackID:  packID,
			Rarity:  model.CardRarity(rarity),
			Counter: counter,
		})
	}

	stmt := UserPackPity.INSERT(
		UserPackPity.UserID,
		UserPackPity.PackID,
		UserPackPity.Rarity,
		UserPackPity.Counter,
	).MODELS(models).
		ON_CONFLICT(UserPackPity.UserID, UserPackPity.PackID, UserPackPity.Rarity).
		DO_UPDATE(postgres.SET(
			UserPackPity.Counter.SET(UserPackPity.EXCLUDED.Counter),
		))

	_, err := stmt.ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
