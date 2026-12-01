// Package driver defines the Driver interface for graphics processing backends and a registry
// used to look up and instantiate drivers by URI scheme.
package driver

import (
	"context"

	"github.com/aaronland/go-roster/v2"
	iiifcache "github.com/go-iiif/go-iiif/v8/cache"
	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
	iiifimage "github.com/go-iiif/go-iiif/v8/image"
	iiifsource "github.com/go-iiif/go-iiif/v8/source"
)

// Driver is the interface implemented by graphics processing backends that create IIIF images.
type Driver interface {
	// NewImageFromConfigWithSource returns the image identified by the final string argument,
	// read from the given Source.
	NewImageFromConfigWithSource(context.Context, *iiifconfig.Config, iiifsource.Source, string) (iiifimage.Image, error)
	// NewImageFromConfigWithCache returns the image identified by the final string argument,
	// read from the given Cache.
	NewImageFromConfigWithCache(context.Context, *iiifconfig.Config, iiifcache.Cache, string) (iiifimage.Image, error)
	// NewImageFromConfig returns the image identified by the final string argument, with its
	// source derived from the given Config.
	NewImageFromConfig(context.Context, *iiifconfig.Config, string) (iiifimage.Image, error)
}

// registry maps URI schemes to Driver initialization functions.
var registry = roster.NewRegistry[Driver]()

// DriverInitializationFunc is a function used to create a Driver from a URI.
type DriverInitializationFunc = roster.Factory[Driver]

// MustRegisterDriver is like RegisterDriver but panics if registration fails.
func MustRegisterDriver(ctx context.Context, scheme string, fn DriverInitializationFunc) {

	err := RegisterDriver(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterDriver registers 'fn' as the function used to create Driver instances for 'scheme'.
func RegisterDriver(ctx context.Context, scheme string, fn DriverInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewDriver returns a new Driver for 'uri', using the initialization function registered for its scheme.
func NewDriver(ctx context.Context, uri string) (Driver, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the list of registered driver schemes.
func Schemes() []string {
	return registry.Schemes(context.Background())
}
