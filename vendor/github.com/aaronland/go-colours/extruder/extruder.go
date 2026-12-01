package extruder

import (
	"context"
	"image"

	"github.com/aaronland/go-colours"
	"github.com/aaronland/go-roster/v2"
)

type Extruder interface {
	Colours(context.Context, image.Image, int) ([]colours.Colour, error)
	Name() string
}

// registry maps URI schemes to Extruder initialization functions.
var registry = roster.NewRegistry[Extruder]()

// ExtruderInitializationFunc is a function used to create a Extruder from a URI.
type ExtruderInitializationFunc = roster.Factory[Extruder]

// MustRegisterExtruder is like RegisterExtruder but panics if registration fails.
func MustRegisterExtruder(ctx context.Context, scheme string, fn ExtruderInitializationFunc) {

	err := RegisterExtruder(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterExtruder registers 'fn' as the function used to create Extruder instances for 'scheme'.
func RegisterExtruder(ctx context.Context, scheme string, fn ExtruderInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewExtruder returns a new Extruder for 'uri', using the initialization function registered for its scheme.
func NewExtruder(ctx context.Context, uri string) (Extruder, error) {
	return registry.New(ctx, uri)
}

// ExtruderSchemes returns the list of registered extruder schemes.
func ExtruderSchemes() []string {
	return registry.Schemes(context.Background())
}
