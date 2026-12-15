// Package servarr talks to Sonarr, Radarr and Prowlarr through golift.io/starr.
package servarr

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"golift.io/starr"
	"golift.io/starr/prowlarr"
	"golift.io/starr/radarr"
	"golift.io/starr/sonarr"

	"github.com/SystemFiles/skycast-media/internal/redact"
)

// Client is one Servarr app. HTTP is golift.io/starr; this type only maps the
// tool calls onto that library and strips secrets from the results.
type Client struct {
	Name     string
	sonarr   *sonarr.Sonarr
	radarr   *radarr.Radarr
	prowlarr *prowlarr.Prowlarr
	scrub    func([]byte) []byte
}

// New builds a client. base is the app origin plus its URL base.
func New(name, base, key string, timeout time.Duration, scrub func([]byte) []byte) *Client {
	if scrub == nil {
		scrub = func(b []byte) []byte { return b }
	}
	cfg := starr.New(key, base, timeout)
	c := &Client{Name: name, scrub: scrub}
	switch name {
	case "sonarr":
		c.sonarr = sonarr.New(cfg)
	case "radarr":
		c.radarr = radarr.New(cfg)
	case "prowlarr":
		c.prowlarr = prowlarr.New(cfg)
	}
	return c
}

// Status returns system status.
func (c *Client) Status(ctx context.Context) (json.RawMessage, error) {
	var (
		v   any
		err error
	)
	switch {
	case c.sonarr != nil:
		v, err = c.sonarr.GetSystemStatusContext(ctx)
	case c.radarr != nil:
		v, err = c.radarr.GetSystemStatusContext(ctx)
	default:
		v, err = c.prowlarr.GetSystemStatusContext(ctx)
	}
	return c.done(v, err)
}

// GetConfig returns one config section with secret fields removed.
func (c *Client) GetConfig(ctx context.Context, section string) (json.RawMessage, error) {
	v, err := c.readSection(ctx, section)
	return c.done(v, err)
}

// UpdateConfig writes the patch onto the current section. Secret fields in
// the patch are ignored, so the stored API key stays in place.
func (c *Client) UpdateConfig(ctx context.Context, section string, patch map[string]any) (json.RawMessage, error) {
	current, err := c.readSection(ctx, section)
	if err != nil {
		return nil, c.scrubErr(err)
	}
	merged, err := merge(current, patch)
	if err != nil {
		return nil, err
	}
	updated, err := c.writeSection(ctx, section, merged)
	return c.done(updated, err)
}

// List returns a collection.
func (c *Client) List(ctx context.Context, resource string) (json.RawMessage, error) {
	v, err := c.readResource(ctx, resource)
	return c.done(v, err)
}

// Save creates or updates a resource. An id greater than zero updates.
func (c *Client) Save(ctx context.Context, resource string, body map[string]any) (json.RawMessage, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	v, err := c.writeResource(ctx, resource, raw, asID(body["id"]))
	return c.done(v, err)
}

// AddRootFolder creates a root folder.
func (c *Client) AddRootFolder(ctx context.Context, path string) (json.RawMessage, error) {
	var (
		v   any
		err error
	)
	switch {
	case c.sonarr != nil:
		v, err = c.sonarr.AddRootFolderContext(ctx, &sonarr.RootFolder{Path: path})
	case c.radarr != nil:
		v, err = c.radarr.AddRootFolderContext(ctx, &radarr.RootFolder{Path: path})
	default:
		return nil, fmt.Errorf("%s: root folders are not a prowlarr resource", c.Name)
	}
	return c.done(v, err)
}

// Delete removes a resource by id.
func (c *Client) Delete(ctx context.Context, resource string, id int) error {
	err := c.deleteResource(ctx, resource, int64(id))
	return c.scrubErr(err)
}

func (c *Client) readSection(ctx context.Context, section string) (any, error) {
	switch {
	case c.sonarr != nil:
		return readSonarrSection(ctx, c.sonarr, section)
	case c.radarr != nil:
		return readRadarrSection(ctx, c.radarr, section)
	default:
		return readProwlarrSection(ctx, c.prowlarr, section)
	}
}

func (c *Client) writeSection(ctx context.Context, section string, raw []byte) (any, error) {
	switch {
	case c.sonarr != nil:
		return writeSonarrSection(ctx, c.sonarr, section, raw)
	case c.radarr != nil:
		return writeRadarrSection(ctx, c.radarr, section, raw)
	default:
		return writeProwlarrSection(ctx, c.prowlarr, section, raw)
	}
}

func (c *Client) readResource(ctx context.Context, resource string) (any, error) {
	switch resource {
	case "rootfolder":
		switch {
		case c.sonarr != nil:
			return c.sonarr.GetRootFoldersContext(ctx)
		case c.radarr != nil:
			return c.radarr.GetRootFoldersContext(ctx)
		default:
			return nil, fmt.Errorf("%s: unknown resource %q", c.Name, resource)
		}
	case "downloadclient":
		switch {
		case c.sonarr != nil:
			return c.sonarr.GetDownloadClientsContext(ctx)
		case c.radarr != nil:
			return c.radarr.GetDownloadClientsContext(ctx)
		default:
			return c.prowlarr.GetDownloadClientsContext(ctx)
		}
	case "qualityprofile":
		switch {
		case c.sonarr != nil:
			return c.sonarr.GetQualityProfilesContext(ctx)
		case c.radarr != nil:
			return c.radarr.GetQualityProfilesContext(ctx)
		default:
			return nil, fmt.Errorf("%s: unknown resource %q", c.Name, resource)
		}
	case "indexer":
		return c.prowlarr.GetIndexersContext(ctx)
	case "application":
		return c.prowlarr.GetApplicationsContext(ctx)
	default:
		return nil, fmt.Errorf("%s: unknown resource %q", c.Name, resource)
	}
}

func (c *Client) writeResource(ctx context.Context, resource string, raw []byte, id int) (any, error) {
	switch resource {
	case "downloadclient":
		return c.saveDownloadClient(ctx, raw, id)
	case "indexer":
		var in prowlarr.IndexerInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		if id > 0 {
			in.ID = int64(id)
			return c.prowlarr.UpdateIndexerContext(ctx, &in, false)
		}
		return c.prowlarr.AddIndexerContext(ctx, &in)
	case "application":
		var in prowlarr.ApplicationInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		if id > 0 {
			in.ID = int64(id)
			return c.prowlarr.UpdateApplicationContext(ctx, &in, false)
		}
		return c.prowlarr.AddApplicationContext(ctx, &in, false)
	default:
		return nil, fmt.Errorf("%s: unknown resource %q", c.Name, resource)
	}
}

func (c *Client) saveDownloadClient(ctx context.Context, raw []byte, id int) (any, error) {
	switch {
	case c.sonarr != nil:
		var in sonarr.DownloadClientInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		if id > 0 {
			in.ID = int64(id)
			return c.sonarr.UpdateDownloadClientContext(ctx, &in, false)
		}
		return c.sonarr.AddDownloadClientContext(ctx, &in)
	case c.radarr != nil:
		var in radarr.DownloadClientInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		if id > 0 {
			in.ID = int64(id)
			return c.radarr.UpdateDownloadClientContext(ctx, &in, false)
		}
		return c.radarr.AddDownloadClientContext(ctx, &in)
	default:
		var in prowlarr.DownloadClientInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		if id > 0 {
			in.ID = int64(id)
			return c.prowlarr.UpdateDownloadClientContext(ctx, &in, false)
		}
		return c.prowlarr.AddDownloadClientContext(ctx, &in)
	}
}

func (c *Client) deleteResource(ctx context.Context, resource string, id int64) error {
	switch resource {
	case "rootfolder":
		switch {
		case c.sonarr != nil:
			return c.sonarr.DeleteRootFolderContext(ctx, id)
		case c.radarr != nil:
			return c.radarr.DeleteRootFolderContext(ctx, id)
		default:
			return fmt.Errorf("%s: unknown resource %q", c.Name, resource)
		}
	case "downloadclient":
		switch {
		case c.sonarr != nil:
			return c.sonarr.DeleteDownloadClientContext(ctx, id)
		case c.radarr != nil:
			return c.radarr.DeleteDownloadClientContext(ctx, id)
		default:
			return c.prowlarr.DeleteDownloadClientContext(ctx, id)
		}
	case "indexer":
		return c.prowlarr.DeleteIndexerContext(ctx, id)
	case "application":
		return c.prowlarr.DeleteApplicationContext(ctx, id)
	default:
		return fmt.Errorf("%s: unknown resource %q", c.Name, resource)
	}
}

func readSonarrSection(ctx context.Context, api *sonarr.Sonarr, section string) (any, error) {
	switch section {
	case "host":
		return api.GetHostConfigContext(ctx)
	case "naming":
		return api.GetNamingContext(ctx)
	case "mediamanagement":
		return api.GetMediaManagementContext(ctx)
	case "downloadclient":
		return api.GetDownloadClientConfigContext(ctx)
	default:
		return nil, fmt.Errorf("sonarr: unknown config section %q", section)
	}
}

func writeSonarrSection(ctx context.Context, api *sonarr.Sonarr, section string, raw []byte) (any, error) {
	switch section {
	case "host":
		var in sonarr.HostConfig
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		return api.UpdateHostConfigContext(ctx, &in)
	case "naming":
		var in sonarr.Naming
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		return api.UpdateNamingContext(ctx, &in)
	case "mediamanagement":
		var in sonarr.MediaManagement
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		return api.UpdateMediaManagementContext(ctx, &in)
	case "downloadclient":
		var in sonarr.DownloadClientConfig
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		return api.UpdateDownloadClientConfigContext(ctx, &in)
	default:
		return nil, fmt.Errorf("sonarr: unknown config section %q", section)
	}
}

func readRadarrSection(ctx context.Context, api *radarr.Radarr, section string) (any, error) {
	switch section {
	case "host":
		// starr v1.5 has no typed Radarr host config. GetInto is the library's HTTP.
		var out map[string]any
		err := api.GetInto(ctx, starr.Request{URI: radarr.APIver + "/config/host"}, &out)
		return out, err
	case "naming":
		return api.GetNamingContext(ctx)
	case "mediamanagement":
		return api.GetMediaManagementContext(ctx)
	case "downloadclient":
		return api.GetDownloadClientConfigContext(ctx)
	default:
		return nil, fmt.Errorf("radarr: unknown config section %q", section)
	}
}

func writeRadarrSection(ctx context.Context, api *radarr.Radarr, section string, raw []byte) (any, error) {
	switch section {
	case "host":
		var out map[string]any
		err := api.PutInto(ctx, starr.Request{URI: radarr.APIver + "/config/host", Body: bytes.NewReader(raw)}, &out)
		return out, err
	case "naming":
		var in radarr.Naming
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		return api.UpdateNamingContext(ctx, &in)
	case "mediamanagement":
		var in radarr.MediaManagement
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		return api.UpdateMediaManagementContext(ctx, &in)
	case "downloadclient":
		var in radarr.DownloadClientConfig
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		return api.UpdateDownloadClientConfigContext(ctx, &in)
	default:
		return nil, fmt.Errorf("radarr: unknown config section %q", section)
	}
}

func readProwlarrSection(ctx context.Context, api *prowlarr.Prowlarr, section string) (any, error) {
	if section != "host" {
		return nil, fmt.Errorf("prowlarr: unknown config section %q", section)
	}
	// starr has no typed Prowlarr host-config call. GetInto is the library's HTTP.
	var out map[string]any
	err := api.GetInto(ctx, starr.Request{URI: prowlarr.APIver + "/config/host"}, &out)
	return out, err
}

func writeProwlarrSection(ctx context.Context, api *prowlarr.Prowlarr, section string, raw []byte) (any, error) {
	if section != "host" {
		return nil, fmt.Errorf("prowlarr: unknown config section %q", section)
	}
	var out map[string]any
	err := api.PutInto(ctx, starr.Request{URI: prowlarr.APIver + "/config/host", Body: bytes.NewReader(raw)}, &out)
	return out, err
}

func (c *Client) done(v any, err error) (json.RawMessage, error) {
	if err != nil {
		return nil, c.scrubErr(err)
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return c.scrub(b), nil
}

func (c *Client) scrubErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s", c.scrub([]byte(err.Error())))
}

func merge(current any, patch map[string]any) ([]byte, error) {
	b, err := json.Marshal(current)
	if err != nil {
		return nil, err
	}
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, err
	}
	for k, v := range patch {
		if redact.SecretField(k) {
			continue
		}
		doc[k] = v
	}
	return json.Marshal(doc)
}

func asID(v any) int {
	switch n := v.(type) {
	case float64:
		if n > 0 && n == float64(int(n)) {
			return int(n)
		}
	case int:
		if n > 0 {
			return n
		}
	}
	return 0
}

// AllowedSection reports whether section is a config document for this app.
func AllowedSection(app, section string) bool {
	switch app {
	case "sonarr", "radarr":
		switch section {
		case "host", "naming", "mediamanagement", "downloadclient":
			return true
		}
	case "prowlarr":
		return section == "host"
	}
	return false
}
