---
status: accepted
date: 2026-12-18
decision-makers: Ben Sykes
---

# Run Sonarr, Radarr, Prowlarr and SABnzbd from LinuxServer stable images

## Context and Problem Statement

[ADR-0004](0004-media-stack-apps.md) runs those four apps from
`ghcr.io/home-operations` images. That org's containers README says the
Sonarr, Radarr and Prowlarr images publish the develop branch, and
Dependabot opened prerelease updates
([#61](https://github.com/SystemFiles/skycast-media/pull/61),
[#63](https://github.com/SystemFiles/skycast-media/pull/63),
[#65](https://github.com/SystemFiles/skycast-media/pull/65)). Which images
and tags give Dependabot a stable release to follow?

## Decision Drivers

* Dependabot should open updates only for stable releases, never develop,
  nightly or unstable builds
* Pinned version tags, and the same non-root pod settings the stack already uses
* Existing config, ports, URL bases and data paths stay where they are

## Considered Options

* LinuxServer images pinned to bare SemVer tags (`major.minor.patch`)
* LinuxServer images pinned to `version-` tags (`version-major.minor.patch.build`)
* Stay on the home-operations images
* LinuxServer `latest`, `develop`, `nightly` or `unstable` tags

## Decision Outcome

Chosen option: "LinuxServer images pinned to bare SemVer tags", because
each bare `major.minor.patch` tag is a canonical version tag matching
`latest` on ghcr.io, which keeps Dependabot's prerelease filter active.

| App | Image |
| --- | --- |
| Sonarr | `ghcr.io/linuxserver/sonarr:4.0.20` |
| Radarr | `ghcr.io/linuxserver/radarr:7.0.3` |
| Prowlarr | `ghcr.io/linuxserver/prowlarr:3.1.0` |
| SABnzbd | `ghcr.io/linuxserver/sabnzbd:5.2.0` |

Checked on 2026-12-19 against ghcr.io: each pinned tag shares a digest with
`latest`. Develop, nightly, unstable and revision-pinned builds use a
different prefix or suffix (`develop`, `develop-version-…`, `nightly`,
`unstable`, `5.2.0-unstable`, `4.0.20.3014-ls…`). There is no `5.0.0`,
`7.1.1` or `3.2.0`. Sonarr's legacy Mono `5.14` tag is higher than `4.0.20`,
but Dependabot rejects it because `5.14 > latest` (`4.0.20`).

The rest of ADR-0004 still stands and is repeated here so this record is
enough on its own. Plex stays `plexinc/pms-docker`, Seerr stays
`ghcr.io/seerr-team/seerr`, and Recyclarr stays `ghcr.io/recyclarr/recyclarr`.
One namespace, `skycast-media`. Each app is a single-replica Deployment
with `strategy: Recreate`. Plex requests `gpu.intel.com/i915: 1` and
tolerates the GPU node's taint. Deluge, FlareSolverr, Unpackerr, a VPN and
Bazarr stay out. A Plex Pass, a Usenet provider and indexer accounts still
come from outside the repo.

* **Non-root:** pods stay `runAsNonRoot`, uid/gid/fsGroup 1000, all
  capabilities dropped, `allowPrivilegeEscalation: false`. LinuxServer's
  non-root doc says to run `/init` as `--user=1000:1000` with `/run` owned
  by that uid and gid. Kubernetes cannot make that mount: an emptyDir is
  uid 0, and `fsGroup` only changes the group (mode 02775). s6-overlay
  3.2.1.0 exits (`/run belongs to uid 0 instead of 1000`), and
  `S6_YES_I_WANT_A_WORLD_WRITABLE_RUN_BECAUSE_KUBERNETES=1` does not accept
  02775. A world-writable `/run` (01777) gets past preinit, then
  `s6-applyuidgid` fails with `Operation not permitted` because all
  capabilities are dropped. Each container therefore runs the image's own
  non-root service command instead of `/init`. Sonarr, Radarr and Prowlarr
  set `TMPDIR=/tmp`, because the images point it at `/run/<app>-temp` and
  uid 1000 cannot create that directory.
* **\*arr:** ports 8989, 7878 and 9696, `/config`, `/data`, and the
  `SONARR__`, `RADARR__` and `PROWLARR__` variables stay. The images set
  `PGGSSENCMODE=disable` for Postgres on Alpine. The command is `Sonarr`,
  `Radarr` or `Prowlarr` with `-nobrowser -data=/config`.
* **SABnzbd:** port 8080, `/config` (`/config/sabnzbd.ini`), `/data` and
  the incomplete volume stay. The command is `python3` with
  `/app/sabnzbd/SABnzbd.py --config-file /config --server ::`. The config
  volume already holds the API key, host whitelist, `inet_exposure = 4`,
  URL base and download folders. SABnzbd keeps them. The unused
  `SABNZBD__HOST_WHITELIST_ENTRIES` env var and SABnzbd's API-keys secret
  mount are removed (`SABNZBD__API_KEY` stays in `skycast-media-api-keys`
  for Decluttarr). A new empty config volume would not get the Git API key
  or host whitelist.

### Consequences

* Good, because Dependabot only proposes bare SemVer tags that are not
  prereleases and do not exceed `latest`
* Good, because the pods still run non-root with all capabilities dropped
* Good, because the SABnzbd config volume keeps its settings and dead
  home-operations env config is removed
* Bad, because the containers do not run `/init`, so LinuxServer Docker
  mods and custom services do not run
* Bad, because bare `major.minor.patch` tags move on LinuxServer `-lsN`
  OS rebuilds and 4th-segment build hotfixes (Dependabot cannot update
  `-lsN` suffixes because it treats each `-lsN` as a distinct suffix)
* Bad, because SABnzbd no longer rewrites its API key and host whitelist
  from the environment on startup
* Bad, because GHCR has no cooldown publication date, so the weekly
  cooldown cannot delay these image updates

### Confirmation

* `latest` and the pinned bare SemVer tag share a digest on ghcr.io for
  all four apps; `develop` and `unstable` do not.
* Sonarr, Radarr and Prowlarr, started as uid 1000 with all capabilities
  dropped, `TMPDIR=/tmp` and the image's service command, answer
  `/sonarr/ping`, `/radarr/ping` and `/prowlarr/ping`.
* SABnzbd, started the same way with the image's service command, answers
  `/sabnzbd/api?mode=version` on both an existing ini and a fresh `/config`.

## Pros and Cons of the Options

### LinuxServer bare SemVer tags

* Good, because `latest` shares a digest with the canonical bare tag, so
  Dependabot's `prerelease?` check stays enabled and rejects any tag above
  `latest` or with a prerelease suffix/name
* Good, because develop, nightly, unstable and `-lsN` tags have a prefix
  or suffix and are excluded by Dependabot's tag comparison
* Bad, because `/init` cannot run under these Kubernetes pod settings
* Bad, because the tag is mutable across `-lsN` rebuilds and 4th-segment
  hotfixes

### LinuxServer `version-` tags

* Good, because they include the 4th-segment build number for `*arr` apps
* Bad, because Dependabot resolves `latest` to the canonical 3-segment bare
  tag (`4.0.20`), sees `4.0.20.3014 > 4.0.20`, classifies the current tag
  as a prerelease, and disables `remove_prereleases` for Sonarr, Radarr and
  Prowlarr

### Stay on home-operations

* Good, because those images run natively as uid 1000 and apply SABnzbd
  settings from environment variables
* Bad, because Sonarr, Radarr and Prowlarr publish develop builds and
  Dependabot opens prerelease upgrades

### LinuxServer floating or prerelease tags

* Good, because `latest` tracks the current stable build
* Bad, because `latest` is unpinned, and `develop`, `nightly` and
  `unstable` are the prereleases this change avoids

## More Information

* This supersedes [ADR-0004](0004-media-stack-apps.md).
* In `dependabot-core` (`docker/lib/dependabot/docker/tag.rb` and
  `update_checker.rb`), `comparable_to?` requires equal prefix, suffix and
  format, and `find_latest_tag` matches `latest`'s digest against canonical
  bare tags (`name == numeric_version`). Because `4.0.20`, `7.0.3`, `3.1.0`
  and `5.2.0` match `latest`, `prerelease?` is `false` for all four pins
  and `remove_prereleases` rejects both prerelease-named tags and any tag
  comparing higher than `latest` (including Sonarr's legacy `5.14` tag).
* [ADR-0007](0007-configuration-in-code.md) says the home-operations image
  writes the SABnzbd API key and host whitelist on startup. That image is
  no longer used; those values live in `sabnzbd.ini` on the config volume.
