package downloads

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/woodleighschool/stemma-plugins/internal/discovery"
	"github.com/woodleighschool/stemma/plugin"
)

// blackmagicOrigin is what the lock keeps to request a Blackmagic download
// again: never an expiring URL or registration data.
type blackmagicOrigin struct {
	DownloadID           string `json:"download_id"`
	RequiresRegistration bool   `json:"requires_registration"`
}

func blackmagic(client *http.Client) func(context.Context, plugin.ResolveRequest[discovery.BlackmagicConfig]) (plugin.ResolveResponse, error) {
	return func(ctx context.Context, request plugin.ResolveRequest[discovery.BlackmagicConfig]) (plugin.ResolveResponse, error) {
		if request.Method == "discover" {
			done := plugin.Stage(ctx, "Discovering vendor release")
			release, err := discovery.Blackmagic(ctx, client, request.Config)
			done(err, plugin.Detail(release.Version))
			if err != nil {
				return plugin.ResolveResponse{}, err
			}
			data, err := json.Marshal(blackmagicOrigin{DownloadID: release.DownloadID, RequiresRegistration: release.RequiresRegistration})
			return plugin.ResolveResponse{Origin: data, Version: release.Version, Immutable: true}, err
		}
		var locked blackmagicOrigin
		if err := json.Unmarshal(request.Origin, &locked); err != nil {
			return plugin.ResolveResponse{}, errors.New("blackmagic: invalid installer origin")
		}
		done := plugin.Stage(ctx, "Requesting Blackmagic download")
		release, err := discovery.BlackmagicDownload(ctx, client, request.Config, locked.DownloadID, locked.RequiresRegistration)
		done(err)
		if err != nil {
			return plugin.ResolveResponse{}, err
		}
		if err := validateRelease(release); err != nil {
			return plugin.ResolveResponse{}, err
		}
		return plugin.ResolveResponse{Download: &plugin.Download{URL: release.URL, Filename: release.Filename}}, nil
	}
}
