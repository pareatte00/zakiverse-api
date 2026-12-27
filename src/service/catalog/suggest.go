package catalog

import (
	"cmp"
	"math"
	"slices"

	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/src/outbound/tenrai"
)

const (
	leadPrismaticFavorites  = 5_000
	otherPrismaticFavorites = 20_000
	maxOtherPrismatics      = 2
)

// slots is how many of a 50-card pack each rarity gets below prismatic; what is
// left is common. Other sizes scale.
var slots = []struct {
	rarity model.CardRarity
	count  int
}{
	{model.CardRarity_Legendary, 4},
	{model.CardRarity_Epic, 8},
	{model.CardRarity_Rare, 12},
}

type suggestion struct {
	Character tenrai.Character
	Rarity    model.CardRarity
}

// suggest picks the lead and the most favorited other characters, size in all,
// and gives each a rarity by rank within the anime.
func suggest(characters []tenrai.Character, leadMalID int32, size int) []suggestion {
	var lead *tenrai.Character
	others := make([]tenrai.Character, 0, len(characters))
	for _, character := range characters {
		if character.MalID == leadMalID {
			lead = &character
		} else {
			others = append(others, character)
		}
	}
	sortByFavorites(others)

	out := make([]suggestion, 0, size)
	remaining := make([]int, len(slots))
	total := min(size, len(characters))
	for i, slot := range slots {
		remaining[i] = max(1, int(math.Round(float64(slot.count*total)/50)))
	}

	if lead != nil {
		rarity := model.CardRarity_Prismatic
		if lead.Favorites < leadPrismaticFavorites {
			rarity = model.CardRarity_Legendary
			remaining[0]--
		}
		out = append(out, suggestion{*lead, rarity})
	}

	prismatics := 0
	for _, character := range others {
		if len(out) >= total {
			break
		}
		rarity := model.CardRarity_Common
		if prismatics < maxOtherPrismatics && character.Favorites >= otherPrismaticFavorites {
			prismatics++
			rarity = model.CardRarity_Prismatic
		} else {
			for i := range remaining {
				if remaining[i] > 0 {
					remaining[i]--
					rarity = slots[i].rarity
					break
				}
			}
		}
		out = append(out, suggestion{character, rarity})
	}
	return out
}

func sortByFavorites(characters []tenrai.Character) {
	slices.SortStableFunc(characters, func(a, b tenrai.Character) int {
		return cmp.Or(cmp.Compare(b.Favorites, a.Favorites), cmp.Compare(a.MalID, b.MalID))
	})
}
