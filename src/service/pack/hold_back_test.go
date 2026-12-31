package pack

import (
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
)

func zeniths(count int) []CardDetail {
	cards := make([]CardDetail, count)
	for i := range cards {
		cards[i] = card("zenith", model.CardRarity_Legendary, 1)
		cards[i].CardID = uuid.New()
	}
	return cards
}

func TestHalfOfThePackHasToComeInBetween(t *testing.T) {
	for _, count := range []int{2, 3, 4, 7, 12} {
		cards := zeniths(count)
		var last []uuid.UUID
		came := map[uuid.UUID]int{}
		const rolls = 24000
		for range rolls {
			got, _ := rollCard(withoutLast(cards, last))
			if slices.Contains(last[max(0, len(last)-count/2):], got.CardID) {
				t.Fatalf("%d cards: one came back too soon", count)
			}
			last = append(last, got.CardID)
			came[got.CardID]++
		}
		// Nobody comes more often than the others.
		for _, times := range came {
			if share := float64(times) * float64(count) / rolls; share < 0.93 || share > 1.07 {
				t.Errorf("%d cards: one came %.2f times its share", count, share)
			}
		}
	}
}

func TestWithoutLastKeepsWhatIsLeft(t *testing.T) {
	single := zeniths(1)
	if got := withoutLast(single, []uuid.UUID{single[0].CardID}); len(got) != 1 {
		t.Errorf("a single card: got %d", len(got))
	}

	two := zeniths(2)
	two[1].IsFeatured = true
	if got := withoutLast(two, []uuid.UUID{two[1].CardID}); len(got) != 2 {
		t.Errorf("a featured card was held back")
	}

	two = zeniths(2)
	two[1].Weight = 0
	if got := withoutLast(two, []uuid.UUID{two[0].CardID}); len(got) != 2 {
		t.Errorf("only a card without weight was left")
	}
}
