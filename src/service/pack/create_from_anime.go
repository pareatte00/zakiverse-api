package pack

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/outbound/tenrai"
	"github.com/zakiverse/zakiverse-api/src/repository"
	animerepo "github.com/zakiverse/zakiverse-api/src/repository/anime"
	cardrepo "github.com/zakiverse/zakiverse-api/src/repository/card"
	packrepo "github.com/zakiverse/zakiverse-api/src/repository/pack"
	pgerror "github.com/zakiverse/zakiverse-api/src/repository/pg_error"
	imagelink "github.com/zakiverse/zakiverse-api/src/service/image_link"
	"github.com/zakiverse/zakiverse-api/util/trace"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

const (
	defaultCardsPerPull = 5
	parallelImageChecks = 10
)

func defaultRarityRates() map[string]float64 {
	return map[string]float64{
		model.CardRarity_Common.String():    60,
		model.CardRarity_Rare.String():      25,
		model.CardRarity_Epic.String():      10,
		model.CardRarity_Legendary.String(): 4,
		model.CardRarity_Prismatic.String(): 1,
	}
}

func defaultPity() map[string]int32 {
	return map[string]int32{
		model.CardRarity_Epic.String():      20,
		model.CardRarity_Legendary.String(): 80,
		model.CardRarity_Prismatic.String(): 150,
	}
}

// withDefaultPity fills in the pity of a new pack that does not mention it. An
// empty pity ({}) is kept: that pack has none.
func withDefaultPity(config modelx.PackConfig) modelx.PackConfig {
	if config.Pity == nil {
		config.Pity = defaultPity()
	}
	return config
}

type AnimeCardParam struct {
	MalID  int32
	Rarity model.CardRarity
	// Name replaces the character's name on a new card.
	Name *string
}

type CreateFromAnimeParam struct {
	AnimeMalID  int32
	Code        string
	Name        string
	Description string
	// Image defaults to the anime's cover.
	Image        *string
	CardsPerPull int32
	Config       *modelx.PackConfig
	TagID        uuid.UUID
	Cards        []AnimeCardParam
}

type CreateFromAnimePayload struct {
	Pack         modelx.Pack
	CreatedCards int
	ReusedCards  int
}

type newCard struct {
	index     int
	character tenrai.Character
	rarity    model.CardRarity
}

// CreateFromAnime saves the pack, the anime and the cards that do not exist yet
// in one transaction. The pack is left out of every pool.
func (s *Service) CreateFromAnime(ctx context.Context, param CreateFromAnimeParam) (CreateFromAnimePayload, code.I) {
	anime, characters, codeErr := s.loadAnime(ctx, param.AnimeMalID)
	if !codeErr.OK() {
		return CreateFromAnimePayload{}, codeErr
	}

	malIDs := make([]int32, len(param.Cards))
	for i, card := range param.Cards {
		malIDs[i] = card.MalID
	}
	existing, err := s.repository.Card.FindAllByMalIds(ctx, param.TagID, malIDs)
	if err != nil {
		return CreateFromAnimePayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	reused, missing, codeErr := splitCards(param.Cards, existing, characters)
	if !codeErr.OK() {
		return CreateFromAnimePayload{}, codeErr
	}

	image := anime.Image
	if param.Image != nil {
		image = *param.Image
	}
	if codeErr := imagelink.Check(ctx, s.outbound.Image, "image", &image, nil); !codeErr.OK() {
		return CreateFromAnimePayload{}, codeErr
	}
	if codeErr := s.checkCardImages(ctx, missing); !codeErr.OK() {
		return CreateFromAnimePayload{}, codeErr
	}

	config := modelx.PackConfig{RarityRates: defaultRarityRates()}
	if param.Config != nil {
		config = *param.Config
	}
	if param.CardsPerPull == 0 {
		param.CardsPerPull = defaultCardsPerPull
	}

	var created modelx.Pack
	codeErr = s.repository.TxFuncCode(ctx, func(txRepo *repository.Repository) code.I {
		var err error
		created, err = txRepo.Pack.CreateOne(ctx, packrepo.CreateOneParam{
			Code:         param.Code,
			Name:         param.Name,
			Description:  param.Description,
			Image:        image,
			CardsPerPull: param.CardsPerPull,
			Config:       withDefaultPity(config).String(),
		})
		if pgerror.IsUniqueViolation(err) {
			return code.DbConstraintUnique.Err().WithFields(validator.FieldError{
				Field:         Pack.Code.Name(),
				RejectedValue: param.Code,
			})
		}
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}

		cardIDs := reused
		if len(missing) > 0 {
			animeID, codeErr := findOrCreateAnime(ctx, txRepo, anime)
			if !codeErr.OK() {
				return codeErr
			}
			for _, card := range missing {
				id, codeErr := createCard(ctx, txRepo, card, animeID, param.TagID)
				if !codeErr.OK() {
					return codeErr
				}
				cardIDs = append(cardIDs, id)
			}
		}

		entries := make([]AddCardParam, len(cardIDs))
		for i, id := range cardIDs {
			entries[i] = AddCardParam{CardID: id, Weight: defaultCardWeight}
		}
		if _, err := txRepo.PackCard.CreateMany(ctx, created.ID, entries); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		return code.OK()
	})
	if !codeErr.OK() {
		return CreateFromAnimePayload{}, codeErr
	}
	return CreateFromAnimePayload{Pack: created, CreatedCards: len(missing), ReusedCards: len(reused)}, code.OK()
}

func (s *Service) loadAnime(ctx context.Context, malID int32) (tenrai.Anime, map[int32]tenrai.Character, code.I) {
	anime, found, err := s.outbound.Tenrai.GetAnime(ctx, malID)
	if err != nil {
		return tenrai.Anime{}, nil, code.CatalogUnavailable.Err().WithError(err)
	}
	if !found {
		return tenrai.Anime{}, nil, code.ModelNotFound.Err().WithFields(validator.FieldError{
			Field: "anime_mal_id", RejectedValue: malID, Rule: "exists",
		})
	}
	list, err := s.outbound.Tenrai.GetAnimeCharacters(ctx, malID)
	if err != nil {
		return tenrai.Anime{}, nil, code.CatalogUnavailable.Err().WithError(err)
	}
	characters := make(map[int32]tenrai.Character, len(list))
	for _, character := range list {
		characters[character.MalID] = character
	}
	return anime, characters, code.OK()
}

// splitCards tells the cards to reuse from the ones to create. A card that
// exists with another rarity is refused: players may already own it.
func splitCards(params []AnimeCardParam, existing []modelx.Card, characters map[int32]tenrai.Character) (reused []uuid.UUID, missing []newCard, codeErr code.I) {
	byMalID := make(map[int32]modelx.Card, len(existing))
	for _, card := range existing {
		byMalID[card.MalID] = card
	}

	var unknown, differs []validator.FieldError
	for i, param := range params {
		field := fmt.Sprintf("cards[%d]", i)
		character, known := characters[param.MalID]
		card, exists := byMalID[param.MalID]
		switch {
		case !known:
			unknown = append(unknown, validator.FieldError{Field: field + ".mal_id", RejectedValue: param.MalID, Rule: "exists"})
		case exists && card.Rarity != param.Rarity:
			differs = append(differs, validator.FieldError{Field: field + ".rarity", RejectedValue: param.Rarity.String(), Rule: "eq", ConstraintValue: card.Rarity.String()})
		case exists:
			reused = append(reused, card.ID)
		default:
			if param.Name != nil {
				character.Name = *param.Name
			}
			missing = append(missing, newCard{index: i, character: character, rarity: param.Rarity})
		}
	}
	if len(unknown) > 0 {
		return nil, nil, code.ModelNotFound.Err().WithFields(unknown...)
	}
	if len(differs) > 0 {
		return nil, nil, code.CardRarityDiffers.Err().WithFields(differs...)
	}
	return reused, missing, code.OK()
}

func (s *Service) checkCardImages(ctx context.Context, cards []newCard) code.I {
	results := make([]error, len(cards))
	limit := make(chan struct{}, parallelImageChecks)
	var wg sync.WaitGroup
	for i, card := range cards {
		wg.Go(func() {
			limit <- struct{}{}
			defer func() { <-limit }()
			results[i] = s.outbound.Image.Check(ctx, card.character.Image)
		})
	}
	wg.Wait()

	var failed []validator.FieldError
	var cause error
	for i, err := range results {
		if err != nil {
			cause = err
			failed = append(failed, validator.FieldError{
				Field:         fmt.Sprintf("cards[%d].mal_id", cards[i].index),
				RejectedValue: cards[i].character.MalID,
				Rule:          "image_link",
			})
		}
	}
	if len(failed) > 0 {
		return code.ImageLinkInvalid.Err().WithError(cause).WithFields(failed...)
	}
	return code.OK()
}

func findOrCreateAnime(ctx context.Context, txRepo *repository.Repository, anime tenrai.Anime) (uuid.UUID, code.I) {
	row, found, err := txRepo.Anime.FindOneByMalId(ctx, anime.MalID)
	if err != nil {
		return uuid.Nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if found {
		return row.ID, code.OK()
	}

	var cover *string
	if anime.Image != "" {
		cover = &anime.Image
	}
	row, err = txRepo.Anime.CreateOne(ctx, animerepo.CreateOneParam{
		MalID:      anime.MalID,
		Title:      truncate(anime.Title, 255),
		Synopsis:   anime.Synopsis,
		CoverImage: cover,
	})
	if pgerror.IsUniqueViolation(err) {
		return uuid.Nil, code.AnimeAlreadyExists.Err().WithError(err)
	}
	if err != nil {
		return uuid.Nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return row.ID, code.OK()
}

func createCard(ctx context.Context, txRepo *repository.Repository, card newCard, animeID, tagID uuid.UUID) (uuid.UUID, code.I) {
	var config modelx.CardConfig
	if card.rarity == model.CardRarity_Prismatic {
		config.BackgroundImage = &card.character.Image
	}
	row, err := txRepo.Card.CreateOne(ctx, cardrepo.CreateOneParam{
		MalID:    card.character.MalID,
		AnimeID:  animeID,
		Rarity:   card.rarity,
		Name:     truncate(card.character.Name, 100),
		Image:    card.character.Image,
		Config:   config.String(),
		TagID:    tagID,
		Favorite: card.character.Favorites,
	})
	if pgerror.IsUniqueViolation(err) {
		return uuid.Nil, code.CardAlreadyExists.Err().WithError(err)
	}
	if pgerror.IsFKViolation(err) {
		return uuid.Nil, code.DbConstraintForeignKey.Err().WithFields(validator.FieldError{
			Field: pgerror.ReferencedTable(err),
			Rule:  "referenced",
		}).WithError(err)
	}
	if err != nil {
		return uuid.Nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return row.ID, code.OK()
}

func truncate(text string, limit int) string {
	if runes := []rune(text); len(runes) > limit {
		return string(runes[:limit])
	}
	return text
}
