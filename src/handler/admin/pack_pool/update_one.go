package packpool

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	jetmodel "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	packpoolservice "github.com/zakiverse/zakiverse-api/src/service/pack_pool"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ImageLinkInvalid,
	code.ModelNotFound,
}

// @Uri
type updateOneUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Request
type updateOneRequest struct {
	Name              string     `json:"name" validate:"omitempty,min=1,max=100"`
	Description       string     `json:"description"`
	Image             *string    `json:"image" validate:"omitempty,max=500"`
	BannerType        string     `json:"banner_type" validate:"omitempty,oneof=standard featured"`
	SortOrder         int32      `json:"sort_order"`
	IsActive          bool       `json:"is_active"`
	OpenAt            *time.Time `json:"open_at"`
	CloseAt           *time.Time `json:"close_at"`
	ActiveCount       int32      `json:"active_count" validate:"omitempty,min=1"`
	RotationType      string     `json:"rotation_type" validate:"omitempty,oneof=none weekly monthly"`
	RotationDay       *int32     `json:"rotation_day" validate:"omitempty,min=0,max=31"`
	RotationInterval  int32      `json:"rotation_interval" validate:"omitempty,min=1"`
	RotationHour      int32      `json:"rotation_hour" validate:"omitempty,min=0,max=23"`
	TimezoneOffset    int32      `json:"timezone_offset" validate:"omitempty,min=-12,max=14"`
	RotationOrderMode string     `json:"rotation_order_mode" validate:"omitempty,oneof=auto manual"`
	PreviewDays       int32      `json:"preview_days" validate:"omitempty,min=0"`
}

// @Response 200
type updateOneResponse struct {
	model.PackPoolResponse
}

// @Summary Update a pack pool
// @Description Changing any rotation field reschedules the next rotation; send timezone_offset with it, because it is not stored. Switching an active pool off clears an open_at that has passed, so the schedule does not open it again.
// @Tag Admin / Pack pool
func (h Handler) UpdateOne(c *gin.Context) {
	var uri updateOneUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	var request updateOneRequest
	if !binder.ShouldBindBufferedJson(c, &request) {
		return
	}

	updated, codeErr := h.service.PackPool.UpdateOne(c.Request.Context(), uuid.MustParse(uri.ID), packpoolservice.UpdateOneParam{
		Name:              binder.JsonOpt(c, "name", request.Name),
		Description:       binder.JsonOpt(c, "description", request.Description),
		Image:             binder.JsonOpt(c, "image", request.Image),
		BannerType:        binder.JsonOpt(c, "banner_type", jetmodel.BannerType(request.BannerType)),
		SortOrder:         binder.JsonOpt(c, "sort_order", request.SortOrder),
		IsActive:          binder.JsonOpt(c, "is_active", request.IsActive),
		OpenAt:            binder.JsonOpt(c, "open_at", request.OpenAt),
		CloseAt:           binder.JsonOpt(c, "close_at", request.CloseAt),
		ActiveCount:       binder.JsonOpt(c, "active_count", request.ActiveCount),
		RotationType:      binder.JsonOpt(c, "rotation_type", jetmodel.RotationType(request.RotationType)),
		RotationDay:       binder.JsonOpt(c, "rotation_day", request.RotationDay),
		RotationInterval:  binder.JsonOpt(c, "rotation_interval", request.RotationInterval),
		RotationHour:      binder.JsonOpt(c, "rotation_hour", request.RotationHour),
		TimezoneOffset:    binder.JsonOpt(c, "timezone_offset", request.TimezoneOffset),
		RotationOrderMode: binder.JsonOpt(c, "rotation_order_mode", jetmodel.RotationOrderMode(request.RotationOrderMode)),
		PreviewDays:       binder.JsonOpt(c, "preview_days", request.PreviewDays),
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(updateOneResponse{}.FromModel(updated)))
}
