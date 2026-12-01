// Package example embeds the HTML, JavaScript and CSS assets of the example viewer served by the iiif-server tool.
package example

import (
	"embed"
)

// FS contains the embedded example assets.
//
//go:embed index.html *.css *.js
var FS embed.FS
