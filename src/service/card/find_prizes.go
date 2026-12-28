package card

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type PrizesPayload struct {
	// Coins by card rarity.
	Prizes map[string]int
	// Cards at the top level whose prize was not taken.
	CardIDs []uuid.UUID
	Coin    int32
}

func (s *Service) FindPrizes(ctx context.Context, userID uuid.UUID) (PrizesPayload, code.I) {
	cards, err := s.repository.UserCard.FindAllUnclaimed(ctx, userID)
	if err != nil {
		return PrizesPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	payload := PrizesPayload{Prizes: s.config.Game.MaxLevelCoins, CardIDs: make([]uuid.UUID, len(cards))}
	for i, card := range cards {
		payload.CardIDs[i] = card.ID
		payload.Coin += int32(payload.Prizes[card.Rarity.String()])
	}
	return payload, code.OK()
}
