package usercard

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

func (r *Repository) FindOneByUserAndCard(ctx context.Context, userID, cardID uuid.UUID) (row modelx.UserCard, found bool, err error) {
	stmt := postgres.SELECT(UserCard.AllColumns).
		FROM(UserCard).
		WHERE(UserCard.UserID.EQ(postgres.UUID(userID)).AND(UserCard.CardID.EQ(postgres.UUID(cardID)))).
		LIMIT(1)

	if err = stmt.QueryContext(ctx, r.db, &row); err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return row, false, nil
		}
		return row, false, trace.Wrap(err)
	}
	return row, true, nil
}
