package packpool

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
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
	if got := rotationAfter(pool); !got.Equal(at("2026-02-28T02:00:00Z")) {
		t.Fatalf("monthly: got %v", got)
	}
	pool.RotationType = model.RotationType_Weekly
	if got := rotationAfter(pool); !got.Equal(at("2026-02-14T02:00:00Z")) {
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
				after := rotationAfter(modelx.PackPool{NextRotationAt: next, RotationType: model.RotationType_Monthly, RotationDay: c.day, RotationHour: c.hour, RotationInterval: 1})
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
	got := rotationAfter(modelx.PackPool{NextRotationAt: &slipped, RotationType: model.RotationType_Monthly, RotationDay: day(15), RotationHour: 3, RotationInterval: 1})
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
