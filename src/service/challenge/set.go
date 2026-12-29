package challenge

import (
	"slices"

	"github.com/google/uuid"
)

// Set is a group of cards that belong together. Its cards are the answer, so
// they never leave the server, except by a hint that was paid for.
type Set struct {
	ID    uuid.UUID
	Code  string
	Title string
	Gives string
	// Cards are in the order in which hints name them.
	Cards []SetCard
}

type SetCard struct {
	ID    uuid.UUID
	Name  string
	Anime Anime
}

// character is what all versions of a card have in common.
type character struct {
	animeID uuid.UUID
	name    string
}

func (c SetCard) character() character { return character{animeID: c.Anime.ID, name: c.Name} }

// normalCards are the characters in a pile of cards. Event cards are left out:
// not everybody could get one.
func normalCards(cards []Card) map[character]bool {
	out := make(map[character]bool, len(cards))
	for _, card := range cards {
		if card.Event == "" {
			out[character{animeID: card.AnimeID, name: card.Name}] = true
		}
	}
	return out
}

func (s Set) count() string { return "set:" + s.Code }

// countIn tells how many cards of the set are in a pile.
func (s Set) countIn(pile map[character]bool) (count int) {
	for _, card := range s.Cards {
		count += int(one(pile[card.character()]))
	}
	return count
}

// anime is the one that all its cards come from, or nil.
func (s Set) anime() *Anime {
	first := s.Cards[0].Anime
	if slices.ContainsFunc(s.Cards, func(card SetCard) bool { return card.Anime.ID != first.ID }) {
		return nil
	}
	return &first
}

// maxHints leaves one card for the player to find.
func (s Set) maxHints() int { return len(s.Cards) - 1 }

func (s Set) hints(known map[uuid.UUID]bool) (names []string) {
	for _, card := range s.Cards {
		if known[card.ID] {
			names = append(names, card.Name)
		}
	}
	return names
}

// nextHint is a card that is neither known nor picked already.
func (s Set) nextHint(known map[uuid.UUID]bool, picked map[character]bool) (SetCard, bool) {
	if len(s.hints(known)) >= s.maxHints() {
		return SetCard{}, false
	}
	i := slices.IndexFunc(s.Cards, func(card SetCard) bool { return !known[card.ID] && !picked[card.character()] })
	if i < 0 {
		return SetCard{}, false
	}
	return s.Cards[i], true
}
