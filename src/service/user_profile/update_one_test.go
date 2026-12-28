package userprofile

import (
	"testing"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/src/service/challenge"
)

func TestIsName(t *testing.T) {
	for name, want := range map[string]bool{
		"Zaki":                  true,
		"One Piece Fan":         true,
		"player_60a0d681be":     true,
		"Jürgen":                true,
		"ab":                    false,
		"this name is too long": false,
		"two  spaces":           false,
		"_edge":                 false,
		"<b>hi</b>":             false,
		"":                      false,
	} {
		if got := isName(name); got != want {
			t.Errorf("%q: got %v", name, got)
		}
	}
}

func TestClosetOnlyHoldsWhatIsOwned(t *testing.T) {
	card, pack, other := uuid.New(), uuid.New(), uuid.New()
	mine := closet{
		cards: map[uuid.UUID]bool{card: true},
		packs: map[uuid.UUID]bool{pack: true, other: false},
		earned: map[string]challenge.Definition{
			"poke":   {Code: "poke", Group: "Secrets", Gives: "picture"},
			"common": {Code: "common", Group: challenge.GroupFrames, Gives: "frame"},
		},
	}

	for code, want := range map[string]bool{"card:" + card.String(): true, "card:" + other.String(): false, "pack:" + pack.String(): false, "own-picture-poke": true, "own-picture-bell": false, "own-cover-poke": false, "https://example.test/a.png": false} {
		if got := mine.hasPicture(code); got != want {
			t.Errorf("picture %s: got %v", code, got)
		}
	}
	for code, want := range map[string]bool{"card:" + card.String(): true, "pack:" + pack.String(): true, "pack:" + other.String(): false, "own-cover-poke": false} {
		if got := mine.hasCover(code); got != want {
			t.Errorf("cover %s: got %v", code, got)
		}
	}
	if !mine.hasFrame("common") || mine.hasFrame("rare") || mine.hasFrame("poke") || mine.hasFrame("own-frame-poke") {
		t.Error("frames")
	}
	if !mine.hasTitle("poke") || mine.hasTitle("common") || mine.hasTitle("bell") {
		t.Error("titles")
	}
}
