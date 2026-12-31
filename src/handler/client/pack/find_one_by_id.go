package pack

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ModelNotFound,
}

// @Uri
type findOneByIdUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

type findOneByIdResponseCard struct {
	model.PackCardDetailResponse

	IsOwned bool `json:"is_owned"`
	// null when the card is not owned.
	Level *int32 `json:"level"`
	// null when the card is not owned.
	ObtainedAt *time.Time `json:"obtained_at"`
}

// @Response 200
type findOneByIdResponse struct {
	model.PackSummaryResponse

	Cards []findOneByIdResponseCard `json:"cards"`
}

// @Summary Get a pack
func (h Handler) FindOneById(c *gin.Context) {
	var uri findOneByIdUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	result, codeErr := h.service.Pack.FindOneById(c.Request.Context(), uuid.MustParse(uri.ID))
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}
	owned, codeErr := h.service.Pack.FindOwned(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, result.Cards)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	cards := make([]findOneByIdResponseCard, len(result.Cards))
	for i, card := range result.Cards {
		cards[i].PackCardDetailResponse = model.PackCardDetailResponse{}.FromModel(card)
		if userCard, ok := owned[card.CardID]; ok {
			cards[i].IsOwned = true
			cards[i].Level = &userCard.Level
			cards[i].ObtainedAt = &userCard.ObtainedAt
		}
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(findOneByIdResponse{
		PackSummaryResponse: model.PackSummaryResponse{
			PackResponse: model.PackResponse{}.FromModel(result.Pack),
			TotalCards:   int64(len(cards)),
			Cost:         h.config.Game.CostOf(result.Event() != nil),
			Event:        result.Event(),
			IsAnnounced:  result.Pack.AnnouncedAt != nil,
		},
		Cards: cards,
	}))
}
