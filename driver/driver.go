package driver

import (
	"context"

	"github.com/aaronland/go-roster/v2"
	iiifcache "github.com/go-iiif/go-iiif/v8/cache"
	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
	iiifimage "github.com/go-iiif/go-iiif/v8/image"
	iiifsource "github.com/go-iiif/go-iiif/v8/source"
)

type Driver interface {
	NewImageFromConfigWithSource(context.Context, *iiifconfig.Config, iiifsource.Source, string) (iiifimage.Image, error)
	NewImageFromConfigWithCache(context.Context, *iiifconfig.Config, iiifcache.Cache, string) (iiifimage.Image, error)
	NewImageFromConfig(context.Context, *iiifconfig.Config, string) (iiifimage.Image, error)
}

var registry = roster.NewRegistry[Driver]()

type DriverInitializationFunc = roster.Factory[Driver]

func MustRegisterDriver(ctx context.Context, scheme string, fn DriverInitializationFunc) {

	err := RegisterDriver(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

func RegisterDriver(ctx context.Context, scheme string, fn DriverInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

func NewDriver(ctx context.Context, uri string) (Driver, error) {
	return registry.New(ctx, uri)
}

func Schemes() []string {
	return registry.Schemes(context.Background())
}
