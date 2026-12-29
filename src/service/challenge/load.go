package challenge

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/pagination"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	packrepo "github.com/zakiverse/zakiverse-api/src/repository/pack"
	"github.com/zakiverse/zakiverse-api/util/gameday"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// missionAll is claimed on a day with every mission done.
const missionAll = "all"

// loadWorld reads every card and pack that players can get.
func (s *Service) loadWorld(ctx context.Context) (World, error) {
	packs, err := s.repository.Pack.FindAllReleased(ctx, nil)
	if err != nil {
		return World{}, trace.Wrap(err)
	}
	ids := make([]uuid.UUID, len(packs))
	for i, pack := range packs {
		ids[i] = pack.ID
	}
	rows, err := s.repository.Card.FindAllByPacks(ctx, ids)
	if err != nil {
		return World{}, trace.Wrap(err)
	}

	var world World
	seenCards, seenAnimes := map[uuid.UUID]bool{}, map[uuid.UUID]bool{}
	cardIDs, isEvent := map[uuid.UUID][]uuid.UUID{}, map[uuid.UUID]bool{}
	for _, row := range rows {
		cardIDs[row.PackID] = append(cardIDs[row.PackID], row.Card.ID)
		if row.CardTag.Event != nil {
			isEvent[row.PackID] = true
		}
		if !seenCards[row.Card.ID] {
			seenCards[row.Card.ID] = true
			world.Cards = append(world.Cards, cardOf(row.Card, row.CardTag, 0))
		}
		if !seenAnimes[row.Anime.ID] {
			seenAnimes[row.Anime.ID] = true
			world.Animes = append(world.Animes, Anime{ID: row.Anime.ID, Title: row.Anime.Title})
		}
	}
	for _, pack := range packs {
		if len(cardIDs[pack.ID]) > 0 {
			world.Packs = append(world.Packs, Pack{ID: pack.ID, Name: pack.Name, Title: pack.PackConfig().Title, IsEvent: isEvent[pack.ID], CardIDs: cardIDs[pack.ID]})
		}
	}
	world.Sets, err = s.loadSets(ctx)
	if err != nil {
		return World{}, trace.Wrap(err)
	}
	return world, nil
}

func (s *Service) loadSets(ctx context.Context) (sets []Set, err error) {
	rows, err := s.repository.CombineSet.FindAllActive(ctx)
	if err != nil {
		return nil, trace.Wrap(err)
	}
	for _, row := range rows {
		if len(sets) == 0 || sets[len(sets)-1].ID != row.CombineSet.ID {
			sets = append(sets, Set{ID: row.CombineSet.ID, Code: row.CombineSet.Code, Title: row.CombineSet.Title, Gives: row.CombineSet.Gives})
		}
		set := &sets[len(sets)-1]
		set.Cards = append(set.Cards, SetCard{ID: row.CombineSetCard.ID, Name: row.Card.Name, Anime: Anime{ID: row.Anime.ID, Title: row.Anime.Title}})
	}
	return sets, nil
}

func cardOf(card modelx.Card, tag modelx.CardTag, level int32) Card {
	out := Card{ID: card.ID, Name: card.Name, Rarity: card.Rarity.String(), AnimeID: card.AnimeID, Level: level}
	if tag.Event != nil {
		out.Event = tag.Event.String()
	}
	return out
}

func (s *Service) loadEarned(ctx context.Context, userID uuid.UUID) (Earned, error) {
	rows, err := s.repository.UserChallenge.FindAllByUser(ctx, userID)
	if err != nil {
		return nil, trace.Wrap(err)
	}
	earned := make(Earned, len(rows))
	for _, row := range rows {
		earned[row.Code] = row.ClaimedAt != nil
	}
	return earned, nil
}

func (s *Service) loadPlayer(ctx context.Context, userID uuid.UUID, now time.Time) (Player, error) {
	player := Player{Packs: map[uuid.UUID]PackInfo{}}

	cards, err := s.repository.UserCard.FindAllCards(ctx, userID)
	if err != nil {
		return player, trace.Wrap(err)
	}
	for _, card := range cards {
		player.Cards = append(player.Cards, cardOf(card.Card, card.CardTag, card.Level))
	}
	if err := s.loadPulls(ctx, userID, &player); err != nil {
		return player, trace.Wrap(err)
	}
	if err := s.loadPicks(ctx, userID, &player); err != nil {
		return player, trace.Wrap(err)
	}

	days, err := s.repository.UserDay.FindAllByUser(ctx, userID)
	if err != nil {
		return player, trace.Wrap(err)
	}
	for _, day := range days {
		player.Days = append(player.Days, Day{Day: dateOf(day.Day), CheckedInAt: day.CheckedInAt})
	}
	claims, err := s.repository.UserMissionClaim.FindAllByUser(ctx, userID)
	if err != nil {
		return player, trace.Wrap(err)
	}
	for _, claim := range claims {
		if claim.Mission == missionAll {
			player.MissionDays = append(player.MissionDays, dateOf(claim.ClaimedOn))
		}
	}
	streaks, err := s.repository.UserCheckIn.FindMaxStreaks(ctx, []uuid.UUID{userID})
	if err != nil {
		return player, trace.Wrap(err)
	}
	player.Streak = int64(streaks[userID])

	friendships, err := s.repository.Friendship.FindAllByUser(ctx, userID)
	if err != nil {
		return player, trace.Wrap(err)
	}
	for _, friendship := range friendships {
		if friendship.AcceptedAt != nil {
			player.Friends = append(player.Friends, friendship.Account.ID)
		}
	}

	balance, found, err := s.repository.UserBalance.FindOneByUserId(ctx, userID)
	if err != nil {
		return player, trace.Wrap(err)
	}
	if found {
		player.Coin = int64(balance.Coin)
		// The ones a new player starts with are no achievement.
		if balance.EchoTicketDay != nil {
			player.Tickets = int64(balance.EchoTicketsOn(gameday.Date(now)))
		}
	}
	return player, nil
}

func (s *Service) loadPulls(ctx context.Context, userID uuid.UUID, player *Player) error {
	pulls, err := s.repository.UserPullHistory.FindAllByUser(ctx, userID)
	if err != nil {
		return trace.Wrap(err)
	}
	ids := []uuid.UUID{}
	for _, pull := range pulls {
		if _, seen := player.Packs[pull.PackID]; !seen {
			player.Packs[pull.PackID] = PackInfo{}
			ids = append(ids, pull.PackID)
		}
		player.Pulls = append(player.Pulls, Pull{
			PackID:   pull.PackID,
			CardID:   pull.CardID,
			Name:     pull.Card.Name,
			Rarity:   pull.Rarity.String(),
			IsPity:   pull.IsPity,
			IsNew:    pull.IsNew,
			PulledAt: pull.PulledAt,
		})
	}
	if len(ids) == 0 {
		return nil
	}

	packs, err := s.repository.Pack.FindAll(ctx, packrepo.FindAllParam{Pagination: pagination.New().SetPageSize(int64(len(ids))), IDs: ids})
	if err != nil {
		return trace.Wrap(err)
	}
	for _, pack := range packs.Data {
		player.Packs[pack.ID] = PackInfo{
			CardsPerPull: int(pack.CardsPerPull),
			IsEvent:      pack.IsEvent(),
			Cost:         int64(s.config.Game.CostOf(pack.IsEvent())),
		}
	}
	return nil
}

func (s *Service) loadPicks(ctx context.Context, userID uuid.UUID, player *Player) error {
	picks, err := s.repository.UserEchoPick.FindAllByUser(ctx, userID)
	if err != nil {
		return trace.Wrap(err)
	}
	ids := make([]uuid.UUID, len(picks))
	for i, pick := range picks {
		ids[i] = pick.EchoID
	}
	cards, err := s.repository.Echo.FindCards(ctx, ids)
	if err != nil {
		return trace.Wrap(err)
	}
	for _, pick := range picks {
		rarities := make([]string, len(cards[pick.EchoID]))
		for i, card := range cards[pick.EchoID] {
			rarities[i] = card.Card.Rarity.String()
		}
		player.Picks = append(player.Picks, Pick{
			CardID:    pick.UserEchoPick.CardID,
			Rarity:    pick.Card.Rarity.String(),
			Rarities:  rarities,
			Owner:     pick.Echo.UserID,
			Spot:      pick.Spot,
			IsNew:     pick.IsNew,
			PickedAt:  pick.UserEchoPick.CreatedAt,
			ExpiresAt: pick.Echo.ExpiresAt,
		})
	}

	given, err := s.repository.UserEchoPick.FindAllFromUser(ctx, userID)
	if err != nil {
		return trace.Wrap(err)
	}
	for _, pick := range given {
		player.GivenRarities = append(player.GivenRarities, pick.Card.Rarity.String())
	}
	return nil
}

// dateOf drops the zone a date column was read with, to match gameday.Date.
func dateOf(day time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
}
