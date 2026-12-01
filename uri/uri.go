package uri

import (
	"context"
	"net/url"
	"strings"

	"github.com/aaronland/go-roster/v2"
)

type URI interface {
	Scheme() string
	String() string
	Origin() string
	Target(*url.Values) (string, error)
}

// registry maps URI schemes to URI initialization functions.
var registry = roster.NewRegistry[URI]()

// URIInitializeFunc is a function used to create a URI from a URI.
type URIInitializeFunc = roster.Factory[URI]

// MustRegisterURI is like RegisterURI but panics if registration fails.
func MustRegisterURI(ctx context.Context, scheme string, fn URIInitializeFunc) {

	err := RegisterURI(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterURI registers 'fn' as the function used to create URI instances for 'scheme'.
func RegisterURI(ctx context.Context, scheme string, fn URIInitializeFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewURI returns a new URI for 'uri', using the initialization function registered for its scheme.
// A 'uri' with no scheme is treated as a path and resolved as a "file" URI.
func NewURI(ctx context.Context, uri string) (URI, error) {

	if !strings.Contains(uri, "://") {
		uri = "file:///" + strings.TrimLeft(uri, "/")
	}

	return registry.New(ctx, uri)
}

// Schemes returns the list of registered uri schemes.
func Schemes() []string {
	return registry.Schemes(context.Background())
}
