package adminmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	toolSearch   = "search_admin_routes"
	toolDescribe = "describe_admin_route"
	toolRead     = "admin_read"
	toolWrite    = "admin_write"
)

const serverInstructions = `Zakiverse admin API. Only /v1/admin routes are reachable.
Workflow: search_admin_routes to find an operation_id, describe_admin_route to see its params, body and response, then admin_read (GET) or admin_write (POST/PUT/DELETE).
Responses are the API's JSON envelope: data under "payload", pagination under "meta", failures under "error.code".
List routes take page + page_size (max 100). Updates are PUT with partial semantics: send only the keys to change; null clears a nullable field.
admin_read takes fields (e.g. ["name","rarity"]) to return only those keys of each payload item; id is always kept. Use it for long lists.
A reply over about 60 KB keeps whole items only and says what it left out in "mcp_note"; it is never cut mid-JSON.
Images are saved as links, and nothing can be uploaded: use a public https URL that opens as an image, from the admin or a lookup. Never invent one; IMG-001 means the link did not open.
Every reply starts with the environment it came from. Every call runs as one admin account and is permission-checked by the API.`

// Options configures NewServer.
type Options struct {
	// Environment names the API the tools reach, e.g. "staging" or a host.
	Environment string
}

type searchInput struct {
	Query  string `json:"query,omitempty" jsonschema:"words to match against domain, operation id, summary, path and request field names, e.g. 'card tag' or 'pool rotation'; empty lists the domains"`
	Method string `json:"method,omitempty" jsonschema:"optional HTTP method filter: GET, POST, PUT or DELETE"`
	Limit  int    `json:"limit,omitempty" jsonschema:"max results, default 25"`
}

type describeInput struct {
	OperationID string `json:"operation_id" jsonschema:"operation id from search_admin_routes, e.g. AdminCardFindAll"`
}

type readInput struct {
	OperationID string            `json:"operation_id" jsonschema:"operation id of a GET admin route"`
	PathParams  map[string]string `json:"path_params,omitempty" jsonschema:"values for {placeholders} in the path, e.g. {\"id\": \"<uuid>\"}"`
	Query       map[string]any    `json:"query,omitempty" jsonschema:"query params; arrays repeat the key (id=a&id=b)"`
	Fields      []string          `json:"fields,omitempty" jsonschema:"optional payload keys to keep in each item, e.g. [\"name\",\"rarity\"]; id is always kept. Omit for the full item."`
}

type writeInput struct {
	OperationID string            `json:"operation_id" jsonschema:"operation id of a POST, PUT or DELETE admin route"`
	PathParams  map[string]string `json:"path_params,omitempty" jsonschema:"values for {placeholders} in the path"`
	Query       map[string]any    `json:"query,omitempty" jsonschema:"query params, if the route has any"`
	Body        any               `json:"body,omitempty" jsonschema:"JSON request body as described by describe_admin_route"`
}

// ClientSource picks the API client a tool call runs as: the admin behind the
// request's OAuth token.
type ClientSource func(ctx context.Context, req *mcp.CallToolRequest) (*Client, error)

// StaticClient is a ClientSource that always answers with c.
func StaticClient(c *Client) ClientSource {
	return func(context.Context, *mcp.CallToolRequest) (*Client, error) { return c, nil }
}

func NewServer(s *Spec, clients ClientSource, opts Options) *mcp.Server {
	instructions := serverInstructions
	if opts.Environment != "" {
		instructions = "Environment: " + opts.Environment + ". Reads and changes here hit this environment's live data.\n" + instructions
	}
	server := mcp.NewServer(
		&mcp.Implementation{Name: "zakiverse-admin", Version: "0.1.0"},
		&mcp.ServerOptions{Instructions: instructions},
	)

	mcp.AddTool(server, &mcp.Tool{
		Name:        toolSearch,
		Description: "Find Zakiverse admin API routes. Returns operation ids with method, path and summary.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: ptr(false)},
	}, func(_ context.Context, _ *mcp.CallToolRequest, in searchInput) (*mcp.CallToolResult, any, error) {
		if strings.TrimSpace(in.Query) == "" && in.Method == "" {
			return jsonResult(map[string]any{"total_routes": len(s.ordered), "domains": s.Domains()}), nil, nil
		}
		limit := in.Limit
		if limit <= 0 {
			limit = 25
		}
		hits := s.Search(in.Query, in.Method, limit)
		if len(hits) == 0 {
			return TextResult("no admin route matches; try fewer or broader words, or an empty query to list domains"), nil, nil
		}
		return jsonResult(hits), nil, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        toolDescribe,
		Description: "Show one admin route's path/query params, JSON body schema, response payload schema and error codes.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: ptr(false)},
	}, func(_ context.Context, _ *mcp.CallToolRequest, in describeInput) (*mcp.CallToolResult, any, error) {
		o, err := s.Lookup(in.OperationID)
		if err != nil {
			return nil, nil, err
		}
		return jsonResult(s.Describe(o)), nil, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        toolRead,
		Description: "Call a GET admin route. Read-only. Pass fields to get only some keys of each item.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, req *mcp.CallToolRequest, in readInput) (*mcp.CallToolResult, any, error) {
		o, err := s.Lookup(in.OperationID)
		if err != nil {
			return nil, nil, err
		}
		if o.Method != "GET" {
			return nil, nil, fmt.Errorf("%s is %s; use %s", o.ID, o.Method, toolWrite)
		}
		return execute(ctx, clients, req, o, CallInput{PathParams: in.PathParams, Query: in.Query}, in.Fields)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        toolWrite,
		Description: "Call a POST, PUT or DELETE admin route. Changes live data for the configured environment.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: ptr(true)},
	}, func(ctx context.Context, req *mcp.CallToolRequest, in writeInput) (*mcp.CallToolResult, any, error) {
		o, err := s.Lookup(in.OperationID)
		if err != nil {
			return nil, nil, err
		}
		if o.Method == "GET" {
			return nil, nil, fmt.Errorf("%s is GET; use %s", o.ID, toolRead)
		}
		if strings.Contains(fmt.Sprint(o.raw["requestBody"]), "multipart/form-data") {
			return nil, nil, fmt.Errorf("%s takes a multipart file upload, which this server cannot send", o.ID)
		}
		return execute(ctx, clients, req, o, CallInput{PathParams: in.PathParams, Query: in.Query, Body: in.Body}, nil)
	})

	return server
}

func (s *Spec) Lookup(id string) (*Operation, error) {
	o, ok := s.ops[strings.TrimSpace(id)]
	if !ok {
		return nil, fmt.Errorf("unknown admin operation_id %q; find one with %s", id, toolSearch)
	}
	return o, nil
}

func execute(ctx context.Context, clients ClientSource, req *mcp.CallToolRequest, o *Operation, in CallInput, fields []string) (*mcp.CallToolResult, any, error) {
	client, err := clients(ctx, req)
	if err != nil {
		return nil, nil, err
	}
	res, err := client.Call(ctx, o, in)
	if err != nil {
		return nil, nil, err
	}
	head := fmt.Sprintf("HTTP %d %s %s", res.Status, o.Method, o.Path)
	if client.Environment != "" {
		head = "[" + client.Environment + "] " + head
	}
	result := TextResult(head + "\n" + shapeBody(res.Body, fields, maxReplyBytes-len(head)-1))
	result.IsError = res.Status >= 400
	return result, nil, nil
}

func TextResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}
}

func jsonResult(v any) *mcp.CallToolResult {
	data, err := json.Marshal(v)
	if err != nil {
		return TextResult(err.Error())
	}
	return TextResult(string(data))
}

func ptr[T any](v T) *T { return &v }
