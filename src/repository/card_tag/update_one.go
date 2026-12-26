package cardtag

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

func (r *Repository) UpdateOne(ctx context.Context, id uuid.UUID, patch modelx.CardTagPatch) (row modelx.CardTag, found bool, err error) {
	cols, vals := patch.SetClause()
	if len(cols) == 0 {
		return r.FindOneById(ctx, id)
	}

	stmt := CardTag.UPDATE(cols).
		SET(vals[0], vals[1:]...).
		WHERE(CardTag.ID.EQ(postgres.UUID(id))).
		RETURNING(CardTag.AllColumns)

	if err = stmt.QueryContext(ctx, r.db, &row); err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return row, false, nil
		}
		return row, false, trace.Wrap(err)
	}
	return row, true, nil
}
