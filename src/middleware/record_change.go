package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/core/cst"
	"github.com/zakiverse/zakiverse-api/logger"
	adminchange "github.com/zakiverse/zakiverse-api/src/service/admin_change"
)

const adminPrefix = "/v1/admin/"

// RecordChange writes every saved admin change to the history. Must run after
// EnforcePermission. The change is already saved when the history is written, so
// a failure there is logged and never turns the reply into an error.
func (m *Middleware) RecordChange(c *gin.Context) {
	if c.Request.Method == http.MethodGet {
		c.Next()
		return
	}

	body := readBody(c.Request)
	resource, _, _ := strings.Cut(strings.TrimPrefix(c.FullPath(), adminPrefix), "/")
	param := adminchange.RecordParam{
		AccountID: corecontext.MustGetAuthenticated(c).ID,
		Method:    c.Request.Method,
		Route:     c.FullPath(),
		Resource:  resource,
		Request:   body,
	}
	// The change must be recorded even when the caller has already hung up.
	ctx := context.WithoutCancel(c.Request.Context())
	if id, err := uuid.Parse(c.Param("id")); err == nil {
		param.ResourceID = &id
		param.Before = m.snapshot(ctx, c, resource, id)
	}

	writer := &capturedWriter{ResponseWriter: c.Writer}
	c.Writer = writer
	c.Next()

	if c.Writer.Status() >= http.StatusBadRequest {
		return
	}
	if param.ResourceID == nil {
		param.ResourceID = createdID(writer.body.Bytes())
	}
	if param.ResourceID != nil {
		param.After = m.snapshot(ctx, c, resource, *param.ResourceID)
	}
	if err := m.service.AdminChange.Record(ctx, param); err != nil {
		m.logChangeError(c, err)
	}
}

// readBody reads the body and puts it back for the handler. A request made
// in-process, as the MCP server does, can have no body at all.
func readBody(r *http.Request) []byte {
	if r.Body == nil {
		return nil
	}
	body, err := io.ReadAll(r.Body)
	r.Body = restoredBody{Reader: io.MultiReader(bytes.NewReader(body), errorReader{err}), Closer: r.Body}
	return body
}

func (m *Middleware) snapshot(ctx context.Context, c *gin.Context, resource string, id uuid.UUID) adminchange.Snapshot {
	snapshot, err := m.service.AdminChange.Snapshot(ctx, resource, id)
	if err != nil {
		m.logChangeError(c, err)
	}
	return snapshot
}

func (m *Middleware) logChangeError(c *gin.Context, err error) {
	logger.Error("change history not written",
		logger.Field(cst.LoggerKeyError, err),
		logger.Field(cst.LoggerKeyPath, c.FullPath()),
		logger.Field(cst.LoggerKeyTraceId, c.GetString(cst.MiddlewareKeyTraceId)),
	)
}

func createdID(response []byte) *uuid.UUID {
	var envelope struct {
		Payload struct {
			ID uuid.UUID `json:"id"`
		} `json:"payload"`
	}
	if json.Unmarshal(response, &envelope) != nil || envelope.Payload.ID == uuid.Nil {
		return nil
	}
	return &envelope.Payload.ID
}

type capturedWriter struct {
	gin.ResponseWriter
	body bytes.Buffer
}

func (w *capturedWriter) Write(data []byte) (int, error) {
	w.body.Write(data)
	return w.ResponseWriter.Write(data)
}

func (w *capturedWriter) WriteString(s string) (int, error) {
	w.body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}

// errorReader hands the handler the error the body ended with, if any.
type errorReader struct{ err error }

func (r errorReader) Read([]byte) (int, error) {
	if r.err != nil {
		return 0, r.err
	}
	return 0, io.EOF
}
