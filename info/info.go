// Package info provides methods for producing IIIF Image API "info.json" records.
package info

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"strings"

	iiifimage "github.com/go-iiif/go-iiif/v8/image"
	iiiflevel "github.com/go-iiif/go-iiif/v8/level"
	iiifservice "github.com/go-iiif/go-iiif/v8/service"
)

// IMAGE_PROTOCOL is the URI for the IIIF Image API protocol.
const IMAGE_PROTOCOL string = "http://iiif.io/api/image"

// IMAGE_V2_CONTEXT is the URI for the IIIF Image API version 2 context.
const IMAGE_V2_CONTEXT string = "http://iiif.io/api/image/2/context.json"

// Size provides a struct for describing scaled (or resized) derivatives of an image.
type Size struct {
	// Height is the height in pixels of each derivative.
	Height int `json:"height"`
	// Width is the width in pixels of each derivative.
	Width int `json:"width"`
}

// Tile provides a struct for describing tiled representations of an image.
type Tile struct {
	// Height is the height in pixels of each tile.
	Height int `json:"height"`
	// Width is the width in pixels of each tile.
	Width int `json:"width"`
	// ScaleFactors is the list of scale factors applied to the source image to produce tiles.
	ScaleFactors []int `json:"scaleFactors"`
}

// Info provides a struct representing a IIIF Image API "info.json" record.
type Info struct {
	// Height is the height in pixels of the image being described.
	Height int `json:"height"`
	// Width is the width in pixels of the image being described.
	Width int `json:"width"`
	// Context is the IIIF API context for the image being described.
	Context string `json:"@context"`
	// Id is the ID (URI) of the image being described.
	Id string `json:"@id"`
	// Protocol is the IIIF API protocol used to describe this image.
	Protocol string `json:"protocol"`
	// Profile is the IIIF profile URI followed by the level (compliance) details for this image.
	Profile []any `json:"profile"`
	// Tiles is zero or more `Tile` entries describing zoomable tiles for this image.
	Tiles []*Tile `json:"tiles,omitempty"`
	// Sizes is zero or more `Size` entries describing derivative sizes for this image.
	Sizes []*Size `json:"sizes,omitempty"`
	// Services is zero or more `iiifservice.Service` entries describing additional or non-standard representations of this image.
	Services []iiifservice.Service `json:"service,omitempty"`
}

// New returns a new `Info` describing 'im' using IIIF level 'l' and the Image API represented by 'iiif_context'.
// The "@id" is the level's endpoint joined with the image identifier, and the profile is the
// level's profile URI followed by the level itself. It returns an error if the image dimensions
// can not be determined.
func New(iiif_context string, l iiiflevel.Level, im iiifimage.Image) (*Info, error) {

	dims, err := im.Dimensions()

	if err != nil {
		return nil, fmt.Errorf("Failed to derive dimensions for image, %w", err)
	}

	endpoint := strings.TrimRight(l.Endpoint(), "/")
	identifier := strings.TrimLeft(im.Identifier(), "/")
	id := fmt.Sprintf("%s/%s", endpoint, identifier)

	i := &Info{
		Context:  iiif_context,
		Protocol: IMAGE_PROTOCOL,
		Id:       id,
		Profile: []any{
			l.Profile(),
			l,
		},
		Height: dims.Height(),
		Width:  dims.Width(),
	}

	return i, nil
}

// MarshalJSON writes the JSON encoding of i to wr.
// Note that, unlike json.Marshaler, it writes to wr rather than returning bytes.
func (i *Info) MarshalJSON(wr io.Writer) error {
	return json.MarshalWrite(wr, i)
}
