package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFileEnvFlagPrecedenceAndSecretRejection(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	body := `{
	  "listen": ":9090",
	  "log_level": "debug",
	  "timeout": "5s",
	  "apps": {
	    "sonarr": {"url": "http://file-sonarr:8989"},
	    "radarr": {"url": "http://file-radarr:7878"},
	    "prowlarr": {"url": "http://file-prowlarr:9696"},
	    "sabnzbd": {"url": "http://file-sabnzbd:8080"},
	    "seerr": {"url": "http://file-seerr:5055"},
	    "plex": {"url": "http://file-plex:32400"}
	  },
	  "oauth": {
	    "issuer": "https://auth.example.test/realms/test",
	    "resource": "https://mcp.example.test/mcp",
	    "required_group": "from-file"
	  }
	}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SONARR_URL", "http://env-sonarr:8989")
	t.Setenv("SONARR__AUTH__APIKEY", "sonarr-test-key")
	t.Setenv("RADARR__AUTH__APIKEY", "radarr-test-key")
	t.Setenv("PROWLARR__AUTH__APIKEY", "prowlarr-test-key")
	t.Setenv("SABNZBD__API_KEY", "sabnzbd-test-key")
	t.Setenv("PLEX_TOKEN", "plex-test-token")
	t.Setenv("MCP_OAUTH_REQUIRED_GROUP", "from-env")
	t.Setenv("LISTEN", "")

	cfg, err := Load([]string{"--config", path, "--listen", ":7070", "--timeout", "9s"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Listen != ":7070" || cfg.Timeout != 9*time.Second {
		t.Fatalf("flags did not win: %+v", cfg)
	}
	if cfg.LogLevel.String() != "DEBUG" {
		t.Fatalf("log level %s", cfg.LogLevel)
	}
	if cfg.Apps.Sonarr.URL != "http://env-sonarr:8989" || cfg.Apps.Radarr.URL != "http://file-radarr:7878" {
		t.Fatalf("url precedence: sonarr %s radarr %s", cfg.Apps.Sonarr.URL, cfg.Apps.Radarr.URL)
	}
	if cfg.Apps.Sonarr.APIKey != "sonarr-test-key" || cfg.OAuth.RequiredGroup != "from-env" {
		t.Fatalf("env overlay: %+v", cfg)
	}
	if cfg.OAuth.RequiredScopes[0] != DefaultOAuthScope {
		t.Fatalf("scopes %+v", cfg.OAuth.RequiredScopes)
	}
}

func TestFileRejectsSecretKeys(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{"api_key":"nope"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load([]string{"--config", path, "--insecure-no-auth"}); err == nil {
		t.Fatal("accepted a secret field in the config file")
	}
}

func TestMissingKeyAndInsecure(t *testing.T) {
	t.Setenv("SONARR_URL", "http://sonarr:8989")
	t.Setenv("RADARR_URL", "http://radarr:7878")
	t.Setenv("PROWLARR_URL", "http://prowlarr:9696")
	t.Setenv("SABNZBD_URL", "http://sabnzbd:8080")
	t.Setenv("SEERR_URL", "http://seerr:5055")
	t.Setenv("PLEX_URL", "http://plex:32400")
	t.Setenv("SONARR__AUTH__APIKEY", "sonarr-test-key")
	t.Setenv("RADARR__AUTH__APIKEY", "radarr-test-key")
	t.Setenv("PROWLARR__AUTH__APIKEY", "prowlarr-test-key")
	t.Setenv("SABNZBD__API_KEY", "sabnzbd-test-key")
	t.Setenv("PLEX_TOKEN", "plex-test-token")
	if _, err := Load(nil); err == nil {
		t.Fatal("oauth issuer was not required")
	}
	cfg, err := Load([]string{"--insecure-no-auth"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Apps.Seerr.APIKey != "" || !cfg.InsecureNoAuth {
		t.Fatalf("%+v", cfg)
	}
}

func TestDeployedConfig(t *testing.T) {
	t.Setenv("SONARR__AUTH__APIKEY", "sonarr-test-key")
	t.Setenv("RADARR__AUTH__APIKEY", "radarr-test-key")
	t.Setenv("PROWLARR__AUTH__APIKEY", "prowlarr-test-key")
	t.Setenv("SABNZBD__API_KEY", "sabnzbd-test-key")
	t.Setenv("PLEX_TOKEN", "plex-test-token")
	cfg, err := Load([]string{"--config", "../../deploy/base/mcp-config.json"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.OAuth.Issuer != "https://auth.apps.sykesdev.ca/realms/sykesdev" ||
		cfg.OAuth.Resource != "https://skycast-media-mcp.apps.sykesdev.ca/mcp" ||
		cfg.OAuth.RequiredGroup != "skycast-media-mcp" ||
		cfg.Apps.Sonarr.URL == "" || cfg.Apps.Plex.URL == "" {
		t.Fatalf("%+v", cfg)
	}
}

func TestQueryInURLRejected(t *testing.T) {
	t.Setenv("SONARR_URL", "http://sonarr:8989?apikey=sonarr-test-key")
	t.Setenv("RADARR_URL", "http://radarr:7878")
	t.Setenv("PROWLARR_URL", "http://prowlarr:9696")
	t.Setenv("SABNZBD_URL", "http://sabnzbd:8080")
	t.Setenv("SEERR_URL", "http://seerr:5055")
	t.Setenv("PLEX_URL", "http://plex:32400")
	t.Setenv("SONARR__AUTH__APIKEY", "sonarr-test-key")
	t.Setenv("RADARR__AUTH__APIKEY", "radarr-test-key")
	t.Setenv("PROWLARR__AUTH__APIKEY", "prowlarr-test-key")
	t.Setenv("SABNZBD__API_KEY", "sabnzbd-test-key")
	t.Setenv("PLEX_TOKEN", "plex-test-token")
	if _, err := Load([]string{"--insecure-no-auth"}); err == nil {
		t.Fatal("accepted an api key in a URL")
	}
}
