package sabnzbd

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/SystemFiles/skycast-media/internal/redact"
)

func TestGetConfigAndSaveServerHideSecrets(t *testing.T) {
	const key = "sabnzbd-test-key"
	const password = "usenet-password"
	var got urlParts
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("apikey") != key {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		switch r.URL.Query().Get("mode") {
		case "get_config":
			_, _ = w.Write([]byte(`{"config":{"misc":{"api_key":"` + key + `","host_whitelist":"sabnzbd"},"servers":[{"name":"usenet","password":"` + password + `"}]}}`))
		case "set_config":
			got = urlParts{
				section:  r.URL.Query().Get("section"),
				keyword:  r.URL.Query().Get("keyword"),
				host:     r.URL.Query().Get("host"),
				password: r.URL.Query().Get("password"),
			}
			_, _ = w.Write([]byte(`{"config":{"servers":[{"name":"usenet","password":"` + password + `"}]}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := New(srv.URL+"/sabnzbd", key, time.Second, redact.New([]string{key, password}).Apply)
	cfg, err := c.GetConfig(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(cfg), key) || strings.Contains(string(cfg), password) || strings.Contains(string(cfg), "api_key") {
		t.Fatalf("config leaked: %s", cfg)
	}
	saved, err := c.SaveServer(context.Background(), Server{
		Name: "usenet", Host: "news.example", Port: 563, Username: "u", Password: password, Connections: 20, SSL: true, Enable: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(saved), password) || strings.Contains(string(saved), key) {
		t.Fatalf("save leaked: %s", saved)
	}
	if got.section != "servers" || got.keyword != "usenet" || got.host != "news.example" || got.password != password {
		t.Fatalf("upstream query = %+v", got)
	}

	_, err = c.SetConfig(context.Background(), "misc", "api_key", "new")
	if err == nil {
		t.Fatal("set api_key was allowed")
	}
}

func TestDialErrorOmitsAPIKey(t *testing.T) {
	c := New("http://127.0.0.1:1/sabnzbd", "sabnzbd-test-key", 200*time.Millisecond, nil)
	_, err := c.GetConfig(context.Background())
	if err == nil || strings.Contains(err.Error(), "sabnzbd-test-key") {
		t.Fatalf("error = %v", err)
	}
}

type urlParts struct {
	section, keyword, host, password string
}
