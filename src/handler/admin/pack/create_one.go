package pack

import (
	"net/http"

	"github.com/gin-gonic/gin"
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
	code.DbConstraintUnique,
	code.DbConstraintForeignKey,
}

// @Request
type createOneRequest struct {
	Code          string            `json:"code" validate:"required,pack_code"`
	Name          string            `json:"name" validate:"required,max=100"`
	Description   string            `json:"description"`
	Image         string            `json:"image" validate:"required,max=500"`
	NameImage     *string           `json:"name_image" validate:"omitempty,max=500"`
	CardsPerPull  int32             `json:"cards_per_pull" validate:"required,min=1,max=20"`
	SortOrder     int32             `json:"sort_order"`
	Config        modelx.PackConfig `json:"config" validate:"required"`
	PoolID        *string           `json:"pool_id" validate:"omitempty,uuid"`
	RotationOrder *int32            `json:"rotation_order"`
}

// @Response 201
type createOneResponse struct {
	model.PackResponse
}

// @Summary Create a pack
// @Tag Admin / Pack
func (h Handler) CreateOne(c *gin.Context) {
	var request createOneRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	created, codeErr := h.service.Pack.CreateOne(c.Request.Context(), packservice.CreateOneParam{
		Code:          request.Code,
		Name:          request.Name,
		Description:   request.Description,
		Image:         request.Image,
		NameImage:     request.NameImage,
		CardsPerPull:  request.CardsPerPull,
		SortOrder:     request.SortOrder,
		Config:        request.Config,
		PoolID:        binder.UUIDPtr(request.PoolID),
		RotationOrder: request.RotationOrder,
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusCreated, response.NewHttp().WithPayload(createOneResponse{}.FromModel(created)))
}
