---
status: accepted
date: 2026-12-15
decision-makers: Ben Sykes
---

# Run a public MCP server so Grok Bot can manage app settings

## Context and Problem Statement

Grok Bot should change Sonarr, Radarr, Prowlarr, SABnzbd, Seerr and Plex
settings ([#35](https://github.com/SystemFiles/skycast-media/issues/35)).
Those settings live in each app, not in Git
([ADR-0007](0007-configuration-in-code.md)). The admin UIs are on the
home-only `k8s` Gateway ([ADR-0006](0006-exposure-and-sign-in.md)), which
Grok Bot's connectors cannot reach. How does the bot reach the apps, and
where do the server and its credentials live?

## Decision Drivers

* Grok Bot's connectors can open the public `apps` Gateway and nothing else
* Same sign-in as the OPNsense MCP: the server checks Keycloak access tokens
  itself
* API keys stay in SealedSecrets and never appear in a tool result or in Git
* One release publishes the image and bumps the manifest tag
* No new platform component for DNS or TLS

## Considered Options

* An MCP server in this repo, on the public `apps` Gateway, checking Keycloak
  tokens, calling each app over its cluster Service
* The same server on the home-only `k8s` Gateway
* A separate repository, deployed like opnsense-mcp-server
* Leave the settings in the UIs

## Decision Outcome

Chosen option: "An MCP server in this repo, on the public `apps` Gateway",
because that is the only path Grok Bot can use, and the apps' own API keys
never leave the namespace.

* **Code and image.** Go, the official MCP Go SDK, and streamable HTTP on
  `/mcp`, with `/healthz` and `/readyz`. The image is a static binary on
  `gcr.io/distroless/static-debian12:nonroot`, run as uid 65532 with a
  read-only root filesystem. Release-please publishes
  `ghcr.io/systemfiles/skycast-media-mcp:vX.Y.Z` when it cuts a release.
  `deploy/base/mcp.yaml` carries `x-release-please-version`, so the release
  PR bumps that tag. There is no `latest` tag.
* **Route.** `HTTPRoute` `skycast-media-mcp.apps.sykesdev.ca` on Gateway
  `apps` / `https` in `platform-gateway`. The namespace is already allowed
  to use `apps` ([ADR-0006](0006-exposure-and-sign-in.md)). External-DNS
  publishes the name. The admin UIs stay on `media.k8s.sykesdev.ca`.
* **Auth.** OAuth 2.1 resource server. Issuer
  `https://auth.apps.sykesdev.ca/realms/sykesdev`, resource
  `https://skycast-media-mcp.apps.sykesdev.ca/mcp`, group
  `skycast-media-mcp`, scope `mcp:tools`. Protected Resource Metadata is
  served at `/.well-known/oauth-protected-resource` and
  `/.well-known/oauth-protected-resource/mcp`. The pod starts while Keycloak
  is down; a request fails until the JWKS can be fetched.
* **Config.** Non-secret URLs and OAuth settings are in
  `deploy/base/mcp-config.json`. API keys are env only:
  `SONARR__AUTH__APIKEY`, `RADARR__AUTH__APIKEY`, `PROWLARR__AUTH__APIKEY`
  and `SABNZBD__API_KEY` from `skycast-media-api-keys`, `PLEX_TOKEN` from
  `skycast-media-plex-account` key `token`. `SEERR_API_KEY` is a new
  SealedSecret, `skycast-media-mcp`, sealed by hand. The file schema rejects
  unknown keys, so a secret cannot be committed there. Tool results drop
  credential fields and any known secret value.
* **Tools.** Each app is called on its cluster Service. Host-config updates
  merge onto the current document and ignore API-key fields. Indexer,
  download-client and Seerr writes send the password the caller supplies and
  do not return it.

### Consequences

* Good, because Grok Bot can change app settings without the home gateway
* Good, because a token for another MCP fails the audience check, and a user
  outside `skycast-media-mcp` is refused
* Good, because the image tag moves only in the release PR
* Bad, because the server is on the internet. It relies on Keycloak, the
  audience, and the group
* Bad, because a revoked token works until it expires
* Bad, because the pod has the *arr API keys, the SABnzbd key, the Plex
  account token and, once sealed, the Seerr key
* Bad, because there is no image until the first release PR merges, so the
  Deployment cannot start before that

### Confirmation

* `go test ./...` calls tools against mocked app APIs and checks that API
  keys and passwords are absent from the results and from dial errors.
* `internal/server/auth_test.go` covers a good Keycloak-shaped token, the
  wrong audience, issuer, expiry, algorithm and group, a missing scope, and
  the metadata document.
* `kubectl get httproute -n skycast-media` shows Plex, Seerr and `mcp` on
  `apps`. `media.k8s.sykesdev.ca` is unchanged.
* A release PR changes the image tag in `deploy/base/mcp.yaml` and
  `internal/version/version.go`, and the release workflow pushes the same
  tag to GHCR.

## Pros and Cons of the Options

### MCP in this repo, public, Keycloak, app APIs

* Good, because the route, the image and the keys ship with the apps they
  manage
* Bad, because a management API is reachable from the internet

### Home-only on the `k8s` Gateway

* Good, because it matches where the admin UIs sit
* Bad, because Grok Bot cannot open that gateway

### A separate repository

* Good, because it would match opnsense-mcp-server's layout
* Bad, because the keys and the app URLs already live here, and a second
  repo would need its own Argo CD app

### Leave the settings in the UIs

* Good, because nothing new is exposed
* Bad, because Grok Bot still cannot change them

## More Information

* ADR-0006 still decides how people reach the apps. This ADR adds one public
  route for the bot.
* The OPNsense server's ADRs 0005, 0012, 0013, 0014, 0015 and 0016 are the
  pattern for transport, config, image, release and Keycloak.
* Platform changes, made in sykesdev-platform-infra and not in this repo:
  in `gitops/platform/keycloak/realm/sykesdev.yaml`, add group
  `skycast-media-mcp`, and add an audience mapper on client scope `mcp:tools`
  whose included custom audience is
  `https://skycast-media-mcp.apps.sykesdev.ca/mcp`. Put the bot's user in
  that group. The `grok-bot` client already exists. DNS and the Gateway
  hostname need no change: the namespace may attach to `apps`, and
  External-DNS creates the record from the HTTPRoute.
* Seal `SEERR_API_KEY` into `deploy/production/mcp-seerr-api-key.yaml` the
  same way as the other SealedSecrets. Create the key in Seerr first.
* The release image is built with [ko](https://ko.build) because the
  `skycast-media` runner is not allowed to run buildah. `Dockerfile` is the
  same distroless image for a local docker build.
