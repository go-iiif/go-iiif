// Package source defines the Source interface for reading primary image bytes
// and a registry of implementations (blob, flickr, memory and RFC 6570 URI template).
package source

import (
	"context"
	"sync"

	"github.com/aaronland/go-roster/v2"
)

// In principle this could also be done with a sync.OnceFunc call but that will
// require that everyone uses Go 1.21 (whose package import changes broke everything)
// which is literally days old as I write this. So maybe a few releases after 1.21.
//
// Also, _not_ using a sync.OnceFunc means we can call the blob scheme registration multiple times
// if and when multiple gomail-sender instances register themselves.

// register_mu guards register_map, which tracks the blob schemes already registered
// so that they are not registered twice.
var register_mu = new(sync.RWMutex)

// register_map records the blob URI schemes that have been registered; see register_mu.
var register_map = map[string]bool{}

// Source is an interface representing a primary image source.
type Source interface {
	// Read returns the body of the file located at 'uri'.
	Read(uri string) ([]byte, error)
	// Close performs any final operations specific to a data source.
	Close() error
}

// registry holds the Source implementations registered by URI scheme.
var registry = roster.NewRegistry[Source]()

// SourceInitializationFunc is a function that creates a new Source from a URI.
type SourceInitializationFunc = roster.Factory[Source]

// MustRegisterSource registers 'fn' as the initializer for 'scheme' and panics on error.
func MustRegisterSource(ctx context.Context, scheme string, fn SourceInitializationFunc) {

	err := RegisterSource(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterSource registers 'fn' as the initializer for 'scheme'.
func RegisterSource(ctx context.Context, scheme string, fn SourceInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewSource returns a new Source using the initializer registered for the scheme of 'uri'.
func NewSource(ctx context.Context, uri string) (Source, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the list of schemes registered with RegisterSource.
func Schemes() []string {
	return registry.Schemes(context.Background())
}
