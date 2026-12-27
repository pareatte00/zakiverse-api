package adminmcp

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

const adminPathPrefix = "/v1/admin/"

// connectPathPrefix holds the routes that connect an AI client; an AI never calls them itself.
const connectPathPrefix = "/v1/admin/mcp/"

type Operation struct {
	ID          string
	Method      string
	Path        string
	Tag         string
	Summary     string
	Description string
	fields      string // lowercased param and body field names, for search
	raw         map[string]any
}

type Spec struct {
	ops     map[string]*Operation
	ordered []*Operation
	schemas map[string]any
}

func LoadSpec(path string) (*Spec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read openapi spec: %w", err)
	}
	return ParseSpec(data)
}

func ParseSpec(data []byte) (*Spec, error) {
	var doc struct {
		Paths      map[string]map[string]json.RawMessage `json:"paths"`
		Components struct {
			Schemas map[string]any `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse openapi spec: %w", err)
	}

	s := &Spec{ops: map[string]*Operation{}, schemas: doc.Components.Schemas}
	for path, methods := range doc.Paths {
		if !strings.HasPrefix(path, adminPathPrefix) || strings.HasPrefix(path, connectPathPrefix) {
			continue
		}
		for method, rawOp := range methods {
			var op map[string]any
			if err := json.Unmarshal(rawOp, &op); err != nil {
				continue // path-level keys such as "parameters" are not operations
			}
			id, _ := op["operationId"].(string)
			tag := firstTag(op)
			if id == "" || !strings.HasPrefix(tag, "Admin") {
				continue
			}
			o := &Operation{
				ID:          id,
				Method:      strings.ToUpper(method),
				Path:        path,
				Tag:         tag,
				Summary:     str(op["summary"]),
				Description: str(op["description"]),
				raw:         op,
			}
			s.ops[id] = o
			s.ordered = append(s.ordered, o)
		}
	}
	if len(s.ops) == 0 {
		return nil, fmt.Errorf("openapi spec has no admin operations")
	}
	for _, o := range s.ordered {
		o.fields = s.fieldNames(o)
	}
	sort.Slice(s.ordered, func(i, j int) bool {
		if s.ordered[i].Tag != s.ordered[j].Tag {
			return s.ordered[i].Tag < s.ordered[j].Tag
		}
		return s.ordered[i].ID < s.ordered[j].ID
	})
	return s, nil
}

// RouteCount is how many admin operations the spec exposes.
func (s *Spec) RouteCount() int { return len(s.ordered) }

type routeSummary struct {
	OperationID string `json:"operation_id"`
	Method      string `json:"method"`
	Path        string `json:"path"`
	Domain      string `json:"domain"`
	Summary     string `json:"summary"`
}

func (o *Operation) summary() routeSummary {
	return routeSummary{OperationID: o.ID, Method: o.Method, Path: o.Path, Domain: domainOf(o.Tag), Summary: o.Summary}
}

type domainCount struct {
	Domain string `json:"domain"`
	Routes int    `json:"routes"`
}

func (s *Spec) Domains() []domainCount {
	counts := map[string]int{}
	for _, o := range s.ordered {
		counts[domainOf(o.Tag)]++
	}
	out := make([]domainCount, 0, len(counts))
	for d, n := range counts {
		out = append(out, domainCount{Domain: d, Routes: n})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Domain < out[j].Domain })
	return out
}

// search ranks operations by how many query words they contain, then by where they matched.
// Routes matching no word are dropped; an empty query matches everything (method filter only).
func (s *Spec) Search(query, method string, limit int) []routeSummary {
	words := strings.Fields(strings.ToLower(query))
	method = strings.ToUpper(strings.TrimSpace(method))
	type scored struct {
		op             *Operation
		matched, score int
	}
	var hits []scored
	for _, o := range s.ordered {
		if method != "" && o.Method != method {
			continue
		}
		domain := strings.ToLower(domainOf(o.Tag))
		id := strings.ToLower(o.ID)
		text := strings.ToLower(strings.Join([]string{o.ID, o.Tag, o.Summary, o.Description, o.Path}, " "))
		matched, score := 0, 0
		for _, w := range words {
			switch {
			case strings.Contains(domain, w):
				matched, score = matched+1, score+4
			case strings.Contains(id, w):
				matched, score = matched+1, score+3
			case strings.Contains(text, w):
				matched, score = matched+1, score+2
			case strings.Contains(o.fields, w):
				matched, score = matched+1, score+1
			}
		}
		if matched > 0 || len(words) == 0 {
			hits = append(hits, scored{o, matched, score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].matched != hits[j].matched {
			return hits[i].matched > hits[j].matched
		}
		return hits[i].score > hits[j].score
	})
	if limit > 0 && len(hits) > limit {
		hits = hits[:limit]
	}
	out := make([]routeSummary, len(hits))
	for i, h := range hits {
		out[i] = h.op.summary()
	}
	return out
}

type paramDoc struct {
	Name     string `json:"name"`
	In       string `json:"in"`
	Required bool   `json:"required,omitempty"`
	Type     string `json:"type,omitempty"`
	Rules    string `json:"rules,omitempty"`
	Enum     []any  `json:"enum,omitempty"`
}

type routeDoc struct {
	routeSummary
	Description string     `json:"description,omitempty"`
	Tool        string     `json:"tool"`
	Params      []paramDoc `json:"params,omitempty"`
	Body        any        `json:"body,omitempty"`
	Response    any        `json:"response,omitempty"`
	ErrorCodes  []string   `json:"error_codes,omitempty"`
}

const maxSchemaDepth = 6

func (s *Spec) Describe(o *Operation) routeDoc {
	doc := routeDoc{routeSummary: o.summary(), Description: o.Description, Tool: toolFor(o.Method)}

	params, _ := o.raw["parameters"].([]any)
	for _, p := range params {
		pm, _ := p.(map[string]any)
		in := str(pm["in"])
		if in == "header" {
			continue // the client sends the auth headers; no route needs another
		}
		schema, _ := pm["schema"].(map[string]any)
		pd := paramDoc{Name: str(pm["name"]), In: in, Required: pm["required"] == true}
		pd.Type = str(schema["type"])
		if items, ok := schema["items"].(map[string]any); ok && pd.Type == "array" {
			pd.Type = "array of " + str(items["type"])
		}
		pd.Rules = strings.TrimPrefix(str(schema["description"]), "Validation: ")
		if enum, ok := schema["enum"].([]any); ok {
			pd.Enum = enum
		}
		doc.Params = append(doc.Params, pd)
	}

	if rb, ok := o.raw["requestBody"].(map[string]any); ok {
		if content, ok := rb["content"].(map[string]any); ok {
			for _, media := range content {
				if mm, ok := media.(map[string]any); ok {
					doc.Body = s.inline(mm["schema"], 0, map[string]bool{})
				}
				break
			}
		}
	}

	codes := map[string]bool{}
	responses, _ := o.raw["responses"].(map[string]any)
	for status, r := range responses {
		rm, _ := r.(map[string]any)
		schema := jsonSchemaOf(rm)
		if strings.HasPrefix(status, "2") && doc.Response == nil {
			doc.Response = s.inline(payloadOf(schema), 0, map[string]bool{})
			continue
		}
		collectEnumCodes(schema, codes)
	}
	for c := range codes {
		doc.ErrorCodes = append(doc.ErrorCodes, c)
	}
	sort.Strings(doc.ErrorCodes)
	return doc
}

// fieldNames lists the query/path params and request-body properties a caller can set,
// so a search for a field ("rotation interval") finds the routes that take it.
func (s *Spec) fieldNames(o *Operation) string {
	names := map[string]bool{}
	params, _ := o.raw["parameters"].([]any)
	for _, p := range params {
		if pm, ok := p.(map[string]any); ok && pm["in"] != "header" {
			names[str(pm["name"])] = true
		}
	}
	if rb, ok := o.raw["requestBody"].(map[string]any); ok {
		content, _ := rb["content"].(map[string]any)
		for _, media := range content {
			if mm, ok := media.(map[string]any); ok {
				collectPropertyNames(s.inline(mm["schema"], 0, map[string]bool{}), names)
			}
		}
	}
	list := make([]string, 0, len(names))
	for n := range names {
		list = append(list, n)
	}
	sort.Strings(list)
	return strings.ToLower(strings.Join(list, " "))
}

func collectPropertyNames(node any, names map[string]bool) {
	switch v := node.(type) {
	case map[string]any:
		if props, ok := v["properties"].(map[string]any); ok {
			for k, val := range props {
				names[k] = true
				collectPropertyNames(val, names)
			}
		}
		for _, k := range []string{"items", "allOf", "oneOf", "anyOf"} {
			collectPropertyNames(v[k], names)
		}
	case []any:
		for _, item := range v {
			collectPropertyNames(item, names)
		}
	}
}

// inline resolves $refs into nested schemas, keeping only the keys that help a caller build a request.
func (s *Spec) inline(node any, depth int, seen map[string]bool) any {
	switch v := node.(type) {
	case map[string]any:
		if ref, ok := v["$ref"].(string); ok {
			name := strings.TrimPrefix(ref, "#/components/schemas/")
			if seen[name] || depth >= maxSchemaDepth {
				return map[string]any{"$ref": name}
			}
			target, ok := s.schemas[name]
			if !ok {
				return map[string]any{"$ref": name}
			}
			next := copySeen(seen)
			next[name] = true
			return s.inline(target, depth+1, next)
		}
		out := map[string]any{}
		for k, val := range v {
			switch k {
			case "properties":
				props := map[string]any{}
				if pm, ok := val.(map[string]any); ok {
					for pk, pv := range pm {
						props[pk] = s.inline(pv, depth+1, seen)
					}
				}
				out[k] = props
			case "items", "additionalProperties":
				out[k] = s.inline(val, depth+1, seen)
			case "allOf", "oneOf", "anyOf":
				if list, ok := val.([]any); ok {
					items := make([]any, len(list))
					for i, item := range list {
						items[i] = s.inline(item, depth+1, seen)
					}
					out[k] = items
				}
			case "type", "format", "enum", "required", "nullable", "description":
				out[k] = val
			}
		}
		return out
	default:
		return node
	}
}

func jsonSchemaOf(response map[string]any) map[string]any {
	content, _ := response["content"].(map[string]any)
	media, _ := content["application/json"].(map[string]any)
	schema, _ := media["schema"].(map[string]any)
	return schema
}

// payloadOf unwraps the {payload, meta, timestamp, version} envelope down to the payload and meta.
func payloadOf(schema map[string]any) any {
	props, _ := schema["properties"].(map[string]any)
	if props == nil {
		return schema
	}
	out := map[string]any{}
	if p, ok := props["payload"]; ok {
		out["payload"] = p
	}
	if m, ok := props["meta"]; ok {
		out["meta"] = m
	}
	if len(out) == 0 {
		return nil
	}
	return map[string]any{"type": "object", "properties": out}
}

func collectEnumCodes(node any, codes map[string]bool) {
	switch v := node.(type) {
	case map[string]any:
		if props, ok := v["properties"].(map[string]any); ok {
			if code, ok := props["code"].(map[string]any); ok {
				if enum, ok := code["enum"].([]any); ok {
					for _, e := range enum {
						if es, ok := e.(string); ok {
							codes[es] = true
						}
					}
				}
			}
		}
		for _, val := range v {
			collectEnumCodes(val, codes)
		}
	case []any:
		for _, val := range v {
			collectEnumCodes(val, codes)
		}
	}
}

func toolFor(method string) string {
	if method == "GET" {
		return toolRead
	}
	return toolPrepare
}

func firstTag(op map[string]any) string {
	tags, _ := op["tags"].([]any)
	if len(tags) == 0 {
		return ""
	}
	return str(tags[0])
}

func domainOf(tag string) string {
	if _, after, ok := strings.Cut(tag, "/"); ok {
		return strings.TrimSpace(after)
	}
	return tag
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func copySeen(seen map[string]bool) map[string]bool {
	out := make(map[string]bool, len(seen)+1)
	for k, v := range seen {
		out[k] = v
	}
	return out
}
