---
status: accepted
date: 2026-11-28
decision-makers: Ben Sykes
---

# Configure the stack from Git with environment variables, SealedSecrets and Recyclarr, and list the few UI-only steps

## Context and Problem Statement

Settings should live in Git where the apps allow it. The apps differ:

* The *arr apps read every `config.xml` setting from environment variables
  (`SONARR__AUTH__APIKEY`, `RADARR__POSTGRES__HOST`, ...), but keep indexers,
  download clients, root folders and quality profiles in their database.
* Plex keeps everything in its own `Preferences.xml` and on plex.tv. The
  official image only reads a few first-run variables.
* Seerr keeps its settings in `settings.json`, written by its setup wizard.
* SABnzbd keeps `sabnzbd.ini`. The home-operations image sets its API keys and
  `host_whitelist` from variables.

How much do we put in Git, and how?

## Decision Drivers

* Rebuilding from Git gets as close to working as the apps allow
* No secrets in plain text ([platform ADR-0028](https://github.com/SystemFiles/sykesdev-platform-infra/blob/main/docs/adr/0028-secrets-with-sealed-secrets.md))
* Upstream tools, no bespoke scripts
* Settings the apps don't expose stay in the UI, written down once

## Considered Options

* Environment variables and SealedSecrets, Recyclarr for profiles, and a short
  list of UI steps
* Also manage indexers, download clients and root folders with the OpenTofu
  providers for the *arr apps
* Seed config files from ConfigMaps with init containers
* Configure everything in the UIs

## Decision Outcome

Chosen option: "Environment variables and SealedSecrets, Recyclarr for
profiles, and a short list of UI steps", because it puts every documented
setting in Git with upstream features only, and leaves only a few one-time
steps.

* **ConfigMap `skycast-media-env`:** non-secret variables: time zone, URL
  bases, `*__AUTH__METHOD=External`, `*__LOG__DBENABLED=false`, Postgres host
  and database names, SABnzbd `host_whitelist` entries.
* **SealedSecret `skycast-media-api-keys`:** one API key each for Sonarr,
  Radarr, Prowlarr and SABnzbd, set by `*__AUTH__APIKEY` and
  `SABNZBD__API_KEY`. Fixed keys let the apps be linked once and stay linked.
  Also the key the Recyclarr server requires, `RECYCLARR_API_KEY`.
* **Postgres credentials:** from CloudNativePG's `skycast-media-db-app`
  Secret, through `secretKeyRef`.
* **Recyclarr:** the v9 server as a Deployment, syncing daily on its built-in
  schedule, with `recyclarr.yml` in a ConfigMap. It syncs TRaSH Guides
  quality definitions, quality profiles, custom formats and naming to Sonarr
  and Radarr. UI edits to those are overwritten.
* **Plex bootstrap:** an init container prepares a fresh Plex volume, and
  leaves it alone after that:
  * If `Preferences.xml` doesn't exist, it writes one with
    `IPNetworkType="v6only"` (the cluster is IPv6-only), the custom access
    URL (ADR-0006), `FriendlyName`, local discovery off, an hourly library
    scan and low-priority scans. Later UI changes are kept.
  * If the server isn't claimed, it gets a claim token from plex.tv with the
    owner's account token, from SealedSecret `skycast-media-plex-account`,
    and hands it to the image's `PLEX_CLAIM_FILE`. A claim token lasts
    about 4 minutes, too short to store.
* **UI steps, once, listed in `CONTRIBUTING.md`:**
  * Plex: add libraries, turn on hardware transcoding, set LAN Networks
    (ADR-0006), share with friends.
  * Prowlarr: add indexers and the Usenet credentials, and link Sonarr and
    Radarr. Prowlarr then syncs indexers to both.
  * Sonarr and Radarr: add SABnzbd as the download client and the root
    folders.
  * SABnzbd: add the Usenet provider and its categories.
  * Seerr: run the setup wizard, connecting Plex, Sonarr and Radarr.

### Consequences

* Good, because API keys, database settings, URL bases and quality rules
  come back from Git
* Good, because quality rules follow TRaSH Guides updates without manual
  work
* Bad, because indexers, download clients, root folders, Plex libraries and
  Seerr settings are only in the apps' storage. Losing it means repeating
  the UI steps
* Bad, because Plex's settings live in `Preferences.xml` on its volume, so a
  rebuild from Git restores only the seeded ones and the claim
* Bad, because the sealed plex.tv account token gives full access to the
  owner's Plex account, and cluster admins can read it
* Bad, because Recyclarr overwrites quality profile edits made in the UI

### Confirmation

* After the Sonarr, Radarr and Prowlarr pods are deleted, they come back with
  the same API keys and settings, and stay linked.
* A Recyclarr run logs synced profiles for Sonarr and Radarr, with no errors.
* `grep -ri apikey deploy/` finds only SealedSecrets.

## Pros and Cons of the Options

### Variables, SealedSecrets, Recyclarr, a short list of UI steps

* Good, because every piece is an upstream feature
* Bad, because a few settings stay outside Git

### Also manage the rest with the OpenTofu providers for the *arr apps

The devopsarr providers manage indexers, download clients and root folders.

* Good, because nearly all *arr settings would be in Git
* Bad, because it needs OpenTofu state, a runner with API access to the
  apps, and a second apply path beside Argo CD
* Bad, because community providers can lag app releases

### Seed config files from ConfigMaps with init containers

* Good, because it could cover Plex and Seerr settings
* Bad, because the apps rewrite those files, so Git and the app drift
  apart, and it's bespoke
* Used only to seed a fresh Plex volume, once, because Plex has no
  variables for these settings

### Configure everything in the UIs

* Good, because it's the apps' default
* Bad, because nothing is reproducible, and API keys change on rebuild

## More Information

* Servarr environment variables: <https://wiki.servarr.com/useful-tools>
* Plex first-run variables: <https://github.com/plexinc/pms-docker>
* SABnzbd image variables: <https://github.com/home-operations/containers/blob/main/apps/sabnzbd/entrypoint.sh>
* Recyclarr: <https://recyclarr.dev>. v9 replaced cron runs with a server:
  <https://recyclarr.dev/guide/upgrade-guide/v9.0/>
* Can be revisited with the OpenTofu providers once the stack is stable.
