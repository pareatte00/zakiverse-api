package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
)

type CheckInPlanResponse struct {
	ID          uuid.UUID       `json:"id"`
	Code        string          `json:"code"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Type        string          `json:"type"`
	Interval    int32           `json:"interval"`
	MaxClaims   int32           `json:"max_claims"`
	Rewards     json.RawMessage `json:"rewards" swaggertype:"object"`
	ResetPolicy string          `json:"reset_policy"`
	IsActive    bool            `json:"is_active"`
	StartsAt    *time.Time      `json:"starts_at"`
	EndsAt      *time.Time      `json:"ends_at"`
	SortOrder   int32           `json:"sort_order"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

func (r CheckInPlanResponse) FromModel(plan modelx.CheckInPlan) CheckInPlanResponse {
	return CheckInPlanResponse{
		ID:          plan.ID,
		Code:        plan.Code,
		Name:        plan.Name,
		Description: plan.Description,
		Type:        plan.Type.String(),
		Interval:    plan.Interval,
		MaxClaims:   plan.MaxClaims,
		Rewards:     json.RawMessage(plan.Rewards),
		ResetPolicy: plan.ResetPolicy.String(),
		IsActive:    plan.IsActive,
		StartsAt:    plan.StartsAt,
		EndsAt:      plan.EndsAt,
		SortOrder:   plan.SortOrder,
		CreatedAt:   plan.CreatedAt,
		UpdatedAt:   plan.UpdatedAt,
	}
}

func (r CheckInPlanResponse) ListModel(ds []modelx.CheckInPlan) []CheckInPlanResponse {
	out := make([]CheckInPlanResponse, len(ds))
	for i, d := range ds {
		out[i] = CheckInPlanResponse{}.FromModel(d)
	}
	return out
}
