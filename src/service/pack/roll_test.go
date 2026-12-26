package pack

import (
	"testing"

	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
)

func card(name string, rarity model.CardRarity, weight float64) CardDetail {
	return CardDetail{
		PackCard: modelx.PackCard{Weight: weight},
		Card:     modelx.Card{Name: name, Rarity: rarity},
	}
}

func TestRollRarityGivesTheRarestReachedPity(t *testing.T) {
	rates := map[string]float64{"common": 100, "epic": 0, "legendary": 0}
	pity := map[string]int32{"epic": 10, "legendary": 50}
	counters := map[string]int32{"epic": 10, "legendary": 50}

	for range 100 {
		if rarity, isPity := rollRarity(rates, pity, counters); rarity != "legendary" || !isPity {
			t.Fatalf("got %s, pity %v; want legendary by pity", rarity, isPity)
		}
	}
}

// A pity on a rarity the pack has no card for used to pick from an empty list
// and panic.
func TestPityIgnoresRaritiesWithoutCards(t *testing.T) {
	cards := groupByRarity([]CardDetail{card("a", model.CardRarity_Common, 1)})
	rates := availableRates(map[string]float64{"common": 90, "legendary": 10}, cards)

	rarity, isPity := rollRarity(rates, map[string]int32{"legendary": 1}, map[string]int32{"legendary": 99})
	if rarity != "common" || isPity {
		t.Fatalf("got %s, pity %v; want common by chance", rarity, isPity)
	}
}

func TestRollRarityFollowsRates(t *testing.T) {
	rates := map[string]float64{"common": 75, "rare": 25}
	const rolls = 40000
	rare := 0
	for range rolls {
		if rarity, _ := rollRarity(rates, nil, nil); rarity == "rare" {
			rare++
		}
	}
	if share := float64(rare) / rolls; share < 0.23 || share > 0.27 {
		t.Fatalf("rare share %.3f, want about 0.25", share)
	}
}

func TestAdvancePity(t *testing.T) {
	counters := map[string]int32{"common": 3, "epic": 7}
	advancePity(counters, map[string]float64{"common": 1, "epic": 1}, "epic")
	if counters["common"] != 4 || counters["epic"] != 0 {
		t.Fatalf("got %v", counters)
	}
}

func TestRollCard(t *testing.T) {
	always := 1.0
	featured := card("featured", model.CardRarity_Common, 0)
	featured.IsFeatured, featured.FeaturedRate = true, &always

	if got, isFeatured := rollCard([]CardDetail{card("plain", model.CardRarity_Common, 100), featured}); got.Card.Name != "featured" || !isFeatured {
		t.Fatalf("got %s, featured %v; want the featured card", got.Card.Name, isFeatured)
	}

	// Weight 0 never wins against a weighted card.
	for range 1000 {
		got, _ := rollCard([]CardDetail{card("never", model.CardRarity_Common, 0), card("always", model.CardRarity_Common, 1)})
		if got.Card.Name != "always" {
			t.Fatal("a card with weight 0 was picked")
		}
	}
}
