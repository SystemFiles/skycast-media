// Package mcp registers the tools that manage each app's configuration.
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/SystemFiles/skycast-media/internal/apps/plex"
	"github.com/SystemFiles/skycast-media/internal/apps/sabnzbd"
	"github.com/SystemFiles/skycast-media/internal/apps/seerr"
	"github.com/SystemFiles/skycast-media/internal/apps/servarr"
	"github.com/SystemFiles/skycast-media/internal/stack"
)

// Instructions is the server prompt shown to MCP clients.
const Instructions = "This server manages Sonarr, Radarr, Prowlarr, SABnzbd, Seerr and Plex settings over their cluster APIs. " +
	"Results never include API keys, passwords or tokens. " +
	"A config update changes only the fields you send, and it cannot change an app API key. " +
	"Download clients, indexers and Seerr services need the full object the app expects, including a password only when you are setting one."

// Register adds every tool to srv.
func Register(srv *mcp.Server, stack *stack.Stack) {
	for _, app := range []struct {
		name   string
		client *servarr.Client
	}{
		{"sonarr", stack.Sonarr},
		{"radarr", stack.Radarr},
		{"prowlarr", stack.Prowlarr},
	} {
		registerServarr(srv, app.name, app.client)
	}
	registerSABnzbd(srv, stack.SABnzbd)
	registerSeerr(srv, stack.Seerr)
	registerPlex(srv, stack.Plex)
}

func registerServarr(srv *mcp.Server, name string, client *servarr.Client) {
	read(srv, name+"_status", "Show "+name+" version and instance name.", func(ctx context.Context, _ struct{}) (json.RawMessage, error) {
		return client.Status(ctx)
	})
	read(srv, name+"_get_config", "Read one "+name+" config section.", func(ctx context.Context, in sectionIn) (json.RawMessage, error) {
		if !servarr.AllowedSection(name, in.Section) {
			return nil, fmt.Errorf("%s: unknown config section %q", name, in.Section)
		}
		return client.GetConfig(ctx, in.Section)
	})
	write(srv, name+"_update_config", "Change fields on one "+name+" config section.", func(ctx context.Context, in sectionBody) (json.RawMessage, error) {
		if !servarr.AllowedSection(name, in.Section) {
			return nil, fmt.Errorf("%s: unknown config section %q", name, in.Section)
		}
		return client.UpdateConfig(ctx, in.Section, in.Body)
	})
	if name == "prowlarr" {
		resource(srv, name, "indexer", "Usenet indexer", client)
		resource(srv, name, "application", "Sonarr or Radarr connection", client)
		return
	}
	read(srv, name+"_list_root_folders", "List "+name+" root folders.", func(ctx context.Context, _ struct{}) (json.RawMessage, error) {
		return client.List(ctx, "rootfolder")
	})
	write(srv, name+"_add_root_folder", "Add a "+name+" root folder.", func(ctx context.Context, in pathIn) (json.RawMessage, error) {
		return client.AddRootFolder(ctx, in.Path)
	})
	write(srv, name+"_delete_root_folder", "Delete a "+name+" root folder.", func(ctx context.Context, in idIn) (json.RawMessage, error) {
		if err := client.Delete(ctx, "rootfolder", in.ID); err != nil {
			return nil, err
		}
		return json.RawMessage(`{"deleted":true}`), nil
	})
	resource(srv, name, "downloadclient", "download client", client)
	read(srv, name+"_list_quality_profiles", "List "+name+" quality profiles.", func(ctx context.Context, _ struct{}) (json.RawMessage, error) {
		return client.List(ctx, "qualityprofile")
	})
}

func resource(srv *mcp.Server, app, kind, label string, client *servarr.Client) {
	read(srv, app+"_list_"+kind+"s", "List "+app+" "+label+"s.", func(ctx context.Context, _ struct{}) (json.RawMessage, error) {
		return client.List(ctx, kind)
	})
	write(srv, app+"_save_"+kind, "Create or update one "+app+" "+label+". Include id to update.", func(ctx context.Context, in bodyIn) (json.RawMessage, error) {
		return client.Save(ctx, kind, in.Body)
	})
	write(srv, app+"_delete_"+kind, "Delete one "+app+" "+label+".", func(ctx context.Context, in idIn) (json.RawMessage, error) {
		if err := client.Delete(ctx, kind, in.ID); err != nil {
			return nil, err
		}
		return json.RawMessage(`{"deleted":true}`), nil
	})
}

func registerSABnzbd(srv *mcp.Server, client *sabnzbd.Client) {
	read(srv, "sabnzbd_get_config", "Read SABnzbd config. API keys and passwords are removed.", func(ctx context.Context, _ struct{}) (json.RawMessage, error) {
		return client.GetConfig(ctx)
	})
	write(srv, "sabnzbd_set_config", "Set one SABnzbd misc (or other flat) keyword. Cannot set api_key or nzb_key.", func(ctx context.Context, in sabSet) (json.RawMessage, error) {
		return client.SetConfig(ctx, in.Section, in.Keyword, in.Value)
	})
	write(srv, "sabnzbd_save_server", "Create or update a SABnzbd Usenet server. The password is sent and not returned.", func(ctx context.Context, in sabnzbd.Server) (json.RawMessage, error) {
		return client.SaveServer(ctx, in)
	})
	write(srv, "sabnzbd_save_category", "Create or update a SABnzbd category.", func(ctx context.Context, in sabCat) (json.RawMessage, error) {
		return client.SaveCategory(ctx, in.Name, in.Dir)
	})
	write(srv, "sabnzbd_delete_server", "Delete a SABnzbd Usenet server.", func(ctx context.Context, in nameIn) (json.RawMessage, error) {
		return client.DeleteServer(ctx, in.Name)
	})
}

func registerSeerr(srv *mcp.Server, client *seerr.Client) {
	read(srv, "seerr_get_settings", "Read Seerr main, plex, sonarr or radarr settings.", func(ctx context.Context, in partIn) (json.RawMessage, error) {
		return client.Get(ctx, in.Part)
	})
	write(srv, "seerr_save_settings", "Create or update Seerr main, plex, sonarr or radarr settings. Sonarr and Radarr use id to update.", func(ctx context.Context, in partBody) (json.RawMessage, error) {
		return client.Save(ctx, in.Part, in.Body)
	})
}

func registerPlex(srv *mcp.Server, client *plex.Client) {
	read(srv, "plex_list_libraries", "List Plex libraries.", func(ctx context.Context, _ struct{}) (json.RawMessage, error) {
		return client.Libraries(ctx)
	})
	write(srv, "plex_add_library", "Add a Plex movie or show library.", func(ctx context.Context, in libraryIn) (json.RawMessage, error) {
		return client.AddLibrary(ctx, in.Name, in.Type, in.Path)
	})
	read(srv, "plex_get_preferences", "Read Plex preferences, leaving out tokens and other credentials.", func(ctx context.Context, _ struct{}) (json.RawMessage, error) {
		return client.Preferences(ctx)
	})
	write(srv, "plex_set_preference", "Set one allowlisted Plex preference: FriendlyName, LanNetworksBandwidth, HardwareAcceleratedCodecs, HardwareAcceleratedEncoders, TranscoderTempDirectory, ButlerTaskScan, ScheduledLibraryUpdateInterval.", func(ctx context.Context, in prefIn) (json.RawMessage, error) {
		return client.SetPreference(ctx, in.Key, in.Value)
	})
}

type sectionIn struct {
	Section string `json:"section" jsonschema:"sonarr and radarr: host, naming, mediamanagement, downloadclient. prowlarr: host"`
}

type sectionBody struct {
	Section string         `json:"section" jsonschema:"config section to change"`
	Body    map[string]any `json:"body" jsonschema:"fields to write"`
}

type pathIn struct {
	Path string `json:"path" jsonschema:"absolute path, such as /data/media/tv"`
}

type idIn struct {
	ID int `json:"id"`
}

type bodyIn struct {
	Body map[string]any `json:"body" jsonschema:"resource body the app API expects"`
}

type sabSet struct {
	Section string `json:"section" jsonschema:"config section, usually misc"`
	Keyword string `json:"keyword"`
	Value   string `json:"value"`
}

type sabCat struct {
	Name string `json:"name"`
	Dir  string `json:"dir" jsonschema:"folder under the complete directory"`
}

type nameIn struct {
	Name string `json:"name"`
}

type partIn struct {
	Part string `json:"part" jsonschema:"main, plex, sonarr, or radarr"`
}

type partBody struct {
	Part string         `json:"part" jsonschema:"main, plex, sonarr, or radarr"`
	Body map[string]any `json:"body"`
}

type libraryIn struct {
	Name string `json:"name"`
	Type string `json:"type" jsonschema:"movie or show"`
	Path string `json:"path" jsonschema:"absolute library path, such as /data/media/movies"`
}

type prefIn struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func read[In any](srv *mcp.Server, name, desc string, h func(context.Context, In) (json.RawMessage, error)) {
	add(srv, name, desc, true, h)
}

func write[In any](srv *mcp.Server, name, desc string, h func(context.Context, In) (json.RawMessage, error)) {
	add(srv, name, desc, false, h)
}

func add[In any](srv *mcp.Server, name, desc string, readOnly bool, h func(context.Context, In) (json.RawMessage, error)) {
	tool := &mcp.Tool{Name: name, Description: desc, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: readOnly}}
	if !readOnly {
		destructive := true
		tool.Annotations.DestructiveHint = &destructive
	}
	// Out is any so the SDK does not invent an output schema. App payloads
	// are objects or arrays, and a schema for json.RawMessage rejects objects.
	mcp.AddTool(srv, tool, func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		raw, err := h(ctx, in)
		if err != nil {
			slog.Warn(name, "err", err)
			return nil, nil, err
		}
		var out any
		if err := json.Unmarshal(raw, &out); err != nil {
			return nil, nil, err
		}
		return nil, out, nil
	})
}
