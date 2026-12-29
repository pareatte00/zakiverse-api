package userprofile

import (
	"slices"
	"testing"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
)

func TestShowcaseKeepsTheSpots(t *testing.T) {
	mine, gone := uuid.New(), uuid.New()
	cards := []OwnedCard{{Card: modelx.Card{ID: mine}}}

	for name, test := range map[string]struct {
		spots []uuid.UUID
		want  []int
	}{
		"only the middle":        {spots: []uuid.UUID{uuid.Nil, mine, uuid.Nil}, want: []int{1}},
		"twice, with a gap":      {spots: []uuid.UUID{mine, uuid.Nil, mine}, want: []int{0, 2}},
		"one that is gone":       {spots: []uuid.UUID{gone, mine}, want: []int{1}},
		"nothing in it":          {spots: []uuid.UUID{uuid.Nil, uuid.Nil}},
		"more than there may be": {spots: []uuid.UUID{mine, mine, mine, mine}, want: []int{0, 1, 2}},
	} {
		t.Run(name, func(t *testing.T) {
			var got []int
			for _, card := range showcaseOf(test.spots, cards) {
				got = append(got, card.Spot)
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("got %v, want %v", got, test.want)
			}
		})
	}
}
