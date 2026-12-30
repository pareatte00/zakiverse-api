package packpool

import "testing"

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
