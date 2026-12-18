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
give Dependabot a stable release to follow?

## Decision Drivers

* Dependabot should open updates for stable releases, not develop, nightly
  or unstable builds
* Exact image tags, and the same non-root pod settings the stack already uses
* Existing config, ports, URL bases and data paths stay where they are

## Considered Options

* LinuxServer images pinned to `version-` tags
* Stay on the home-operations images
* LinuxServer `latest`, `develop`, `nightly` or `unstable` tags

## Decision Outcome

Chosen option: "LinuxServer images pinned to `version-` tags", because those
tags are the stable app releases and Dependabot only compares tags with the
same prefix.

| App | Image |
| --- | --- |
| Sonarr | `ghcr.io/linuxserver/sonarr:version-4.0.20.3014` |
| Radarr | `ghcr.io/linuxserver/radarr:version-7.0.3.10918` |
| Prowlarr | `ghcr.io/linuxserver/prowlarr:version-3.1.0.5799` |
| SABnzbd | `ghcr.io/linuxserver/sabnzbd:version-5.2.0` |

Checked on 2026-12-18 against ghcr.io: each pinned tag has the same digest
as `latest`. Develop, nightly and unstable builds are other tags
(`develop`, `develop-version-…`, `nightly`, `nightly-version-…`,
`unstable`, `unstable-version-…`, `5.2.0-unstable`). There is no `version-`
tag for those builds. Older stable releases are also `version-` tags, so
the next stable release is the update Dependabot can open.

The rest of ADR-0004 still stands and is repeated here so this record is
enough on its own. Plex stays `plexinc/pms-docker`, Seerr stays
`ghcr.io/seerr-team/seerr`, and Recyclarr stays `ghcr.io/recyclarr/recyclarr`.
One namespace, `skycast-media`. Each app is a single-replica Deployment
with `strategy: Recreate`. Plex requests `gpu.intel.com/i915: 1` and
tolerates the GPU node's taint. Deluge, FlareSolverr, Unpackerr, a VPN and
Bazarr stay out. A Plex Pass, a Usenet provider and indexer accounts still
come from outside the repo.

* **Non-root:** pods stay `runAsNonRoot`, uid/gid/fsGroup 1000, all
  capabilities dropped, `allowPrivilegeEscalation: false`. LinuxServer
  documents `--user=1000:1000`
  ([non-root](https://github.com/linuxserver/docker-documentation/blob/main/docs/misc/non-root.md)).
  Their init (`/init`, s6) will not start unless `/run` is owned by that
  uid, or a setuid helper may change it. Dropping all capabilities blocks
  that helper (`s6-overlay-suexec` cannot setgid to root), and a Kubernetes
  emptyDir is owned by root, not uid 1000. The containers run the app
  binary, not `/init`. `TMPDIR` is `/tmp` for Sonarr, Radarr and Prowlarr,
  because the images point it at `/run/<app>-temp`, which this user cannot
  create.
* **\*arr:** ports 8989, 7878 and 9696, `/config`, `/data`, and the
  `SONARR__`, `RADARR__` and `PROWLARR__` variables stay. The apps read
  those variables. The images set `PGGSSENCMODE=disable` for Postgres on
  Alpine.
* **SABnzbd:** port 8080, `/config/sabnzbd.ini`, `/data` and the incomplete
  volume stay. It listens on `[::]:8080`, as the previous image did. The
  LinuxServer image does not apply `SABNZBD__API_KEY` or
  `SABNZBD__HOST_WHITELIST_ENTRIES`. A startup script writes those, and
  `inet_exposure = 4`, into the existing ini before SABnzbd starts. Other
  ini settings are left as they are. A new ini gets `url_base = /sabnzbd`
  and the download folders from ADR-0005 and ADR-0010.

### Consequences

* Good, because Dependabot's next update is another `version-` tag, which
  is how LinuxServer publishes stable releases
* Good, because the pods still do not run as root
* Good, because the SABnzbd config volume keeps its settings
* Bad, because the containers do not run LinuxServer's init, so Docker mods
  and custom services do not run
* Bad, because a future `version-` tag that is not a stable release would
  be offered. LinuxServer does not publish develop, nightly or unstable
  that way today
* Bad, because GHCR has no cooldown publication date, so the weekly
  cooldown cannot delay these image updates

### Confirmation

* `latest` and the pinned `version-` tag share a digest. `develop`,
  `nightly` and `unstable` do not.
* Sonarr, started as uid 1000 with every capability dropped and
  `TMPDIR=/tmp`, answers `/sonarr/ping` and reads `SONARR__POSTGRES__HOST`.
* SABnzbd, started the same way, answers `/sabnzbd/api?mode=version`. The
  API key and host whitelist come from the environment. Download folders
  and servers already in the ini stay.

## Pros and Cons of the Options

### LinuxServer `version-` tags

* Good, because `latest` points at the stable `version-` tag
* Good, because prerelease tags use a different prefix or suffix, so
  Dependabot does not treat them as updates of a `version-` pin
* Bad, because the image's init needs either a `/run` owned by the
  container uid or a setuid helper, and this pod security context has
  neither

### Stay on home-operations

* Good, because those images already run as uid 1000 and apply the
  SABnzbd settings from the environment
* Bad, because the published Sonarr, Radarr and Prowlarr tags are develop
  builds, and Dependabot opens those as upgrades

### LinuxServer floating or prerelease tags

* Good, because `latest` is the same build as the stable `version-` tag
* Bad, because `latest` is not an exact tag, and `develop`, `nightly` and
  `unstable` are the prereleases this change is avoiding

## More Information

* This supersedes [ADR-0004](0004-media-stack-apps.md).
* Dependabot compares Docker tags that share a prefix and suffix
  (`dependabot-core` `docker/lib/dependabot/docker/tag.rb`) and skips tags
  it classifies as pre-releases. A `version-` pin is not one. `develop`,
  `nightly`, `unstable`, `develop-version-…` and `5.2.0-unstable` do not
  share that prefix and empty suffix. `latest` is not a canonical version
  tag here (its name is not the bare version), so Dependabot does not use
  it to reject a higher `version-` tag. The prefix match is what keeps
  those prereleases out. No ignore rule was added: Docker ignore rules do
  not accept globs.
* [ADR-0007](0007-configuration-in-code.md) says the home-operations image
  writes the SABnzbd API key and host whitelist. That image is no longer
  used. The startup script writes the same values. Setting them from Git
  is unchanged.
