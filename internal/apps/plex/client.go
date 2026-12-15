// Package plex talks to a Plex Media Server through jrudio/go-plex-client.
// Preference reads and writes stay here: that library has no preference API.
package plex

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	plexapi "github.com/jrudio/go-plex-client/v2"

	"github.com/SystemFiles/skycast-media/internal/redact"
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
	api   *plexapi.Plex
	scrub func([]byte) []byte
}

// New builds a client. token is the Plex account or server token.
func New(base, token string, timeout time.Duration, scrub func([]byte) []byte) *Client {
	if scrub == nil {
		scrub = func(b []byte) []byte { return b }
	}
	api, err := plexapi.New(strings.TrimRight(base, "/"), token)
	if err != nil {
		api = &plexapi.Plex{URL: strings.TrimRight(base, "/"), Token: token, Headers: plexapi.DefaultHeaders()}
	}
	api.HTTPClient.Timeout = timeout
	return &Client{api: api, scrub: scrub}
}

// Libraries lists library sections.
func (c *Client) Libraries(ctx context.Context) (json.RawMessage, error) {
	_ = ctx
	libs, err := c.api.GetLibraries()
	return c.done(libs, err)
}

// AddLibrary creates a movie or show library at path.
func (c *Client) AddLibrary(ctx context.Context, name, kind, path string) (json.RawMessage, error) {
	_ = ctx
	params := plexapi.CreateLibraryParams{Name: name, Location: path, Language: "en-US"}
	switch kind {
	case "movie":
		params.LibraryType = "movie"
		params.Agent = "tv.plex.agents.movie"
		params.Scanner = "Plex Movie"
	case "show":
		params.LibraryType = "show"
		params.Agent = "tv.plex.agents.series"
		params.Scanner = "Plex TV Series"
	default:
		return nil, fmt.Errorf("plex: library type must be movie or show")
	}
	if err := c.api.CreateLibrary(params); err != nil {
		return nil, c.scrubErr(err)
	}
	return c.scrub([]byte(`{"created":true}`)), nil
}

// Preferences returns preference entries whose ids are not credentials.
func (c *Client) Preferences(ctx context.Context) (json.RawMessage, error) {
	b, err := c.pref(ctx, http.MethodGet, "/:/prefs", nil)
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
	if _, err := c.pref(ctx, http.MethodPut, "/:/prefs?"+q.Encode(), nil); err != nil {
		return nil, err
	}
	return c.scrub([]byte(fmt.Sprintf(`{"key":%q,"value":%q}`, key, value))), nil
}

// pref is the preference call go-plex-client does not wrap. The token stays
// in the header the library uses for every other call.
func (c *Client) pref(ctx context.Context, method, path string, body io.Reader) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.api.URL+path, body)
	if err != nil {
		return nil, errors.New("plex: bad request url")
	}
	req.Header.Set("Accept", c.api.Headers.Accept)
	req.Header.Set("X-Plex-Token", c.api.Token)
	resp, err := c.api.HTTPClient.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			return nil, fmt.Errorf("plex: %s", ue.Err.Error())
		}
		return nil, errors.New("plex: request failed")
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, errors.New("plex: read response")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("plex: %s %s: %d", method, req.URL.Path, resp.StatusCode)
	}
	return b, nil
}

func (c *Client) done(v any, err error) (json.RawMessage, error) {
	if err != nil {
		return nil, c.scrubErr(err)
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return c.scrub(b), nil
}

func (c *Client) scrubErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s", c.scrub([]byte(err.Error())))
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
