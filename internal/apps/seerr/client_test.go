package seerr

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/SystemFiles/skycast-media/internal/redact"
)

func TestSaveSonarrStripsAPIKeyFromResult(t *testing.T) {
	const key = "seerr-test-key"
	const sonarrKey = "sonarr-test-key-value"
	var method, path, body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != key {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		method, path = r.Method, r.URL.Path
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":3,"name":"TV","hostname":"sonarr","port":8989,"apiKey":"` + sonarrKey + `","useSsl":false,"activeProfileId":1,"activeProfileName":"Any","activeDirectory":"/data/media/tv","is4k":false,"enableSeasonFolders":true,"isDefault":true}`))
	}))
	defer srv.Close()

	c := New(srv.URL, key, time.Second, redact.New([]string{key, sonarrKey}).Apply)
	out, err := c.Save(context.Background(), "sonarr", map[string]any{
		"id": 3, "name": "TV", "hostname": "sonarr", "port": 8989, "apiKey": sonarrKey,
		"useSsl": false, "activeProfileId": 1, "activeProfileName": "Any", "activeDirectory": "/data/media/tv",
		"is4k": false, "enableSeasonFolders": true, "isDefault": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if method != http.MethodPut || path != "/api/v1/settings/sonarr/3" {
		t.Fatalf("%s %s", method, path)
	}
	if !strings.Contains(body, sonarrKey) {
		t.Fatal("api key was not sent upstream")
	}
	if strings.Contains(string(out), sonarrKey) || strings.Contains(string(out), "apiKey") {
		t.Fatalf("result leaked: %s", out)
	}
}

func TestMissingKey(t *testing.T) {
	c := New("http://seerr:5055", "", time.Second, nil)
	if _, err := c.Get(context.Background(), "main"); err == nil || !strings.Contains(err.Error(), "SEERR_API_KEY") {
		t.Fatalf("error = %v", err)
	}
}
