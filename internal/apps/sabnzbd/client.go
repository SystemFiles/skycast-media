// Package sabnzbd talks to SABnzbd's API.
package sabnzbd

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/SystemFiles/skycast-media/internal/redact"
	"github.com/SystemFiles/skycast-media/internal/upstream"
)

// Client calls one SABnzbd.
type Client struct {
	base  string
	key   string
	http  *http.Client
	scrub func([]byte) []byte
}

// Server is a Usenet server. Password is sent and then dropped from the result.
type Server struct {
	Name        string `json:"name"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	Connections int    `json:"connections"`
	SSL         bool   `json:"ssl"`
	Enable      bool   `json:"enable"`
}

// New builds a client. base includes the /sabnzbd URL base.
func New(base, key string, timeout time.Duration, scrub func([]byte) []byte) *Client {
	if scrub == nil {
		scrub = func(b []byte) []byte { return b }
	}
	return &Client{base: strings.TrimRight(base, "/"), key: key, http: &http.Client{Timeout: timeout}, scrub: scrub}
}

// GetConfig returns the config with secret fields removed.
func (c *Client) GetConfig(ctx context.Context) (json.RawMessage, error) {
	return c.call(ctx, url.Values{"mode": {"get_config"}})
}

// SetConfig sets one flat keyword. API keys cannot be changed here.
func (c *Client) SetConfig(ctx context.Context, section, keyword, value string) (json.RawMessage, error) {
	if section == "servers" || section == "categories" {
		return nil, fmt.Errorf("sabnzbd: section %s has its own tool", section)
	}
	if redact.SecretField(keyword) {
		return nil, fmt.Errorf("sabnzbd: refusing to set %s", keyword)
	}
	return c.call(ctx, url.Values{
		"mode":    {"set_config"},
		"section": {section},
		"keyword": {keyword},
		"value":   {value},
	})
}

// SaveServer creates or updates a Usenet server.
func (c *Client) SaveServer(ctx context.Context, s Server) (json.RawMessage, error) {
	if s.Name == "" || s.Host == "" || s.Port <= 0 {
		return nil, fmt.Errorf("sabnzbd: server name, host and port are required")
	}
	q := url.Values{
		"mode":        {"set_config"},
		"section":     {"servers"},
		"keyword":     {s.Name},
		"host":        {s.Host},
		"port":        {strconv.Itoa(s.Port)},
		"username":    {s.Username},
		"connections": {strconv.Itoa(s.Connections)},
		"ssl":         {bit(s.SSL)},
		"enable":      {bit(s.Enable)},
	}
	if s.Password != "" {
		q.Set("password", s.Password)
	}
	return c.call(ctx, q)
}

// SaveCategory creates or updates a category folder.
func (c *Client) SaveCategory(ctx context.Context, name, dir string) (json.RawMessage, error) {
	if name == "" {
		return nil, fmt.Errorf("sabnzbd: category name is required")
	}
	return c.call(ctx, url.Values{
		"mode":    {"set_config"},
		"section": {"categories"},
		"keyword": {name},
		"dir":     {dir},
	})
}

// DeleteServer removes a Usenet server by name.
func (c *Client) DeleteServer(ctx context.Context, name string) (json.RawMessage, error) {
	if name == "" {
		return nil, fmt.Errorf("sabnzbd: server name is required")
	}
	return c.call(ctx, url.Values{
		"mode":    {"del_config"},
		"section": {"servers"},
		"keyword": {name},
	})
}

func (c *Client) call(ctx context.Context, q url.Values) (json.RawMessage, error) {
	q.Set("output", "json")
	q.Set("apikey", c.key)
	raw := c.base + "/api?" + q.Encode()
	b, err := upstream.DoJSON(ctx, c.http, http.MethodGet, raw, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("sabnzbd: %w", err)
	}
	out := c.scrub(b)
	return out, nil
}

func bit(v bool) string {
	if v {
		return "1"
	}
	return "0"
}
