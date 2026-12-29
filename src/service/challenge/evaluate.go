package challenge

import (
	"time"

	"github.com/google/uuid"
	usercardrepo "github.com/zakiverse/zakiverse-api/src/repository/user_card"
)

// A copy after this level pays coins.
const maxCardLevel = usercardrepo.MaxLevel

// Status is a challenge and how far a player is with it.
type Status struct {
	Definition

	Progress  int64
	IsEarned  bool
	IsClaimed bool
	// IsReady is a set that is not solved, though the player has all its cards.
	IsReady bool
}

// Earned maps the challenges a player has done to whether they took the reward.
type Earned map[string]bool

// evaluate returns every challenge for a player. What was done once stays done.
func evaluate(world World, player Player, earned Earned, now time.Time) []Status {
	counts := countPlayer(world, player, now)
	most := world.most()
	ready := readySets(world, player)

	var out []Status
	var titles int64
	add := func(definition Definition) {
		isClaimed, isEarned := earned[definition.Code]
		progress := counts[definition.Count]
		if definition.Count != "" && progress >= definition.Goal {
			isEarned = true
		}
		if limit, isLimited := most[definition.Count]; isLimited && limit < definition.Goal && !isEarned {
			return
		}
		if isEarned {
			progress = definition.Goal
		}
		if isEarned && definition.Group != GroupFrames {
			titles++
		}
		out = append(out, Status{Definition: definition, Progress: min(progress, definition.Goal), IsEarned: isEarned, IsClaimed: isClaimed, IsReady: ready[definition.Code] && !isEarned})
	}

	all := definitions(world)
	for _, definition := range all {
		if definition.Group != groupTitles {
			add(definition)
		}
	}
	// Counted after the rest, and not each other.
	counts["titles"] = titles
	for _, definition := range all {
		if definition.Group == groupTitles {
			add(definition)
		}
	}
	return out
}

// readySets are the codes of the sets that the player has every card of.
func readySets(world World, player Player) map[string]bool {
	normal := normalCards(player.Cards)
	out := map[string]bool{}
	for _, set := range world.Sets {
		out[set.Code] = set.countIn(normal) == len(set.Cards)
	}
	return out
}

func countPlayer(world World, player Player, now time.Time) map[string]int64 {
	counts := countCards(player.Cards)
	counts["joined"] = 1
	countLevels(counts, player, maxCardLevel)
	countPacks(counts, player)
	countDays(counts, player, now)
	countPicks(counts, player)

	owned := make(map[uuid.UUID]bool, len(player.Cards))
	for _, card := range player.Cards {
		owned[card.ID] = true
	}
	for _, pack := range world.Packs {
		var have int64
		for _, id := range pack.CardIDs {
			have += one(owned[id])
		}
		counts["pack:"+pack.ID.String()] = have
		counts["finished"] += one(len(pack.CardIDs) > 0 && have == int64(len(pack.CardIDs)))
	}

	counts["friends"] = int64(len(player.Friends))
	counts["saved_2000"], counts["saved_10000"] = player.Coin, player.Coin
	counts["tickets_5"] = player.Tickets
	counts["tickets_out"] = one(player.Tickets == 0 && len(player.Picks) > 0)
	// Everybody starts with nothing, so it counts after the first pack.
	counts["broke"] = one(player.Coin < 100 && len(player.Pulls) > 0)
	return counts
}
