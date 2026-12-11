package material

import "embed"

//go:embed assets/*.svg assets_png/*.png
var embeddedFS embed.FS
