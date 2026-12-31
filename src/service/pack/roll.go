package pack

import (
	"slices"

	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/util/random"
)

// rarities lists every rarity, commonest first.
var rarities = func() []string {
	out := make([]string, len(model.CardRarityAllValues))
	for i, rarity := range model.CardRarityAllValues {
		out[i] = rarity.String()
	}
	return out
}()

func groupByRarity(cards []CardDetail) map[string][]CardDetail {
	grouped := make(map[string][]CardDetail)
	for _, card := range cards {
		rarity := card.Card.Rarity.String()
		grouped[rarity] = append(grouped[rarity], card)
	}
	return grouped
}

// availableRates keeps the rates of rarities the pack has a card for, so a roll
// can never land on an empty rarity.
func availableRates(rates map[string]float64, cards map[string][]CardDetail) map[string]float64 {
	out := make(map[string]float64, len(rates))
	for rarity, rate := range rates {
		if len(cards[rarity]) > 0 {
			out[rarity] = rate
		}
	}
	return out
}

// rollRarity picks a rarity. A rarity whose pity threshold is reached is given
// outright, the rarest one when several are; otherwise the rates decide. Counters
// hold the misses so far, so a threshold of 10 is reached after 9 of them.
func rollRarity(rates map[string]float64, pity, counters map[string]int32) (rarity string, isPity bool) {
	for _, rarity := range slices.Backward(rarities) {
		_, available := rates[rarity]
		if threshold := pity[rarity]; available && threshold > 0 && counters[rarity]+1 >= threshold {
			return rarity, true
		}
	}

	total := 0.0
	for _, rate := range rates {
		total += rate
	}

	roll := random.Float64() * total
	for _, candidate := range rarities {
		rate, available := rates[candidate]
		if !available {
			continue
		}
		rarity = candidate
		if roll < rate {
			return rarity, false
		}
		roll -= rate
	}
	return rarity, false
}

// advancePity counts one more pull without each rarity but the one just pulled.
func advancePity(counters map[string]int32, rates map[string]float64, pulled string) {
	for rarity := range rates {
		if rarity == pulled {
			counters[rarity] = 0
		} else {
			counters[rarity]++
		}
	}
}

// rollCard picks one of cards, which must not be empty. Each featured card gets
// its own chance first; if none hits, all cards compete by weight.
func rollCard(cards []CardDetail) (card CardDetail, isFeatured bool) {
	total := 0.0
	for _, card := range cards {
		if card.IsFeatured && card.FeaturedRate != nil && random.Float64() < *card.FeaturedRate {
			return card, true
		}
		total += card.Weight
	}

	roll := random.Float64() * total
	for _, card := range cards {
		if roll < card.Weight {
			return card, false
		}
		roll -= card.Weight
	}
	return cards[len(cards)-1], false
}
