package pack

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/cst"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/logger"
	"github.com/zakiverse/zakiverse-api/src/service/push"
)

// notifyBigPull tells the phones of the other players about an Eternal. A
// Zenith is too common for that, it only shows in the list of big pulls. Packs
// opened together send one message, about the first card.
func (s *Service) notifyBigPull(ctx context.Context, userID uuid.UUID, cards []PulledCard) {
	first, count := findEternals(cards)
	if count == 0 {
		return
	}

	account, found, err := s.repository.Account.FindOneById(ctx, userID)
	if err != nil || !found {
		logger.Error("Big pull not announced", logger.Field(cst.LoggerKeyError, err))
		return
	}
	s.push.Notify(&userID, bigPullMessage(account.Username, first, count))
}

// findEternals returns the first Eternal, and how many there are.
func findEternals(cards []PulledCard) (first PulledCard, count int) {
	for _, card := range cards {
		if card.Card.Card.Rarity != model.CardRarity_Prismatic {
			continue
		}
		if count == 0 {
			first = card
		}
		count++
	}
	return first, count
}

func bigPullMessage(username string, first PulledCard, count int) push.Message {
	card := first.Card.Card
	title := fmt.Sprintf("%s pulled %s", username, card.Name)
	if count > 1 {
		title = fmt.Sprintf("%s and %d more", title, count-1)
	}
	return push.Message{
		Title: title,
		Body:  "An Eternal! It is in Echo Pick for the next 24 hours.",
		Image: card.Image,
		URL:   "/?inbox=pulls",
	}
}
