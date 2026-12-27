package catalog

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/src/outbound/tenrai"
	"github.com/zakiverse/zakiverse-api/util/trace"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

type PlanPackParam struct {
	AnimeMalID int32
	LeadMalID  *int32
	// TagID finds the cards the pack would reuse.
	TagID *uuid.UUID
	Size  int
}

type PlannedCard struct {
	Character      tenrai.Character
	Rarity         model.CardRarity
	ExistingCardID *uuid.UUID
}

type PlanPackPayload struct {
	Anime          tenrai.Anime
	Lead           tenrai.Character
	LeadIsGuess    bool
	Mains          []tenrai.Character
	CharacterCount int
	Cards          []PlannedCard
}

func (s *Service) PlanPack(ctx context.Context, param PlanPackParam) (PlanPackPayload, code.I) {
	anime, found, err := s.outbound.Tenrai.GetAnime(ctx, param.AnimeMalID)
	if err != nil {
		return PlanPackPayload{}, code.CatalogUnavailable.Err().WithError(err)
	}
	if !found {
		return PlanPackPayload{}, notFound("mal_id", param.AnimeMalID)
	}
	all, err := s.outbound.Tenrai.GetAnimeCharacters(ctx, param.AnimeMalID)
	if err != nil {
		return PlanPackPayload{}, code.CatalogUnavailable.Err().WithError(err)
	}

	// A card needs a picture.
	characters := make([]tenrai.Character, 0, len(all))
	for _, character := range all {
		if character.Image != "" {
			characters = append(characters, character)
		}
	}
	if len(characters) == 0 {
		return PlanPackPayload{}, notFound("mal_id", param.AnimeMalID)
	}
	sortByFavorites(characters)

	payload := PlanPackPayload{Anime: anime, CharacterCount: len(all), LeadIsGuess: param.LeadMalID == nil}
	for _, character := range characters {
		if character.IsMain {
			payload.Mains = append(payload.Mains, character)
		}
	}
	switch {
	case param.LeadMalID != nil:
		lead, ok := findCharacter(characters, *param.LeadMalID)
		if !ok {
			return PlanPackPayload{}, notFound("lead_mal_id", *param.LeadMalID)
		}
		payload.Lead = lead
	case len(payload.Mains) > 0:
		payload.Lead = payload.Mains[0]
	default:
		payload.Lead = characters[0]
	}

	suggestions := suggest(characters, payload.Lead.MalID, param.Size)
	payload.Cards = make([]PlannedCard, len(suggestions))
	malIDs := make([]int32, len(suggestions))
	for i, suggestion := range suggestions {
		payload.Cards[i] = PlannedCard{Character: suggestion.Character, Rarity: suggestion.Rarity}
		malIDs[i] = suggestion.Character.MalID
	}

	if param.TagID != nil {
		existing, err := s.repository.Card.FindAllByMalIds(ctx, *param.TagID, malIDs)
		if err != nil {
			return PlanPackPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		for _, card := range existing {
			for i := range payload.Cards {
				if payload.Cards[i].Character.MalID == card.MalID {
					// Players may own it, so a pack never changes its rarity.
					payload.Cards[i].Rarity = card.Rarity
					payload.Cards[i].ExistingCardID = &card.ID
				}
			}
		}
	}
	return payload, code.OK()
}

func findCharacter(characters []tenrai.Character, malID int32) (tenrai.Character, bool) {
	for _, character := range characters {
		if character.MalID == malID {
			return character, true
		}
	}
	return tenrai.Character{}, false
}

func notFound(field string, value int32) code.I {
	return code.ModelNotFound.Err().WithFields(validator.FieldError{Field: field, RejectedValue: value, Rule: "exists"})
}
