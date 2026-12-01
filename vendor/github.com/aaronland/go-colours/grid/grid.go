package grid

import (
	"context"

	"github.com/aaronland/go-colours"
	"github.com/aaronland/go-colours/palette"
	"github.com/aaronland/go-roster/v2"
)

type Grid interface {
	Closest(context.Context, colours.Colour, palette.Palette) (colours.Colour, error)
}

// registry maps URI schemes to Grid initialization functions.
var registry = roster.NewRegistry[Grid]()

// GridInitializationFunc is a function used to create a Grid from a URI.
type GridInitializationFunc = roster.Factory[Grid]

// MustRegisterGrid is like RegisterGrid but panics if registration fails.
func MustRegisterGrid(ctx context.Context, scheme string, fn GridInitializationFunc) {

	err := RegisterGrid(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterGrid registers 'fn' as the function used to create Grid instances for 'scheme'.
func RegisterGrid(ctx context.Context, scheme string, fn GridInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewGrid returns a new Grid for 'uri', using the initialization function registered for its scheme.
func NewGrid(ctx context.Context, uri string) (Grid, error) {
	return registry.New(ctx, uri)
}

// GridSchemes returns the list of registered grid schemes.
func GridSchemes() []string {
	return registry.Schemes(context.Background())
}
