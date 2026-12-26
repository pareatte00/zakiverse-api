package packpool

import (
	"time"

	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
)

// nextRotationAt is the first rotation after now, in UTC. rotationHour is in the
// admin's timezone, timezoneOffset hours ahead of UTC.
func nextRotationAt(now time.Time, rotationType model.RotationType, rotationDay *int32, rotationHour, timezoneOffset int32) *time.Time {
	now = now.UTC()
	utcHour := int(rotationHour - timezoneOffset)

	switch rotationType {
	case model.RotationType_Weekly:
		day := 0
		if rotationDay != nil {
			day = int(*rotationDay)
		}
		daysUntil := (day - int(now.Weekday()) + 7) % 7
		next := time.Date(now.Year(), now.Month(), now.Day()+daysUntil, utcHour, 0, 0, 0, time.UTC)
		if !next.After(now) {
			next = next.AddDate(0, 0, 7)
		}
		return &next

	case model.RotationType_Monthly:
		next := monthDay(now.Year(), now.Month(), rotationDay, utcHour)
		if !next.After(now) {
			next = monthDay(now.Year(), now.Month()+1, rotationDay, utcHour)
		}
		return &next
	}

	return nil
}

// monthDay is the given day of a month at hour UTC, or the month's last day when
// the month is shorter. A nil day is the 1st.
func monthDay(year int, month time.Month, day *int32, hour int) time.Time {
	d := 1
	if day != nil {
		d = int(*day)
	}
	lastDay := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	return time.Date(year, month, min(d, lastDay), hour, 0, 0, 0, time.UTC)
}
