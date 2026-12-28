package challenge

import (
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/util/gameday"
)

const (
	aDay  = 24 * time.Hour
	aWeek = 7 * aDay
)

// countPacks adds what a player's packs say: how many, when, and what was in them.
func countPacks(counts map[string]int64, player Player) {
	packs := player.openings()
	var (
		packsOf    = map[uuid.UUID]int64{}
		copies     = map[uuid.UUID]int64{}
		packsIn    = map[time.Time]int64{}
		bigsIn     = map[time.Time]int64{}
		spentIn    = map[time.Time]int64{}
		resetDays  = map[time.Time]int64{}
		weekends   = map[time.Time]int64{}
		weekdays   = map[time.Weekday]map[time.Time]int64{}
		hours      = map[int][]time.Time{}
		dry        int64
		bigRun     int64
		lastOpened time.Time
	)

	for i, pack := range packs {
		info := player.Packs[pack.packID]
		day := gameday.Date(pack.at)
		local := pack.at.In(gameday.Zone)
		date := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)

		counts["packs"]++
		counts["spent_1000"] += info.Cost
		counts["event_25"] += one(info.IsEvent)
		counts["single_25"] += one(pack.together == 1)
		isFirstOfTap := i == 0 || !packs[i-1].at.Equal(pack.at) || packs[i-1].packID != pack.packID
		counts["ten"] += one(isFirstOfTap && pack.together >= 10)
		packsOf[pack.packID]++
		packsIn[day]++
		spentIn[day] += info.Cost

		countTimes(counts, local)
		if pack.at.Sub(gameday.Start(pack.at)) < 10*time.Minute {
			resetDays[day]++
		}
		counts["last_call"] += one(gameday.End(pack.at).Sub(pack.at) <= 10*time.Minute)
		if weekdays[local.Weekday()] == nil {
			weekdays[local.Weekday()] = map[time.Time]int64{}
		}
		weekdays[local.Weekday()][date]++
		switch local.Weekday() {
		case time.Saturday:
			weekends[date]++
		case time.Sunday:
			weekends[date.AddDate(0, 0, -1)]++
		}
		counts["first_days"] += one(local.Day() == 1)
		hours[local.Hour()] = append(hours[local.Hour()], date)
		counts["comeback"] += one(!lastOpened.IsZero() && pack.at.Sub(lastOpened) >= aWeek)
		lastOpened = pack.at

		bigs := countContents(counts, pack)
		if bigs > 0 {
			dry = 0
			bigRun++
		} else {
			dry++
			bigRun = 0
		}
		counts["dry_run"] = max(counts["dry_run"], dry)
		counts["back_to_back"] += one(bigRun >= 2)
		counts["lucky_starts"] += one(packsIn[day] == 1 && bigs > 0)
		bigsIn[day] += bigs
		for _, card := range pack.cards {
			copies[card.CardID]++
		}
	}

	counts["ten_10"] = counts["ten"]
	counts["spent_10000"], counts["spent_50000"] = counts["spent_1000"], counts["spent_1000"]
	counts["spree"] = biggest(spentIn)
	counts["packs_in_day"] = biggest(packsIn)
	counts["big_in_day"] = biggest(bigsIn)
	counts["same_pack"] = biggest(packsOf)
	counts["same_card"] = biggest(copies)
	counts["pack_kinds"] = int64(len(packsOf))
	counts["reset_days"] = int64(len(resetDays))
	counts["weekends"] = int64(len(weekends))
	counts["monday"] = int64(len(weekdays[time.Monday]))
	counts["friday"] = int64(len(weekdays[time.Friday]))
	counts["whole_week"] = int64(len(weekdays))
	counts["days_7"] = longestRun(keysOf(packsIn))
	counts["days_30"] = counts["days_7"]
	for _, days := range hours {
		counts["clockwork"] = max(counts["clockwork"], longestRun(days))
	}
}

func countTimes(counts map[string]int64, local time.Time) {
	hour := local.Hour()
	counts["night_packs"] += one(hour >= 2 && hour < 4)
	counts["morning_packs"] += one(hour >= 5 && hour < 7)
	counts["lunch"] += one(hour == 12)
	counts["midnight_pack"] += one(hour == 0)
}

// countContents looks at the cards of one pack and returns how many are Zenith
// or Eternal.
func countContents(counts map[string]int64, pack opening) (bigs int64) {
	cards := pack.cards
	ofRarity := map[string]int64{}
	ofCard := map[uuid.UUID]int64{}
	ofLetter := map[string]int64{}
	var isNew int64
	rises, falls := true, true
	for i, card := range cards {
		ofRarity[card.Rarity]++
		ofCard[card.CardID]++
		ofLetter[firstLetter(card.Name)]++
		isNew += one(card.IsNew)
		if isBig(card.Rarity) {
			bigs++
			counts["lucky_pulls"] += one(!card.IsPity)
		}
		counts["pity_zenith"] += one(card.IsPity && card.Rarity == "legendary")
		counts["pity_eternals"] += one(card.IsPity && card.Rarity == "prismatic")
		if i > 0 {
			before, now := RarityRank(cards[i-1].Rarity), RarityRank(card.Rarity)
			rises, falls = rises && now >= before, falls && now <= before
		}
	}

	size := int64(len(cards))
	counts["pulled_1000"] += size
	counts["pulled_5000"] += size
	counts["pulled_core_500"] += ofRarity["common"]
	counts["double_big"] += one(bigs >= 2)
	counts["all_new_packs"] += one(size >= 5 && isNew == size)
	counts["one_new"] += one(isNew == 1)
	counts["no_new"] += one(isNew == 0)
	counts["no_new_10"] += one(isNew == 0)
	counts["all_core_packs"] += one(size >= 5 && ofRarity["common"] == size)
	counts["rainbow"] += one(len(ofRarity) >= 4)
	counts["twins"] += one(biggest(ofCard) >= 2)
	counts["same_letter"] += one(biggest(ofLetter) >= 3)
	counts["flux_four"] += one(ofRarity["rare"] >= 4)
	counts["aura_two"] += one(ofRarity["epic"] >= 2)
	counts["aura_three"] += one(ofRarity["epic"] >= 3)
	counts["full_house"] += one(size == 5 && len(ofRarity) == 2 && biggest(ofRarity) == 3)
	counts["first_card"] += one(isBig(cards[0].Rarity))
	counts["last_card"] += one(size > 1 && isBig(cards[size-1].Rarity))
	counts["sandwich"] += one(size == 5 && ofRarity["common"] == 4 && cards[2].Rarity != "common")
	isMixed := len(ofRarity) > 1
	counts["stairs_up"] += one(isMixed && rises)
	counts["stairs_down"] += one(isMixed && falls)
	return bigs
}
