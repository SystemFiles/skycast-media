// Package plex talks to a Plex Media Server.
package plex

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/SystemFiles/skycast-media/internal/redact"
	"github.com/SystemFiles/skycast-media/internal/upstream"
)

// Preference keys a tool may set. Anything else, including tokens, is refused.
var settable = map[string]struct{}{
	"FriendlyName":                   {},
	"LanNetworksBandwidth":           {},
	"HardwareAcceleratedCodecs":      {},
	"HardwareAcceleratedEncoders":    {},
	"TranscoderTempDirectory":        {},
	"ButlerTaskScan":                 {},
	"ScheduledLibraryUpdateInterval": {},
}

// Client calls one Plex server.
type Client struct {
	base  string
	token string
	http  *http.Client
	scrub func([]byte) []byte
}

// New builds a client. token is the Plex account or server token.
func New(base, token string, timeout time.Duration, scrub func([]byte) []byte) *Client {
	if scrub == nil {
		scrub = func(b []byte) []byte { return b }
	}
	return &Client{base: strings.TrimRight(base, "/"), token: token, http: &http.Client{Timeout: timeout}, scrub: scrub}
}

// Libraries lists library sections.
func (c *Client) Libraries(ctx context.Context) (json.RawMessage, error) {
	return c.get(ctx, "/library/sections")
}

// AddLibrary creates a movie or show library at path.
func (c *Client) AddLibrary(ctx context.Context, name, kind, path string) (json.RawMessage, error) {
	q := url.Values{}
	q.Set("name", name)
	q.Set("language", "en-US")
	q.Set("location", path)
	switch kind {
	case "movie":
		q.Set("type", "movie")
		q.Set("agent", "tv.plex.agents.movie")
		q.Set("scanner", "Plex Movie")
	case "show":
		q.Set("type", "show")
		q.Set("agent", "tv.plex.agents.series")
		q.Set("scanner", "Plex TV Series")
	default:
		return nil, fmt.Errorf("plex: library type must be movie or show")
	}
	return c.send(ctx, http.MethodPost, "/library/sections?"+q.Encode(), nil)
}

// Preferences returns preference entries whose ids are not credentials.
func (c *Client) Preferences(ctx context.Context) (json.RawMessage, error) {
	b, err := c.do(ctx, http.MethodGet, "/:/prefs", nil)
	if err != nil {
		return nil, err
	}
	filtered, err := dropSecretSettings(b)
	if err != nil {
		return nil, err
	}
	return c.scrub(filtered), nil
}

// SetPreference writes one allowlisted preference.
func (c *Client) SetPreference(ctx context.Context, key, value string) (json.RawMessage, error) {
	if _, ok := settable[key]; !ok || redact.SecretField(key) {
		return nil, fmt.Errorf("plex: preference %q cannot be set", key)
	}
	q := url.Values{}
	q.Set(key, value)
	if _, err := c.do(ctx, http.MethodPut, "/:/prefs?"+q.Encode(), nil); err != nil {
		return nil, err
	}
	return c.scrub([]byte(fmt.Sprintf(`{"key":%q,"value":%q}`, key, value))), nil
}

func (c *Client) get(ctx context.Context, path string) (json.RawMessage, error) {
	return c.send(ctx, http.MethodGet, path, nil)
}

func (c *Client) send(ctx context.Context, method, path string, body []byte) (json.RawMessage, error) {
	b, err := c.do(ctx, method, path, body)
	if err != nil {
		return nil, err
	}
	return c.scrub(b), nil
}

func (c *Client) do(ctx context.Context, method, path string, body []byte) ([]byte, error) {
	b, err := upstream.DoJSON(ctx, c.http, method, c.base+path, map[string]string{
		"X-Plex-Token": c.token,
		"Accept":       "application/json",
	}, body)
	if err != nil {
		return nil, fmt.Errorf("plex: %w", err)
	}
	return b, nil
}

func dropSecretSettings(b []byte) ([]byte, error) {
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		return b, nil
	}
	mc, _ := doc["MediaContainer"].(map[string]any)
	if mc == nil {
		return b, nil
	}
	settings, _ := mc["Setting"].([]any)
	kept := make([]any, 0, len(settings))
	for _, item := range settings {
		row, _ := item.(map[string]any)
		id, _ := row["id"].(string)
		if redact.SecretField(id) {
			continue
		}
		kept = append(kept, row)
	}
	mc["Setting"] = kept
	return json.Marshal(doc)
}
