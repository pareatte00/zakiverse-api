package echo

import (
	"context"
	"errors"
	"time"

	"github.com/go-jet/jet/v2/qrm"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CreateOneParam struct {
	// UserID is who opened the pack, nil for the daily ones.
	UserID *uuid.UUID
	// DailyOn is the game day of a daily one, nil for the others.
	DailyOn *time.Time
	// DailySlot tells the daily ones of a day apart, nil for the others.
	DailySlot *int32
	PackID    uuid.UUID
	IsBigPull bool
	ExpiresAt time.Time
	// CardIDs in the order they came out of the pack.
	CardIDs []uuid.UUID
}

// CreateOne saves an echo with its cards. It does nothing when the day already
// has a daily one in that slot.
func (r *Repository) CreateOne(ctx context.Context, param CreateOneParam) error {
	var row model.Echo
	stmt := Echo.INSERT(Echo.UserID, Echo.DailyOn, Echo.DailySlot, Echo.PackID, Echo.IsBigPull, Echo.ExpiresAt).
		MODEL(model.Echo{
			UserID:    param.UserID,
			DailyOn:   param.DailyOn,
			DailySlot: param.DailySlot,
			PackID:    param.PackID,
			IsBigPull: param.IsBigPull,
			ExpiresAt: param.ExpiresAt,
		}).
		ON_CONFLICT(Echo.DailyOn, Echo.DailySlot).DO_NOTHING().
		RETURNING(Echo.AllColumns)
	if err := stmt.QueryContext(ctx, r.db, &row); err != nil {
		if errors.Is(err, qrm.ErrNoRows) {
			return nil
		}
		return trace.Wrap(err)
	}

	cards := make([]model.EchoCard, len(param.CardIDs))
	for i, cardID := range param.CardIDs {
		cards[i] = model.EchoCard{EchoID: row.ID, CardID: cardID, Position: int32(i)}
	}
	_, err := EchoCard.INSERT(EchoCard.EchoID, EchoCard.CardID, EchoCard.Position).MODELS(cards).ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
