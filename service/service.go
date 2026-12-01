// Package service defines IIIF "related services" (see the links below) and a registry
// of implementations: blurhash, imagehash and palette.
package service

// http://iiif.io/api/image/2.1/#related-services
// http://iiif.io/api/annex/services/

import (
	"context"
	"fmt"

	"github.com/aaronland/go-roster/v2"
	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
	iiifimage "github.com/go-iiif/go-iiif/v8/image"
)

// registry maps URI schemes to ServiceInitializationFunc functions. Because a ServiceInitializationFunc
// needs a config and image (and so can't be a roster.Factory), the registry's factories simply return
// the registered ServiceInitializationFunc, which NewService then invokes.
var registry = roster.NewRegistry[ServiceInitializationFunc]()

// ServiceInitializationFunc is a function that creates a new Service for the image 'im'.
type ServiceInitializationFunc func(ctx context.Context, config *iiifconfig.Config, im iiifimage.Image) (Service, error)

// Service is a IIIF related service whose value is derived from an image.
type Service interface {
	// Context returns the JSON-LD "@context" of the service.
	Context() string
	// Profile returns the profile URI of the service.
	Profile() string
	// Label returns the label of the service.
	Label() string
	// Value returns the data computed by the service.
	Value() any
}

// NewService returns a new Service for the image 'im' using the initializer registered for the
// scheme of 'uri'.
func NewService(ctx context.Context, uri string, cfg *iiifconfig.Config, im iiifimage.Image) (Service, error) {

	init_func, err := registry.New(ctx, uri)

	if err != nil {
		return nil, err
	}

	return init_func(ctx, cfg, im)
}

// MustRegisterService is like RegisterService but panics if the registration fails.
// MustRegisterService is like RegisterService but panics if the initializer can not be registered.
func MustRegisterService(ctx context.Context, scheme string, init_func ServiceInitializationFunc) {

	err := RegisterService(ctx, scheme, init_func)

	if err != nil {
		panic(err)
	}
}

// RegisterService registers 'init_func' as the initializer for services with the URI scheme 'scheme'.
func RegisterService(ctx context.Context, scheme string, init_func ServiceInitializationFunc) error {

	if init_func == nil {
		return fmt.Errorf("Nothing to register for scheme '%s'", scheme)
	}

	factory := func(ctx context.Context, uri string) (ServiceInitializationFunc, error) {
		return init_func, nil
	}

	return registry.Register(ctx, scheme, factory)
}
