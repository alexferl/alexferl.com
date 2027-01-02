package components

import (
	"strings"
	"sync/atomic"

	"github.com/alexferl/templaui/bulma"
)

// BulmaLocalPrefix is the URL prefix under which the embedded Bulma
// stylesheet is served. The Bulma version is part of the path so the asset
// can be cached immutably across releases.
const BulmaLocalPrefix = "/static/css/bulma-" + bulma.Version + "/"

// BulmaLocalPath is the versioned URL of the embedded Bulma stylesheet.
const BulmaLocalPath = BulmaLocalPrefix + bulma.AssetPath

// assetResolver resolves logical names under public to fingerprinted URLs.
var assetResolver atomic.Pointer[func(string) string]

// SetAssetResolver installs the zerohttp asset manifest used by AssetURL.
func SetAssetResolver(resolve func(string) string) {
	if resolve == nil {
		assetResolver.Store(nil)
		return
	}
	assetResolver.Store(&resolve)
}

// AssetURL returns the fingerprinted URL for a logical asset name such as
// "style.css" or "theme.js".
func AssetURL(name string) string {
	if resolve := assetResolver.Load(); resolve != nil {
		return (*resolve)(name)
	}
	return "/public/" + strings.TrimPrefix(name, "/")
}
