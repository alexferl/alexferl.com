package components

import "github.com/alexferl/templaui/bulma"

// BulmaLocalPrefix is the URL prefix under which the embedded Bulma
// stylesheet is served. The Bulma version is part of the path so the asset
// can be cached immutably across releases.
const BulmaLocalPrefix = "/static/css/bulma-" + bulma.Version + "/"

// BulmaLocalPath is the versioned URL of the embedded Bulma stylesheet.
const BulmaLocalPath = BulmaLocalPrefix + bulma.AssetPath
