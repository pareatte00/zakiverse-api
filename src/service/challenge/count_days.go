package challenge

import (
	"slices"
	"time"

	"github.com/zakiverse/zakiverse-api/util/gameday"
)

// keysOf returns the days of a map.
func keysOf(days map[time.Time]int64) []time.Time {
	out := make([]time.Time, 0, len(days))
	for day := range days {
		out = append(out, day)
	}
	return out
}

// runsOf splits days into the stretches without a gap, oldest first.
func runsOf(days []time.Time) (runs [][]time.Time) {
	days = slices.Clone(days)
	slices.SortFunc(days, time.Time.Compare)
	for _, day := range days {
		if len(runs) > 0 {
			last := runs[len(runs)-1]
			before := last[len(last)-1]
			if day.Equal(before) {
				continue
			}
			if day.Equal(before.AddDate(0, 0, 1)) {
				runs[len(runs)-1] = append(last, day)
				continue
			}
		}
		runs = append(runs, []time.Time{day})
	}
	return runs
}

func longestRun(days []time.Time) (longest int64) {
	for _, run := range runsOf(days) {
		longest = max(longest, int64(len(run)))
	}
	return longest
}

// countDays adds what a player's days say: rewards, missions and just being here.
func countDays(counts map[string]int64, player Player, now time.Time) {
	today := gameday.Date(now)
	opened := map[time.Time]bool{}
	for _, pull := range player.Pulls {
		opened[gameday.Date(pull.PulledAt)] = true
	}

	var checkedIn, quiet []time.Time
	for _, day := range player.Days {
		// Today is not over, so a pack may still be opened.
		if day.Day.Before(today) && !opened[day.Day] {
			quiet = append(quiet, day.Day)
		}
		if day.CheckedInAt == nil {
			continue
		}
		checkedIn = append(checkedIn, day.Day)
		counts["payday"] += one(day.CheckedInAt.Sub(gameday.Start(*day.CheckedInAt)) < time.Minute)
		counts["late"] += one(gameday.End(*day.CheckedInAt).Sub(*day.CheckedInAt) <= time.Hour)
	}

	for _, run := range runsOf(checkedIn) {
		isOver := run[len(run)-1].Before(today.AddDate(0, 0, -1))
		counts["streak_lost"] += one(isOver && len(run) >= 3)
	}
	counts["streak"] = max(player.Streak, longestRun(checkedIn))
	counts["no_spend"] = longestRun(quiet)
	counts["days_played"] = int64(len(player.Days))
	counts["mission_days"] = int64(len(player.MissionDays))
	counts["missions_7"] = longestRun(player.MissionDays)
}
