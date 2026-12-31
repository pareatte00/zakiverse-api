package pack

import (
	"context"
	"slices"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/src/repository"
	userpullhistoryrepo "github.com/zakiverse/zakiverse-api/src/repository/user_pull_history"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// heldBackRarities come so seldom that the same card again is a letdown.
var heldBackRarities = []model.CardRarity{model.CardRarity_Legendary, model.CardRarity_Prismatic}

// heldBack is how many of the last cards of a rarity cannot come next: half of
// all the pack has. A pack with a single one gives it every time.
func heldBack(cards []CardDetail) int {
	return len(cards) / 2
}

// findLastCards returns, for each rarity that is held back, the cards the user
// pulled last from the pack, oldest first.
func findLastCards(ctx context.Context, txRepo *repository.Repository, userID, packID uuid.UUID, byRarity map[string][]CardDetail) (map[string][]uuid.UUID, error) {
	last := make(map[string][]uuid.UUID, len(heldBackRarities))
	for _, rarity := range heldBackRarities {
		last[rarity.String()] = nil
		count := heldBack(byRarity[rarity.String()])
		if count == 0 {
			continue
		}
		ids, err := txRepo.UserPullHistory.FindLastCards(ctx, userpullhistoryrepo.FindLastCardsParam{
			UserID: userID,
			PackID: packID,
			Rarity: rarity,
			Limit:  count,
		})
		if err != nil {
			return nil, trace.Wrap(err)
		}
		last[rarity.String()] = ids
	}
	return last, nil
}

// withoutLast leaves out the cards that came last. A featured card stays, as it
// is meant to come more often.
func withoutLast(cards []CardDetail, last []uuid.UUID) []CardDetail {
	recent := last[max(0, len(last)-heldBack(cards)):]
	total := 0.0
	left := make([]CardDetail, 0, len(cards))
	for _, card := range cards {
		if card.IsFeatured || !slices.Contains(recent, card.CardID) {
			left = append(left, card)
			total += card.Weight
		}
	}
	// The rest never comes by itself.
	if total == 0 {
		return cards
	}
	return left
}
