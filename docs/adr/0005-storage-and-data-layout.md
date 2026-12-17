---
status: accepted
date: 2026-11-28
decision-makers: Ben Sykes
---

# Keep media and downloads on one shared NFS volume, app state in CloudNativePG, and only Plex, Seerr and SABnzbd on local disks

## Context and Problem Statement

SABnzbd writes downloads, Sonarr and Radarr move them into the library, and
Plex reads the library ([ADR-0004](0004-media-stack-apps.md)). The library is
terabytes and can be downloaded again if lost. The platform offers
`proxmox-local-lvm` (ReadWriteOnce, pinned to one host, the default) and, once
platform ADR-0054 lands, `nfs` (ReadWriteMany, gizmo's ZFS pool,
`reclaimPolicy: Retain`). The *arr apps keep their state in SQLite by default,
which shouldn't sit on NFS. Where does each kind of data live?

## Decision Drivers

* Imports are instant renames, not copies, so they need one filesystem
* Pods can move between nodes without moving their data
* No databases on NFS
* Lost media is acceptable. Lost app state should be rare
* Fewest volumes

## Considered Options

* One shared `nfs` volume for media and downloads; Postgres for the *arr apps
  and Seerr
* Separate `nfs` volumes for downloads and media
* SQLite on `proxmox-local-lvm` volumes for every app

## Decision Outcome

Chosen option: "One shared `nfs` volume for media and downloads; Postgres for
the *arr apps and Seerr", because one filesystem makes every import a rename,
and Postgres takes app state off local disks, so most apps can run anywhere.

* **`data` PVC:** `nfs`, ReadWriteMany, mounted at `/data` in SABnzbd, Sonarr
  and Radarr, and read-only in Plex. The layout follows the TRaSH Guides:

  ```
  /data
  ├── usenet/{incomplete,complete/{tv,movies}}
  └── media/{tv,movies}
  ```

  Incomplete downloads start on NFS too. They move to a local volume only if
  the SMR disks turn out too slow. An init container in the Plex pod creates
  these folders and gives them to UID/GID `1000`.
* **Postgres:** one CloudNativePG `Cluster`, `skycast-media-db`, two
  instances on different hosts. `Database` resources for `sonarr`, `radarr`,
  `prowlarr` and `seerr`, owned by the app user. The *arr log databases are
  off (`*__LOG__DBENABLED=false`).
* **Local volumes (`proxmox-local-lvm`):**
  * Plex `/config`: the library database, metadata and `Preferences.xml`.
    Plex only supports SQLite.
  * Seerr `/app/config`: `settings.json`. Its database is in Postgres.
  * SABnzbd `/config`: `sabnzbd.ini`, queue and history.
* **No volume:** Sonarr, Radarr and Prowlarr use an `emptyDir` for `/config`.
  Every `config.xml` setting comes from environment variables (ADR-0007), and
  their data is in Postgres. Losing the `emptyDir` loses logs and cached
  posters only.
* **Plex transcode directory:** an 8Gi RAM-backed `emptyDir` (`medium: Memory`, `sizeLimit: 8Gi`).
* **File owner:** every pod that mounts `/data` runs as UID/GID `1000`, so
  files moved between apps keep working permissions.
* **Backups:** none for `/data`. Postgres and Plex `/config` backups are out
  of scope for now, as in platform ADR-0052.

### Consequences

* Good, because imports are renames on the same filesystem, so they're
  instant and don't need twice the space
* Good, because only Plex, Seerr and SABnzbd are tied to a host by their
  volume
* Good, because a host failure doesn't lose *arr or Seerr state, thanks to the
  second Postgres instance
* Bad, because every app that touches media depends on gizmo's NFS server
* Bad, because the *arr apps can't move an existing SQLite database to
  Postgres. Choosing Postgres means starting fresh, which is fine for a new
  install
* Bad, because losing Plex's `/config` loses watch history and library
  settings
* Bad, because the NFS volume has no size limit inside the platform's 6T quota

### Confirmation

* A finished download moves into `/data/media` without its bytes being
  copied: its inode number stays the same.
* Sonarr, Radarr and Prowlarr come back with their settings after their pods
  are deleted.
* No pod in `skycast-media` has a SQLite file on an `nfs` volume.

## Pros and Cons of the Options

### One shared `nfs` volume; Postgres for the *arr apps and Seerr

* Good, because hardlinks and renames work across every app
* Bad, because one volume holds everything, so a mistake in one app can touch
  all the files

### Separate `nfs` volumes for downloads and media

* Good, because each app could mount only what it needs
* Bad, because every import becomes a copy across volumes, and needs twice
  the space for a while

### SQLite on `proxmox-local-lvm` volumes for every app

* Good, because it's the apps' default, with no database to run
* Bad, because five more volumes pin five apps to one host each
* Bad, because a host failure takes that app's state with it

## More Information

* Platform ADR-0054 (NFS), ADR-0038 (local volumes), ADR-0052 (CloudNativePG):
  <https://github.com/SystemFiles/sykesdev-platform-infra/tree/main/docs/adr>
* TRaSH Guides folder layout: <https://trash-guides.info/File-and-Folder-Structure/>
* Sonarr on Postgres: <https://wiki.servarr.com/sonarr/postgres-setup>
* Seerr database options: <https://docs.seerr.dev/extending-seerr/database-config/>
