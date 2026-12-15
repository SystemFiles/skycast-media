// Package seerr talks to Seerr through the generated devopsarr client.
package seerr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/devopsarr/seerr-go/seerr"
)

// Client calls Seerr. An empty API key fails the call and leaves the process up.
type Client struct {
	api   *seerr.APIClient
	key   string
	scrub func([]byte) []byte
}

// New builds a client.
func New(base, key string, timeout time.Duration, scrub func([]byte) []byte) *Client {
	if scrub == nil {
		scrub = func(b []byte) []byte { return b }
	}
	cfg := seerr.NewConfiguration()
	cfg.HTTPClient = &http.Client{Timeout: timeout}
	server := cfg.Servers[0].Variables["server"]
	server.DefaultValue = strings.TrimRight(base, "/")
	cfg.Servers[0].Variables["server"] = server
	return &Client{api: seerr.NewAPIClient(cfg), key: key, scrub: scrub}
}

// Get returns one settings document.
func (c *Client) Get(ctx context.Context, part string) (json.RawMessage, error) {
	if err := c.ready(); err != nil {
		return nil, err
	}
	ctx = c.auth(ctx)
	var (
		v    any
		resp *http.Response
		err  error
	)
	switch part {
	case "main":
		v, resp, err = c.api.SettingsAPI.GetMain(ctx).Execute()
	case "sonarr":
		v, resp, err = c.api.SettingsAPI.ListSonarr(ctx).Execute()
	case "radarr":
		v, resp, err = c.api.SettingsAPI.ListRadarr(ctx).Execute()
	case "plex":
		v, resp, err = c.api.SettingsAPI.GetPlex(ctx).Execute()
	default:
		return nil, fmt.Errorf("seerr: unknown settings %q", part)
	}
	return c.finish(v, resp, err)
}

// Save creates or updates a settings document. Sonarr and Radarr use PUT when
// the body has an id.
func (c *Client) Save(ctx context.Context, part string, body map[string]any) (json.RawMessage, error) {
	if err := c.ready(); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	ctx = c.auth(ctx)
	id := asID(body["id"])
	var (
		v    any
		resp *http.Response
	)
	switch part {
	case "main":
		var in seerr.MainSettings
		if err = json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		v, resp, err = c.api.SettingsAPI.CreateMain(ctx).MainSettings(in).Execute()
	case "plex":
		var in seerr.PlexSettings
		if err = json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		v, resp, err = c.api.SettingsAPI.CreatePlex(ctx).PlexSettings(in).Execute()
	case "sonarr":
		var in seerr.SonarrSettings
		if err = json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		if id > 0 {
			v, resp, err = c.api.SettingsAPI.UpdateSonarr(ctx, int32(id)).SonarrSettings(in).Execute()
		} else {
			v, resp, err = c.api.SettingsAPI.CreateSonarr(ctx).SonarrSettings(in).Execute()
		}
	case "radarr":
		var in seerr.RadarrSettings
		if err = json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		if id > 0 {
			v, resp, err = c.api.SettingsAPI.UpdateRadarr(ctx, int32(id)).RadarrSettings(in).Execute()
		} else {
			v, resp, err = c.api.SettingsAPI.CreateRadarr(ctx).RadarrSettings(in).Execute()
		}
	default:
		return nil, fmt.Errorf("seerr: unknown settings %q", part)
	}
	return c.finish(v, resp, err)
}

func (c *Client) finish(v any, resp *http.Response, err error) (json.RawMessage, error) {
	if resp != nil && resp.Body != nil {
		resp.Body.Close()
	}
	if err != nil {
		return nil, fmt.Errorf("seerr: %s", c.scrub([]byte(err.Error())))
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return c.scrub(b), nil
}

func (c *Client) ready() error {
	if strings.TrimSpace(c.key) == "" {
		return errors.New("seerr: SEERR_API_KEY is not set")
	}
	return nil
}

func (c *Client) auth(ctx context.Context) context.Context {
	return context.WithValue(ctx, seerr.ContextAPIKeys, map[string]seerr.APIKey{
		"apiKey": {Key: c.key},
	})
}

func asID(v any) int {
	switch n := v.(type) {
	case float64:
		if n > 0 && n == float64(int(n)) {
			return int(n)
		}
	case int:
		if n > 0 {
			return n
		}
	}
	return 0
}
