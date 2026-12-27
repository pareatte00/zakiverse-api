package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/permission"
	adminchange "github.com/zakiverse/zakiverse-api/src/repository/admin_change"
)

type ChangeResponse struct {
	ID           uuid.UUID  `json:"id"`
	AccountID    uuid.UUID  `json:"account_id"`
	Username     string     `json:"username"`
	Action       string     `json:"action"` // what was done, e.g. "Update a card"
	Method       string     `json:"method"`
	Resource     string     `json:"resource"`
	ResourceID   *uuid.UUID `json:"resource_id"`
	ResourceName string     `json:"resource_name"`
	CreatedAt    time.Time  `json:"created_at"`
}

func (r ChangeResponse) FromModel(change adminchange.Detail) ChangeResponse {
	return ChangeResponse{
		ID:           change.AdminChange.ID,
		AccountID:    change.AccountID,
		Username:     change.Account.Username,
		Action:       actionOf(change.Method, change.Route),
		Method:       change.Method,
		Resource:     change.Resource,
		ResourceID:   change.ResourceID,
		ResourceName: change.ResourceName,
		CreatedAt:    change.AdminChange.CreatedAt,
	}
}

func (r ChangeResponse) ListModel(ds []adminchange.Detail) []ChangeResponse {
	out := make([]ChangeResponse, len(ds))
	for i, d := range ds {
		out[i] = ChangeResponse{}.FromModel(d)
	}
	return out
}

type ChangeDetailResponse struct {
	ChangeResponse

	Request json.RawMessage  `json:"request" swaggertype:"object"`
	Before  *json.RawMessage `json:"before" swaggertype:"object"`
	After   *json.RawMessage `json:"after" swaggertype:"object"`
}

func (r ChangeDetailResponse) FromModel(change adminchange.Detail) ChangeDetailResponse {
	return ChangeDetailResponse{
		ChangeResponse: ChangeResponse{}.FromModel(change),
		Request:        json.RawMessage(change.Request),
		Before:         rawJSON(change.Before),
		After:          rawJSON(change.After),
	}
}

func rawJSON(text *string) *json.RawMessage {
	if text == nil {
		return nil
	}
	raw := json.RawMessage(*text)
	return &raw
}

// actionOf names a change after its route, or by the route itself once that is gone.
func actionOf(method, route string) string {
	for _, known := range permission.KnownRoutes {
		if known.Method == method && known.Path == route {
			return known.Description
		}
	}
	return method + " " + route
}
