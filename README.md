# skycast-media

Media server for the home cluster. This slice runs it locally on kind.

## Local cluster

Needs Docker, [kind](https://kind.sigs.k8s.io/), and kubectl.

```bash
make up
make down
```

`make up` creates a cluster named `skycast`, mounts `.data/` (gitignored) into
the node for config and media, and deploys `deploy/overlays/kind`. Changing the
kind config means `make down` and then `make up` again.

| App | URL |
| --- | --- |
| Jellyfin | http://127.0.0.1:8096 |
| Jellyseerr | http://127.0.0.1:5055 |
| Sonarr | http://127.0.0.1:8989 |
| Radarr | http://127.0.0.1:7878 |
| Bazarr | http://127.0.0.1:6767 |
| Prowlarr | http://127.0.0.1:9696 |
| Deluge | http://127.0.0.1:8112 |
| FlareSolverr | http://127.0.0.1:8191 |

Inside the cluster, service names match the old Compose hostnames (`deluge`,
`sonarr`, and the rest). Deluge's daemon is `deluge:58846`; its web UI is
`deluge:8112`.
