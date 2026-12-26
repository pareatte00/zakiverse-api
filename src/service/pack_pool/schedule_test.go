package packpool

import (
	"testing"
	"time"

	"github.com/google/uuid"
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
