package card

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/repository"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// ClaimPrizes pays every prize that is ready and returns the coins the player has
// now. They are marked and paid together, so a double tap cannot be paid twice.
func (s *Service) ClaimPrizes(ctx context.Context, userID uuid.UUID) (coin int32, codeErr code.I) {
	codeErr = s.repository.TxFuncCode(ctx, func(txRepo *repository.Repository) code.I {
		cards, err := txRepo.UserCard.FindAllUnclaimed(ctx, userID)
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		prizes := make(map[uuid.UUID]int32, len(cards))
		cardIDs := make([]uuid.UUID, len(cards))
		for i, card := range cards {
			cardIDs[i] = card.ID
			prizes[card.ID] = int32(s.config.Game.MaxLevelCoins[card.Rarity.String()])
		}

		claimed, err := txRepo.UserCard.ClaimPrizes(ctx, userID, cardIDs)
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if len(claimed) == 0 {
			return code.CardPrizeNothingToClaim.Err()
		}

		var total int32
		for _, row := range claimed {
			total += prizes[row.CardID]
		}
		coin, _, err = txRepo.PayReward(ctx, userID, total, 0, time.Now())
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		return code.OK()
	})
	return coin, codeErr
}
