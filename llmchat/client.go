package llmchat

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/ricochet2200/glimmer/inputs"
)

// Client talks to one OpenAI-compatible server.
//
// **invariant:** baseURL is stored without a trailing slash, so path joins
// never produce a double slash. The bearer token and http client are
// guarded so they can be changed between requests.
type Client struct {
	mu      sync.Mutex
	baseURL string
	token   string
	http    *http.Client
}

// NewClient returns a client for baseURL, the address before
// /chat/completions (for example http://127.0.0.1:8089/v1). A trailing
// slash is ignored.
func NewClient(baseURL string) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), http: http.DefaultClient}
}

// SetBearer sets the Authorization: Bearer token sent on requests. An empty
// token sends no header. Safe to call between requests.
func (c *Client) SetBearer(token string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.token = token
}

// SetHTTPClient replaces the HTTP client used for requests. A nil client
// restores http.DefaultClient.
func (c *Client) SetHTTPClient(h *http.Client) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if h == nil {
		h = http.DefaultClient
	}
	c.http = h
}

func (c *Client) snapshot() (string, *http.Client) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.token, c.http
}

func (c *Client) do(ctx context.Context, req *http.Request) (*http.Response, error) {
	token, hc := c.snapshot()
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return hc.Do(req.WithContext(ctx))
}

// effortOrder is the fixed lowest-first order for reasoning effort levels.
var effortOrder = []string{"none", "minimal", "low", "medium", "high", "xhigh", "max"}

func effortRank(e string) int {
	for i, v := range effortOrder {
		if v == e {
			return i
		}
	}
	return -1
}

// orderEfforts sorts efforts lowest first by the fixed order; values not in
// the fixed order keep their received order after the known ones.
func orderEfforts(in []string) []string {
	known := make([]string, 0, len(in))
	var other []string
	for _, e := range in {
		if effortRank(e) >= 0 {
			known = append(known, e)
		} else {
			other = append(other, e)
		}
	}
	// stable insertion sort by rank (effort lists are tiny).
	for i := 1; i < len(known); i++ {
		for j := i; j > 0 && effortRank(known[j]) < effortRank(known[j-1]); j-- {
			known[j], known[j-1] = known[j-1], known[j]
		}
	}
	return append(known, other...)
}

// modelsResponse mirrors the server's model list. The per-entry shape is
// decoded loosely (json.RawMessage / nested structs with omitempty) because
// servers report reasoning capabilities in two different shapes.
type modelsResponse struct {
	Data []modelEntry `json:"data"`
}

type modelEntry struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	OwnedBy   string `json:"owned_by"`
	Reasoning *struct {
		SupportedEfforts []string `json:"supported_efforts"`
		DefaultEffort    string   `json:"default_effort"`
	} `json:"reasoning"`
	Capabilities *struct {
		Reasoning *struct {
			Effort []string `json:"effort"`
		} `json:"reasoning"`
	} `json:"capabilities"`
}

// Models reads the server's model list, in the server's order.
func (c *Client) Models(ctx context.Context) ([]inputs.ChatModel, error) {
	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/models", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.do(ctx, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, statusError(resp)
	}
	var raw modelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("llmchat: decoding models: %w", err)
	}
	out := make([]inputs.ChatModel, 0, len(raw.Data))
	for _, e := range raw.Data {
		m := inputs.ChatModel{ID: e.ID, Label: e.Name, Group: e.OwnedBy}
		if e.Reasoning != nil {
			if len(e.Reasoning.SupportedEfforts) > 0 {
				m.Efforts = orderEfforts(e.Reasoning.SupportedEfforts)
			}
			m.DefaultEffort = e.Reasoning.DefaultEffort
		}
		if len(m.Efforts) == 0 && e.Capabilities != nil && e.Capabilities.Reasoning != nil {
			m.Efforts = orderEfforts(e.Capabilities.Reasoning.Effort)
		}
		out = append(out, m)
	}
	return out, nil
}

// statusError builds an error carrying the HTTP status code and, when the
// body has an error.message, that message.
func statusError(resp *http.Response) error {
	body, _ := io.ReadAll(resp.Body)
	var payload struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(body, &payload)
	if payload.Error.Message != "" {
		return fmt.Errorf("llmchat: server returned status %d: %s", resp.StatusCode, payload.Error.Message)
	}
	return fmt.Errorf("llmchat: server returned status %d", resp.StatusCode)
}
