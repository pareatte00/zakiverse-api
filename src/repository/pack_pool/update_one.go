package packpool

import (
	"context"
	"errors"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/go-jet/jet/v2/qrm"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) UpdateOne(ctx context.Context, id uuid.UUID, patch modelx.PackPoolPatch) (row modelx.PackPool, found bool, err error) {
	cols, vals := patch.SetClause()
	if len(cols) == 0 {
		return r.FindOneById(ctx, id)
	}

	stmt := PackPool.UPDATE(cols).
		SET(vals[0], vals[1:]...).
		WHERE(PackPool.ID.EQ(postgres.UUID(id))).
		RETURNING(PackPool.AllColumns)

	if err = stmt.QueryContext(ctx, r.db, &row); err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return row, false, nil
		}
		return row, false, trace.Wrap(err)
	}
	return row, true, nil
}
