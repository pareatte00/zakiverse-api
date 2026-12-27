package catalog

import (
	"testing"

	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/src/outbound/tenrai"
)

func cast(favorites ...int32) []tenrai.Character {
	out := make([]tenrai.Character, len(favorites))
	for i, f := range favorites {
		out[i] = tenrai.Character{MalID: int32(i + 1), Favorites: f}
	}
	return out
}

func crowd(n int, favorites ...int32) []tenrai.Character {
	for len(favorites) < n {
		favorites = append(favorites, 10)
	}
	return cast(favorites...)
}

func count(out []suggestion) map[model.CardRarity]int {
	counts := map[model.CardRarity]int{}
	for _, s := range out {
		counts[s.Rarity]++
	}
	return counts
}

func TestSuggest(t *testing.T) {
	type want struct{ prismatic, legendary, epic, rare, common int }
	for name, tc := range map[string]struct {
		cast []tenrai.Character
		lead int32
		size int
		want want
	}{
		"two others over 20,000 join the lead":  {crowd(80, 75_000, 147_000, 57_000, 29_000, 22_000), 1, 50, want{3, 4, 8, 12, 23}},
		"a lead over 5,000 is prismatic":        {crowd(80, 5_000, 19_999), 1, 50, want{1, 4, 8, 12, 25}},
		"a lead under 5,000 takes a legendary":  {crowd(80, 4_999), 1, 50, want{0, 4, 8, 12, 26}},
		"a star does not replace a small lead":  {crowd(80, 100, 64_000), 1, 50, want{1, 4, 8, 12, 25}},
		"a lead outside the top is still there": {crowd(80), 80, 50, want{0, 4, 8, 12, 26}},
		"another size scales":                   {crowd(200, 9_000), 1, 100, want{1, 8, 16, 24, 51}},
		"a cast smaller than the pack scales":   {crowd(25, 9_000), 1, 50, want{1, 2, 4, 6, 12}},
		"a tiny cast":                           {crowd(3, 9_000), 1, 50, want{1, 1, 1, 0, 0}},
	} {
		t.Run(name, func(t *testing.T) {
			out := suggest(tc.cast, tc.lead, tc.size)
			c := count(out)
			got := want{c[model.CardRarity_Prismatic], c[model.CardRarity_Legendary], c[model.CardRarity_Epic], c[model.CardRarity_Rare], c[model.CardRarity_Common]}
			if got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
			if out[0].Character.MalID != tc.lead {
				t.Errorf("first is %d, want the lead", out[0].Character.MalID)
			}
			seen := map[int32]bool{}
			for _, s := range out {
				if seen[s.Character.MalID] {
					t.Errorf("%d is in twice", s.Character.MalID)
				}
				seen[s.Character.MalID] = true
			}
		})
	}
}
