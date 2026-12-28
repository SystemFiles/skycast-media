# Skycast Media

Skycast Media is a home media server for family and friends. Watch movies and
TV in Plex, and request titles in Seerr. The rest of the stack finds,
downloads, files, and cleans up on its own.

## Watch

Open [Plex](https://plex.apps.sykesdev.ca) in a browser, or use a Plex app on
a TV, phone, or streaming stick. Sign in with your Plex account. You need
access to this server.

## Request a movie or show

Open [Seerr](https://requests.apps.sykesdev.ca) and sign in with Plex. Only
accounts that can use the Plex server can sign in.

Ask for a movie or a show. When it is ready, it shows up in Plex.

## What happens after a request

You do not run these steps. After you request a title:

1. Sonarr (TV) or Radarr (movies) looks it up.
2. Prowlarr supplies the Usenet indexers those apps search.
3. SABnzbd downloads the files.
4. Sonarr or Radarr files them in the library, and Plex picks them up.
5. Recyclarr keeps quality profiles in sync.
6. Decluttarr removes failed or stuck downloads so the apps can try again.

## Admin apps

Prowlarr, Sonarr, Radarr, and SABnzbd are for the owner. Reach them on the
home network or the tailnet at `https://media.k8s.sykesdev.ca`:

| App | Path |
| --- | --- |
| Prowlarr | `/prowlarr` |
| Sonarr | `/sonarr` |
| Radarr | `/radarr` |
| SABnzbd | `/sabnzbd` |

Sign in with Keycloak. Only the `media-admins` group is allowed.
See [ADR-0006](docs/adr/0006-exposure-and-sign-in.md).

## More

- Local setup, repo layout, and contribution rules: [CONTRIBUTING.md](CONTRIBUTING.md)
- Architecture decisions: [docs/adr/](docs/adr/)
