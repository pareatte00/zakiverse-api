package packpool

import "testing"

func TestReleaseDay(t *testing.T) {
	// Midnight in Thailand is 17:00 UTC the day before.
	cases := map[string]string{
		"2026-12-31T16:59:59Z": "2026-12-14T17:00:00Z",
		"2026-12-31T17:00:00Z": "2026-12-31T17:00:00Z",
		"2027-01-14T16:59:59Z": "2026-12-31T17:00:00Z",
		"2027-01-14T17:00:00Z": "2027-01-14T17:00:00Z",
		"2027-01-31T16:00:00Z": "2027-01-14T17:00:00Z",
	}
	for now, want := range cases {
		if got := releaseDay(at(now)); !got.Equal(at(want)) {
			t.Errorf("%s: got %s, want %s", now, got, want)
		}
	}
	if !releaseDay(at("2026-12-31T16:59:59Z")).Before(firstReleaseGift) || releaseDay(at("2026-12-31T17:00:00Z")).Before(firstReleaseGift) {
		t.Error("the first gift is on 1 January 2027")
	}
}
