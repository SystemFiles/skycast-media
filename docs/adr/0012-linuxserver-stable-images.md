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
as `latest`. Current develop, nightly and unstable builds are other tags
(`develop`, `develop-version-…`, `nightly`, `nightly-version-…`,
`unstable`, `unstable-version-…`, `5.2.0-unstable`). There is no
`version-5.0.0.3119`, `version-7.1.1.11035` or `version-3.2.0.5840`.
Two old `version-` tags are not plain numeric releases: SABnzbd
`version-3.1.1RC1` and Radarr `version-v0.2.0.1504`. Both are older than
the pins above. Dependabot does not propose a lower tag.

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
  non-root doc says to run `/init` as `--user=1000:1000`, and when
  no-new-privileges is set to mount `/run` owned by that uid and gid.
  That startup works here: `/run` owned by uid 1000, `/init`, every
  capability dropped, and Sonarr answered `/sonarr/ping`. Kubernetes
  cannot make that mount. An emptyDir is uid 0; `fsGroup` only changes
  the group, to mode 02775. These images ship s6-overlay 3.2.1.0, which
  then exits: `/run belongs to uid 0 instead of 1000`.
  `S6_YES_I_WANT_A_WORLD_WRITABLE_RUN_BECAUSE_KUBERNETES=1` does not
  accept 02775. A world-writable `/run` (01777) plus that variable gets
  past preinit, then `s6-applyuidgid` fails with `Operation not
  permitted` because the capability set is empty, and the app does not
  listen. The containers therefore run the command the image's non-root
  service runs, not `/init`. Sonarr, Radarr and Prowlarr set
  `TMPDIR=/tmp`, because the images point it at `/run/<app>-temp` and
  uid 1000 cannot create that directory.
* **\*arr:** ports 8989, 7878 and 9696, `/config`, `/data`, and the
  `SONARR__`, `RADARR__` and `PROWLARR__` variables stay. The apps read
  those variables. The images set `PGGSSENCMODE=disable` for Postgres on
  Alpine. The command is `Sonarr`, `Radarr` or `Prowlarr` with
  `-nobrowser -data=/config`.
* **SABnzbd:** port 8080, `/config` (ini at `/config/sabnzbd.ini`), `/data`
  and the incomplete volume stay. The command is the image's non-root
  service command: `python3 /app/sabnzbd/SABnzbd.py --config-file /config
  --server ::`. The config volume already holds the API key, host
  whitelist, `inet_exposure = 4`, URL base and download folders. SABnzbd
  keeps them. The image has no variables for those settings, and this
  decision adds no script to rewrite the ini. A new empty config volume
  would not get the Git API key or host whitelist.

### Consequences

* Good, because Dependabot's next update is another `version-` tag, which
  is how LinuxServer publishes stable releases
* Good, because the pods still do not run as root
* Good, because the SABnzbd config volume keeps its settings
* Bad, because the containers do not run `/init`. Docker mods and custom
  services do not run. `/init` needs a `/run` owned by uid 1000, which
  these pod settings cannot provide on Kubernetes
* Bad, because SABnzbd no longer rewrites its API key and host whitelist
  from the environment on every start. The copy in the config volume is
  what the app uses
* Bad, because a newer `version-` tag that is not a stable release would
  be offered. Current develop, nightly and unstable builds are not
  published that way. The old `version-3.1.1RC1` tag is a lower version
* Bad, because GHCR has no cooldown publication date, so the weekly
  cooldown cannot delay these image updates

### Confirmation

* `latest` and the pinned `version-` tag share a digest. `develop`,
  `nightly` and `unstable` do not.
* With `/run` owned by uid 1000, `/init` and every capability dropped,
  Sonarr answers `/sonarr/ping`. With `/run` owned by root and group
  1000, `/init` does not.
* Sonarr, Radarr and Prowlarr, started as uid 1000 with every capability
  dropped, `TMPDIR=/tmp` and the image's service command, answer
  `/sonarr/ping`, `/radarr/ping` and `/prowlarr/ping`.
* SABnzbd, started the same way with the image's service command and an
  existing ini, answers `/sabnzbd/api?mode=version`. The API key, host
  whitelist, `inet_exposure`, download folders and server entry stay.

## Pros and Cons of the Options

### LinuxServer `version-` tags

* Good, because `latest` points at the stable `version-` tag
* Good, because current develop, nightly and unstable tags use a
  different prefix or suffix, so Dependabot does not treat them as
  updates of a `version-` pin. `version-3.1.1RC1` shares the prefix and
  is lower than `version-5.2.0`
* Bad, because `/init` needs `/run` owned by uid 1000, and a Kubernetes
  emptyDir under these pod settings is owned by root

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
  those prereleases out. SABnzbd `version-3.1.1RC1` and Radarr
  `version-v0.2.0.1504` are old `version-` tags and are lower than the
  pins, so they are not upgrades. No ignore rule was added: Docker
  ignore rules do not accept globs.
* [ADR-0007](0007-configuration-in-code.md) says the home-operations image
  writes the SABnzbd API key and host whitelist on startup. That image is
  no longer used. Those values are already in `sabnzbd.ini` on the config
  volume. LinuxServer reads that file and does not rewrite it.
