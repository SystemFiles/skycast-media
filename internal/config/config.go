// Package config loads process settings from defaults, an optional JSON file,
// environment variables, and flags. Flags win when they are set. API keys and
// the Plex token are read only from the environment.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/url"
	"os"
	"strings"
	"time"
)

const DefaultOAuthScope = "mcp:tools"

// Config is the resolved process configuration.
type Config struct {
	Listen         string
	LogLevel       slog.Level
	Stdio          bool
	InsecureNoAuth bool
	ConfigPath     string
	Timeout        time.Duration

	Apps  Apps
	OAuth OAuth
}

// Apps holds one upstream per media app. APIKey is empty for Seerr until
// SEERR_API_KEY is sealed.
type Apps struct {
	Sonarr   App
	Radarr   App
	Prowlarr App
	SABnzbd  App
	Seerr    App
	Plex     App
}

// App is one upstream base URL and its credential.
type App struct {
	URL    string
	APIKey string
}

// OAuth configures /mcp as a resource server. It is on when Issuer is set.
type OAuth struct {
	Issuer         string
	Resource       string
	RequiredGroup  string
	RequiredScopes []string
}

// Enabled reports whether Keycloak tokens are required on /mcp.
func (o OAuth) Enabled() bool { return o.Issuer != "" }

// SecretValues returns credentials the scrubber must keep out of tool output.
func (c Config) SecretValues() []string {
	return []string{
		c.Apps.Sonarr.APIKey,
		c.Apps.Radarr.APIKey,
		c.Apps.Prowlarr.APIKey,
		c.Apps.SABnzbd.APIKey,
		c.Apps.Seerr.APIKey,
		c.Apps.Plex.APIKey,
	}
}

type fileConfig struct {
	Listen   string `json:"listen"`
	LogLevel string `json:"log_level"`
	Timeout  string `json:"timeout"`
	Apps     struct {
		Sonarr   fileApp `json:"sonarr"`
		Radarr   fileApp `json:"radarr"`
		Prowlarr fileApp `json:"prowlarr"`
		SABnzbd  fileApp `json:"sabnzbd"`
		Seerr    fileApp `json:"seerr"`
		Plex     fileApp `json:"plex"`
	} `json:"apps"`
	OAuth struct {
		Issuer         string   `json:"issuer"`
		Resource       string   `json:"resource"`
		RequiredGroup  string   `json:"required_group"`
		RequiredScopes []string `json:"required_scopes"`
	} `json:"oauth"`
}

type fileApp struct {
	URL string `json:"url"`
}

// Load resolves configuration. args is the process argument list without argv[0].
func Load(args []string) (Config, error) {
	fs := flag.NewFlagSet("skycast-media-mcp", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	configPath := fs.String("config", "", "JSON config file")
	listen := fs.String("listen", "", "listen address")
	logLevel := fs.String("log-level", "", "debug, info, warn, or error")
	timeout := fs.String("timeout", "", "upstream request timeout")
	stdio := fs.Bool("stdio", false, "serve MCP on stdin/stdout")
	insecure := fs.Bool("insecure-no-auth", false, "serve /mcp without a bearer token")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	visited := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { visited[f.Name] = true })

	cfg := Config{Listen: ":8080", LogLevel: slog.LevelInfo, Timeout: 30 * time.Second}
	path := os.Getenv("CONFIG_PATH")
	if visited["config"] {
		path = *configPath
	}
	cfg.ConfigPath = path
	if path != "" {
		if err := applyFile(&cfg, path); err != nil {
			return Config{}, err
		}
	}
	if err := applyEnv(&cfg); err != nil {
		return Config{}, err
	}
	if err := applyFlags(&cfg, visited, *listen, *logLevel, *timeout, *stdio, *insecure); err != nil {
		return Config{}, err
	}
	if cfg.OAuth.Enabled() && len(cfg.OAuth.RequiredScopes) == 0 {
		cfg.OAuth.RequiredScopes = []string{DefaultOAuthScope}
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func applyFile(cfg *Config, path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("config file: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var f fileConfig
	if err := dec.Decode(&f); err != nil {
		return fmt.Errorf("config file: %w", err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("config file: trailing data")
	}
	if f.Listen != "" {
		cfg.Listen = f.Listen
	}
	if f.LogLevel != "" {
		level, err := parseLevel(f.LogLevel)
		if err != nil {
			return fmt.Errorf("config file log_level: %w", err)
		}
		cfg.LogLevel = level
	}
	if f.Timeout != "" {
		d, err := time.ParseDuration(f.Timeout)
		if err != nil {
			return fmt.Errorf("config file timeout: %w", err)
		}
		cfg.Timeout = d
	}
	setURL(&cfg.Apps.Sonarr.URL, f.Apps.Sonarr.URL)
	setURL(&cfg.Apps.Radarr.URL, f.Apps.Radarr.URL)
	setURL(&cfg.Apps.Prowlarr.URL, f.Apps.Prowlarr.URL)
	setURL(&cfg.Apps.SABnzbd.URL, f.Apps.SABnzbd.URL)
	setURL(&cfg.Apps.Seerr.URL, f.Apps.Seerr.URL)
	setURL(&cfg.Apps.Plex.URL, f.Apps.Plex.URL)
	if f.OAuth.Issuer != "" {
		cfg.OAuth.Issuer = f.OAuth.Issuer
	}
	if f.OAuth.Resource != "" {
		cfg.OAuth.Resource = f.OAuth.Resource
	}
	if f.OAuth.RequiredGroup != "" {
		cfg.OAuth.RequiredGroup = f.OAuth.RequiredGroup
	}
	if len(f.OAuth.RequiredScopes) > 0 {
		cfg.OAuth.RequiredScopes = f.OAuth.RequiredScopes
	}
	return nil
}

func applyEnv(cfg *Config) error {
	if err := setLevel(cfg, os.Getenv("LOG_LEVEL")); err != nil {
		return fmt.Errorf("LOG_LEVEL: %w", err)
	}
	if err := setDuration(&cfg.Timeout, os.Getenv("MCP_TIMEOUT")); err != nil {
		return fmt.Errorf("MCP_TIMEOUT: %w", err)
	}
	if v := os.Getenv("LISTEN"); v != "" {
		cfg.Listen = v
	}
	if err := setBool(&cfg.Stdio, os.Getenv("MCP_STDIO")); err != nil {
		return fmt.Errorf("MCP_STDIO: %w", err)
	}
	if err := setBool(&cfg.InsecureNoAuth, os.Getenv("MCP_INSECURE_NO_AUTH")); err != nil {
		return fmt.Errorf("MCP_INSECURE_NO_AUTH: %w", err)
	}
	setURL(&cfg.Apps.Sonarr.URL, os.Getenv("SONARR_URL"))
	setURL(&cfg.Apps.Radarr.URL, os.Getenv("RADARR_URL"))
	setURL(&cfg.Apps.Prowlarr.URL, os.Getenv("PROWLARR_URL"))
	setURL(&cfg.Apps.SABnzbd.URL, os.Getenv("SABNZBD_URL"))
	setURL(&cfg.Apps.Seerr.URL, os.Getenv("SEERR_URL"))
	setURL(&cfg.Apps.Plex.URL, os.Getenv("PLEX_URL"))
	cfg.Apps.Sonarr.APIKey = os.Getenv("SONARR__AUTH__APIKEY")
	cfg.Apps.Radarr.APIKey = os.Getenv("RADARR__AUTH__APIKEY")
	cfg.Apps.Prowlarr.APIKey = os.Getenv("PROWLARR__AUTH__APIKEY")
	cfg.Apps.SABnzbd.APIKey = os.Getenv("SABNZBD__API_KEY")
	cfg.Apps.Seerr.APIKey = os.Getenv("SEERR_API_KEY")
	cfg.Apps.Plex.APIKey = os.Getenv("PLEX_TOKEN")
	if v := os.Getenv("MCP_OAUTH_ISSUER"); v != "" {
		cfg.OAuth.Issuer = v
	}
	if v := os.Getenv("MCP_OAUTH_RESOURCE"); v != "" {
		cfg.OAuth.Resource = v
	}
	if v := os.Getenv("MCP_OAUTH_REQUIRED_GROUP"); v != "" {
		cfg.OAuth.RequiredGroup = v
	}
	return nil
}

func applyFlags(cfg *Config, visited map[string]bool, listen, logLevel, timeout string, stdio, insecure bool) error {
	if visited["listen"] {
		cfg.Listen = listen
	}
	if visited["log-level"] {
		if err := setLevel(cfg, logLevel); err != nil {
			return fmt.Errorf("--log-level: %w", err)
		}
	}
	if visited["timeout"] {
		if err := setDuration(&cfg.Timeout, timeout); err != nil {
			return fmt.Errorf("--timeout: %w", err)
		}
	}
	if visited["stdio"] {
		cfg.Stdio = stdio
	}
	if visited["insecure-no-auth"] {
		cfg.InsecureNoAuth = insecure
	}
	return nil
}

func (c Config) validate() error {
	if !c.Stdio {
		if _, _, err := net.SplitHostPort(c.Listen); err != nil {
			return fmt.Errorf("LISTEN: %w", err)
		}
	}
	if c.Timeout <= 0 {
		return errors.New("MCP_TIMEOUT: must be > 0")
	}
	apps := []struct {
		name string
		app  App
		key  string
		need bool
	}{
		{"sonarr", c.Apps.Sonarr, "SONARR__AUTH__APIKEY", true},
		{"radarr", c.Apps.Radarr, "RADARR__AUTH__APIKEY", true},
		{"prowlarr", c.Apps.Prowlarr, "PROWLARR__AUTH__APIKEY", true},
		{"sabnzbd", c.Apps.SABnzbd, "SABNZBD__API_KEY", true},
		{"seerr", c.Apps.Seerr, "SEERR_API_KEY", false},
		{"plex", c.Apps.Plex, "PLEX_TOKEN", true},
	}
	for _, a := range apps {
		if err := checkURL(a.app.URL); err != nil {
			return fmt.Errorf("%s url: %w", a.name, err)
		}
		if a.need && strings.TrimSpace(a.app.APIKey) == "" {
			return fmt.Errorf("%s: required (environment only)", a.key)
		}
	}
	if !c.OAuth.Enabled() {
		if !c.Stdio && !c.InsecureNoAuth {
			return errors.New("MCP_OAUTH_ISSUER: required unless --stdio or --insecure-no-auth is set")
		}
		return nil
	}
	if err := checkOAuthURL(c.OAuth.Issuer); err != nil {
		return fmt.Errorf("MCP_OAUTH_ISSUER: %w", err)
	}
	if strings.HasSuffix(c.OAuth.Issuer, "/") {
		return errors.New("MCP_OAUTH_ISSUER: must not end with /")
	}
	if strings.TrimSpace(c.OAuth.Resource) == "" {
		return errors.New("MCP_OAUTH_RESOURCE: required when MCP_OAUTH_ISSUER is set")
	}
	if err := checkOAuthURL(c.OAuth.Resource); err != nil {
		return fmt.Errorf("MCP_OAUTH_RESOURCE: %w", err)
	}
	if u, _ := url.Parse(c.OAuth.Resource); u.Path != "/mcp" {
		return errors.New("MCP_OAUTH_RESOURCE: path must be /mcp")
	}
	if strings.TrimSpace(c.OAuth.RequiredGroup) == "" {
		return errors.New("MCP_OAUTH_REQUIRED_GROUP: required when MCP_OAUTH_ISSUER is set")
	}
	for _, s := range c.OAuth.RequiredScopes {
		if s == "" || strings.ContainsAny(s, " \t") {
			return fmt.Errorf("oauth scope: invalid %q", s)
		}
	}
	return nil
}

func setURL(dst *string, v string) {
	if v != "" {
		*dst = v
	}
}

func setLevel(cfg *Config, v string) error {
	if v == "" {
		return nil
	}
	level, err := parseLevel(v)
	if err != nil {
		return err
	}
	cfg.LogLevel = level
	return nil
}

func setDuration(dst *time.Duration, v string) error {
	if v == "" {
		return nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return err
	}
	*dst = d
	return nil
}

func setBool(dst *bool, v string) error {
	if v == "" {
		return nil
	}
	b, err := parseBool(v)
	if err != nil {
		return err
	}
	*dst = b
	return nil
}

func checkURL(raw string) error {
	if strings.TrimSpace(raw) == "" {
		return errors.New("required")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return errors.New("scheme must be http or https")
	}
	if u.Host == "" {
		return errors.New("host is required")
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("must not include userinfo, a query, or a fragment")
	}
	return nil
}

func checkOAuthURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("must be an https URL with a host and no userinfo, query, or fragment")
	}
	switch u.Scheme {
	case "https":
		return nil
	case "http":
		host := u.Hostname()
		if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
			return errors.New("must use https (http only on loopback)")
		}
		return nil
	default:
		return errors.New("must use https")
	}
}

func parseBool(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "t", "true", "y", "yes", "on":
		return true, nil
	case "0", "f", "false", "n", "no", "off":
		return false, nil
	default:
		return false, fmt.Errorf("invalid boolean %q", s)
	}
}

func parseLevel(s string) (slog.Level, error) {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("invalid log level %q", s)
	}
}
