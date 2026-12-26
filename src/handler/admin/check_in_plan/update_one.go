package checkinplan

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	jetmodel "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	checkinplanservice "github.com/zakiverse/zakiverse-api/src/service/check_in_plan"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ModelNotFound,
	code.DbConstraintUnique,
}

// @Uri
type updateOneUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Request
type updateOneRequest struct {
	Code        string     `json:"code" validate:"omitempty,min=1,max=50"`
	Name        string     `json:"name" validate:"omitempty,min=1,max=100"`
	Description string     `json:"description"`
	Type        string     `json:"type" validate:"omitempty,oneof=recurring streak calendar"`
	Interval    int32      `json:"interval" validate:"omitempty,min=1"`
	MaxClaims   int32      `json:"max_claims" validate:"omitempty,min=0"`
	Rewards     string     `json:"rewards" validate:"omitempty,json"`
	ResetPolicy string     `json:"reset_policy" validate:"omitempty,oneof=rolling daily_reset weekly_reset monthly_reset"`
	IsActive    bool       `json:"is_active"`
	StartsAt    *time.Time `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
	SortOrder   int32      `json:"sort_order"`
}

// @Response 200
type updateOneResponse struct {
	model.CheckInPlanResponse
}

// @Summary Update a check-in plan
// @Tag Admin / Check-in plan
func (h Handler) UpdateOne(c *gin.Context) {
	var uri updateOneUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	var request updateOneRequest
	if !binder.ShouldBindBufferedJson(c, &request) {
		return
	}

	updated, codeErr := h.service.CheckInPlan.UpdateOne(c.Request.Context(), uuid.MustParse(uri.ID), checkinplanservice.UpdateOneParam{
		Code:        binder.JsonOpt(c, "code", request.Code),
		Name:        binder.JsonOpt(c, "name", request.Name),
		Description: binder.JsonOpt(c, "description", request.Description),
		Type:        binder.JsonOpt(c, "type", jetmodel.CheckInType(request.Type)),
		Interval:    binder.JsonOpt(c, "interval", request.Interval),
		MaxClaims:   binder.JsonOpt(c, "max_claims", request.MaxClaims),
		Rewards:     binder.JsonOpt(c, "rewards", request.Rewards),
		ResetPolicy: binder.JsonOpt(c, "reset_policy", jetmodel.CheckInResetPolicy(request.ResetPolicy)),
		IsActive:    binder.JsonOpt(c, "is_active", request.IsActive),
		StartsAt:    binder.JsonOpt(c, "starts_at", request.StartsAt),
		EndsAt:      binder.JsonOpt(c, "ends_at", request.EndsAt),
		SortOrder:   binder.JsonOpt(c, "sort_order", request.SortOrder),
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(updateOneResponse{}.FromModel(updated)))
}
