package card

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) FindAllByMalIds(ctx context.Context, tagID uuid.UUID, malIDs []int32) (rows []modelx.Card, err error) {
	if len(malIDs) == 0 {
		return nil, nil
	}

	ids := make([]postgres.Expression, len(malIDs))
	for i, id := range malIDs {
		ids[i] = postgres.Int32(id)
	}
	stmt := postgres.SELECT(Card.AllColumns).
		FROM(Card).
		WHERE(Card.TagID.EQ(postgres.UUID(tagID)).AND(Card.MalID.IN(ids...)))

	if err = stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	return rows, nil
}
