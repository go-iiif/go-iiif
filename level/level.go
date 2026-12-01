// Package level provides the IIIF Image API compliance levels (0 and 2) supported by the server.
package level

import (
	"fmt"

	iiifcompliance "github.com/go-iiif/go-iiif/v8/compliance"
	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
)

// Level describes a level of IIIF Image API compliance served from a given endpoint.
type Level interface {
	// Compliance returns the Compliance used to validate image requests at this level.
	Compliance() iiifcompliance.Compliance
	// Endpoint returns the base URI of the image service.
	Endpoint() string
	// Profile returns the URI of the IIIF compliance level profile.
	Profile() string
}

// NewLevelFromConfig returns the Level for the compliance level ("0" or "2") set in
// config.Level.Compliance. Any other value results in an error.
func NewLevelFromConfig(config *iiifconfig.Config, endpoint string) (Level, error) {

	compliance := config.Level.Compliance

	switch compliance {
	case "0":
		return NewLevel0(config, endpoint)
	case "2":
		return NewLevel2(config, endpoint)
	default:
		return nil, fmt.Errorf("Invalid compliance level '%s'", compliance)
	}
}
