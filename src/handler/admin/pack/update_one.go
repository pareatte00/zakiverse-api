package pack

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	packservice "github.com/zakiverse/zakiverse-api/src/service/pack"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ImageLinkInvalid,
	code.ModelNotFound,
	code.DbConstraintUnique,
	code.DbConstraintForeignKey,
}

// @Uri
type updateOneUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Request
type updateOneRequest struct {
	Code          string            `json:"code" validate:"omitempty,min=1,max=20"`
	Name          string            `json:"name" validate:"omitempty,min=1,max=100"`
	Description   string            `json:"description"`
	Image         string            `json:"image" validate:"omitempty,min=1,max=500"`
	NameImage     *string           `json:"name_image" validate:"omitempty,max=500"`
	CardsPerPull  int32             `json:"cards_per_pull" validate:"omitempty,min=1,max=20"`
	SortOrder     int32             `json:"sort_order"`
	Config        modelx.PackConfig `json:"config"`
	PoolID        *string           `json:"pool_id" validate:"omitempty,uuid"`
	RotationOrder *int32            `json:"rotation_order"`
}

// @Response 200
type updateOneResponse struct {
	model.PackResponse
}

// @Summary Update a pack
// @Tag Admin / Pack
func (h Handler) UpdateOne(c *gin.Context) {
	var uri updateOneUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	var request updateOneRequest
	if !binder.ShouldBindBufferedJson(c, &request) {
		return
	}

	updated, codeErr := h.service.Pack.UpdateOne(c.Request.Context(), uuid.MustParse(uri.ID), packservice.UpdateOneParam{
		Code:          binder.JsonOpt(c, "code", request.Code),
		Name:          binder.JsonOpt(c, "name", request.Name),
		Description:   binder.JsonOpt(c, "description", request.Description),
		Image:         binder.JsonOpt(c, "image", request.Image),
		NameImage:     binder.JsonOpt(c, "name_image", request.NameImage),
		CardsPerPull:  binder.JsonOpt(c, "cards_per_pull", request.CardsPerPull),
		SortOrder:     binder.JsonOpt(c, "sort_order", request.SortOrder),
		Config:        binder.JsonOpt(c, "config", request.Config),
		PoolID:        binder.JsonOpt(c, "pool_id", binder.UUIDPtr(request.PoolID)),
		RotationOrder: binder.JsonOpt(c, "rotation_order", request.RotationOrder),
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(updateOneResponse{}.FromModel(updated)))
}
