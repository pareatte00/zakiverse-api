package model

import (
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/src/outbound/tenrai"
	"github.com/zakiverse/zakiverse-api/src/service/catalog"
)

type CatalogAnimeResponse struct {
	MalID        int32  `json:"mal_id"`
	Title        string `json:"title"`
	TitleEnglish string `json:"title_english"`
	Image        string `json:"image"`
	Type         string `json:"type"`
	Year         int32  `json:"year"`
	Members      int32  `json:"members"`
}

func (r CatalogAnimeResponse) FromModel(anime tenrai.Anime) CatalogAnimeResponse {
	return CatalogAnimeResponse{
		MalID:        anime.MalID,
		Title:        anime.Title,
		TitleEnglish: anime.TitleEnglish,
		Image:        anime.Image,
		Type:         anime.Type,
		Year:         anime.Year,
		Members:      anime.Members,
	}
}

func (r CatalogAnimeResponse) ListModel(ds []tenrai.Anime) []CatalogAnimeResponse {
	out := make([]CatalogAnimeResponse, len(ds))
	for i, d := range ds {
		out[i] = CatalogAnimeResponse{}.FromModel(d)
	}
	return out
}

type CatalogCharacterResponse struct {
	MalID     int32  `json:"mal_id"`
	Name      string `json:"name"`
	Image     string `json:"image"`
	Favorites int32  `json:"favorites"`
}

func (r CatalogCharacterResponse) FromModel(character tenrai.Character) CatalogCharacterResponse {
	return CatalogCharacterResponse{
		MalID:     character.MalID,
		Name:      character.Name,
		Image:     character.Image,
		Favorites: character.Favorites,
	}
}

func (r CatalogCharacterResponse) ListModel(ds []tenrai.Character) []CatalogCharacterResponse {
	out := make([]CatalogCharacterResponse, len(ds))
	for i, d := range ds {
		out[i] = CatalogCharacterResponse{}.FromModel(d)
	}
	return out
}

type PlannedCardResponse struct {
	CatalogCharacterResponse

	IsMain         bool       `json:"is_main"`
	Rarity         string     `json:"rarity"`
	ExistingCardID *uuid.UUID `json:"existing_card_id"`
}

func (r PlannedCardResponse) ListModel(ds []catalog.PlannedCard) []PlannedCardResponse {
	out := make([]PlannedCardResponse, len(ds))
	for i, d := range ds {
		out[i] = PlannedCardResponse{
			CatalogCharacterResponse: CatalogCharacterResponse{}.FromModel(d.Character),
			IsMain:                   d.Character.IsMain,
			Rarity:                   d.Rarity.String(),
			ExistingCardID:           d.ExistingCardID,
		}
	}
	return out
}

type CatalogRoleResponse struct {
	MalID  int32  `json:"mal_id"`
	Title  string `json:"title"`
	Image  string `json:"image"`
	IsMain bool   `json:"is_main"`
}

type CatalogCharacterDetailResponse struct {
	CatalogCharacterResponse

	Pictures []string              `json:"pictures"`
	Anime    []CatalogRoleResponse `json:"anime"`
}

func (r CatalogCharacterDetailResponse) FromModel(character tenrai.CharacterDetail) CatalogCharacterDetailResponse {
	out := CatalogCharacterDetailResponse{
		CatalogCharacterResponse: CatalogCharacterResponse{}.FromModel(character.Character),
		Pictures:                 append([]string{}, character.Pictures...),
		Anime:                    make([]CatalogRoleResponse, len(character.Roles)),
	}
	for i, role := range character.Roles {
		out.Anime[i] = CatalogRoleResponse{MalID: role.Anime.MalID, Title: role.Anime.Title, Image: role.Anime.Image, IsMain: role.IsMain}
	}
	return out
}
