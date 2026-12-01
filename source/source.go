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
// Also, _not_ using a sync.OnceFunc means we can call RegisterSchemes multiple times
// if and when multiple gomail-sender instances register themselves.

var register_mu = new(sync.RWMutex)
var register_map = map[string]bool{}

// Source is an interface representing a primary image source.
type Source interface {
	// Read returns the body of the file located at 'uri'.
	Read(uri string) ([]byte, error)
	// Close performs any final operations specific to a data source.
	Close() error
}

var registry = roster.NewRegistry[Source]()

type SourceInitializationFunc = roster.Factory[Source]

func MustRegisterSource(ctx context.Context, scheme string, fn SourceInitializationFunc) {

	err := RegisterSource(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

func RegisterSource(ctx context.Context, scheme string, fn SourceInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

func NewSource(ctx context.Context, uri string) (Source, error) {
	return registry.New(ctx, uri)
}

func Schemes() []string {
	return registry.Schemes(context.Background())
}
