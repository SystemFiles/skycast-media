# skycast-media

The media server on the sykesdev platform: Plex, Seerr, Prowlarr, Sonarr,
Radarr, SABnzbd and Recyclarr ([ADR-0004](docs/adr/0004-media-stack-apps.md)),
plus Decluttarr ([ADR-0011](docs/adr/0011-clean-up-downloads-with-decluttarr.md)).
Grok Bot changes app settings through the MCP server
([ADR-0012](docs/adr/0012-media-config-mcp.md)).

- `deploy/base`: the manifests every environment shares
- `deploy/production`: what the platform deploys
- `local/kind`: a local kind cluster

## Run it locally

Needs Docker with about 3 GB of free memory, openssl and
[mise](https://mise.jdx.dev). `mise install` sets up kind, kubectl, helm and
Task. Run from the repo root.

```sh
task up    # create the cluster and deploy the stack
task down  # delete the cluster
```

Open an app with a port-forward, for example:

```sh
kubectl --context kind-skycast-media -n skycast-media port-forward svc/sonarr 8989
```

| App | Port | Path |
| --- | --- | --- |
| Plex | 32400 | `/web` |
| Seerr | 5055 | `/` |
| Prowlarr | 9696 | `/prowlarr` |
| Sonarr | 8989 | `/sonarr` |
| Radarr | 7878 | `/radarr` |
| SABnzbd | 8080 | `/sabnzbd` |

`.data/` on your machine is the shared `/data` volume, so files dropped into
`.data/media` show up in Plex.
