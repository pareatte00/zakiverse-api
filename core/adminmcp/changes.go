package adminmcp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const maxChanges = 25

// PendingStore keeps prepared changes for one admin until they are saved. Take
// hands one out at most once.
type PendingStore interface {
	Put(ctx context.Context, data []byte) (id string, expiresAt time.Time, err error)
	Take(ctx context.Context, id string) (data []byte, found bool, err error)
}

type changeInput struct {
	OperationID string            `json:"operation_id" jsonschema:"operation id of a POST, PUT or DELETE admin route"`
	PathParams  map[string]string `json:"path_params,omitempty" jsonschema:"values for {placeholders} in the path"`
	Query       map[string]any    `json:"query,omitempty" jsonschema:"query params, if the route has any"`
	Body        any               `json:"body,omitempty" jsonschema:"JSON request body as described by describe_admin_route"`
}

type prepareInput struct {
	Changes []changeInput `json:"changes" jsonschema:"1 to 25 changes, saved in this order"`
}

type saveInput struct {
	ChangeID string `json:"change_id" jsonschema:"change_id from admin_prepare_changes, after the admin agreed to its preview"`
}

type pendingChange struct {
	changeInput

	// Seen is a hash of the item as previewed; empty when the change has none.
	Seen string `json:"seen,omitempty"`
}

type fieldChange struct {
	From any `json:"from"`
	To   any `json:"to"`
}

type changePreview struct {
	OperationID string                 `json:"operation_id"`
	Action      string                 `json:"action"`
	Item        any                    `json:"item,omitempty"`
	Fields      map[string]fieldChange `json:"fields,omitempty"`
	Sends       any                    `json:"sends,omitempty"`
	Deletes     bool                   `json:"deletes,omitempty"`
	// Unchanged says the item already has every value sent.
	Unchanged bool `json:"unchanged,omitempty"`
}

func (s *Spec) prepare(ctx context.Context, clients ClientSource, req *mcp.CallToolRequest, in prepareInput) (*mcp.CallToolResult, error) {
	if len(in.Changes) == 0 || len(in.Changes) > maxChanges {
		return nil, fmt.Errorf("send 1 to %d changes", maxChanges)
	}
	client, err := clients(ctx, req)
	if err != nil {
		return nil, err
	}
	if client.Pending == nil {
		return nil, errors.New("this server cannot keep prepared changes")
	}

	pending := make([]pendingChange, len(in.Changes))
	previews := make([]changePreview, len(in.Changes))
	for i, change := range in.Changes {
		o, err := s.lookupWrite(change)
		if err != nil {
			return nil, fmt.Errorf("change %d: %w", i+1, err)
		}
		current, seen, err := s.current(ctx, client, o, change)
		if err != nil {
			return nil, fmt.Errorf("change %d: %w", i+1, err)
		}
		pending[i] = pendingChange{changeInput: change, Seen: seen}
		previews[i] = preview(o, change, current)
	}

	data, err := json.Marshal(pending)
	if err != nil {
		return nil, err
	}
	id, expiresAt, err := client.Pending.Put(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("keep the changes: %w", err)
	}
	reply, err := json.Marshal(map[string]any{
		"status":     "NOT SAVED",
		"next":       "Show the admin every change below in plain words, then stop and wait. Call " + toolSave + " only after they agree in a new message.",
		"change_id":  id,
		"expires_at": expiresAt.UTC().Format(time.RFC3339),
		"changes":    previews,
	})
	if err != nil {
		return nil, err
	}
	return TextResult(client.heading("") + string(reply)), nil
}

func (s *Spec) save(ctx context.Context, clients ClientSource, req *mcp.CallToolRequest, in saveInput) (*mcp.CallToolResult, error) {
	client, err := clients(ctx, req)
	if err != nil {
		return nil, err
	}
	if client.Pending == nil {
		return nil, errors.New("this server cannot keep prepared changes")
	}
	data, found, err := client.Pending.Take(ctx, strings.TrimSpace(in.ChangeID))
	if err != nil {
		return nil, fmt.Errorf("read the changes: %w", err)
	}
	if !found {
		return nil, fmt.Errorf("no changes are waiting under that change_id: they were already saved, expired, or belong to another admin. Nothing was saved now; check the current data, then use %s again if needed", toolPrepare)
	}
	var pending []pendingChange
	if err := json.Unmarshal(data, &pending); err != nil {
		return nil, err
	}

	ops := make([]*Operation, len(pending))
	for i, change := range pending {
		if ops[i], err = s.lookupWrite(change.changeInput); err != nil {
			return nil, fmt.Errorf("nothing was saved: change %d: %w", i+1, err)
		}
		_, seen, err := s.current(ctx, client, ops[i], change.changeInput)
		if err != nil {
			return nil, fmt.Errorf("nothing was saved: change %d: %w", i+1, err)
		}
		if seen != change.Seen {
			return nil, fmt.Errorf("nothing was saved: the item in change %d was edited after the preview. Use %s again and show the admin the new preview", i+1, toolPrepare)
		}
	}

	var out strings.Builder
	limit := maxReplyBytes / len(pending)
	for i, change := range pending {
		res, err := client.Call(ctx, ops[i], change.callInput())
		status := fmt.Sprintf("HTTP %d", res.Status)
		if err != nil {
			status, res.Body = "FAILED", err.Error()
		}
		head := client.heading(fmt.Sprintf("%s %s %s", status, ops[i].Method, ops[i].Path))
		out.WriteString(head)
		out.WriteString(shapeBody(res.Body, nil, limit-len(head)-200))
		out.WriteByte('\n')
		if err != nil || res.Status >= 400 {
			fmt.Fprintf(&out, "Change %d of %d failed. %d saved before it; the ones after it were not tried.", i+1, len(pending), i)
			result := TextResult(out.String())
			result.IsError = true
			return result, nil
		}
	}
	fmt.Fprintf(&out, "Saved all %d.", len(pending))
	return TextResult(out.String()), nil
}

func (c changeInput) callInput() CallInput {
	return CallInput{PathParams: c.PathParams, Query: c.Query, Body: c.Body}
}

// lookupWrite finds the route and refuses what can only fail or be ignored, so
// the admin never agrees to a change that does nothing.
func (s *Spec) lookupWrite(change changeInput) (*Operation, error) {
	o, err := s.Lookup(change.OperationID)
	if err != nil {
		return nil, err
	}
	if o.Method == "GET" {
		return nil, fmt.Errorf("%s is GET; use %s", o.ID, toolRead)
	}
	if strings.Contains(fmt.Sprint(o.raw["requestBody"]), "multipart/form-data") {
		return nil, fmt.Errorf("%s takes a multipart file upload, which this server cannot send", o.ID)
	}
	if _, err := fillPath(o.Path, change.PathParams); err != nil {
		return nil, err
	}

	body, isObject := change.Body.(map[string]any)
	if change.Body != nil && !isObject {
		return nil, fmt.Errorf("%s needs a JSON object as body", o.ID)
	}
	known := s.bodyKeys(o)
	for key := range body {
		if !slices.Contains(known, key) {
			return nil, fmt.Errorf("%s has no body field %q; it takes: %s", o.ID, key, strings.Join(known, ", "))
		}
	}
	return o, nil
}

func (s *Spec) bodyKeys(o *Operation) []string {
	requestBody, _ := o.raw["requestBody"].(map[string]any)
	names := map[string]bool{}
	collectTopKeys(s.inline(jsonSchemaOf(requestBody), 0, map[string]bool{}), names)
	keys := make([]string, 0, len(names))
	for name := range names {
		keys = append(keys, name)
	}
	slices.Sort(keys)
	return keys
}

func collectTopKeys(schema any, names map[string]bool) {
	object, _ := schema.(map[string]any)
	properties, _ := object["properties"].(map[string]any)
	for name := range properties {
		names[name] = true
	}
	parts, _ := object["allOf"].([]any)
	for _, part := range parts {
		collectTopKeys(part, names)
	}
}

// current reads the item a change is about: /card/{id} for /card/{id}, and
// /pack/{id} for /pack/{id}/cards. It is nil when the route names no item, or
// one that no admin route can read.
func (s *Spec) current(ctx context.Context, client *Client, o *Operation, change changeInput) (item map[string]any, hash string, err error) {
	prefix, _, ok := strings.Cut(o.Path, "{id}")
	if !ok {
		return nil, "", nil
	}
	index := slices.IndexFunc(s.ordered, func(read *Operation) bool { return read.Method == "GET" && read.Path == prefix+"{id}" })
	if index < 0 {
		return nil, "", nil
	}
	res, err := client.Call(ctx, s.ordered[index], CallInput{PathParams: change.PathParams})
	if err != nil {
		return nil, "", err
	}
	if res.Status >= 400 {
		return nil, "", fmt.Errorf("reading the item first answered HTTP %d: %s", res.Status, cutText(res.Body, 500))
	}
	var envelope struct {
		Payload json.RawMessage `json:"payload"`
	}
	if err := json.Unmarshal([]byte(res.Body), &envelope); err != nil {
		return nil, "", err
	}
	if err := json.Unmarshal(envelope.Payload, &item); err != nil {
		return nil, "", err
	}
	// Re-encoding sorts the keys, so the same data always hashes the same.
	data, err := json.Marshal(item)
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(data)
	return item, hex.EncodeToString(sum[:]), nil
}

func preview(o *Operation, change changeInput, current map[string]any) changePreview {
	out := changePreview{OperationID: o.ID, Action: o.Summary}
	if current != nil {
		out.Item = identity(current)
	}
	body, _ := change.Body.(map[string]any)
	if o.Method == "DELETE" && len(body) == 0 {
		out.Deletes = true
		return out
	}
	if o.Method != "PUT" || current == nil {
		out.Sends = change.Body
		return out
	}

	sends := map[string]any{}
	for key, to := range body {
		from, ok := current[key]
		switch {
		case !ok:
			sends[key] = to
		case !sameJSON(from, to):
			if out.Fields == nil {
				out.Fields = map[string]fieldChange{}
			}
			out.Fields[key] = fieldChange{From: from, To: to}
		}
	}
	if len(sends) > 0 {
		out.Sends = sends
	}
	out.Unchanged = out.Fields == nil && out.Sends == nil
	return out
}

func sameJSON(a, b any) bool {
	x, errX := json.Marshal(a)
	y, errY := json.Marshal(b)
	return errX == nil && errY == nil && string(x) == string(y)
}

// identity keeps what tells the admin which item this is; a list becomes its length.
func identity(item map[string]any) map[string]any {
	out := map[string]any{}
	for _, key := range []string{"id", "name", "title", "code", "rarity", "tag_name", "event", "banner_type", "is_active", "total_cards"} {
		if value, ok := item[key]; ok {
			out[key] = value
		}
	}
	for key, value := range item {
		if list, ok := value.([]any); ok {
			out[key+"_count"] = len(list)
		}
	}
	return out
}
