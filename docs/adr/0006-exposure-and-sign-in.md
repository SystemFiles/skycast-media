---
status: accepted
date: 2026-11-28
decision-makers: Ben Sykes
---

# Put Plex and Seerr on the public `apps` Gateway, and the admin apps on the home-only `k8s` Gateway behind oauth2-proxy and Keycloak

## Context and Problem Statement

Family and friends need Plex and Seerr from the internet, over IPv4 and IPv6,
without a VPN ([ADR-0004](0004-media-stack-apps.md)). The admin apps
(Prowlarr, Sonarr, Radarr, SABnzbd) are only for the owner. The platform has a
public `apps` Gateway (`*.apps.sykesdev.ca`, IPv6 and IPv4 through Tayga,
opt-in by the namespace label `kube.sykesdev.ca/exposure: public`), a
home-only `k8s` Gateway (`*.k8s.sykesdev.ca`), a tailnet route to the home
network, and Keycloak with oauth2-proxy for apps with no login of their own
(platform ADRs 0049–0051, 0053). Plex can't use Keycloak; it signs users in
through plex.tv. How is each app reached, and who signs in where?

## Decision Drivers

* Remote viewers connect directly, not through Plex's bandwidth-capped relay
* Nothing admin-facing on the internet
* One sign-in for the owner across admin apps, using the existing Keycloak
* Follow the platform's Gateway and DNS contract; no new platform parts

## Considered Options

* Plex and Seerr public; admin apps home-only behind one oauth2-proxy
* Plex and Seerr public; admin apps home-only with their built-in logins
* Everything public, with admin apps behind oauth2-proxy
* Plex only through Plex's own Remote Access on port 32400

## Decision Outcome

Chosen option: "Plex and Seerr public; admin apps home-only behind one
oauth2-proxy", because only what viewers use is on the internet, and the
owner signs in once with Keycloak from home or the tailnet.

* **Namespace:** the platform registration labels `skycast-media` with
  `kube.sykesdev.ca/exposure: public`.
* **Plex:** `HTTPRoute` `plex.apps.sykesdev.ca` on `apps`, to port 32400.
  * Plex's Remote Access (port mapping) stays off. "Custom server access
    URLs" is `https://plex.apps.sykesdev.ca:443`, so clients connect through
    the Gateway, over IPv4 or IPv6.
  * "LAN Networks" lists the home ranges, so viewers from outside count as
    remote for quality limits.
  * The route sets no timeouts. Cilium then turns off Envoy's route timeout,
    so long streams aren't cut off.
* **Seerr:** `HTTPRoute` `requests.apps.sykesdev.ca` on `apps`. Users sign in
  with Plex. Only accounts with access to the Plex server can sign in.
* **Admin apps:** one host, `media.k8s.sykesdev.ca`, on `k8s`. One
  oauth2-proxy Deployment routes by path: `/prowlarr`, `/sonarr`, `/radarr`,
  `/sabnzbd`. Each app sets that path as its URL base.
  * oauth2-proxy uses a `KeycloakOIDCClient` `skycast-media` in the
    `sykesdev` realm, added in the platform repo, and allows only the
    `media-admins` group.
  * The *arr apps set `*__AUTH__METHOD=External`, so there's no second
    login. SABnzbd's login stays off, and its `host_whitelist` lists the
    host.
  * Away from home, the owner reaches `media.k8s.sykesdev.ca` over the
    tailnet.
* **App to app:** Sonarr, Radarr, Prowlarr, SABnzbd, Seerr and Plex talk to
  each other over cluster Services with API keys, not through the Gateways.
* Every admin `HTTPRoute` names the `k8s` Gateway in `parentRefs`. Because
  the namespace is public, a route to `apps` would be accepted.

### Consequences

* Good, because viewers connect directly over IPv4 or IPv6, with no relay
  cap and no VPN
* Good, because the admin apps can't be reached from the internet, and need a
  Keycloak sign-in at home too
* Good, because there's one oauth2-proxy, one Keycloak client and one admin
  hostname
* Bad, because a wrong `parentRefs` would publish an admin app, since the
  whole namespace may use `apps`
* Bad, because Plex and Seerr are open to internet scanners and rely on
  plex.tv sign-in
* Bad, because every remote stream goes out over the home upload, WireGuard
  and the Vultr VPS, so it counts against the VPS's monthly transfer
* Bad, because Plex sees viewers as coming from the Gateway. If Plex ignores
  `X-Forwarded-For`, every viewer looks local, and remote quality limits don't
  apply

### Confirmation

* From outside, over IPv4 and IPv6, `https://plex.apps.sykesdev.ca` loads,
  and a Plex app on mobile data plays a title as "Remote", not "Relay".
* `media.k8s.sykesdev.ca` doesn't resolve to a public IPv4 address and can't
  be reached from outside the home network or tailnet.
* `media.k8s.sykesdev.ca/sonarr` asks for a Keycloak sign-in, and refuses
  users outside `media-admins`.
* `kubectl get httproute -n skycast-media` shows only Plex and Seerr on
  `apps`.

## Pros and Cons of the Options

### Plex and Seerr public; admin apps home-only behind one oauth2-proxy

* Good, because it uses only parts the platform already has
* Bad, because it needs a Keycloak client and a group in the platform repo

### Plex and Seerr public; admin apps home-only with their built-in logins

* Good, because there's no oauth2-proxy
* Bad, because there are four logins to keep, and SABnzbd's is basic

### Everything public, with admin apps behind oauth2-proxy

* Good, because no tailnet is needed away from home
* Bad, because admin apps with full control of downloads are one proxy
  mistake from the internet

### Plex only through Plex's own Remote Access on port 32400

* Good, because it's Plex's default
* Bad, because the platform has no inbound path except the Gateways, so
  remote viewers would fall back to the relay

## More Information

* Platform ADR-0050 (IPv4 via Tayga), ADR-0051 (Gateways),
  ADR-0053 (Keycloak and oauth2-proxy):
  <https://github.com/SystemFiles/sykesdev-platform-infra/tree/main/docs/adr>
* Cilium disables the route timeout when an `HTTPRoute` sets none:
  <https://github.com/cilium/cilium/pull/31514>
* Servarr `AUTH__METHOD`: <https://wiki.servarr.com/sonarr/environment-variables>
