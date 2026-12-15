package servarr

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

func TestUpdateConfigKeepsAPIKeyOutOfTheResult(t *testing.T) {
	const key = "sonarr-test-key-value"
	var put string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != key {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		if r.URL.Path != "/sonarr/api/v3/config/host" && r.URL.Path != "/sonarr/api/v3/config/host/1" {
			http.NotFound(w, r)
			return
		}
		if r.Method == http.MethodPut {
			b, _ := io.ReadAll(r.Body)
			put = string(b)
			_, _ = w.Write(b)
			return
		}
		_, _ = w.Write([]byte(`{"id":1,"instanceName":"Sonarr","apiKey":"` + key + `","urlBase":"/sonarr"}`))
	}))
	defer srv.Close()

	c := New("sonarr", srv.URL+"/sonarr", key, time.Second, redact.New([]string{key}).Apply)
	out, err := c.UpdateConfig(context.Background(), "host", map[string]any{
		"instanceName": "TV",
		"apiKey":       "should-not-apply",
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), key) || strings.Contains(string(out), "apiKey") {
		t.Fatalf("tool result leaked the key: %s", out)
	}
	if !strings.Contains(string(out), "TV") {
		t.Fatalf("patch not applied: %s", out)
	}
	if !strings.Contains(put, key) || strings.Contains(put, "should-not-apply") {
		t.Fatalf("upstream body = %s", put)
	}
}

func TestErrorOmitsAPIKey(t *testing.T) {
	c := New("sonarr", "http://127.0.0.1:1/sonarr", "sonarr-test-key-value", 200*time.Millisecond, nil)
	_, err := c.Status(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	if strings.Contains(err.Error(), "sonarr-test-key-value") {
		t.Fatalf("error leaked key: %v", err)
	}
}
