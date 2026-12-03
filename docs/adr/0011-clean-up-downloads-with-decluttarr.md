---
status: accepted
date: 2026-12-02
decision-makers: Ben Sykes
---

# Clean up failed and stuck downloads with Decluttarr

## Context and Problem Statement

On Nov 30, season packs failed in SABnzbd, but Sonarr had no grab record for
them because its sends had timed out. Sonarr logged "Download wasn't grabbed
by Sonarr, skipping" and never blocklisted or searched again
([#40](https://github.com/SystemFiles/skycast-media/issues/40)).
[ADR-0010](0010-sabnzbd-incomplete-on-local-volume.md) fixed the timeouts,
but Sonarr and Radarr still leave some downloads in the queue for a person to
remove: failed imports, missing files, and downloads for media that was
deleted or unmonitored. What removes them?

## Decision Drivers

* No sign-in other than oauth2-proxy and Keycloak ([ADR-0006](0006-exposure-and-sign-in.md))
* Settings in Git, with no new UI-only step ([ADR-0007](0007-configuration-in-code.md))
* Fewest new parts: volumes, databases, routes
* Works with SABnzbd, not only torrent clients
* Runs as non-root

## Considered Options

* Decluttarr
* Cleanuparr
* Swaparr
* Sonarr and Radarr's own failed download handling only

## Decision Outcome

Chosen option: "Decluttarr", because it has no UI to sign in to, reads all
its settings from a file in Git, and needs no volume or database.

* **Deployment `decluttarr`:** `ghcr.io/manimatter/decluttarr`, exact tag,
  UID 1000, no Service or route.
* **ConfigMap `decluttarr`:** `config.yaml` with Sonarr, Radarr and SABnzbd.
  API keys come from `skycast-media-api-keys` through `!ENV`.
* **Jobs:** remove failed downloads, failed imports, slow downloads,
  orphans, unmonitored and missing-files downloads. Everything else off.
* **Rollout:** start with `test_run: true`, which logs what it would remove
  without removing it. Turn it off in a later PR, once the logs look right.

### Consequences

* Good, because there's no login, volume, database or route to add
* Good, because it asks Sonarr and Radarr for queue items they didn't grab
  (`includeUnknownSeriesItems`), so it may catch jobs like the Nov 30 packs
* Good, because removed failed and slow downloads are blocklisted, so Sonarr
  and Radarr search again when their "Redownload Failed" setting is on (the
  default)
* Bad, because no malware blocker: its bad-files job works only with
  qBittorrent
* Bad, because strikes for slow downloads are held in memory and reset on a
  pod restart
* Bad, because removing unmonitored downloads can hit a multi-season pack
  with some seasons unmonitored. Its only guard is a qBittorrent tag
* Bad, because it only publishes tags, not GitHub releases, so updates are
  harder to follow

### Confirmation

* The pod runs as UID 1000 and logs a run every 10 minutes with no errors.
* In `test_run`, its logs list only downloads a person would remove.
* After `test_run` is off, a download SABnzbd marks Failed leaves the
  Sonarr or Radarr queue, is blocklisted, and is searched again with no one
  stepping in.

## Pros and Cons of the Options

### Decluttarr

<https://github.com/ManiMatter/decluttarr>: about 910 stars, GPL-3.0, last
pushed 2026-11-14.

* Good, because config is one YAML file or environment variables, with a
  dry-run mode
* Good, because it supports SABnzbd for measuring slow downloads
* Bad, because its default image runs as root. The app needs no root, but
  UID 1000 isn't documented

### Cleanuparr

<https://github.com/Cleanuparr/Cleanuparr>: about 2,760 stars, GPL-3.0,
v2.11.3 on 2026-11-29.

* Good, because it removes SABnzbd jobs that fail, and has a malware blocker
* Bad, because it has its own login. Behind oauth2-proxy, it must skip
  sign-in for trusted IP ranges, so any pod in the pod network gets in
  unless a NetworkPolicy limits it to oauth2-proxy
* Bad, because settings are UI-only and stored in its database: a Postgres
  database, a `/config` volume for its keys, and new UI steps

### Swaparr

<https://github.com/ThijmenGThN/swaparr>: about 390 stars, 0.12.0 on
2026-02-23.

* Good, because it has no UI and is set with environment variables
* Bad, because it only removes slow or stalled downloads, not failed ones
* Bad, because it's built around torrents

### Sonarr and Radarr's own failed download handling only

* Good, because there's nothing new to run
* Bad, because failed imports, missing files, orphans and untracked jobs
  stay in the queue until a person removes them

## More Information

* Decluttarr jobs: <https://github.com/ManiMatter/decluttarr#jobs>
* Cleanuparr sign-in settings: <https://github.com/Cleanuparr/Cleanuparr/blob/main/docs/docs/configuration/general/index.mdx>
