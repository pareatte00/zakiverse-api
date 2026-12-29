package model

import (
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/config"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	packrepo "github.com/zakiverse/zakiverse-api/src/repository/pack"
	challengeservice "github.com/zakiverse/zakiverse-api/src/service/challenge"
	userprofileservice "github.com/zakiverse/zakiverse-api/src/service/user_profile"
)

// CollectionCardResponse is a card as a profile shows it.
type CollectionCardResponse struct {
	ID       uuid.UUID         `json:"id"`
	Name     string            `json:"name"`
	Image    string            `json:"image"`
	Config   modelx.CardConfig `json:"config"`
	Rarity   string            `json:"rarity"`
	TagName  string            `json:"tag_name"`
	Event    *string           `json:"event"`
	Favorite int32             `json:"favorite"`
	Anime    CardAnimeResponse `json:"anime"`
	// null when the player does not have it.
	Level *int32 `json:"level"`
}

func (r CollectionCardResponse) FromModel(card modelx.Card, anime modelx.Anime, tag modelx.CardTag, level *int32) CollectionCardResponse {
	return CollectionCardResponse{
		ID:       card.ID,
		Name:     card.Name,
		Image:    card.Image,
		Config:   card.CardConfig(),
		Rarity:   card.Rarity.String(),
		TagName:  tag.Name,
		Event:    (*string)(tag.Event),
		Favorite: card.Favorite,
		Anime:    CardAnimeResponse{Title: anime.Title, CoverImage: anime.CoverImage},
		Level:    level,
	}
}

func (r CollectionCardResponse) ListOwned(ds []userprofileservice.OwnedCard) []CollectionCardResponse {
	out := make([]CollectionCardResponse, len(ds))
	for i, d := range ds {
		out[i] = CollectionCardResponse{}.FromModel(d.Card, d.Anime, d.CardTag, &d.Level)
	}
	return out
}

type CollectionPackResponse struct {
	PackSummaryResponse

	OwnedCards int64       `json:"owned_cards"`
	CardIDs    []uuid.UUID `json:"card_ids"`
}

type CollectionResponse struct {
	// Every card players can get, once.
	Cards []CollectionCardResponse `json:"cards"`
	Packs []CollectionPackResponse `json:"packs"`
}

func (r CollectionResponse) FromService(collection userprofileservice.Collection, game config.ConfigConstantGame) CollectionResponse {
	out := CollectionResponse{
		Cards: make([]CollectionCardResponse, len(collection.Cards)),
		Packs: make([]CollectionPackResponse, len(collection.Packs)),
	}
	for i, card := range collection.Cards {
		var level *int32
		if owned, ok := collection.Levels[card.Card.ID]; ok {
			level = &owned
		}
		out.Cards[i] = CollectionCardResponse{}.FromModel(card.Card, card.Anime, card.CardTag, level)
	}
	for i, pack := range collection.Packs {
		var owned int64
		for _, id := range pack.CardIDs {
			if _, ok := collection.Levels[id]; ok {
				owned++
			}
		}
		out.Packs[i] = CollectionPackResponse{
			PackSummaryResponse: PackSummaryResponse{}.ListModel([]packrepo.WithCardCount{pack.WithCardCount}, game)[0],
			OwnedCards:          owned,
			CardIDs:             pack.CardIDs,
		}
	}
	return out
}

type CountResponse struct {
	Have  int `json:"have"`
	Total int `json:"total"`
}

type ProfileCountsResponse struct {
	Cards      CountResponse `json:"cards"`
	Challenges CountResponse `json:"challenges"`
	Pictures   CountResponse `json:"pictures"`
	Covers     CountResponse `json:"covers"`
	Frames     CountResponse `json:"frames"`
	Titles     CountResponse `json:"titles"`
}

type UserProfileResponse struct {
	PlayerResponse

	Bio string `json:"bio"`
	// null for who has not picked one.
	Cover *ArtResponse `json:"cover"`
	// Up to 3, in order. The same card may be in it more than once.
	ShowcaseCards []CollectionCardResponse `json:"showcase_cards"`
	// The spot of each of those cards, from 0. Spots may stay empty.
	ShowcaseSpots []int `json:"showcase_spots"`
	// Their 3 rarest cards.
	BestCards []CollectionCardResponse `json:"best_cards"`
	Counts    ProfileCountsResponse    `json:"counts"`
	// The cards split by rarity.
	Rarities map[string]CountResponse `json:"rarities"`
	// The frames they have.
	Frames []string `json:"frames"`
	// How many rewards of challenges wait.
	Claimable int `json:"claimable"`
	// What they are to you: none, friend, sent or asked.
	Status string `json:"status"`
}

func (r UserProfileResponse) FromService(profile userprofileservice.Detail, status string) UserProfileResponse {
	count := func(c challengeservice.Count) CountResponse { return CountResponse{Have: c.Have, Total: c.Total} }
	overview := profile.Overview
	rarities := map[string]CountResponse{}
	for rarity, c := range overview.Rarities {
		rarities[rarity] = count(c)
	}
	frames := []string{}
	for _, challenge := range overview.Statuses {
		if challenge.IsEarned && challenge.Group == challengeservice.GroupFrames {
			frames = append(frames, challenge.Code)
		}
	}
	showcase, spots := []userprofileservice.OwnedCard{}, []int{}
	for _, card := range profile.Showcase {
		showcase, spots = append(showcase, card.OwnedCard), append(spots, card.Spot)
	}
	return UserProfileResponse{
		PlayerResponse: PlayerResponse{}.FromService(profile.Look),
		Bio:            profile.Profile.Bio,
		Cover:          ArtResponse{}.FromService(profile.Cover),
		ShowcaseCards:  CollectionCardResponse{}.ListOwned(showcase),
		ShowcaseSpots:  spots,
		BestCards:      CollectionCardResponse{}.ListOwned(profile.Best),
		Counts: ProfileCountsResponse{
			Cards:      count(overview.Cards),
			Challenges: count(overview.Challenges),
			Pictures:   count(overview.Pictures),
			Covers:     count(overview.Covers),
			Frames:     count(overview.Frames),
			Titles:     count(overview.Titles),
		},
		Rarities:  rarities,
		Frames:    frames,
		Claimable: overview.Claimable,
		Status:    status,
	}
}
