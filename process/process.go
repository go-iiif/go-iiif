// Package process applies sets of IIIF transformation instructions to images
// and reports on the results.
package process

import (
	"context"

	iiifimage "github.com/go-iiif/go-iiif/v8/image"
	iiifuri "github.com/go-iiif/go-iiif/v8/uri"
)

// Label is the name of a set of IIIF instructions (for example the size label of a derivative).
type Label string

// Processor is an interface for types that process URIs according to IIIF instructions.
type Processor interface {
	// ProcessURIWithInstructions applies the instructions to the image identified by the URI and
	// returns the URI of the derivative and the transformed image.
	ProcessURIWithInstructions(context.Context, iiifuri.URI, Label, IIIFInstructions) (iiifuri.URI, iiifimage.Image, error)
}
