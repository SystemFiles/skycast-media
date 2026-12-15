// Package oauthtest runs an in-process stand-in for the Keycloak realm.
package oauthtest

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
)

const (
	Resource = "https://skycast-media-mcp.example.test/mcp"
	Group    = "skycast-media-mcp"
	Scope    = "mcp:tools"
)

// IdP serves the realm JWKS and signs access tokens.
type IdP struct {
	Issuer string
	key    *rsa.PrivateKey
}

// New starts the JWKS server.
func New(t *testing.T) *IdP {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	jwks := jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "k1", Algorithm: "RS256", Use: "sig"}}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /realms/test/protocol/openid-connect/certs", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(jwks)
	})
	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	return &IdP{Issuer: ts.URL + "/realms/test", key: key}
}

// Claims returns a valid access-token payload.
func (p *IdP) Claims() map[string]any {
	now := time.Now()
	return map[string]any{
		"iss":    p.Issuer,
		"sub":    "user-1",
		"aud":    []string{Resource, "account"},
		"azp":    "grok-bot",
		"typ":    "Bearer",
		"scope":  "openid " + Scope,
		"groups": []string{Group},
		"iat":    now.Unix(),
		"exp":    now.Add(5 * time.Minute).Unix(),
	}
}

// Sign signs claims with the realm key.
func (p *IdP) Sign(t *testing.T, claims map[string]any) string {
	t.Helper()
	return SignWith(t, jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: p.key, KeyID: "k1"}}, claims)
}

// Token is a valid signed access token.
func (p *IdP) Token(t *testing.T) string {
	t.Helper()
	return p.Sign(t, p.Claims())
}

// SignWith signs claims with any key.
func SignWith(t *testing.T, key jose.SigningKey, claims map[string]any) string {
	t.Helper()
	signer, err := jose.NewSigner(key, (&jose.SignerOptions{}).WithType("JWT"))
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	jws, err := signer.Sign(payload)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := jws.CompactSerialize()
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
