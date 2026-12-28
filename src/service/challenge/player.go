package challenge

import (
	"time"

	"github.com/google/uuid"
)

// Pull is one card that came out of a pack.
type Pull struct {
	PackID   uuid.UUID
	CardID   uuid.UUID
	Name     string
	Rarity   string
	IsPity   bool
	IsNew    bool
	PulledAt time.Time
}

// Pick is one card taken in an Echo Pick.
type Pick struct {
	CardID uuid.UUID
	Rarity string
	// Rarities of all the cards that lay face down.
	Rarities []string
	// Owner opened the pack, nil for a daily one.
	Owner     *uuid.UUID
	Spot      *int32
	IsNew     bool
	PickedAt  time.Time
	ExpiresAt time.Time
}

// Day is a game day the player came by.
type Day struct {
	Day         time.Time
	CheckedInAt *time.Time
}

// PackInfo is what one opening of a pack gives and costs.
type PackInfo struct {
	CardsPerPull int
	IsEvent      bool
	Cost         int64
}

// Player is everything the game remembers of a player.
type Player struct {
	Cards []Card
	// Pulls, Picks, Days and MissionDays are oldest first.
	Pulls []Pull
	Packs map[uuid.UUID]PackInfo
	Picks []Pick
	// GivenRarities are the cards that others picked from this player's packs.
	GivenRarities []string
	Days          []Day
	// MissionDays are the game days with all missions done.
	MissionDays []time.Time
	// Streak is the best one of the daily rewards.
	Streak  int64
	Friends []uuid.UUID
	Coin    int64
	Tickets int64
}

// opening is one pack, or one of the ten that were opened at once.
type opening struct {
	packID uuid.UUID
	cards  []Pull
	at     time.Time
	// together is how many packs were opened with the same tap.
	together int
}

// openings puts the cards back into the packs they came out of. The cards of one
// tap are saved at the very same moment.
func (p Player) openings() (out []opening) {
	for start := 0; start < len(p.Pulls); {
		first, end := p.Pulls[start], start
		for end < len(p.Pulls) && p.Pulls[end].PulledAt.Equal(first.PulledAt) && p.Pulls[end].PackID == first.PackID {
			end++
		}
		size := max(p.Packs[first.PackID].CardsPerPull, 1)
		together := (end - start + size - 1) / size
		for i := start; i < end; i += size {
			out = append(out, opening{packID: first.PackID, cards: p.Pulls[i:min(i+size, end)], at: first.PulledAt, together: together})
		}
		start = end
	}
	return out
}
