package http

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	gohttp "net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	iiifcache "github.com/go-iiif/go-iiif/v8/cache"
	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
	"github.com/go-iiif/go-iiif/v8/defaults"
	iiifimage "github.com/go-iiif/go-iiif/v8/image"
	"github.com/go-iiif/go-iiif/v8/native"
)

const test_pattern = "/{identifier}/{region}/{size}/{rotation}/{quality_dot_format}"

type test_server struct {
	server      *httptest.Server
	derivatives iiifcache.Cache
	source_uri  string
}

func new_test_server(t *testing.T) *test_server {

	t.Helper()

	ctx := context.Background()

	body, err := defaults.FS.ReadFile("config.json")

	if err != nil {
		t.Fatalf("Failed to read default config, %v", err)
	}

	cfg, err := iiifconfig.NewConfigFromBytes(body)

	if err != nil {
		t.Fatalf("Failed to parse config, %v", err)
	}

	dr, err := native.NewNativeDriver(ctx, "native://")

	if err != nil {
		t.Fatalf("Failed to create driver, %v", err)
	}

	images_cache, err := iiifcache.NewMemoryCache(ctx, "memory://")

	if err != nil {
		t.Fatalf("Failed to create images cache, %v", err)
	}

	derivatives_cache, err := iiifcache.NewMemoryCache(ctx, "memory://")

	if err != nil {
		t.Fatalf("Failed to create derivatives cache, %v", err)
	}

	im := image.NewNRGBA(image.Rect(0, 0, 80, 40))

	for y := 0; y < 40; y++ {
		for x := 0; x < 80; x++ {
			im.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 3), G: uint8(y * 6), B: 128, A: 255})
		}
	}

	var b bytes.Buffer

	if err := png.Encode(&b, im); err != nil {
		t.Fatalf("Failed to encode fixture, %v", err)
	}

	if err := images_cache.Set("example.png", b.Bytes()); err != nil {
		t.Fatalf("Failed to seed images cache, %v", err)
	}

	// ristretto admits writes asynchronously.
	deadline := time.Now().Add(2 * time.Second)

	for {
		if _, err := images_cache.Get("example.png"); err == nil {
			break
		}

		if time.Now().After(deadline) {
			t.Fatalf("Seeded image never became available")
		}

		time.Sleep(5 * time.Millisecond)
	}

	h, err := ImageHandler(cfg, dr, images_cache, derivatives_cache)

	if err != nil {
		t.Fatalf("Failed to create handler, %v", err)
	}

	mux := gohttp.NewServeMux()
	mux.Handle(test_pattern, h)

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return &test_server{server: srv, derivatives: derivatives_cache, source_uri: cfg.Images.Source.URI}
}

func (s *test_server) get(t *testing.T, path string) (int, string, []byte) {

	t.Helper()

	rsp, err := gohttp.Get(s.server.URL + path)

	if err != nil {
		t.Fatalf("Failed to GET %s, %v", path, err)
	}

	defer rsp.Body.Close()

	var b bytes.Buffer

	if _, err := b.ReadFrom(rsp.Body); err != nil {
		t.Fatalf("Failed to read response, %v", err)
	}

	return rsp.StatusCode, rsp.Header.Get("Content-Type"), b.Bytes()
}

type image_handler_status_case struct {
	name string
	path string
	want int
}

var image_handler_status_tests = []image_handler_status_case{
	{name: "valid", path: "/example.png/full/40,/0/default.png", want: gohttp.StatusOK},
	{name: "valid jpg", path: "/example.png/0,0,40,40/!20,20/90/default.jpg", want: gohttp.StatusOK},
	{name: "unknown identifier", path: "/missing.png/full/40,/0/default.png", want: gohttp.StatusNotFound},
	{name: "bad region", path: "/example.png/nonsense/40,/0/default.png", want: gohttp.StatusBadRequest},
	{name: "bad size", path: "/example.png/full/nonsense/0/default.png", want: gohttp.StatusBadRequest},
	{name: "bad rotation", path: "/example.png/full/40,/abc/default.png", want: gohttp.StatusBadRequest},
	{name: "unsupported arbitrary rotation", path: "/example.png/full/40,/45/default.png", want: gohttp.StatusBadRequest},
	{name: "bad quality", path: "/example.png/full/40,/0/nonsense.png", want: gohttp.StatusBadRequest},
	{name: "bad format", path: "/example.png/full/40,/0/default.nonsense", want: gohttp.StatusBadRequest},
	{name: "region outside image", path: "/example.png/5000,5000,10,10/40,/0/default.png", want: gohttp.StatusBadRequest},
	{name: "size over limit", path: "/example.png/full/99999,/0/default.png", want: gohttp.StatusBadRequest},
}

func TestImageHandlerStatus(t *testing.T) {

	s := new_test_server(t)

	for _, tc := range image_handler_status_tests {

		t.Run(tc.name, func(t *testing.T) {

			code, _, _ := s.get(t, tc.path)

			if code != tc.want {
				t.Fatalf("GET %s: got %d, want %d", tc.path, code, tc.want)
			}
		})
	}
}

func TestImageHandlerResponse(t *testing.T) {

	s := new_test_server(t)

	code, ctype, body := s.get(t, "/example.png/full/40,/90/default.png")

	if code != gohttp.StatusOK {
		t.Fatalf("Unexpected status %d", code)
	}

	if ctype != "image/png" {
		t.Errorf("Unexpected content type '%s'", ctype)
	}

	im, _, err := image.Decode(bytes.NewReader(body))

	if err != nil {
		t.Fatalf("Response is not a decodable image, %v", err)
	}

	// 80x40 scaled to width 40 is 40x20, and a 90 degree rotation makes it 20x40.
	b := im.Bounds()

	if b.Dx() != 20 || b.Dy() != 40 {
		t.Errorf("Got %dx%d, want 20x40", b.Dx(), b.Dy())
	}
}

func TestImageHandlerDerivativeCache(t *testing.T) {

	s := new_test_server(t)

	path := "/example.png/full/40,/0/default.png"
	key := derivative_cache_key(s.source_uri, "example.png", &iiifimage.Transformation{
		Region: "full", Size: "40,", Rotation: "0", Quality: "color", Format: "png",
	})

	code, first_type, first := s.get(t, path)
	if code != gohttp.StatusOK {
		t.Fatalf("Unexpected status %d on uncached request", code)
	}

	deadline := time.Now().Add(2 * time.Second)

	for {
		if _, err := s.derivatives.Get(key); err == nil {
			break
		}

		if time.Now().After(deadline) {
			t.Fatal("derivative was not cached in time")
		}

		time.Sleep(10 * time.Millisecond)
	}

	code, second_type, second := s.get(t, path)

	if code != gohttp.StatusOK {
		t.Fatalf("Unexpected status %d on cached request", code)
	}

	if first_type != second_type {
		t.Errorf("Cached response has content type '%s', want '%s'", second_type, first_type)
	}

	if !bytes.Equal(first, second) {
		t.Errorf("Cached response differs from the original response")
	}
}

type derivative_cache_key_case struct {
	name       string
	source_uri string
	identifier string
}

var derivative_cache_key_tests = []derivative_cache_key_case{
	{name: "whitespace", source_uri: "memory://first", identifier: "a b.png"},
	{name: "literal percent", source_uri: "memory://first", identifier: "a%20b.png"},
	{name: "different source", source_uri: "memory://second", identifier: "a b.png"},
}

func TestDerivativeCacheKeyPreservesSourceIdentity(t *testing.T) {
	tr := &iiifimage.Transformation{Region: "full", Size: "40,", Rotation: "0", Quality: "color", Format: "png"}
	seen := make(map[string]string)

	for _, tc := range derivative_cache_key_tests {
		t.Run(tc.name, func(t *testing.T) {
			key := derivative_cache_key(tc.source_uri, tc.identifier, tr)
			if key != derivative_cache_key(tc.source_uri, tc.identifier, tr) {
				t.Fatal("key is not stable")
			}
			if previous, ok := seen[key]; ok {
				t.Fatalf("cache key aliases %s", previous)
			}
			seen[key] = tc.name
		})
	}
}

func TestImageHandlerConcurrent(t *testing.T) {

	s := new_test_server(t)

	paths := []string{
		"/example.png/full/40,/0/default.png",
		"/example.png/full/20,/90/default.jpg",
		"/example.png/0,0,40,40/!20,20/180/default.png",
	}

	var wg sync.WaitGroup

	for i := 0; i < 24; i++ {

		wg.Add(1)

		go func(path string) {

			defer wg.Done()

			rsp, err := gohttp.Get(s.server.URL + path)

			if err != nil {
				t.Errorf("Failed to GET %s, %v", path, err)
				return
			}

			rsp.Body.Close()

			if rsp.StatusCode != gohttp.StatusOK {
				t.Errorf("GET %s: got %d", path, rsp.StatusCode)
			}
		}(paths[i%len(paths)])
	}

	wg.Wait()
}
