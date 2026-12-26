package binder

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	opt "github.com/zakiverse/zakiverse-api/util/optional"
)

func TestJsonArrayOptPreservesNestedPresence(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("PUT", "/", strings.NewReader(`{
		"songs": [
			{"published_at": null},
			{},
			{"published_at": "2026-08-08T00:00:00Z"}
		]
	}`))
	c.Request.Header.Set("Content-Type", "application/json")

	var request struct {
		Songs []struct {
			PublishedAt *time.Time `json:"published_at"`
		} `json:"songs"`
	}
	if !ShouldBindBufferedJson(c, &request) {
		t.Fatal("expected request to bind")
	}

	nullValue := JsonArrayOpt(c, "songs", 0, "published_at", request.Songs[0].PublishedAt)
	if opt.IsUndefined(nullValue) || nullValue.V != nil {
		t.Fatalf("explicit null = %#v, want defined nil", nullValue)
	}

	omitted := JsonArrayOpt(c, "songs", 1, "published_at", request.Songs[1].PublishedAt)
	if opt.IsDefined(omitted) {
		t.Fatalf("omitted field = %#v, want undefined", omitted)
	}

	value := JsonArrayOpt(c, "songs", 2, "published_at", request.Songs[2].PublishedAt)
	if opt.IsUndefined(value) || value.V == nil || value.V.Format(time.RFC3339) != "2026-08-08T00:00:00Z" {
		t.Fatalf("timestamp = %#v, want defined timestamp", value)
	}

	outOfRange := JsonArrayOpt(c, "songs", 3, "published_at", (*time.Time)(nil))
	if opt.IsDefined(outOfRange) {
		t.Fatalf("out-of-range item = %#v, want undefined", outOfRange)
	}
}
