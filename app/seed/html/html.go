// Package html embeds the HTML, JavaScript and CSS assets used to display seeded tiles as a "slippy" map.
package html

import (
	"embed"
)

// FS contains the embedded HTML, CSS and JavaScript assets.
//
//go:embed *.html *.css *.js
var FS embed.FS
