package challenge

import (
	"slices"

	"github.com/google/uuid"
)

// Card is what the challenges ask about a card.
type Card struct {
	ID      uuid.UUID
	Name    string
	Rarity  string
	Event   string
	AnimeID uuid.UUID
	// Level is 0 for a card nobody owns.
	Level int32
}

type Anime struct {
	ID    uuid.UUID
	Title string
}

type Pack struct {
	ID   uuid.UUID
	Name string
	// Title is what owning every card gives. Empty for the usual one.
	Title   string
	IsEvent bool
	CardIDs []uuid.UUID
}

func (p Pack) title() string {
	switch {
	case p.IsEvent:
		return p.Name
	case p.Title != "":
		return p.Title
	default:
		return p.Name + " Master"
	}
}

// World is everything players can get.
type World struct {
	Cards  []Card
	Animes []Anime
	Packs  []Pack
	Sets   []Set
}

// most is how far each count about cards can go. A challenge that asks for more
// is not shown yet, so nothing on the list is impossible.
func (w World) most() map[string]int64 {
	counts := countCards(w.Cards)
	counts["pack_kinds"] = int64(len(w.Packs))
	counts["finished"] = int64(len(w.Packs))
	normal := normalCards(w.Cards)
	for _, set := range w.Sets {
		counts[set.count()] = one(set.countIn(normal) == len(set.Cards))
	}
	// These need one Eternal in the game.
	for _, count := range []string{"max_eternals", "pity_eternals", "echo_eternals"} {
		counts[count] = min(counts["eternal"], 1)
	}
	return counts
}

// RarityRank is 0 for the most common, and -1 for one that does not exist.
func RarityRank(code string) int {
	return slices.IndexFunc(rarities, func(r rarity) bool { return r.code == code })
}

func isBig(rarityCode string) bool {
	return rarityCode == "legendary" || rarityCode == "prismatic"
}
