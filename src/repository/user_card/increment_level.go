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

// MaxLevel is the highest level a card reaches; user_card_level_check enforces it.
const MaxLevel = 5

// IncrementLevel levels a card up; found is false when it is not owned or
// already at MaxLevel.
func (r *Repository) IncrementLevel(ctx context.Context, userID, cardID uuid.UUID) (row modelx.UserCard, found bool, err error) {
	stmt := UserCard.UPDATE(UserCard.Level).
		SET(UserCard.Level.ADD(postgres.Int32(1))).
		WHERE(
			UserCard.UserID.EQ(postgres.UUID(userID)).
				AND(UserCard.CardID.EQ(postgres.UUID(cardID))).
				AND(UserCard.Level.LT(postgres.Int32(MaxLevel))),
		).
		RETURNING(UserCard.AllColumns)

	if err = stmt.QueryContext(ctx, r.db, &row); err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return row, false, nil
		}
		return row, false, trace.Wrap(err)
	}
	return row, true, nil
}
