package challenge

import (
	"slices"
	"time"

	"github.com/google/uuid"
)

// countPicks adds what a player's Echo Picks say, and the ones others made from
// their packs.
func countPicks(counts map[string]int64, player Player) {
	spots := map[int32]bool{}
	var best, worst, sameSpot int64
	var lastSpot *int32
	for _, pick := range player.Picks {
		counts["echo_picks"]++
		counts["echo_new"] += one(pick.IsNew)
		counts["echo_new_10"] += one(pick.IsNew)
		counts["echo_dup"] += one(!pick.IsNew)
		counts["echo_daily"] += one(pick.Owner == nil)
		counts["echo_friend"] += one(pick.Owner != nil && slices.Contains(player.Friends, *pick.Owner))
		counts["echo_zenith"] += one(pick.Rarity == "legendary")
		counts["echo_eternals"] += one(pick.Rarity == "prismatic")
		counts["echo_late"] += one(pick.ExpiresAt.Sub(pick.PickedAt) < 10*time.Minute)

		if pick.Spot != nil {
			spots[*pick.Spot] = true
			if lastSpot == nil || *lastSpot != *pick.Spot {
				sameSpot = 0
			}
			sameSpot++
			lastSpot = pick.Spot
			counts["echo_spot"] = max(counts["echo_spot"], sameSpot)
		}

		// Five alike have no best or worst.
		lowest, highest := RarityRank(pick.Rarity), RarityRank(pick.Rarity)
		for _, code := range pick.Rarities {
			lowest, highest = min(lowest, RarityRank(code)), max(highest, RarityRank(code))
		}
		best, worst = best+1, worst+1
		if lowest == highest || RarityRank(pick.Rarity) != highest {
			best = 0
		}
		if lowest == highest || RarityRank(pick.Rarity) != lowest {
			worst = 0
		}
		counts["best_picks"] += one(best > 0)
		counts["worst_picks"] += one(worst > 0)
		counts["echo_best_row"] = max(counts["echo_best_row"], best)
		counts["echo_worst_row"] = max(counts["echo_worst_row"], worst)
	}
	counts["echo_spots"] = int64(len(spots))

	counts["picked_from"] = int64(len(player.GivenRarities))
	for _, code := range player.GivenRarities {
		counts["given_big"] += one(isBig(code))
	}
}

// countLevels adds the levels of the cards, and the copies that came after the last one.
func countLevels(counts map[string]int64, player Player, maxLevel int32) {
	copies := map[uuid.UUID]int64{}
	for _, pull := range player.Pulls {
		copies[pull.CardID]++
	}
	for _, pick := range player.Picks {
		copies[pick.CardID]++
	}
	for _, count := range copies {
		counts["overflow"] += max(count-int64(maxLevel), 0)
	}
	counts["overflow_50"] = counts["overflow"]

	for _, card := range player.Cards {
		counts["level_2"] += one(card.Level >= 2)
		if card.Level < maxLevel {
			continue
		}
		counts["max_cards"]++
		counts["level_core"] += one(card.Rarity == "common")
		counts["max_eternals"] += one(card.Rarity == "prismatic")
	}
}
