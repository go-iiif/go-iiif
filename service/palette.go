package service

// https://groups.google.com/forum/#!topic/iiif-discuss/sPU5BvSWEOo
// http://palette.davidnewbury.com/

import (
	"context"
	"encoding/json/v2"
	"fmt"

	"github.com/aaronland/go-colours"
	"github.com/aaronland/go-colours/extruder"
	"github.com/aaronland/go-colours/grid"
	"github.com/aaronland/go-colours/palette"
	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
	iiifimage "github.com/go-iiif/go-iiif/v8/image"
)

// init registers the "palette" service scheme.
func init() {
	MustRegisterService(context.Background(), "palette", initPaletteService)
}

// initPaletteService is the ServiceInitializationFunc for the "palette" scheme.
// initPaletteService is the ServiceInitializationFunc registered for the "palette" scheme.
func initPaletteService(ctx context.Context, cfg *iiifconfig.Config, im iiifimage.Image) (Service, error) {
	return NewPaletteService(cfg.PaletteServiceConfig, im)
}

// PaletteService is a Service that exposes the dominant colours of an image.
type PaletteService struct {
	// Service is the embedded Service interface; it is omitted from JSON output.
	Service `json:"-"`
	// PaletteContext is the JSON-LD "@context" of the service.
	PaletteContext string `json:"@context"`
	// PaletteProfile is the profile URI of the service.
	PaletteProfile string `json:"profile"`
	// PaletteLabel is the label of the service.
	PaletteLabel string `json:"label"`
	// Palette is the list of colours, each with its closest palette matches appended.
	Palette []colours.Colour `json:"palette,omitempty"`
}

// palette_colour is the JSON representation of a colours.Colour. The colours package
// types embed an interface, which encoding/json/v2 refuses to marshal.
type palette_colour struct {
	Name      string           `json:"name,omitempty"`
	Hex       string           `json:"hex"`
	Reference string           `json:"reference,omitempty"`
	Closest   []palette_colour `json:"closest,omitempty"`
}

func new_palette_colour(c colours.Colour) palette_colour {

	pc := palette_colour{
		Name:      c.Name(),
		Hex:       c.Hex(),
		Reference: c.Reference(),
	}

	// CommonColour doesn't implement Closest(); calling it would hit its nil embedded Colour.
	if cc, ok := c.(*colours.CommonColour); ok {

		for _, cl := range cc.CommonClosest {
			pc.Closest = append(pc.Closest, new_palette_colour(cl))
		}
	}

	return pc
}

// MarshalJSON returns the JSON representation of the service.
func (s *PaletteService) MarshalJSON() ([]byte, error) {

	out := struct {
		Context string           `json:"@context"`
		Profile string           `json:"profile"`
		Label   string           `json:"label"`
		Palette []palette_colour `json:"palette,omitempty"`
	}{
		Context: s.PaletteContext,
		Profile: s.PaletteProfile,
		Label:   s.PaletteLabel,
	}

	for _, c := range s.Palette {
		out.Palette = append(out.Palette, new_palette_colour(c))
	}

	return json.Marshal(out)
}

// Context returns the JSON-LD context of the service.
func (s *PaletteService) Context() string {
	return s.PaletteContext
}

// Profile returns the profile of the service.
func (s *PaletteService) Profile() string {
	return s.PaletteProfile
}

// Label returns the label of the service.
func (s *PaletteService) Label() string {
	return s.PaletteLabel
}

// Value returns the list of colours.
func (s *PaletteService) Value() any {
	return s.Palette
}

// NewPaletteService returns a Service containing the colours extruded from 'image' using the
// extruders in 'cfg'. Each colour is matched against every configured palette using the configured grid.
func NewPaletteService(cfg iiifconfig.PaletteServiceConfig, image iiifimage.Image) (Service, error) {

	ctx := context.Background()

	im, err := iiifimage.IIIFImageToGolangImage(image)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive image, %w", err)
	}

	extruders := make([]extruder.Extruder, len(cfg.Extruders))
	palettes := make([]palette.Palette, len(cfg.Palettes))

	extruder_counts := make(map[string]int)

	for idx, e_cfg := range cfg.Extruders {

		e, err := extruder.NewExtruder(ctx, e_cfg.URI)

		if err != nil {
			return nil, fmt.Errorf("Failed to create new extruder (%s), %w", e_cfg.URI, err)
		}

		extruder_counts[e.Name()] = e_cfg.Count
		extruders[idx] = e
	}

	for idx, p_cfg := range cfg.Palettes {

		p, err := palette.NewPalette(ctx, p_cfg.URI)

		if err != nil {
			return nil, fmt.Errorf("Failed to create new palette (%s), %w", p_cfg.URI, err)
		}

		palettes[idx] = p
	}

	gr, err := grid.NewGrid(ctx, cfg.Grid.URI)

	if err != nil {
		return nil, fmt.Errorf("Failed to create new grid (%s), %w", cfg.Grid.URI, err)
	}

	all_colours := make([]colours.Colour, 0)

	for _, ex := range extruders {

		max_colours := extruder_counts[ex.Name()]
		has_colours, err := ex.Colours(ctx, im, max_colours)

		if err != nil {
			return nil, fmt.Errorf("Failed to derive colours for extruder %s, %w", ex.Name(), err)
		}

		for _, c := range has_colours {

			for _, pl := range palettes {

				cl, err := gr.Closest(ctx, c, pl)

				if err != nil {
					return nil, fmt.Errorf("Failed to derive closest match for '%s' from '%s', %w", c, pl.Reference(), err)
				}

				err = c.AppendClosest(cl)

				if err != nil {
					return nil, fmt.Errorf("Failed to append closest colour to '%s', %w", c, err)
				}
			}

			all_colours = append(all_colours, c)
		}
	}

	s := PaletteService{
		PaletteContext: "x-urn:service:go-iiif#palette",
		PaletteProfile: "x-urn:service:go-iiif#palette",
		PaletteLabel:   "x-urn:service:go-iiif#palette",
		Palette:        all_colours,
	}

	return &s, nil
}
