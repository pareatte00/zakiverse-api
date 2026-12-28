package packpool

import (
	"time"

	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
)

// nextRotationAt is the first rotation after now, in UTC. rotationDay and
// rotationHour are in the admin's timezone, timezoneOffset hours ahead of UTC.
func nextRotationAt(now time.Time, rotationType model.RotationType, rotationDay *int32, rotationHour, timezoneOffset int32) *time.Time {
	offset := time.Duration(timezoneOffset) * time.Hour
	// Local wall-clock time, held in a UTC value.
	local := now.UTC().Add(offset)

	var next time.Time
	switch rotationType {
	case model.RotationType_Daily:
		next = time.Date(local.Year(), local.Month(), local.Day(), int(rotationHour), 0, 0, 0, time.UTC)
		if !next.After(local) {
			next = next.AddDate(0, 0, 1)
		}

	case model.RotationType_Weekly:
		day := 0
		if rotationDay != nil {
			day = int(*rotationDay)
		}
		daysUntil := (day - int(local.Weekday()) + 7) % 7
		next = time.Date(local.Year(), local.Month(), local.Day()+daysUntil, int(rotationHour), 0, 0, 0, time.UTC)
		if !next.After(local) {
			next = next.AddDate(0, 0, 7)
		}

	case model.RotationType_Monthly:
		next = monthDay(local.Year(), local.Month(), rotationDay, int(rotationHour))
		if !next.After(local) {
			next = monthDay(local.Year(), local.Month()+1, rotationDay, int(rotationHour))
		}

	default:
		return nil
	}

	next = next.Add(-offset)
	return &next
}

// monthDay is the given day of a month, or the month's last day when the month is
// shorter. A nil day is the 1st.
func monthDay(year int, month time.Month, day *int32, hour int) time.Time {
	d := 1
	if day != nil {
		// Day 0 would be the month before, which is always already due.
		d = max(int(*day), 1)
	}
	lastDay := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	return time.Date(year, month, min(d, lastDay), hour, 0, 0, 0, time.UTC)
}

// scheduledOffset works out the timezone a monthly rotation was scheduled in,
// which is not stored: at that offset, at falls on rotationDay at rotationHour.
// When none does, the nearest to UTC that fits the hour is used, which brings a
// schedule that has slipped back to its day.
func scheduledOffset(at time.Time, rotationDay *int32, rotationHour int32) time.Duration {
	var nearest time.Duration
	found := false
	for hours := -12; hours <= 14; hours++ {
		offset := time.Duration(hours) * time.Hour
		local := at.UTC().Add(offset)
		if local.Hour() != int(rotationHour) {
			continue
		}
		if local.Day() == monthDay(local.Year(), local.Month(), rotationDay, 0).Day() {
			return offset
		}
		if !found || offset.Abs() < nearest.Abs() {
			nearest, found = offset, true
		}
	}
	return nearest
}
