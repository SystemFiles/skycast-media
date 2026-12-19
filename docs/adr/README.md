# Architecture decision records

Each ADR records one decision: the context, the options we looked at, and why
we picked one. ADRs use the [MADR](https://adr.github.io/madr/) format
([template](templates/adr-template.md)).

## Rules

- File name: `NNNN-kebab-case-title.md`. Numbers are sequential and never reused.
- One decision per ADR.
- Once accepted, an ADR is not edited. Write a new ADR that supersedes it and
  set the old one's status to `superseded by ADR-NNNN`.
- Agents follow the [`write-adr`](../../.agents/skills/write-adr/SKILL.md) skill.

| Status | Meaning |
| --- | --- |
| `proposed` | Under discussion |
| `accepted` | Agreed and in force |
| `rejected` | Considered, not adopted |
| `deprecated` | No longer relevant |
| `superseded by ADR-NNNN` | Replaced by a newer ADR |

## Index

| ADR | Decision | Status |
| --- | --- | --- |
| [0000](0000-use-adrs.md) | Record decisions as MADR ADRs | accepted |
| [0001](0001-semantic-versioning.md) | Version releases with SemVer | accepted |
| [0002](0002-conventional-commits.md) | Use Conventional Commits | accepted |
| [0003](0003-trunk-based-development.md) | Use trunk-based development | accepted |
| [0004](0004-media-stack-apps.md) | Run Plex, Seerr, Prowlarr, Sonarr, Radarr, SABnzbd and Recyclarr as the media stack, with Usenet as the only download source | superseded by ADR-0012 |
| [0005](0005-storage-and-data-layout.md) | Keep media and downloads on one shared NFS volume, app state in CloudNativePG, and only Plex, Seerr and SABnzbd on local disks | accepted |
| [0006](0006-exposure-and-sign-in.md) | Put Plex and Seerr on the public `apps` Gateway, and the admin apps on the home-only `k8s` Gateway behind oauth2-proxy and Keycloak | accepted |
| [0007](0007-configuration-in-code.md) | Configure the stack from Git with environment variables, SealedSecrets and Recyclarr, and list the few UI-only steps | accepted |
| [0008](0008-task-and-mise.md) | Run repo commands with Task and pin their tools with mise | accepted |
| [0009](0009-lint-pull-requests.md) | Lint workflows, secrets and manifests on every pull request | accepted |
| [0010](0010-sabnzbd-incomplete-on-local-volume.md) | Keep SABnzbd's incomplete downloads on a local volume mounted over `/data/usenet/incomplete` | accepted |
| [0011](0011-clean-up-downloads-with-decluttarr.md) | Clean up failed and stuck downloads with Decluttarr | accepted |
| [0012](0012-linuxserver-stable-images.md) | Run Sonarr, Radarr, Prowlarr and SABnzbd from LinuxServer stable images | accepted |
