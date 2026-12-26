package card

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	jetmodel "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	cardservice "github.com/zakiverse/zakiverse-api/src/service/card"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ImageLinkInvalid,
	code.ModelNotFound,
	code.CardAlreadyExists,
	code.DbConstraintForeignKey,
}

// @Uri
type updateOneUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Request
type updateOneRequest struct {
	Rarity   string            `json:"rarity" validate:"omitempty,oneof=common uncommon rare epic legendary prismatic"`
	Name     string            `json:"name" validate:"omitempty,min=1,max=100"`
	Image    string            `json:"image" validate:"omitempty,min=1,max=500"`
	Config   modelx.CardConfig `json:"config"`
	TagID    uuid.UUID         `json:"tag_id" validate:"omitempty,gouuid"`
	Favorite int32             `json:"favorite"`
}

// @Response 200
type updateOneResponse struct {
	model.CardResponse
}

// @Summary Update a card
// @Tag Admin / Card
func (h Handler) UpdateOne(c *gin.Context) {
	var uri updateOneUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	var request updateOneRequest
	if !binder.ShouldBindBufferedJson(c, &request) {
		return
	}

	updated, codeErr := h.service.Card.UpdateOne(c.Request.Context(), uuid.MustParse(uri.ID), cardservice.UpdateOneParam{
		Rarity:   binder.JsonOpt(c, "rarity", jetmodel.CardRarity(request.Rarity)),
		Name:     binder.JsonOpt(c, "name", request.Name),
		Image:    binder.JsonOpt(c, "image", request.Image),
		Config:   binder.JsonOpt(c, "config", request.Config),
		TagID:    binder.JsonOpt(c, "tag_id", request.TagID),
		Favorite: binder.JsonOpt(c, "favorite", request.Favorite),
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(updateOneResponse{}.FromModel(updated)))
}
