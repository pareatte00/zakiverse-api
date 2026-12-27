package catalog

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	catalogservice "github.com/zakiverse/zakiverse-api/src/service/catalog"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

const defaultPackSize = 50

// @ErrorCode
var _ = []code.Code{
	code.CatalogUnavailable,
	code.ModelNotFound,
}

// @Uri
type planPackUri struct {
	MalID int32 `uri:"mal_id" validate:"required,min=1"`
}

// @Query
type planPackQuery struct {
	LeadMalID *int32  `form:"lead_mal_id" validate:"omitempty,min=1"`  // the protagonist's character id
	TagID     *string `form:"tag_id" validate:"omitempty,uuid"`        // marks cards that already exist with this tag
	Size      int     `form:"size" validate:"omitempty,min=5,max=100"` // default 50
}

// @Response 200
type planPackResponse struct {
	Anime model.CatalogAnimeResponse     `json:"anime"`
	Lead  model.CatalogCharacterResponse `json:"lead"`
	// True when lead_mal_id was not sent: the lead is then only the most favorited main character.
	LeadIsGuess    bool                             `json:"lead_is_guess"`
	MainCharacters []model.CatalogCharacterResponse `json:"main_characters"`
	CharacterCount int                              `json:"character_count"`
	RarityCounts   map[string]int                   `json:"rarity_counts"`
	Cards          []model.PlannedCardResponse      `json:"cards"`
}

// @Summary Plan a pack from an anime
// @Description Suggests the characters and rarities for a pack; saves nothing. Send lead_mal_id for the real protagonist, picked from main_characters. The lead is prismatic with 5,000+ favorites, up to two others with 20,000+, and the rest go by favorites rank. A card that already exists keeps its rarity.
// @Tag Admin / Catalog
func (h Handler) PlanPack(c *gin.Context) {
	var uri planPackUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	var query planPackQuery
	if !binder.ShouldBindQuery(c, &query) {
		return
	}
	if query.Size == 0 {
		query.Size = defaultPackSize
	}

	plan, codeErr := h.service.Catalog.PlanPack(c.Request.Context(), catalogservice.PlanPackParam{
		AnimeMalID: uri.MalID,
		LeadMalID:  query.LeadMalID,
		TagID:      binder.UUIDPtr(query.TagID),
		Size:       query.Size,
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	counts := map[string]int{}
	for _, card := range plan.Cards {
		counts[card.Rarity.String()]++
	}
	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(planPackResponse{
		Anime:          model.CatalogAnimeResponse{}.FromModel(plan.Anime),
		Lead:           model.CatalogCharacterResponse{}.FromModel(plan.Lead),
		LeadIsGuess:    plan.LeadIsGuess,
		MainCharacters: model.CatalogCharacterResponse{}.ListModel(plan.Mains),
		CharacterCount: plan.CharacterCount,
		RarityCounts:   counts,
		Cards:          model.PlannedCardResponse{}.ListModel(plan.Cards),
	}))
}
