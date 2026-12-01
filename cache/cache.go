// Package cache provides a Cache interface and implementations for storing IIIF files in supported
// locations, including memory, GoCloud blob buckets (for example on disk or Amazon S3), and a null cache.
package cache

import (
	"context"
	"sync"

	"github.com/aaronland/go-roster/v2"
)

// In principle this could also be done with a sync.OnceFunc call but that will
// require that everyone uses Go 1.21 (whose package import changes broke everything)
// which is literally days old as I write this. So maybe a few releases after 1.21.
//
// Also, _not_ using a sync.OnceFunc means we can call RegisterSchemes multiple times
// if and when multiple gomail-sender instances register themselves.

// register_mu guards register_map, which records the schemes already registered by the
// Register*CacheSchemes functions so that they can safely be called more than once.
var register_mu = new(sync.RWMutex)
var register_map = map[string]bool{}

// Cache is the interface implemented by cache providers. Keys are provider-specific
// strings, typically relative paths or URIs.
type Cache interface {
	// Exists returns a boolean value indicating whether a key exists in the cache.
	Exists(string) bool
	// Get returns the value for a specific key in the cache.
	Get(string) ([]byte, error)
	// Set assigns the value for a specific key in the cache.
	Set(string, []byte) error
	// Unset removes a specific key from the cache.
	Unset(string) error
	// Close performs any final operations specific to a cache provider.
	Close() error
}

// registry maps URI schemes to Cache initialization functions.
var registry = roster.NewRegistry[Cache]()

// CacheInitializationFunc is a function used to create a Cache from a URI.
type CacheInitializationFunc = roster.Factory[Cache]

// MustRegisterCache is like RegisterCache but panics if registration fails.
func MustRegisterCache(ctx context.Context, scheme string, fn CacheInitializationFunc) {

	err := RegisterCache(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterCache registers 'fn' as the function used to create Cache instances for 'scheme'.
func RegisterCache(ctx context.Context, scheme string, fn CacheInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewCache returns a new Cache for 'uri', using the initialization function registered for its scheme.
func NewCache(ctx context.Context, uri string) (Cache, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the list of registered cache schemes.
func Schemes() []string {
	return registry.Schemes(context.Background())
}
