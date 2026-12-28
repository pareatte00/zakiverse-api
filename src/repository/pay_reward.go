package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/util/gameday"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// PayReward adds coins and Echo tickets and returns what the player has now.
// Call it in a transaction, together with what marks the reward as taken.
func (r *Repository) PayReward(ctx context.Context, userID uuid.UUID, coin, tickets int32, now time.Time) (coinNow, ticketsNow int32, err error) {
	if err := r.UserBalance.Ensure(ctx, userID); err != nil {
		return 0, 0, trace.Wrap(err)
	}
	// Adding nothing still locks the balance until the tickets are saved.
	balance, _, err := r.UserBalance.AddCoin(ctx, userID, coin)
	if err != nil {
		return 0, 0, trace.Wrap(err)
	}

	today := gameday.Date(now)
	ticketsNow = balance.EchoTicketsOn(today) + tickets
	if tickets > 0 {
		if err := r.UserBalance.SetEchoTicket(ctx, userID, ticketsNow, today); err != nil {
			return 0, 0, trace.Wrap(err)
		}
	}
	return balance.Coin, ticketsNow, nil
}
