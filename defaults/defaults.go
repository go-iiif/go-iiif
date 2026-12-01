// Package defaults embeds the default go-iiif configuration and instructions JSON files.
package defaults

import (
	"embed"
)

// FS is the embedded filesystem containing the default JSON files in this package,
// such as config.json and instructions.json.
//
//go:embed *.json
var FS embed.FS

// URI is the pseudo bucket URI used to indicate that data should be read from FS rather than a real bucket.
const URI string = "defaults://"
