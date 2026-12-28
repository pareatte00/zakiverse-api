package challenge

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

// countCards counts what a pile of cards has, the same way for one player's
// cards and for all there are.
func countCards(cards []Card) map[string]int64 {
	counts := map[string]int64{"cards": int64(len(cards))}
	for _, r := range rarities {
		counts[r.count] = 0
	}
	for _, event := range events {
		counts["event:"+event.code] = 0
	}

	animes := map[uuid.UUID]bool{}
	seenRarities := map[string]bool{}
	seenEvents := map[string]bool{}
	letters := map[string]int64{}
	words := map[string]int64{}
	for _, card := range cards {
		animes[card.AnimeID] = true
		seenRarities[card.Rarity] = true
		counts["anime:"+card.AnimeID.String()]++
		if rank := RarityRank(card.Rarity); rank >= 0 {
			counts[rarities[rank].count]++
		}
		if card.Event != "" {
			seenEvents[card.Event] = true
			counts["event:"+card.Event]++
		}

		letters[firstLetter(card.Name)]++
		size := countLetters(card.Name)
		counts["short_name"] += one(size <= 4)
		counts["long_name"] += one(size >= 15)
		counts["one_word"] += one(!strings.Contains(card.Name, " "))
		counts["double_letters"] += one(hasDoubleLetter(card.Name))
		own := map[string]bool{}
		for _, word := range strings.Fields(card.Name) {
			if countLetters(word) > 2 && !own[word] {
				own[word] = true
				words[word]++
			}
		}
	}

	counts["animes"] = int64(len(animes))
	counts["rarities"] = int64(len(seenRarities))
	counts["events"] = int64(len(seenEvents))
	counts["alphabet"] = int64(len(letters))
	counts["one_letter"] = biggest(letters)
	counts["family"] = biggest(words)
	return counts
}

func one(ok bool) int64 {
	if ok {
		return 1
	}
	return 0
}

func biggest[K comparable](counts map[K]int64) (most int64) {
	for _, count := range counts {
		most = max(most, count)
	}
	return most
}

func firstLetter(name string) string {
	letter, _ := utf8.DecodeRuneInString(name)
	return string(unicode.ToUpper(letter))
}

func countLetters(name string) (count int) {
	for _, letter := range name {
		if unicode.IsLetter(letter) {
			count++
		}
	}
	return count
}

func hasDoubleLetter(name string) bool {
	var before rune
	for _, letter := range strings.ToLower(name) {
		if letter == before && unicode.IsLetter(letter) {
			return true
		}
		before = letter
	}
	return false
}
