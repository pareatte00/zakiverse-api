package binder

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestShouldBindBufferedJsonChecksSentFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for body, want := range map[string]bool{
		`{}`:                     true,
		`{"interval":2}`:         true,
		`{"interval":0}`:         false,
		`{"interval":null}`:      false,
		`{"hour":0}`:             true,
		`{"name":""}`:            false,
		`{"name":null}`:          false,
		`{"description":""}`:     true,
		`{"active":false}`:       true,
		`{"active":null}`:        false,
		`{"kind":""}`:            false,
		`{"image":null,"day":0}`: true,
		`{"config":null}`:        false,
		`{"config":{}}`:          true,
		`{"tag_id":"00000000-0000-0000-0000-000000000000"}`: false,
		`{"unknown":null}`: true,
	} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPut, "/", strings.NewReader(body))
		var request struct {
			Name        string    `json:"name" validate:"omitempty,min=1,max=10"`
			Description string    `json:"description"`
			Interval    int32     `json:"interval" validate:"omitempty,min=1"`
			Hour        int32     `json:"hour" validate:"omitempty,min=0,max=23"`
			Active      bool      `json:"active"`
			Kind        string    `json:"kind" validate:"omitempty,oneof=a b"`
			Image       *string   `json:"image" validate:"omitempty,max=10"`
			Day         *int32    `json:"day" validate:"omitempty,min=0,max=31"`
			TagID       uuid.UUID `json:"tag_id" validate:"omitempty,gouuid"`
			Config      struct{}  `json:"config"`
		}
		if got := ShouldBindBufferedJson(c, &request); got != want {
			t.Errorf("%s: accepted=%v, want %v (%s)", body, got, want, w.Body)
		} else if !want && w.Code != http.StatusBadRequest {
			t.Errorf("%s: HTTP %d, want 400", body, w.Code)
		}
	}
}
