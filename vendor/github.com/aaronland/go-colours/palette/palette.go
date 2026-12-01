package palette

import (
	"context"
	"embed"

	"github.com/aaronland/go-colours"
	"github.com/aaronland/go-roster/v2"
)

//go:embed *.json
var FS embed.FS

type Palette interface {
	Reference() string
	Colours() []colours.Colour
}

// registry maps URI schemes to Palette initialization functions.
var registry = roster.NewRegistry[Palette]()

// PaletteInitializationFunc is a function used to create a Palette from a URI.
type PaletteInitializationFunc = roster.Factory[Palette]

// MustRegisterPalette is like RegisterPalette but panics if registration fails.
func MustRegisterPalette(ctx context.Context, scheme string, fn PaletteInitializationFunc) {

	err := RegisterPalette(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterPalette registers 'fn' as the function used to create Palette instances for 'scheme'.
func RegisterPalette(ctx context.Context, scheme string, fn PaletteInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewPalette returns a new Palette for 'uri', using the initialization function registered for its scheme.
func NewPalette(ctx context.Context, uri string) (Palette, error) {
	return registry.New(ctx, uri)
}

// PaletteSchemes returns the list of registered palette schemes.
func PaletteSchemes() []string {
	return registry.Schemes(context.Background())
}
