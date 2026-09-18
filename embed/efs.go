package embed

import "embed"

//go:embed all:dist
var FrontendFiles embed.FS
