package uri

import (
	"context"
	"net/url"
	"testing"
)

func TestNewURI(t *testing.T) {

	ctx := context.Background()

	candidates := []string{
		"/tmp/example.jpg",
		"file:///tmp/example.jpg",
		"idsecret:///tmp/example.jpg?id=1234",
		"rewrite:///tmp/example.jpg?target=bob.jpg",
	}

	for _, str_uri := range candidates {

		_, err := NewURI(ctx, str_uri)

		if err != nil {
			t.Fatalf("Failed to create new IIIF URI for '%s', %v", str_uri, err)
		}
	}
}

type new_uri_resolution_case struct {
	name        string
	uri         string
	want_scheme string
	want_origin string
	want_target string
}

var new_uri_resolution_tests = []new_uri_resolution_case{
	{name: "bare path", uri: "/tmp/example.jpg", want_scheme: "file", want_origin: "tmp/example.jpg", want_target: "tmp/example.jpg"},
	{name: "relative path", uri: "example.jpg", want_scheme: "file", want_origin: "example.jpg", want_target: "example.jpg"},
	{name: "many leading slashes", uri: "///tmp/example.jpg", want_scheme: "file", want_origin: "tmp/example.jpg", want_target: "tmp/example.jpg"},
	{name: "explicit file", uri: "file:///tmp/example.jpg", want_scheme: "file", want_origin: "tmp/example.jpg", want_target: "tmp/example.jpg"},
	{name: "file with target", uri: "file:///tmp/example.jpg?target=other.jpg", want_scheme: "file", want_origin: "tmp/example.jpg", want_target: "other.jpg"},
	{name: "rewrite", uri: "rewrite:///tmp/example.jpg?target=bob.jpg", want_scheme: "rewrite", want_origin: "tmp/example.jpg", want_target: "bob.jpg"},
}

func TestNewURIResolution(t *testing.T) {

	ctx := context.Background()

	for _, tc := range new_uri_resolution_tests {

		t.Run(tc.name, func(t *testing.T) {

			u, err := NewURI(ctx, tc.uri)

			if err != nil {
				t.Fatalf("Failed to create URI for '%s', %v", tc.uri, err)
			}

			if u.Scheme() != tc.want_scheme {
				t.Errorf("Scheme: got '%s', want '%s'", u.Scheme(), tc.want_scheme)
			}

			if u.Origin() != tc.want_origin {
				t.Errorf("Origin: got '%s', want '%s'", u.Origin(), tc.want_origin)
			}

			target, err := u.Target(&url.Values{})

			if err != nil {
				t.Fatalf("Failed to derive target, %v", err)
			}

			if target != tc.want_target {
				t.Errorf("Target: got '%s', want '%s'", target, tc.want_target)
			}
		})
	}
}

func TestNewURIErrors(t *testing.T) {

	ctx := context.Background()

	for _, str_uri := range []string{"", "/", "///", "file:///", "nosuchscheme:///tmp/example.jpg"} {

		_, err := NewURI(ctx, str_uri)

		if err == nil {
			t.Errorf("Expected an error for '%s'", str_uri)
		}
	}
}

func FuzzNewURI(f *testing.F) {

	for _, tc := range new_uri_resolution_tests {
		f.Add(tc.uri)
	}

	for _, seed := range []string{"", "/", "://", "file://", "file:///../../etc/passwd", "idsecret:///a?id=", "rewrite:///a?target=", "%", "\x00"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, str_uri string) {

		u, err := NewURI(context.Background(), str_uri)

		if err != nil {
			return
		}

		if u.Scheme() == "" {
			t.Fatalf("URI for %q has an empty scheme", str_uri)
		}

		// Exercise the remaining methods; they must not panic.
		_ = u.String()
		_ = u.Origin()
		_, _ = u.Target(&url.Values{})
	})
}
