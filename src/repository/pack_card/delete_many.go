package packcard

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) DeleteMany(ctx context.Context, packID uuid.UUID, cardIDs []uuid.UUID) (rowsAffected int64, err error) {
	if len(cardIDs) == 0 {
		return 0, nil
	}

	stmt := PackCard.DELETE().WHERE(
		PackCard.PackID.EQ(postgres.UUID(packID)).
			AND(filter.InUUIDs(PackCard.CardID, cardIDs)),
	)

	res, err := stmt.ExecContext(ctx, r.db)
	if err != nil {
		return 0, trace.Wrap(err)
	}
	return res.RowsAffected()
}
