# Contributing

Rules are in [AGENTS.md](AGENTS.md); they bind humans too.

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

## Seal the Seerr API key

Seerr's API key is not one of the `skycast-media-api-keys`. Create a key in
Seerr, then seal it into `deploy/production/mcp-seerr-api-key.yaml` the same
way as the other files in that directory. The key name inside the secret is
`SEERR_API_KEY`. Until that ciphertext is there, the MCP starts and the Seerr
tools return an error.

Sonarr, Radarr, Prowlarr and SABnzbd keys stay in `skycast-media-api-keys`.
The Plex token is `token` in `skycast-media-plex-account`.

Keycloak still needs a group and an audience in sykesdev-platform-infra.
[ADR-0012](docs/adr/0012-media-config-mcp.md) lists the edit. This repo does
not make it.

## Record a decision

Copy [the template](docs/adr/templates/adr-template.md) to
`docs/adr/NNNN-title.md` and add it to the [index](docs/adr/README.md). Agents
use the [`write-adr`](.agents/skills/write-adr/SKILL.md) skill.
