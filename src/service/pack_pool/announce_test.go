package packpool

import (
	"testing"
	"time"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	packrepo "github.com/zakiverse/zakiverse-api/src/repository/pack"
)

func TestWithIntroLeavesOutPacksThatAreOnlyBack(t *testing.T) {
	before, event := time.Now(), "christmas"
	brandNew := packrepo.WithCardCount{Pack: modelx.Pack{ID: uuid.New()}}
	back := packrepo.WithCardCount{Pack: modelx.Pack{ID: uuid.New(), FirstAnnouncedAt: &before}}
	eventBack := packrepo.WithCardCount{Pack: modelx.Pack{ID: uuid.New(), FirstAnnouncedAt: &before}, Event: &event}
	stillOpen := packrepo.WithCardCount{Pack: modelx.Pack{ID: uuid.New()}}

	packs := withIntro([]packrepo.WithCardCount{brandNew, back, eventBack, stillOpen}, []uuid.UUID{brandNew.ID, back.ID, eventBack.ID})
	if len(packs) != 2 || packs[0].ID != brandNew.ID || packs[1].ID != eventBack.ID {
		t.Errorf("got %d packs, want the brand new one and the one of the event", len(packs))
	}
}

func TestNewPacksPushKeepsThePacksSecret(t *testing.T) {
	for count, body := range map[int]string{
		1: "A new pack is open. Come see which one!",
		3: "3 new packs are open. Come see which ones!",
	} {
		message := newPacksPush(count)
		if message.Body != body {
			t.Errorf("%d packs: got %q, want %q", count, message.Body, body)
		}
		if message.Image != "" {
			t.Errorf("%d packs: the picture gives the pack away", count)
		}
	}
}
