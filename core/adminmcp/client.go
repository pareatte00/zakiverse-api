package adminmcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
)

type Authenticator interface {
	Apply(ctx context.Context, req *http.Request) error
}

// SystemAuth sends an account's access token plus the system key every /v1 route asks for.
type SystemAuth struct {
	AccessToken string
	SystemKey   string
}

func (a SystemAuth) Apply(_ context.Context, req *http.Request) error {
	req.Header.Set("Authorization", "Bearer "+a.AccessToken)
	req.Header.Set("X-System-Key", a.SystemKey)
	return nil
}

type Client struct {
	baseURL string
	auth    Authenticator
	http    *http.Client
	// Environment names the API this client reaches, e.g. "staging (api.example.com)".
	// It heads every tool reply so the AI never mixes up two connected environments.
	Environment string
	Pending     PendingStore
}

// heading is the first line of a reply: the environment, then text.
func (c *Client) heading(text string) string {
	if c.Environment != "" {
		text = strings.TrimSpace("[" + c.Environment + "] " + text)
	}
	return text + "\n"
}

func NewClient(baseURL string, auth Authenticator, httpClient *http.Client) *Client {
	return &Client{baseURL: baseURL, auth: auth, http: httpClient}
}

// HandlerTransport sends requests straight into an http.Handler, so a server
// that hosts the API can call it without leaving the process. RemoteAddr and
// Forward carry the original caller's address, so per-client limits and logs
// still see who is calling.
type HandlerTransport struct {
	Handler    http.Handler
	RemoteAddr string
	Forward    http.Header
}

func (t HandlerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.RemoteAddr = t.RemoteAddr
	for key, values := range t.Forward {
		req.Header[key] = values
	}
	rec := httptest.NewRecorder()
	t.Handler.ServeHTTP(rec, req)
	return rec.Result(), nil
}

type CallInput struct {
	PathParams map[string]string
	Query      map[string]any
	Body       any
}

type CallResult struct {
	Status int
	Body   string
}

func (c *Client) Call(ctx context.Context, o *Operation, in CallInput) (CallResult, error) {
	path, err := fillPath(o.Path, in.PathParams)
	if err != nil {
		return CallResult{}, err
	}
	query, err := encodeQuery(in.Query)
	if err != nil {
		return CallResult{}, err
	}
	target := strings.TrimRight(c.baseURL, "/") + path
	if query != "" {
		target += "?" + query
	}

	var body io.Reader
	if in.Body != nil {
		data, err := json.Marshal(in.Body)
		if err != nil {
			return CallResult{}, fmt.Errorf("encode body: %w", err)
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, o.Method, target, body)
	if err != nil {
		return CallResult{}, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	if err := c.auth.Apply(ctx, req); err != nil {
		return CallResult{}, err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return CallResult{}, fmt.Errorf("%s %s: %w", o.Method, path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return CallResult{}, fmt.Errorf("read response: %w", err)
	}
	return CallResult{Status: resp.StatusCode, Body: string(raw)}, nil
}

func fillPath(template string, params map[string]string) (string, error) {
	var out strings.Builder
	rest := template
	for {
		start := strings.IndexByte(rest, '{')
		if start < 0 {
			out.WriteString(rest)
			break
		}
		end := strings.IndexByte(rest[start:], '}')
		if end < 0 {
			return "", fmt.Errorf("malformed path template %q", template)
		}
		name := rest[start+1 : start+end]
		value, ok := params[name]
		if !ok || value == "" {
			return "", fmt.Errorf("missing path param %q for %s", name, template)
		}
		out.WriteString(rest[:start])
		out.WriteString(url.PathEscape(value))
		rest = rest[start+end+1:]
	}
	return out.String(), nil
}

func encodeQuery(query map[string]any) (string, error) {
	values := url.Values{}
	for key, v := range query {
		switch val := v.(type) {
		case nil:
		case []any:
			for _, item := range val {
				s, err := scalar(item)
				if err != nil {
					return "", fmt.Errorf("query %q: %w", key, err)
				}
				values.Add(key, s)
			}
		default:
			s, err := scalar(val)
			if err != nil {
				return "", fmt.Errorf("query %q: %w", key, err)
			}
			values.Set(key, s)
		}
	}
	return values.Encode(), nil
}

func scalar(v any) (string, error) {
	switch val := v.(type) {
	case string:
		return val, nil
	case bool:
		return strconv.FormatBool(val), nil
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64), nil
	case json.Number:
		return val.String(), nil
	case int:
		return strconv.Itoa(val), nil
	default:
		return "", fmt.Errorf("value must be a string, number, bool or array of those")
	}
}
