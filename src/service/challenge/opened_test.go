package challenge

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestOpenedCacheIsFresh(t *testing.T) {
	now := at(9, 21, 0)
	a, b := uuid.New(), uuid.New()
	cache := openedCache{packIDs: []uuid.UUID{a}, loadedAt: now}

	if !cache.isFresh([]uuid.UUID{a}, now.Add(keepOpened-time.Second)) {
		t.Error("read again too soon")
	}
	if cache.isFresh([]uuid.UUID{a}, now.Add(keepOpened)) {
		t.Error("kept for too long")
	}
	if cache.isFresh([]uuid.UUID{a, b}, now) || cache.isFresh([]uuid.UUID{b}, now) || cache.isFresh(nil, now) {
		t.Error("a change of the open packs was missed")
	}
	if (&openedCache{}).isFresh(nil, now) {
		t.Error("an empty cache counts as read")
	}
}
