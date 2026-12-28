package modelx

import (
	"testing"
	"time"
)

func TestEchoTicketsOn(t *testing.T) {
	today := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
	daysAgo := func(days int) *time.Time {
		day := today.AddDate(0, 0, -days)
		return &day
	}

	for name, test := range map[string]struct {
		left int32
		day  *time.Time
		want int32
	}{
		"a new player starts with one":    {0, nil, 1},
		"used today":                      {0, daysAgo(0), 0},
		"used yesterday":                  {0, daysAgo(1), 1},
		"missed days add up":              {1, daysAgo(3), 4},
		"free ones stop at the most":      {3, daysAgo(400), 5},
		"earned ones stay above the most": {7, daysAgo(3), 7},
	} {
		balance := UserBalance{}
		balance.EchoTicket, balance.EchoTicketDay = test.left, test.day
		if got := balance.EchoTicketsOn(today); got != test.want {
			t.Errorf("%s: got %d, want %d", name, got, test.want)
		}
	}
}
