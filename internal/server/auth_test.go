package server

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"

	"github.com/SystemFiles/skycast-media/internal/config"
	"github.com/SystemFiles/skycast-media/internal/oauthtest"
)

func oauthConfig(issuer string) config.Config {
	return config.Config{
		OAuth: config.OAuth{
			Issuer:         issuer,
			Resource:       oauthtest.Resource,
			RequiredGroup:  oauthtest.Group,
			RequiredScopes: []string{config.DefaultOAuthScope},
		},
	}
}

func call(h http.Handler, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

var noContent = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNoContent)
})

func TestOAuthTokens(t *testing.T) {
	idp := oauthtest.New(t)
	h := requireAuth(oauthConfig(idp.Issuer), noContent)
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	with := func(edit func(map[string]any)) string {
		c := idp.Claims()
		edit(c)
		return idp.Sign(t, c)
	}
	cases := []struct {
		name  string
		token string
		want  int
	}{
		{"good token", idp.Token(t), http.StatusNoContent},
		{"no token", "", http.StatusUnauthorized},
		{"garbage", "not-a-jwt", http.StatusUnauthorized},
		{"wrong audience", with(func(c map[string]any) { c["aud"] = []string{"https://other.example.test/mcp"} }), http.StatusUnauthorized},
		{"wrong issuer", with(func(c map[string]any) { c["iss"] = "https://evil.example.test/realms/test" }), http.StatusUnauthorized},
		{"expired", with(func(c map[string]any) { c["exp"] = time.Now().Add(-time.Minute).Unix() }), http.StatusUnauthorized},
		{"id token typ", with(func(c map[string]any) { c["typ"] = "ID" }), http.StatusUnauthorized},
		{"not in group", with(func(c map[string]any) { c["groups"] = []string{"other"} }), http.StatusUnauthorized},
		{"missing scope", with(func(c map[string]any) { c["scope"] = "openid" }), http.StatusForbidden},
		{"wrong signing key", oauthtest.SignWith(t, jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: otherKey, KeyID: "k1"}}, idp.Claims()), http.StatusUnauthorized},
		{"hs256", oauthtest.SignWith(t, jose.SigningKey{Algorithm: jose.HS256, Key: []byte("0123456789abcdef0123456789abcdef")}, idp.Claims()), http.StatusUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := call(h, tc.token)
			if rec.Code != tc.want {
				t.Fatalf("status %d, want %d: %s", rec.Code, tc.want, rec.Body)
			}
		})
	}
}

func TestOAuthChallenge(t *testing.T) {
	idp := oauthtest.New(t)
	rec := call(requireAuth(oauthConfig(idp.Issuer), noContent), "")
	got := rec.Header().Get("WWW-Authenticate")
	want := `Bearer resource_metadata="https://skycast-media-mcp.example.test/.well-known/oauth-protected-resource/mcp", scope="mcp:tools"`
	if got != want {
		t.Fatalf("WWW-Authenticate\n got %s\nwant %s", got, want)
	}
}

func TestProtectedResourceMetadata(t *testing.T) {
	idp := oauthtest.New(t)
	cfg := oauthConfig(idp.Issuer)
	for _, path := range []string{prmPath, prmPath + "/mcp"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		protectedResourceMetadata(cfg.OAuth).ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: %d", path, rec.Code)
		}
		var doc struct {
			Resource             string   `json:"resource"`
			AuthorizationServers []string `json:"authorization_servers"`
			ScopesSupported      []string `json:"scopes_supported"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&doc); err != nil {
			t.Fatal(err)
		}
		if doc.Resource != oauthtest.Resource || len(doc.AuthorizationServers) != 1 || doc.AuthorizationServers[0] != idp.Issuer ||
			strings.Join(doc.ScopesSupported, " ") != config.DefaultOAuthScope {
			t.Fatalf("%s: %+v", path, doc)
		}
	}
}
