---
status: accepted
date: 2026-12-01
decision-makers: Ben Sykes
---

# Keep SABnzbd's incomplete downloads on a local volume mounted over `/data/usenet/incomplete`

## Context and Problem Statement

[ADR-0005](0005-storage-and-data-layout.md) put incomplete downloads on the
`nfs` volume and said they'd move to a local volume "only if the SMR disks
turn out too slow". They are ([#36](https://github.com/SystemFiles/skycast-media/issues/36)):

* Creating, syncing and deleting a small file takes 4.1 s on `/data` and
  10 ms on SABnzbd's local `/config`.
* SABnzbd keeps about 1,400 small files per season pack in the job folder, so
  adding or deleting one takes minutes.
* Sonarr gives up on SABnzbd after 100 s, keeps no grab record, and can't
  blocklist or re-search the download when it fails.
* SABnzbd fails its readiness check and drops out of its Service.

Where should incomplete downloads live?

## Decision Drivers

* SABnzbd must answer Sonarr and Radarr within their timeouts
* Completed downloads and the library stay on NFS (ADR-0005)
* Settings stay in Git, with no new UI-only step ([ADR-0007](0007-configuration-in-code.md))
* In-progress downloads survive a pod restart

## Considered Options

* A `proxmox-local-lvm` volume mounted over `/data/usenet/incomplete`
* A `proxmox-local-lvm` volume at its own path, with SABnzbd's Temporary
  Download Folder changed to match
* An `emptyDir`
* Keep incomplete downloads on NFS and fix the NAS

## Decision Outcome

Chosen option: "A `proxmox-local-lvm` volume mounted over
`/data/usenet/incomplete`", because it takes the slow writes off NFS without
changing any SABnzbd setting.

* **`sabnzbd-incomplete` PVC:** default storage class, ReadWriteOnce, 64 Gi,
  mounted in SABnzbd only.
* SABnzbd's Temporary Download Folder stays `/data/usenet/incomplete`.
  Its Completed Download Folder stays on NFS.

### Consequences

* Good, because each small-file write takes milliseconds, not seconds
* Good, because no SABnzbd setting or path changes
* Bad, because a finished job is copied to NFS instead of renamed. Unpacking
  already wrote new files there, so only jobs without archives copy more
* Bad, because 64 Gi is smaller than one 70–80 GB season pack. SABnzbd needs
  room for "the largest complete job + 10%" and pauses when the folder is
  full. The storage class allows growing the volume later
* Bad, because the NFS folder under the mount is hidden from SABnzbd but still
  visible to Sonarr and Radarr

### Confirmation

* `df /data/usenet/incomplete` in the SABnzbd pod shows a local device, not NFS.
* Sonarr logs "Report sent to SABnzbd" seconds after "Adding report", even for
  a season pack.
* No new SABnzbd readiness-probe failures.
* A finished download still imports into `/data/media`.

## Pros and Cons of the Options

### A `proxmox-local-lvm` volume mounted over `/data/usenet/incomplete`

* Good, because it keeps ADR-0005's folder layout and SABnzbd's settings
* Good, because SABnzbd is already tied to one host by its `/config` volume
* Bad, because mounting one volume inside another is easy to miss when reading
  the manifest

### A `proxmox-local-lvm` volume at its own path

* Good, because the mount is obvious
* Bad, because the Temporary Download Folder lives in `sabnzbd.ini`, so this
  adds a UI-only step to ADR-0007

### An `emptyDir`

* Good, because there's no volume to manage
* Bad, because a pod restart loses every in-progress download

### Keep incomplete downloads on NFS and fix the NAS

* Good, because nothing changes in this repo
* Bad, because the NAS is outside this repo, and turning off sync writes risks
  losing data on a crash

## More Information

* SABnzbd folders: <https://sabnzbd.org/wiki/configuration/5.0/folders>
* TRaSH Guides folder layout: <https://trash-guides.info/File-and-Folder-Structure/>
