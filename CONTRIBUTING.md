# Contributing

Rules are in [AGENTS.md](AGENTS.md); they bind humans too.

## Layout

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

## Every change

1. Read the [ADRs](docs/adr/) that touch your area.
2. Branch off `main` with a Conventional Commit prefix (`feat/…`, `fix/…`);
   keep it small ([ADR-0003](docs/adr/0003-trunk-based-development.md)).
3. `mise install`, then run `task lint`.
4. Open a PR with [the template](.github/PULL_REQUEST_TEMPLATE.md).

## Change CI

Workflows are in `.github/workflows/` and run on the self-hosted runner named
after the repo. Pin actions to a commit SHA with a version comment, and keep
`Taskfile.yml` matching CI.

## Record a decision

Copy [the template](docs/adr/templates/adr-template.md) to
`docs/adr/NNNN-title.md` and add it to the [index](docs/adr/README.md). Agents
use the [`write-adr`](.agents/skills/write-adr/SKILL.md) skill.
