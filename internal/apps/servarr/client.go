// Package servarr talks to Sonarr, Radarr and Prowlarr.
package servarr

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/SystemFiles/skycast-media/internal/redact"
	"github.com/SystemFiles/skycast-media/internal/upstream"
)

// Client is one Servarr app.
type Client struct {
	Name    string
	base    string
	version string
	key     string
	http    *http.Client
	scrub   func([]byte) []byte
}

// New builds a client. base is the app origin plus its URL base.
func New(name, base, version, key string, timeout time.Duration, scrub func([]byte) []byte) *Client {
	if scrub == nil {
		scrub = func(b []byte) []byte { return b }
	}
	return &Client{
		Name:    name,
		base:    strings.TrimRight(base, "/"),
		version: version,
		key:     key,
		http:    &http.Client{Timeout: timeout},
		scrub:   scrub,
	}
}

// Status returns system status.
func (c *Client) Status(ctx context.Context) (json.RawMessage, error) {
	return c.get(ctx, c.api("/system/status"))
}

// GetConfig returns one config section with secret fields removed.
func (c *Client) GetConfig(ctx context.Context, section string) (json.RawMessage, error) {
	return c.get(ctx, c.api("/config/"+section))
}

// UpdateConfig writes the patch onto the current section. Secret fields in
// the patch are ignored, so the stored API key stays in place.
func (c *Client) UpdateConfig(ctx context.Context, section string, patch map[string]any) (json.RawMessage, error) {
	path := c.api("/config/" + section)
	raw, err := c.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	var current map[string]any
	if err := json.Unmarshal(raw, &current); err != nil {
		return nil, fmt.Errorf("%s config %s: %w", c.Name, section, err)
	}
	for k, v := range patch {
		if redact.SecretField(k) {
			continue
		}
		current[k] = v
	}
	body, err := json.Marshal(current)
	if err != nil {
		return nil, err
	}
	out, err := c.do(ctx, http.MethodPut, path, body)
	if err != nil {
		return nil, err
	}
	return c.scrub(out), nil
}

// List returns a collection.
func (c *Client) List(ctx context.Context, resource string) (json.RawMessage, error) {
	return c.get(ctx, c.api("/"+resource))
}

// Save creates or updates a resource. An id greater than zero updates.
func (c *Client) Save(ctx context.Context, resource string, body map[string]any) (json.RawMessage, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	path := c.api("/" + resource)
	method := http.MethodPost
	if id, ok := asID(body["id"]); ok {
		method = http.MethodPut
		path += "/" + strconv.Itoa(id)
	}
	out, err := c.do(ctx, method, path, b)
	if err != nil {
		return nil, err
	}
	return c.scrub(out), nil
}

// AddRootFolder creates a root folder.
func (c *Client) AddRootFolder(ctx context.Context, path string) (json.RawMessage, error) {
	return c.Save(ctx, "rootfolder", map[string]any{"path": path})
}

// Delete removes a resource by id.
func (c *Client) Delete(ctx context.Context, resource string, id int) error {
	_, err := c.do(ctx, http.MethodDelete, c.api("/"+resource+"/"+strconv.Itoa(id)), nil)
	return err
}

func (c *Client) get(ctx context.Context, path string) (json.RawMessage, error) {
	b, err := c.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	return c.scrub(b), nil
}

func (c *Client) do(ctx context.Context, method, path string, body []byte) ([]byte, error) {
	b, err := upstream.DoJSON(ctx, c.http, method, c.base+path, map[string]string{"X-Api-Key": c.key}, body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", c.Name, err)
	}
	return b, nil
}

func (c *Client) api(path string) string {
	return "/api/" + c.version + path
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

// AllowedSection reports whether section is a config document for this app.
func AllowedSection(app, section string) bool {
	switch app {
	case "sonarr", "radarr":
		switch section {
		case "host", "naming", "mediamanagement", "downloadclient":
			return true
		}
	case "prowlarr":
		return section == "host"
	}
	return false
}
