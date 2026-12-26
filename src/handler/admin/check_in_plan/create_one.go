package checkinplan

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/code"
	jetmodel "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	checkinplanservice "github.com/zakiverse/zakiverse-api/src/service/check_in_plan"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.DbConstraintUnique,
}

// @Request
type createOneRequest struct {
	Code        string     `json:"code" validate:"required,max=50"`
	Name        string     `json:"name" validate:"required,max=100"`
	Description string     `json:"description"`
	Type        string     `json:"type" validate:"required,oneof=recurring streak calendar"`
	Interval    int32      `json:"interval" validate:"required,min=1"`
	MaxClaims   int32      `json:"max_claims" validate:"omitempty,min=0"`
	Rewards     string     `json:"rewards" validate:"required,json"`
	ResetPolicy string     `json:"reset_policy" validate:"required,oneof=rolling daily_reset weekly_reset monthly_reset"`
	IsActive    bool       `json:"is_active"`
	StartsAt    *time.Time `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
	SortOrder   int32      `json:"sort_order"`
}

// @Response 201
type createOneResponse struct {
	model.CheckInPlanResponse
}

// @Summary Create a check-in plan
// @Description interval is in seconds. rewards is a JSON string: a list of {type, amount, day}.
// @Tag Admin / Check-in plan
func (h Handler) CreateOne(c *gin.Context) {
	var request createOneRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	created, codeErr := h.service.CheckInPlan.CreateOne(c.Request.Context(), checkinplanservice.CreateOneParam{
		Code:        request.Code,
		Name:        request.Name,
		Description: request.Description,
		Type:        jetmodel.CheckInType(request.Type),
		Interval:    request.Interval,
		MaxClaims:   request.MaxClaims,
		Rewards:     request.Rewards,
		ResetPolicy: jetmodel.CheckInResetPolicy(request.ResetPolicy),
		IsActive:    request.IsActive,
		StartsAt:    request.StartsAt,
		EndsAt:      request.EndsAt,
		SortOrder:   request.SortOrder,
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusCreated, response.NewHttp().WithPayload(createOneResponse{}.FromModel(created)))
}
