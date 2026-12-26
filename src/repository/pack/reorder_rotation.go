package pack

import (
	"context"

	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/model"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) ReorderRotation(ctx context.Context, ids []uuid.UUID) (int64, error) {
	affected, err := model.Reorder(ctx, r.db, Pack, Pack.ID, Pack.RotationOrder, ids)
	return affected, trace.Wrap(err)
}
