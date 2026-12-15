package server_test

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/SystemFiles/skycast-media/internal/config"
	"github.com/SystemFiles/skycast-media/internal/oauthtest"
	"github.com/SystemFiles/skycast-media/internal/server"
	"github.com/SystemFiles/skycast-media/internal/stack"
)

const (
	sonarrKey = "sonarr-test-key-value"
	sabKey    = "sabnzbd-test-key"
	plexToken = "plex-test-token-value"
	seerrKey  = "seerr-test-key-value"
)

func TestToolCallsAgainstMockApps(t *testing.T) {
	idp := oauthtest.New(t)
	appsrv := mockApps(t)
	defer appsrv.Close()

	cfg := config.Config{
		Listen:   ":8080",
		LogLevel: slog.LevelInfo,
		Timeout:  time.Second,
		Apps: config.Apps{
			Sonarr:   config.App{URL: appsrv.URL + "/sonarr", APIKey: sonarrKey},
			Radarr:   config.App{URL: appsrv.URL + "/radarr", APIKey: "radarr-test-key"},
			Prowlarr: config.App{URL: appsrv.URL + "/prowlarr", APIKey: "prowlarr-test-key"},
			SABnzbd:  config.App{URL: appsrv.URL + "/sabnzbd", APIKey: sabKey},
			Seerr:    config.App{URL: appsrv.URL + "/seerr", APIKey: seerrKey},
			Plex:     config.App{URL: appsrv.URL + "/plex", APIKey: plexToken},
		},
		OAuth: config.OAuth{
			Issuer:         idp.Issuer,
			Resource:       oauthtest.Resource,
			RequiredGroup:  oauthtest.Group,
			RequiredScopes: []string{config.DefaultOAuthScope},
		},
	}
	app, err := server.New(cfg, stack.New(cfg))
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(app.Handler)
	defer ts.Close()

	health, err := http.Get(ts.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(health.Body)
	health.Body.Close()
	if health.StatusCode != http.StatusOK || !strings.Contains(string(body), "ok") {
		t.Fatalf("health %d %s", health.StatusCode, body)
	}
	ready, err := http.Get(ts.URL + "/readyz")
	if err != nil {
		t.Fatal(err)
	}
	ready.Body.Close()
	if ready.StatusCode != http.StatusOK {
		t.Fatalf("ready %d", ready.StatusCode)
	}

	meta, err := http.Get(ts.URL + "/.well-known/oauth-protected-resource/mcp")
	if err != nil {
		t.Fatal(err)
	}
	metaBody, _ := io.ReadAll(meta.Body)
	meta.Body.Close()
	if meta.StatusCode != http.StatusOK || !strings.Contains(string(metaBody), oauthtest.Resource) {
		t.Fatalf("metadata %d %s", meta.StatusCode, metaBody)
	}

	token := idp.Token(t)
	unauth := post(t, ts.URL, "", "", initialize)
	unauth.Body.Close()
	if unauth.StatusCode != http.StatusUnauthorized {
		t.Fatalf("mcp without token: %d", unauth.StatusCode)
	}

	initResp := post(t, ts.URL, token, "", initialize)
	defer initResp.Body.Close()
	initBody, _ := io.ReadAll(initResp.Body)
	if initResp.StatusCode != http.StatusOK || !strings.Contains(string(initBody), "skycast-media-mcp") {
		t.Fatalf("initialize %d %s", initResp.StatusCode, initBody)
	}
	sid := initResp.Header.Get("Mcp-Session-Id")
	if sid == "" {
		t.Fatal("missing session id")
	}

	list := post(t, ts.URL, token, sid, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	defer list.Body.Close()
	listBody, _ := io.ReadAll(list.Body)
	if list.StatusCode != http.StatusOK {
		t.Fatalf("tools/list %d %s", list.StatusCode, listBody)
	}
	for _, name := range []string{
		"sonarr_get_config", "sonarr_update_config", "sonarr_add_root_folder", "sonarr_save_downloadclient",
		"radarr_list_quality_profiles", "prowlarr_save_indexer", "prowlarr_save_application",
		"sabnzbd_get_config", "sabnzbd_save_server", "seerr_get_settings", "seerr_save_settings",
		"plex_list_libraries", "plex_add_library", "plex_set_preference",
	} {
		if !strings.Contains(string(listBody), name) {
			t.Fatalf("tools/list missing %s", name)
		}
	}

	call := post(t, ts.URL, token, sid, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"sonarr_get_config","arguments":{"section":"host"}}}`)
	defer call.Body.Close()
	callBody, _ := io.ReadAll(call.Body)
	if call.StatusCode != http.StatusOK || strings.Contains(string(callBody), `"error"`) {
		t.Fatalf("tools/call %d %s", call.StatusCode, callBody)
	}
	if !strings.Contains(string(callBody), `"instanceName"`) || !strings.Contains(string(callBody), "TV") {
		t.Fatalf("call body %s", callBody)
	}
	for _, leak := range []string{sonarrKey, sabKey, plexToken, seerrKey, "apiKey"} {
		if strings.Contains(string(callBody), leak) {
			t.Fatalf("tool result contains %s: %s", leak, callBody)
		}
	}

	sab := post(t, ts.URL, token, sid, `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"sabnzbd_get_config","arguments":{}}}`)
	defer sab.Body.Close()
	sabBody, _ := io.ReadAll(sab.Body)
	if sab.StatusCode != http.StatusOK || strings.Contains(string(sabBody), `"error"`) || strings.Contains(string(sabBody), sabKey) || strings.Contains(string(sabBody), "usenet-password") {
		t.Fatalf("sabnzbd %d %s", sab.StatusCode, sabBody)
	}
	if !strings.Contains(string(sabBody), "sabnzbd") {
		t.Fatalf("sabnzbd body %s", sabBody)
	}
}

func TestListenAndServe(t *testing.T) {
	appsrv := mockApps(t)
	defer appsrv.Close()
	cfg := testConfig(appsrv.URL)
	cfg.InsecureNoAuth = true
	cfg.Listen = "127.0.0.1:0"
	app, err := server.New(cfg, stack.New(cfg))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() { errCh <- app.ListenAndServe(ctx) }()

	deadline := time.Now().Add(2 * time.Second)
	var res *http.Response
	for {
		if time.Now().After(deadline) {
			cancel()
			t.Fatal("server did not accept a connection")
		}
		if addr := app.Addr(); addr != "" {
			res, err = http.Get("http://" + addr + "/healthz")
			if err == nil {
				break
			}
		}
		time.Sleep(15 * time.Millisecond)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || !strings.Contains(string(body), "ok") {
		t.Fatalf("health %d %s", res.StatusCode, body)
	}
	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("shutdown hung")
	}
}

func testConfig(base string) config.Config {
	return config.Config{
		Listen:   ":8080",
		LogLevel: slog.LevelError,
		Timeout:  time.Second,
		Apps: config.Apps{
			Sonarr:   config.App{URL: base + "/sonarr", APIKey: sonarrKey},
			Radarr:   config.App{URL: base + "/radarr", APIKey: "radarr-test-key"},
			Prowlarr: config.App{URL: base + "/prowlarr", APIKey: "prowlarr-test-key"},
			SABnzbd:  config.App{URL: base + "/sabnzbd", APIKey: sabKey},
			Seerr:    config.App{URL: base + "/seerr", APIKey: seerrKey},
			Plex:     config.App{URL: base + "/plex", APIKey: plexToken},
		},
	}
}

func mockApps(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/sonarr/api/v3/config/host"):
			if r.Header.Get("X-Api-Key") != sonarrKey {
				http.Error(w, "no", http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"instanceName":"TV","apiKey":"` + sonarrKey + `","urlBase":"/sonarr"}`))
		case strings.HasPrefix(r.URL.Path, "/sabnzbd/api"):
			if r.URL.Query().Get("apikey") != sabKey {
				http.Error(w, "no", http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"config":{"misc":{"api_key":"` + sabKey + `","host_whitelist":"sabnzbd"},"servers":[{"password":"usenet-password"}]}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

const initialize = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}`

func post(t *testing.T, base, token, session, payload string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, base+"/mcp", bytes.NewBufferString(payload))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if session != "" {
		req.Header.Set("Mcp-Session-Id", session)
		req.Header.Set("MCP-Protocol-Version", "2025-03-26")
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}
