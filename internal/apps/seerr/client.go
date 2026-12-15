// Package seerr talks to Seerr's settings API.
package seerr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/SystemFiles/skycast-media/internal/upstream"
)

// Client calls Seerr. An empty API key fails the call and leaves the process up.
type Client struct {
	base  string
	key   string
	http  *http.Client
	scrub func([]byte) []byte
}

// New builds a client.
func New(base, key string, timeout time.Duration, scrub func([]byte) []byte) *Client {
	if scrub == nil {
		scrub = func(b []byte) []byte { return b }
	}
	return &Client{base: strings.TrimRight(base, "/"), key: key, http: &http.Client{Timeout: timeout}, scrub: scrub}
}

// Get returns one settings document.
func (c *Client) Get(ctx context.Context, part string) (json.RawMessage, error) {
	if err := c.ready(); err != nil {
		return nil, err
	}
	if !allowed(part) {
		return nil, fmt.Errorf("seerr: unknown settings %q", part)
	}
	b, err := upstream.DoJSON(ctx, c.http, http.MethodGet, c.base+"/api/v1/settings/"+part, c.headers(), nil)
	if err != nil {
		return nil, fmt.Errorf("seerr: %w", err)
	}
	return c.scrub(b), nil
}

// Save creates or updates a settings document. Sonarr and Radarr use PUT when
// the body has an id.
func (c *Client) Save(ctx context.Context, part string, body map[string]any) (json.RawMessage, error) {
	if err := c.ready(); err != nil {
		return nil, err
	}
	if !allowed(part) {
		return nil, fmt.Errorf("seerr: unknown settings %q", part)
	}
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	method := http.MethodPost
	path := c.base + "/api/v1/settings/" + part
	if part == "sonarr" || part == "radarr" {
		if id, ok := asID(body["id"]); ok {
			method = http.MethodPut
			path += "/" + strconv.Itoa(id)
		}
	}
	out, err := upstream.DoJSON(ctx, c.http, method, path, c.headers(), b)
	if err != nil {
		return nil, fmt.Errorf("seerr: %w", err)
	}
	return c.scrub(out), nil
}

func (c *Client) ready() error {
	if strings.TrimSpace(c.key) == "" {
		return errors.New("seerr: SEERR_API_KEY is not set")
	}
	return nil
}

func (c *Client) headers() map[string]string {
	return map[string]string{"X-Api-Key": c.key}
}

func allowed(part string) bool {
	switch part {
	case "main", "sonarr", "radarr", "plex":
		return true
	default:
		return false
	}
}

func asID(v any) (int, bool) {
	switch n := v.(type) {
	case float64:
		if n > 0 && n == float64(int(n)) {
			return int(n), true
		}
	case int:
		if n > 0 {
			return n, true
		}
	}
	return 0, false
}
