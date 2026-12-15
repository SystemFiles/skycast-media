package server

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/oauthex"

	"github.com/SystemFiles/skycast-media/internal/config"
)

const (
	prmPath     = "/.well-known/oauth-protected-resource"
	clockSkew   = 30 * time.Second
	jwksTimeout = 10 * time.Second
)

func requireAuth(cfg config.Config, next http.Handler) http.Handler {
	opts := &auth.RequireBearerTokenOptions{}
	if cfg.OAuth.Enabled() {
		opts.ResourceMetadataURL = resourceMetadataURL(cfg.OAuth.Resource)
		opts.Scopes = cfg.OAuth.RequiredScopes
	}
	return auth.RequireBearerToken(newTokenVerifier(cfg), opts)(next)
}

// newTokenVerifier checks Keycloak access tokens locally. go-oidc checks the
// signature, RS256, iss, exp, and that aud contains the resource URL.
func newTokenVerifier(cfg config.Config) auth.TokenVerifier {
	var jwt *oidc.IDTokenVerifier
	if cfg.OAuth.Enabled() {
		ctx := oidc.ClientContext(context.Background(), &http.Client{Timeout: jwksTimeout})
		keys := oidc.NewRemoteKeySet(ctx, cfg.OAuth.Issuer+"/protocol/openid-connect/certs")
		jwt = oidc.NewVerifier(cfg.OAuth.Issuer, keys, &oidc.Config{
			ClientID:             cfg.OAuth.Resource,
			SupportedSigningAlgs: []string{oidc.RS256},
			Now:                  func() time.Time { return time.Now().Add(-clockSkew) },
		})
	}
	return func(ctx context.Context, token string, _ *http.Request) (*auth.TokenInfo, error) {
		if jwt == nil {
			return nil, auth.ErrInvalidToken
		}
		idToken, err := jwt.Verify(ctx, token)
		if err != nil {
			slog.Info("mcp auth rejected", "auth", "oauth", "err", err)
			return nil, auth.ErrInvalidToken
		}
		var claims struct {
			Typ    string   `json:"typ"`
			Azp    string   `json:"azp"`
			Scope  string   `json:"scope"`
			Groups []string `json:"groups"`
		}
		if err := idToken.Claims(&claims); err != nil {
			slog.Info("mcp auth rejected", "auth", "oauth", "err", err)
			return nil, auth.ErrInvalidToken
		}
		if claims.Typ != "Bearer" || idToken.Subject == "" {
			slog.Info("mcp auth rejected", "auth", "oauth", "sub", idToken.Subject, "typ", claims.Typ)
			return nil, auth.ErrInvalidToken
		}
		if !slices.Contains(claims.Groups, cfg.OAuth.RequiredGroup) {
			slog.Info("mcp auth rejected", "auth", "oauth", "sub", idToken.Subject, "azp", claims.Azp, "err", "not in required group")
			return nil, auth.ErrInvalidToken
		}
		slog.Info("mcp auth", "auth", "oauth", "sub", idToken.Subject, "azp", claims.Azp)
		return &auth.TokenInfo{
			UserID:     idToken.Subject,
			Scopes:     strings.Fields(claims.Scope),
			Expiration: idToken.Expiry,
		}, nil
	}
}

func protectedResourceMetadata(o config.OAuth) http.Handler {
	return auth.ProtectedResourceMetadataHandler(&oauthex.ProtectedResourceMetadata{
		Resource:               o.Resource,
		AuthorizationServers:   []string{o.Issuer},
		ScopesSupported:        o.RequiredScopes,
		BearerMethodsSupported: []string{"header"},
		ResourceName:           "skycast-media-mcp",
	})
}

func resourceMetadataURL(resource string) string {
	u, err := url.Parse(resource)
	if err != nil {
		return ""
	}
	return u.Scheme + "://" + u.Host + prmPath + u.Path
}
