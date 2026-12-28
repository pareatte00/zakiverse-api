// Package gameday says which day it is in the game. Everything that comes back
// once a day does so at 8 PM in Thailand, wherever the server runs.
package gameday

import "time"

// resetHour is the hour a game day begins, when most players come online.
const resetHour = 20

// Zone is the clock the game goes by.
var Zone = time.FixedZone("Asia/Bangkok", 7*60*60)

// Start is the moment the game day of now began.
func Start(now time.Time) time.Time {
	year, month, day := now.In(Zone).Add(-resetHour * time.Hour).Date()
	return time.Date(year, month, day, resetHour, 0, 0, 0, Zone)
}

// End is the moment the next game day begins.
func End(now time.Time) time.Time {
	return Start(now).AddDate(0, 0, 1)
}

// Date is the game day of now, for a date column. It is named after the
// evening it began on.
func Date(now time.Time) time.Time {
	year, month, day := Start(now).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
