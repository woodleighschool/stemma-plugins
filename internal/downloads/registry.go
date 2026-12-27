package downloads

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/woodleighschool/stemma-plugins/internal/discovery"
	"github.com/woodleighschool/stemma/plugin"
)

// Register adds the catalog's vendor resolvers.
func Register(registry *plugin.Registry, client *http.Client) error {
	if client == nil {
		return errors.New("download resolvers require an HTTP client")
	}
	for _, err := range []error{
		plugin.Register(registry, resolver("blackmagic"), blackmagic(client)),
		plugin.Register(registry, resolver("python"), configured(client, discovery.Python, nil)),
		plugin.Register(registry, resolver("cricut"), configured(client, discovery.Cricut, discovery.CricutDownload)),
		plugin.Register(registry, resolver("microsoft"), configured(client, discovery.Microsoft, nil)),
		plugin.Register(registry, resolver("epson"), configured(client, discovery.Epson, nil)),
		plugin.Register(registry, resolver("unity"), configured(client, discovery.Unity, nil)),
	} {
		if err != nil {
			return err
		}
	}
	return nil
}

func resolver(name string) plugin.Operation {
	return plugin.Operation{Name: name, Kind: "resolve", Resolver: &plugin.ResolverKind{Version: "3"}, Methods: []string{"validate", "discover", "run"}, SideEffects: "none"}
}

// origin is what the lock keeps to fetch a download again: its URL and the
// filename the vendor gives the file, which a first fetch needs.
type origin struct {
	URL      string `json:"url,omitempty"`
	Filename string `json:"filename"`
}

// configured adapts a vendor's discovery. A resolver that signs expiring URLs
// passes sign, and its origins keep only the filename to sign again.
func configured[C any](client *http.Client, discover func(context.Context, *http.Client, C) (discovery.Release, error), sign func(context.Context, *http.Client, C, string) (string, error)) func(context.Context, plugin.ResolveRequest[C]) (plugin.ResolveResponse, error) {
	return func(ctx context.Context, request plugin.ResolveRequest[C]) (plugin.ResolveResponse, error) {
		if request.Method == "discover" {
			done := plugin.Stage(ctx, "Discovering vendor release")
			release, err := discover(ctx, client, request.Config)
			done(err, plugin.Detail(release.Version))
			if err != nil {
				return plugin.ResolveResponse{}, err
			}
			if err := validateRelease(release); err != nil {
				return plugin.ResolveResponse{}, err
			}
			found := origin{URL: release.URL, Filename: release.Filename}
			if sign != nil {
				found.URL = ""
			}
			data, err := json.Marshal(found)
			return plugin.ResolveResponse{Origin: data, Version: release.Version}, err
		}
		var locked origin
		if err := json.Unmarshal(request.Origin, &locked); err != nil || sign != nil && locked.URL != "" {
			return plugin.ResolveResponse{}, errors.New("invalid installer origin")
		}
		release := discovery.Release{URL: locked.URL, Filename: locked.Filename}
		if sign != nil {
			address, err := sign(ctx, client, request.Config, locked.Filename)
			if err != nil {
				return plugin.ResolveResponse{}, err
			}
			release.URL = address
		}
		if err := validateRelease(release); err != nil {
			return plugin.ResolveResponse{}, err
		}
		return plugin.ResolveResponse{Download: &plugin.Download{URL: release.URL, Filename: release.Filename}}, nil
	}
}
