---
status: superseded by ADR-0012
date: 2026-11-28
decision-makers: Ben Sykes
---

# Run Plex, Seerr, Prowlarr, Sonarr, Radarr, SABnzbd and Recyclarr as the media stack, with Usenet as the only download source

## Context and Problem Statement

This repo deploys a media server to the sykesdev platform as the app
`skycast-media` ([#2](https://github.com/SystemFiles/skycast-media/issues/2)).
Family and friends stream from the internet on their own TVs and phones,
with no VPN. Downloads come from Usenet. The old Compose stack, which
[#1](https://github.com/SystemFiles/skycast-media/pull/1) ports to kind, runs
Jellyfin, Jellyseerr, Deluge (torrents), FlareSolverr and Bazarr. Which apps
make up the stack?

## Decision Drivers

* Remote viewers sign in without accounts we run, and connect without a VPN
* Polished apps on smart TVs, streaming sticks, consoles and phones
* Hardware transcoding that needs little tuning
* Usenet, not torrents
* Fewest apps that cover search, download, import and requests
* Fits the platform's app rules: no privileged pods, exact image tags,
  SealedSecrets

## Considered Options

* Plex, Seerr, Prowlarr, Sonarr, Radarr, SABnzbd, Recyclarr
* The same, with Jellyfin instead of Plex
* The same, with NZBGet instead of SABnzbd
* Keep the Compose stack: Jellyfin, Jellyseerr, Deluge, FlareSolverr, Bazarr

## Decision Outcome

Chosen option: "Plex, Seerr, Prowlarr, Sonarr, Radarr, SABnzbd, Recyclarr",
because Plex covers remote sign-in, client apps and hardware transcoding with
the least work, and the rest is the smallest set that automates Usenet.

| App | Job | Image |
| --- | --- | --- |
| Plex Media Server | Streams the library. Needs Plex Pass | `plexinc/pms-docker` (official) |
| Seerr | Family and friends request titles, signed in with Plex | `ghcr.io/seerr-team/seerr` |
| Prowlarr | Manages Usenet indexers and syncs them to Sonarr and Radarr | `ghcr.io/home-operations/prowlarr` |
| Sonarr | TV: finds, grabs and imports episodes | `ghcr.io/home-operations/sonarr` |
| Radarr | Movies: the same as Sonarr | `ghcr.io/home-operations/radarr` |
| SABnzbd | Downloads from Usenet over TLS, repairs and unpacks | `ghcr.io/home-operations/sabnzbd` |
| Recyclarr | Applies quality profiles to Sonarr and Radarr from Git (ADR-0007) | `ghcr.io/recyclarr/recyclarr` |

* **Images:** exact tags. The home-operations images run as non-root, which
  fits the `restricted` Pod Security level the namespace warns on.
  LinuxServer images start as root.
* **Workloads:** one namespace, `skycast-media`. Each app, Recyclarr
  included, is a single-replica Deployment with `strategy: Recreate`. Plain
  kustomize under `deploy/`, which the platform registration points at.
* **Placement:** Plex requests `gpu.intel.com/i915: 1` and tolerates the GPU
  node's taint, which places it on the gizmo GPU worker (platform ADR-0055).
  The other apps have no node selector.
* **Left out:** Deluge and FlareSolverr (torrent only; Usenet indexers have
  APIs), Unpackerr (SABnzbd unpacks), a VPN (Usenet runs over TLS to the
  provider), and Bazarr (add later if needed).
* **Needed from outside:** a Plex Pass, a Usenet provider, and one or more
  Usenet indexer accounts. The human buys these.

### Consequences

* Good, because friends sign in with plex.tv accounts and get native apps
* Good, because Seerr gives them one place to ask for titles, with no new
  passwords
* Good, because no download traffic needs a VPN or an inbound port
* Bad, because Plex accounts and sharing live on plex.tv, not in Keycloak.
  Plex can't use our own sign-in
* Bad, because Plex Pass, a Usenet provider and indexers are paid
* Bad, because home-operations images are community-built. A slow update
  means switching images
* Bad, because this replaces most of what #1 deploys

### Confirmation

* Every app's pod is Ready in `skycast-media`, and none runs as root except
  Plex. The official Plex image starts as root and then runs the server as
  its `plex` user, so Plex runs as root with no added capabilities.
* A request in Seerr becomes a download in SABnzbd and then a playable title
  in Plex, with no manual step.

## Pros and Cons of the Options

### Plex, Seerr, Prowlarr, Sonarr, Radarr, SABnzbd, Recyclarr

* Good, because Plex handles sign-in and connections through plex.tv, and its
  apps are on nearly every device
* Good, because hardware transcoding is one setting with Plex Pass
* Bad, because Plex is closed source and depends on plex.tv being up

### With Jellyfin instead of Plex

* Good, because it's free and open source, and can use Keycloak through a
  community SSO plugin
* Bad, because we'd run accounts and public login ourselves, TV apps can't do
  SSO (they pair with Quick Connect codes), and transcoding needs more tuning

### With NZBGet instead of SABnzbd

* Good, because it's lighter on CPU
* Bad, because the original project stopped in 2022. A community fork
  continues it, with fewer guides than SABnzbd

### Keep the Compose stack

* Good, because it already runs in #1
* Bad, because it's torrent-based, and needs FlareSolverr and Jellyfin's
  own accounts for remote viewers

## More Information

* Platform ADRs this depends on: NFS volumes (0054), the iGPU worker (0055),
  public `apps` Gateway (0051), CloudNativePG (0052), Keycloak (0053), in
  <https://github.com/SystemFiles/sykesdev-platform-infra/tree/main/docs/adr>.
* Seerr is the merged Overseerr and Jellyseerr project:
  <https://github.com/seerr-team/seerr>.
