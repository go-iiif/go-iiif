package colours

import (
	"context"

	"github.com/aaronland/go-roster/v2"
)

type Colour interface {
	Name() string
	Hex() string
	Reference() string
	Closest() []Colour
	AppendClosest(Colour) error // I don't love this... (20180605/thisisaaronland)
	String() string
}

// registry maps URI schemes to Colour initialization functions.
var registry = roster.NewRegistry[Colour]()

// ColourInitializationFunc is a function used to create a Colour from a URI.
type ColourInitializationFunc = roster.Factory[Colour]

// MustRegisterColour is like RegisterColour but panics if registration fails.
func MustRegisterColour(ctx context.Context, scheme string, fn ColourInitializationFunc) {

	err := RegisterColour(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterColour registers 'fn' as the function used to create Colour instances for 'scheme'.
func RegisterColour(ctx context.Context, scheme string, fn ColourInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewColour returns a new Colour for 'uri', using the initialization function registered for its scheme.
func NewColour(ctx context.Context, uri string) (Colour, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the list of registered colour schemes.
func Schemes() []string {
	return registry.Schemes(context.Background())
}
