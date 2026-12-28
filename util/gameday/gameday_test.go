package gameday

import (
	"testing"
	"time"
)

func TestDayStartsAtEightInTheEveningInThailand(t *testing.T) {
	before := time.Date(2026, 12, 27, 12, 59, 59, 0, time.UTC)
	after := before.Add(time.Second)

	if got := Date(before).Format(time.DateOnly); got != "2026-12-26" {
		t.Errorf("before 8 PM: %s", got)
	}
	if got := Date(after).Format(time.DateOnly); got != "2026-12-27" {
		t.Errorf("after 8 PM: %s", got)
	}
	if !End(before).Equal(after) || !Start(after).Equal(after) {
		t.Errorf("day changes at %s and %s, want %s", End(before), Start(after), after)
	}

	midnight := time.Date(2026, 12, 27, 17, 0, 0, 0, time.UTC)
	if !Start(midnight).Equal(after) {
		t.Errorf("midnight starts a new day: %s", Start(midnight))
	}
}
