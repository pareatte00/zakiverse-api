package pack

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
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

// @Response 200
type findOneByIdResponse struct {
	model.PackSummaryResponse

	Cards []model.PackCardDetailResponse `json:"cards"`
}

// @Summary Get a pack
// @Tag Admin / Pack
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

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(findOneByIdResponse{
		PackSummaryResponse: model.PackSummaryResponse{
			PackResponse: model.PackResponse{}.FromModel(result.Pack),
			TotalCards:   int64(len(result.Cards)),
			Cost:         h.config.Game.CostOf(result.Event() != nil),
			Event:        result.Event(),
			IsAnnounced:  result.Pack.AnnouncedAt != nil,
		},
		Cards: model.PackCardDetailResponse{}.ListModel(result.Cards),
	}))
}
