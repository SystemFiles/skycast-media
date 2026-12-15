package plex

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/SystemFiles/skycast-media/internal/redact"
)

func TestLibrariesAndPreferencesHideToken(t *testing.T) {
	const token = "plex-test-token-value"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Plex-Token") != token {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		if strings.Contains(r.URL.RawQuery, "X-Plex-Token") || strings.Contains(r.URL.RawQuery, token) {
			t.Errorf("token in query: %s", r.URL.RawQuery)
		}
		switch r.URL.Path {
		case "/library/sections":
			if r.Method == http.MethodPost {
				if r.URL.Query().Get("type") != "movie" || r.URL.Query().Get("location") != "/data/media/movies" {
					t.Errorf("query %s", r.URL.RawQuery)
				}
				_, _ = w.Write([]byte(`{"MediaContainer":{"Directory":[{"title":"Movies"}]}}`))
				return
			}
			_, _ = w.Write([]byte(`{"MediaContainer":{"Directory":[{"title":"Movies","key":"1"}]}}`))
		case "/:/prefs":
			_, _ = w.Write([]byte(`{"MediaContainer":{"Setting":[{"id":"FriendlyName","value":"Sky"},{"id":"PlexOnlineToken","value":"` + token + `"}]}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := New(srv.URL, token, time.Second, redact.New([]string{token}).Apply)
	libs, err := c.Libraries(context.Background())
	if err != nil || !strings.Contains(string(libs), "Movies") || strings.Contains(string(libs), token) {
		t.Fatalf("libraries %s %v", libs, err)
	}
	prefs, err := c.Preferences(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(prefs), token) || strings.Contains(string(prefs), "PlexOnlineToken") {
		t.Fatalf("prefs leaked: %s", prefs)
	}
	if !strings.Contains(string(prefs), "FriendlyName") {
		t.Fatalf("prefs %s", prefs)
	}
	if _, err := c.SetPreference(context.Background(), "PlexOnlineToken", "nope"); err == nil {
		t.Fatal("token preference was settable")
	}
	added, err := c.AddLibrary(context.Background(), "Movies", "movie", "/data/media/movies")
	if err != nil || strings.Contains(string(added), token) {
		t.Fatalf("add %s %v", added, err)
	}
}
