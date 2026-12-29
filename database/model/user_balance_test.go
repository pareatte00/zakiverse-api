package modelx

import (
	"testing"
	"time"
)

func TestEchoTicketsAt(t *testing.T) {
	now := time.Date(2026, 12, 29, 15, 0, 0, 0, time.UTC)
	ago := func(d time.Duration) *time.Time {
		at := now.Add(-d)
		return &at
	}

	for name, test := range map[string]struct {
		left  int32
		at    *time.Time
		want  int32
		since *time.Time
	}{
		"a new player starts full":        {0, nil, 5, &now},
		"just used the last":              {0, ago(0), 0, &now},
		"almost there":                    {0, ago(4*time.Hour - time.Second), 0, ago(4*time.Hour - time.Second)},
		"one came":                        {0, ago(4 * time.Hour), 1, &now},
		"the wait for the next goes on":   {1, ago(9 * time.Hour), 3, ago(time.Hour)},
		"free ones stop at the most":      {3, ago(400 * 24 * time.Hour), 5, &now},
		"a full day fills it up":          {0, ago(20 * time.Hour), 5, &now},
		"earned ones stay above the most": {7, ago(30 * time.Hour), 7, &now},
		"a clock that went back":          {2, ago(-time.Hour), 2, ago(-time.Hour)},
	} {
		balance := UserBalance{}
		balance.EchoTicket, balance.EchoTicketAt = test.left, test.at
		got, since := balance.EchoTicketsAt(now)
		if got != test.want || !since.Equal(*test.since) {
			t.Errorf("%s: got %d since %s, want %d since %s", name, got, since, test.want, test.since)
		}
	}
}
