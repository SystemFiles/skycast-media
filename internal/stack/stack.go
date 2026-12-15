// Package stack builds the upstream clients from process config.
package stack

import (
	"github.com/SystemFiles/skycast-media/internal/apps/plex"
	"github.com/SystemFiles/skycast-media/internal/apps/sabnzbd"
	"github.com/SystemFiles/skycast-media/internal/apps/seerr"
	"github.com/SystemFiles/skycast-media/internal/apps/servarr"
	"github.com/SystemFiles/skycast-media/internal/config"
	"github.com/SystemFiles/skycast-media/internal/redact"
)

// Stack is every app the tools call.
type Stack struct {
	Sonarr   *servarr.Client
	Radarr   *servarr.Client
	Prowlarr *servarr.Client
	SABnzbd  *sabnzbd.Client
	Seerr    *seerr.Client
	Plex     *plex.Client
}

// New builds clients. Results have the configured credentials removed.
func New(cfg config.Config) *Stack {
	scrub := redact.New(cfg.SecretValues()).Apply
	return &Stack{
		Sonarr:   servarr.New("sonarr", cfg.Apps.Sonarr.URL, "v3", cfg.Apps.Sonarr.APIKey, cfg.Timeout, scrub),
		Radarr:   servarr.New("radarr", cfg.Apps.Radarr.URL, "v3", cfg.Apps.Radarr.APIKey, cfg.Timeout, scrub),
		Prowlarr: servarr.New("prowlarr", cfg.Apps.Prowlarr.URL, "v1", cfg.Apps.Prowlarr.APIKey, cfg.Timeout, scrub),
		SABnzbd:  sabnzbd.New(cfg.Apps.SABnzbd.URL, cfg.Apps.SABnzbd.APIKey, cfg.Timeout, scrub),
		Seerr:    seerr.New(cfg.Apps.Seerr.URL, cfg.Apps.Seerr.APIKey, cfg.Timeout, scrub),
		Plex:     plex.New(cfg.Apps.Plex.URL, cfg.Apps.Plex.APIKey, cfg.Timeout, scrub),
	}
}
