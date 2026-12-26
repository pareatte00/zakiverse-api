package packcard

import (
	"context"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CreateManyParam struct {
	CardID       uuid.UUID
	Weight       float64
	IsFeatured   bool
	FeaturedRate *float64
}

// CreateMany adds cards to a pack and returns the rows it inserted; a card
// already in the pack is left as it is.
func (r *Repository) CreateMany(ctx context.Context, packID uuid.UUID, params []CreateManyParam) (rows []modelx.PackCard, err error) {
	if len(params) == 0 {
		return nil, nil
	}

	models := make([]model.PackCard, len(params))
	for i, p := range params {
		models[i] = model.PackCard{
			PackID:       packID,
			CardID:       p.CardID,
			Weight:       p.Weight,
			IsFeatured:   p.IsFeatured,
			FeaturedRate: p.FeaturedRate,
		}
	}

	stmt := PackCard.INSERT(
		PackCard.PackID,
		PackCard.CardID,
		PackCard.Weight,
		PackCard.IsFeatured,
		PackCard.FeaturedRate,
	).MODELS(models).
		ON_CONFLICT(PackCard.PackID, PackCard.CardID).DO_NOTHING().
		RETURNING(PackCard.AllColumns)

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
