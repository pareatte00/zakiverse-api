package packpool

import (
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	packrepo "github.com/zakiverse/zakiverse-api/src/repository/pack"
)

func day(d int32) *int32 { return &d }

func at(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestNextRotationAt(t *testing.T) {
	// 2026-01-14 is a Wednesday.
	now := at("2026-01-14T12:00:00Z")
	cases := []struct {
		name     string
		rotation model.RotationType
		day      *int32
		hour     int32
		offset   int32
		want     string
	}{
		{"tonight", model.RotationType_Daily, nil, 20, 7, "2026-01-14T13:00:00Z"},
		{"daily but past", model.RotationType_Daily, nil, 19, 7, "2026-01-15T12:00:00Z"},
		{"later this week", model.RotationType_Weekly, day(5), 9, 0, "2026-01-16T09:00:00Z"},
		{"today but past", model.RotationType_Weekly, day(3), 9, 0, "2026-01-21T09:00:00Z"},
		{"bangkok hour", model.RotationType_Weekly, day(5), 9, 7, "2026-01-16T02:00:00Z"},
		{"this month", model.RotationType_Monthly, day(20), 0, 0, "2026-01-20T00:00:00Z"},
		{"bangkok early hour", model.RotationType_Monthly, day(15), 3, 7, "2026-01-14T20:00:00Z"},
		{"thursday early in bangkok", model.RotationType_Weekly, day(4), 3, 7, "2026-01-14T20:00:00Z"},
		{"tonight west of utc", model.RotationType_Weekly, day(3), 20, -8, "2026-01-15T04:00:00Z"},
		{"day 0 is the 1st", model.RotationType_Monthly, day(0), 0, 0, "2026-02-01T00:00:00Z"},
		{"clamped to february", model.RotationType_Monthly, day(14), 0, 0, "2026-02-14T00:00:00Z"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := nextRotationAt(now, c.rotation, c.day, c.hour, c.offset)
			if got == nil || !got.Equal(at(c.want)) {
				t.Fatalf("got %v, want %s", got, c.want)
			}
		})
	}

	if got := nextRotationAt(now, model.RotationType_None, nil, 0, 0); got != nil {
		t.Fatalf("a pool that does not rotate got %v", got)
	}
}

func TestMonthDayClampsToTheLastDay(t *testing.T) {
	if got := monthDay(2026, 2, day(31), 5); !got.Equal(at("2026-02-28T05:00:00Z")) {
		t.Fatalf("got %v", got)
	}
	if got := monthDay(2026, 13, day(31), 5); !got.Equal(at("2027-01-31T05:00:00Z")) {
		t.Fatalf("got %v", got)
	}
}

func TestRotationAfterStepsFromTheSchedule(t *testing.T) {
	prev := at("2026-01-31T02:00:00Z")
	pool := modelx.PackPool{NextRotationAt: &prev, RotationType: model.RotationType_Monthly, RotationDay: day(31), RotationInterval: 2}
	if got := stepRotation(pool); !got.Equal(at("2026-02-28T02:00:00Z")) {
		t.Fatalf("monthly: got %v", got)
	}
	pool.RotationType = model.RotationType_Weekly
	if got := stepRotation(pool); !got.Equal(at("2026-02-14T02:00:00Z")) {
		t.Fatalf("every two weeks: got %v", got)
	}
}

func TestMonthlyRotationKeepsItsLocalDay(t *testing.T) {
	cases := []struct {
		name         string
		day          *int32
		hour, offset int32
	}{
		{"bangkok early hour", day(15), 3, 7},
		{"bangkok 1st", day(1), 0, 7},
		{"no day", nil, 0, 7},
		{"bangkok 31st", day(31), 3, 7},
		{"west of utc", day(31), 20, -8},
		{"utc", day(10), 5, 0},
		{"both ends of the range", day(1), 6, 14},
		{"the other end", day(1), 18, -12},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			next := nextRotationAt(at("2026-01-05T12:00:00Z"), model.RotationType_Monthly, c.day, c.hour, c.offset)
			for range 30 {
				local := next.Add(time.Duration(c.offset) * time.Hour)
				want := monthDay(local.Year(), local.Month(), c.day, int(c.hour))
				if !local.Equal(want) {
					t.Fatalf("rotates at %v local, want %v", local, want)
				}
				after := stepRotation(modelx.PackPool{NextRotationAt: next, RotationType: model.RotationType_Monthly, RotationDay: c.day, RotationHour: c.hour, RotationInterval: 1})
				if months := int(after.Add(time.Duration(c.offset)*time.Hour).Month()-local.Month()+12) % 12; months != 1 {
					t.Fatalf("%v is followed by %v", next, after)
				}
				next = after
			}
		})
	}
}

// 2026-01-16T20:00Z is where the old code left a pool set for the 15th, 03:00 in Bangkok.
func TestSlippedMonthlyRotationReturnsToItsDay(t *testing.T) {
	slipped := at("2026-01-16T20:00:00Z")
	got := stepRotation(modelx.PackPool{NextRotationAt: &slipped, RotationType: model.RotationType_Monthly, RotationDay: day(15), RotationHour: 3, RotationInterval: 1})
	if !got.Equal(at("2026-02-14T20:00:00Z")) {
		t.Fatalf("got %v", got)
	}
}

func TestCheckRotationDay(t *testing.T) {
	if checkRotationDay(model.RotationType_Monthly, day(0)).OK() {
		t.Error("day 0 of a month was accepted")
	}
	for _, ok := range []code.I{
		checkRotationDay(model.RotationType_Monthly, day(1)),
		checkRotationDay(model.RotationType_Monthly, nil),
		checkRotationDay(model.RotationType_Weekly, day(0)),
	} {
		if !ok.OK() {
			t.Error("a valid day was rejected")
		}
	}
}

func TestRequireSameIDs(t *testing.T) {
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	existing := []uuid.UUID{a, b}
	for name, ids := range map[string][]uuid.UUID{"missing": {a}, "foreign": {a, c}, "repeated": {a, a}, "extra": {a, b, c}} {
		if requireSameIDs(ids, existing).OK() {
			t.Errorf("%s: accepted", name)
		}
	}
	if !requireSameIDs([]uuid.UUID{b, a}, existing).OK() {
		t.Error("a full reorder was rejected")
	}
}

func TestRotationAfterSkipsMissedDays(t *testing.T) {
	prev := at("2026-01-10T13:00:00Z")
	pool := modelx.PackPool{NextRotationAt: &prev, RotationType: model.RotationType_Daily, RotationInterval: 1}
	if got := rotationAfter(pool, at("2026-01-14T13:00:30Z")); !got.Equal(at("2026-01-15T13:00:00Z")) {
		t.Fatalf("after days off: got %v", got)
	}
	// The first pick comes before the first change.
	if got := rotationAfter(pool, at("2026-01-10T09:00:00Z")); !got.Equal(prev) {
		t.Fatalf("before the change: got %v", got)
	}
}

// Plays many days of a pool the way the schedule does.
func TestPickRandomGivesEveryPackItsTurn(t *testing.T) {
	for _, c := range []struct{ packs, count int }{{1, 1}, {2, 1}, {3, 2}, {5, 2}, {6, 3}, {7, 3}, {3, 5}} {
		packs := make([]packrepo.WithCardCount, c.packs+1)
		for i := range packs {
			packs[i].ID = uuid.New()
			packs[i].TotalCards = 10
		}
		empty := packs[c.packs].ID
		packs[c.packs].TotalCards = 0

		var round *time.Time
		last := map[uuid.UUID]int{}
		shown := map[uuid.UUID]int{}
		var before []uuid.UUID
		now := at("2026-01-14T13:00:00Z")
		const days = 400
		for d := range days {
			slices.SortStableFunc(packs, func(a, b packrepo.WithCardCount) int {
				at := func(p packrepo.WithCardCount) time.Time {
					if p.LastPoolActivatedAt == nil {
						return time.Time{}
					}
					return *p.LastPoolActivatedAt
				}
				return at(b).Compare(at(a))
			})
			pick := pickRandom(packs, c.count, round)
			today := append(slices.Clone(pick.ids), pick.lastOfRound...)
			if len(today) != min(c.count, c.packs) {
				t.Fatalf("%v: %d packs on day %d", c, len(today), d)
			}
			stamp, early := now, now.Add(-time.Microsecond)
			for i := range packs {
				if slices.Contains(pick.ids, packs[i].ID) {
					packs[i].LastPoolActivatedAt = &stamp
				}
				if slices.Contains(pick.lastOfRound, packs[i].ID) {
					packs[i].LastPoolActivatedAt = &early
				}
			}
			if pick.startsRound {
				round = &stamp
			}
			for _, id := range today {
				if id == empty {
					t.Fatalf("%v: offered a pack without cards", c)
				}
				if c.packs >= 2*c.count && slices.Contains(before, id) {
					t.Fatalf("%v: a pack came back the next day", c)
				}
				if wait := d - last[id]; wait > 2*((c.packs+c.count-1)/c.count) {
					t.Fatalf("%v: a pack waited %d days", c, wait)
				}
				last[id] = d
				shown[id]++
			}
			before = today
			now = now.AddDate(0, 0, 1)
		}
		fair := float64(days*min(c.count, c.packs)) / float64(c.packs)
		for _, n := range shown {
			if float64(n) < fair*.9 || float64(n) > fair*1.1 {
				t.Errorf("%v: shown %d times, fair is %.0f", c, n, fair)
			}
		}
		if len(shown) != c.packs {
			t.Errorf("%v: only %d packs were ever shown", c, len(shown))
		}
	}
}

// A pack that leaves the pool during the day has its place filled by another one,
// which was never picked. That was its turn all the same.
func TestFillingAPlaceIsATurn(t *testing.T) {
	round := at("2026-01-14T13:00:00Z")
	old := round.AddDate(0, 0, -5)
	for name, stamp := range map[string]*time.Time{"never picked": nil, "picked long ago": &old} {
		for range 200 {
			packs := make([]packrepo.WithCardCount, 9)
			for i := range packs {
				packs[i].ID = uuid.New()
				packs[i].TotalCards = 10
			}
			packs[0].LastPoolActivatedAt, packs[1].LastPoolActivatedAt, packs[2].LastPoolActivatedAt = &round, &round, stamp
			filler := packs[2].ID

			now := round
			seen := map[uuid.UUID]bool{packs[0].ID: true, packs[1].ID: true, filler: true}
			for range 2 {
				now = now.AddDate(0, 0, 1)
				pick := pickRandom(packs, 3, &round)
				today, before := now, now.Add(-2*time.Microsecond)
				for i := range packs {
					if slices.Contains(pick.fillers, packs[i].ID) {
						packs[i].LastPoolActivatedAt = &before
					}
					if slices.Contains(pick.ids, packs[i].ID) {
						if seen[packs[i].ID] {
							t.Fatalf("%s: a pack came back before every other had its turn", name)
						}
						seen[packs[i].ID] = true
						packs[i].LastPoolActivatedAt = &today
					}
				}
				slices.SortStableFunc(packs, func(a, b packrepo.WithCardCount) int {
					switch {
					case a.LastPoolActivatedAt == nil && b.LastPoolActivatedAt == nil:
						return 0
					case a.LastPoolActivatedAt == nil:
						return 1
					case b.LastPoolActivatedAt == nil:
						return -1
					}
					return b.LastPoolActivatedAt.Compare(*a.LastPoolActivatedAt)
				})
			}
			if len(seen) != 9 {
				t.Fatalf("%s: %d of 9 packs had a turn after three days", name, len(seen))
			}
		}
	}
}

// The rotation that brought Conan back while Hololive still waited, a day later.
func TestTheLastOneWaitingComesNext(t *testing.T) {
	round := at("2026-12-29T13:11:43Z")
	second, third := at("2026-12-30T13:00:56Z"), at("2026-12-31T13:00:04Z")
	for range 200 {
		packs := make([]packrepo.WithCardCount, 9)
		for i, stamp := range []*time.Time{&third, &third, &third, &second, &second, &second, &round, &round, nil} {
			packs[i].ID = uuid.New()
			packs[i].TotalCards = 10
			packs[i].LastPoolActivatedAt = stamp
		}
		pick := pickRandom(packs, 3, &round)
		if all := append(slices.Clone(pick.ids), pick.lastOfRound...); !slices.Contains(all, packs[8].ID) || len(all) != 3 {
			t.Fatal("the one that still waits was not picked")
		}
	}
}

func TestFirstChange(t *testing.T) {
	now := at("2026-01-14T12:00:00Z")
	past, soon, later := now.Add(-time.Hour), now.Add(time.Hour), now.Add(2*time.Hour)

	if got := firstChange([]modelx.PackPool{{OpenAt: &past, CloseAt: &later}, {NextRotationAt: &soon}}, now); got == nil || !got.Equal(soon) {
		t.Fatalf("got %v, want %v", got, soon)
	}
	// Exactly now is part of this run, not the next.
	if got := firstChange([]modelx.PackPool{{OpenAt: &past, NextRotationAt: &now}}, now); got != nil {
		t.Fatalf("got %v, want none", got)
	}
}
