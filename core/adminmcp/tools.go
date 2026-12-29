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
	toolPrepare  = "admin_prepare_changes"
	toolSave     = "admin_save_changes"
)

const serverInstructions = `Zakiverse admin API: the only place admins create, update and delete game data; the admin site just shows it. Only /v1/admin routes are reachable.
Workflow: search_admin_routes to find an operation_id, describe_admin_route to see its params, body and response, then admin_read for a GET route, or the two steps below for a change.
Changing anything takes two steps. (1) admin_prepare_changes takes one or many changes, saves nothing, and returns a preview with a change_id. Show the admin every change in plain words, before and after, using names rather than ids, then end your turn. (2) Only when they agree in a new message, call admin_save_changes with that change_id. "Yes" to one preview covers that preview only. If they want something different, prepare again.
Put changes that belong together in one call so the admin answers once. A change cannot use an id created by another in the same call: save the first, then prepare the rest.
Responses are the API's JSON envelope: data under "payload", pagination under "meta", failures under "error.code".
List routes take page + page_size (max 100). Updates are PUT with partial semantics: send only the keys to change; null clears a nullable field.
admin_read takes fields (e.g. ["name","rarity"]) to return only those keys of each payload item; id is always kept. Use it for long lists.
A reply over about 60 KB keeps whole items only and says what it left out in "mcp_note"; it is never cut mid-JSON.
Show data as a short table of the columns the admin cares about, never raw JSON.
Images are saved as links, and nothing can be uploaded: use a public https URL that opens as an image, from the admin or a lookup. Never invent one; IMG-001 means the link did not open.
Rarities are common, rare, epic, legendary and prismatic. A prismatic card needs config.background_image; its own image works, and is shown blurred.
An event look (Halloween, Christmas and so on) is set on a card tag, and every card with that tag gets it. A character has one card per tag, so an event version needs its own tag, e.g. "halloween 2026".
To make a pack from an anime, which the admin always picks: AdminCatalogFindAllAnime for its mal_id, then research the story first (arcs, who drives them, who comes back). AdminCatalogPlanPack with lead_mal_id set to the real protagonist (the data does not name one) gives a first list, but by popularity, which misses important people. Put in everyone important to the story, with no fixed size, and leave out one-episode and unnamed characters and guests from other anime. Always ask first: show the admin the full list by rarity, a short "maybe" list, and who was left out and why. A maybe is only added when they say so. Check that each character is the right person, because a one-episode character can have the same name: compare the name in Japanese and look at the picture. Only use pictures from MyAnimeList; leave out anybody who has none there. Only after they agree to the list, prepare AdminPackCreateFromAnime with the final cards; it takes 100, so create the others as cards and add them after with AdminPackAddCards.
Guests: MyAnimeList also lists crossover, collaboration and cameo characters under an anime. Before showing a plan, read each character with AdminCatalogFindOneCharacter. One whose own anime is another one (a main role there, only supporting here) never goes in the pack; use the next character instead. Sequels, films, prequels and spin-offs of the same story are not guests. Ask the admin when it is not clear.
To make one card: AdminCatalogFindAllCharacter for its mal_id, then AdminCatalogFindOneCharacter for other pictures and the anime to put it under.
Every saved change is in the history: AdminChangeFindAll. To undo one, read its "before" and prepare the change back.
Every reply starts with the environment it came from. Every call runs as one admin account and is permission-checked by the API.`

// Options configures NewServer.
type Options struct {
	// Environment names the API the tools reach, e.g. "staging" or a host.
	Environment string
	// SiteURL is the admin site's origin, for linking to an item's page.
	SiteURL string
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
	if opts.SiteURL != "" {
		page := opts.SiteURL + "/admin/"
		instructions += "\nEvery item has a page on the admin site. Link it when you show or save one: " +
			page + "cards/<id>, " + page + "tags/<id>, " + page + "packs/<id>, " + page + "pools/<id>, " + page + "anime/<id>, " + page + "check-ins/<id>, " + page + "changes/<id>."
	}
	server := mcp.NewServer(
		&mcp.Implementation{Name: "zakiverse-admin", Version: "0.2.0"},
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
			return nil, nil, fmt.Errorf("%s is %s; use %s", o.ID, o.Method, toolPrepare)
		}
		return execute(ctx, clients, req, o, CallInput{PathParams: in.PathParams, Query: in.Query}, in.Fields)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        toolPrepare,
		Description: "Step 1 of a change: check and preview POST, PUT or DELETE admin calls. Saves nothing. Returns what would change and a change_id for " + toolSave + ".",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, req *mcp.CallToolRequest, in prepareInput) (*mcp.CallToolResult, any, error) {
		result, err := s.prepare(ctx, clients, req, in)
		return result, nil, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        toolSave,
		Description: "Step 2 of a change: save what " + toolPrepare + " previewed, once. Changes live data for the configured environment. Call it only after the admin has seen the preview and agreed.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: ptr(true)},
	}, func(ctx context.Context, req *mcp.CallToolRequest, in saveInput) (*mcp.CallToolResult, any, error) {
		result, err := s.save(ctx, clients, req, in)
		return result, nil, err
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
	head := client.heading(fmt.Sprintf("HTTP %d %s %s", res.Status, o.Method, o.Path))
	result := TextResult(head + shapeBody(res.Body, fields, maxReplyBytes-len(head)))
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
