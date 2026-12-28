package packpool

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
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
}

// @Request
type createOneRequest struct {
	Name              string     `json:"name" validate:"required,max=100"`
	Description       string     `json:"description"`
	Image             *string    `json:"image" validate:"omitempty,max=500"`
	BannerType        string     `json:"banner_type" validate:"required,oneof=standard featured"`
	SortOrder         int32      `json:"sort_order"`
	IsActive          bool       `json:"is_active"`
	OpenAt            *time.Time `json:"open_at"`
	CloseAt           *time.Time `json:"close_at"`
	ActiveCount       int32      `json:"active_count" validate:"required,min=1"`
	RotationType      string     `json:"rotation_type" validate:"required,oneof=none daily weekly monthly"`
	RotationDay       *int32     `json:"rotation_day" validate:"omitempty,min=0,max=31"`
	RotationInterval  int32      `json:"rotation_interval" validate:"required,min=1"`
	RotationHour      int32      `json:"rotation_hour" validate:"omitempty,min=0,max=23"`
	TimezoneOffset    int32      `json:"timezone_offset" validate:"omitempty,min=-12,max=14"`
	RotationOrderMode string     `json:"rotation_order_mode" validate:"required,oneof=auto manual random"`
}

// @Response 201
type createOneResponse struct {
	model.PackPoolResponse
}

// @Summary Create a pack pool
// @Description rotation_hour is in the timezone timezone_offset hours ahead of UTC. rotation_day is a weekday from 0 (Sunday) for weekly pools and a day of the month for monthly ones; daily pools ignore it. Players' days start at 20:00 in Bangkok: rotation_hour 20, timezone_offset 7. rotation_order_mode random picks active_count packs by chance, and every pack gets its turn before one returns. open_at and close_at limit when the pool is open, whether its packs rotate or not.
// @Tag Admin / Pack pool
func (h Handler) CreateOne(c *gin.Context) {
	var request createOneRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	created, codeErr := h.service.PackPool.CreateOne(c.Request.Context(), packpoolservice.CreateOneParam{
		Name:              request.Name,
		Description:       request.Description,
		Image:             request.Image,
		BannerType:        jetmodel.BannerType(request.BannerType),
		SortOrder:         request.SortOrder,
		IsActive:          request.IsActive,
		OpenAt:            request.OpenAt,
		CloseAt:           request.CloseAt,
		ActiveCount:       request.ActiveCount,
		RotationType:      jetmodel.RotationType(request.RotationType),
		RotationDay:       request.RotationDay,
		RotationInterval:  request.RotationInterval,
		RotationHour:      request.RotationHour,
		TimezoneOffset:    request.TimezoneOffset,
		RotationOrderMode: jetmodel.RotationOrderMode(request.RotationOrderMode),
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusCreated, response.NewHttp().WithPayload(createOneResponse{}.FromModel(created)))
}
