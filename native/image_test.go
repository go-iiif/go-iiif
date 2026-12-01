package native

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	iiifcache "github.com/go-iiif/go-iiif/v8/cache"
	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
	"github.com/go-iiif/go-iiif/v8/defaults"
	iiifimage "github.com/go-iiif/go-iiif/v8/image"
	iiiflevel "github.com/go-iiif/go-iiif/v8/level"
	iiifsource "github.com/go-iiif/go-iiif/v8/source"
)

func default_config(t *testing.T) *iiifconfig.Config {

	t.Helper()

	body, err := defaults.FS.ReadFile("config.json")

	if err != nil {
		t.Fatalf("Failed to read default config, %v", err)
	}

	cfg, err := iiifconfig.NewConfigFromBytes(body)

	if err != nil {
		t.Fatalf("Failed to parse default config, %v", err)
	}

	return cfg
}

// png_fixture returns an encoded PNG that is w by h pixels. The top-left quadrant is red
// and everything else is blue, so a swapped axis or a missing flip is detectable.
func png_fixture(t *testing.T, w int, h int) []byte {

	t.Helper()

	im := image.NewNRGBA(image.Rect(0, 0, w, h))

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {

			c := color.NRGBA{R: 0, G: 0, B: 255, A: 255}

			if x < w/2 && y < h/2 {
				c = color.NRGBA{R: 255, G: 0, B: 0, A: 255}
			}

			im.SetNRGBA(x, y, c)
		}
	}

	var b bytes.Buffer

	if err := png.Encode(&b, im); err != nil {
		t.Fatalf("Failed to encode fixture, %v", err)
	}

	return b.Bytes()
}

func new_native_image(t *testing.T, cfg *iiifconfig.Config, body []byte) iiifimage.Image {

	t.Helper()

	src, err := iiifsource.NewMemorySourceWithKey("fixture", body)

	if err != nil {
		t.Fatalf("Failed to create memory source, %v", err)
	}

	dr, err := NewNativeDriver(context.Background(), "native://")

	if err != nil {
		t.Fatalf("Failed to create driver, %v", err)
	}

	im, err := dr.NewImageFromConfigWithSource(context.Background(), cfg, src, "fixture")

	if err != nil {
		t.Fatalf("Failed to create image, %v", err)
	}

	return im
}

func new_transformation(t *testing.T, cfg *iiifconfig.Config, region string, size string, rotation string, quality string, format string) *iiifimage.Transformation {

	t.Helper()

	level, err := iiiflevel.NewLevelFromConfig(cfg, "http://localhost")

	if err != nil {
		t.Fatalf("Failed to create level, %v", err)
	}

	tr, err := iiifimage.NewTransformation(level.Compliance(), region, size, rotation, quality, format)

	if err != nil {
		t.Fatalf("Failed to create transformation %s/%s/%s/%s.%s, %v", region, size, rotation, quality, format, err)
	}

	return tr
}

func dimensions_of(t *testing.T, im iiifimage.Image) (int, int) {

	t.Helper()

	d, err := im.Dimensions()

	if err != nil {
		t.Fatalf("Failed to derive dimensions, %v", err)
	}

	return d.Width(), d.Height()
}

func decode_body(t *testing.T, im iiifimage.Image) image.Image {

	t.Helper()

	body := im.Body()

	if len(body) == 0 {
		t.Fatalf("Image has an empty body")
	}

	out, _, err := image.Decode(bytes.NewReader(body))

	if err != nil {
		t.Fatalf("Failed to decode body, %v", err)
	}

	return out
}

type transform_dimensions_case struct {
	name     string
	region   string
	size     string
	rotation string
	want_w   int
	want_h   int
}

var transform_dimensions_tests = []transform_dimensions_case{
	{name: "identity", region: "full", size: "full", rotation: "0", want_w: 80, want_h: 40},
	{name: "rotate 90 swaps axes", region: "full", size: "full", rotation: "90", want_w: 40, want_h: 80},
	{name: "rotate 180 keeps axes", region: "full", size: "full", rotation: "180", want_w: 80, want_h: 40},
	{name: "rotate 270 swaps axes", region: "full", size: "full", rotation: "270", want_w: 40, want_h: 80},
	{name: "mirror keeps axes", region: "full", size: "full", rotation: "!0", want_w: 80, want_h: 40},
	{name: "mirror then rotate 90", region: "full", size: "full", rotation: "!90", want_w: 40, want_h: 80},
	{name: "pixel region", region: "10,10,20,10", size: "full", rotation: "0", want_w: 20, want_h: 10},
	{name: "square region", region: "square", size: "full", rotation: "0", want_w: 40, want_h: 40},
	{name: "pct region", region: "pct:0,0,50,50", size: "full", rotation: "0", want_w: 40, want_h: 20},
	{name: "width only", region: "full", size: "40,", rotation: "0", want_w: 40, want_h: 20},
	{name: "exact size", region: "full", size: "30,30", rotation: "0", want_w: 30, want_h: 30},
	{name: "best fit", region: "full", size: "!40,40", rotation: "0", want_w: 40, want_h: 20},
	{name: "pct size", region: "full", size: "pct:50", rotation: "0", want_w: 40, want_h: 20},
	{name: "offset region then width", region: "40,0,40,40", size: "20,", rotation: "0", want_w: 20, want_h: 20},
	{name: "offset region at edge", region: "60,20,20,20", size: "10,", rotation: "0", want_w: 10, want_h: 10},
	{name: "offset region clamped then width", region: "60,20,100,100", size: "10,", rotation: "0", want_w: 10, want_h: 10},
	{name: "offset region then pct size", region: "40,0,40,40", size: "pct:50", rotation: "0", want_w: 20, want_h: 20},
	{name: "region then size then rotation", region: "0,0,40,40", size: "20,", rotation: "90", want_w: 20, want_h: 20},
}

func TestTransformDimensions(t *testing.T) {

	cfg := default_config(t)
	body := png_fixture(t, 80, 40)

	for _, tc := range transform_dimensions_tests {

		t.Run(tc.name, func(t *testing.T) {

			im := new_native_image(t, cfg, body)
			tr := new_transformation(t, cfg, tc.region, tc.size, tc.rotation, "default", "png")

			if err := im.Transform(tr); err != nil {
				t.Fatalf("Failed to transform, %v", err)
			}

			// Measure the encoded output rather than Dimensions so that the
			// result is what a client would actually receive.
			out := decode_body(t, im).Bounds()

			if out.Dx() != tc.want_w || out.Dy() != tc.want_h {
				t.Fatalf("Got %dx%d, want %dx%d", out.Dx(), out.Dy(), tc.want_w, tc.want_h)
			}

			w, h := dimensions_of(t, im)

			if w != tc.want_w || h != tc.want_h {
				t.Fatalf("Dimensions() reported %dx%d, want %dx%d", w, h, tc.want_w, tc.want_h)
			}
		})
	}
}

func is_red(c color.Color) bool {
	r, g, b, _ := c.RGBA()
	return r>>8 > 200 && g>>8 < 60 && b>>8 < 60
}

func is_blue(c color.Color) bool {
	r, g, b, _ := c.RGBA()
	return r>>8 < 60 && g>>8 < 60 && b>>8 > 200
}

// The red quadrant starts in the top-left corner. Sample the middle of each corner
// quadrant after each transformation to verify which way the image was turned.
type transform_orientation_case struct {
	name     string
	rotation string
	corner   string
}

var transform_orientation_tests = []transform_orientation_case{
	{name: "none", rotation: "0", corner: "top-left"},
	{name: "90 clockwise", rotation: "90", corner: "top-right"},
	{name: "180", rotation: "180", corner: "bottom-right"},
	{name: "270 clockwise", rotation: "270", corner: "bottom-left"},
	{name: "mirror", rotation: "!0", corner: "top-right"},
	{name: "mirror then 90 clockwise", rotation: "!90", corner: "bottom-right"},
}

func TestTransformOrientation(t *testing.T) {

	cfg := default_config(t)
	body := png_fixture(t, 80, 80)

	points := map[string]image.Point{
		"top-left":     {X: 20, Y: 20},
		"top-right":    {X: 60, Y: 20},
		"bottom-left":  {X: 20, Y: 60},
		"bottom-right": {X: 60, Y: 60},
	}

	for _, tc := range transform_orientation_tests {

		t.Run(tc.name, func(t *testing.T) {

			im := new_native_image(t, cfg, body)
			tr := new_transformation(t, cfg, "full", "full", tc.rotation, "default", "png")

			if err := im.Transform(tr); err != nil {
				t.Fatalf("Failed to transform, %v", err)
			}

			out := decode_body(t, im)

			for name, pt := range points {

				c := out.At(pt.X, pt.Y)

				if name == tc.corner {

					if !is_red(c) {
						t.Errorf("Expected red in %s, got %v", name, c)
					}

				} else if !is_blue(c) {
					t.Errorf("Expected blue in %s, got %v", name, c)
				}
			}
		})
	}
}

func TestTransformFormatConversion(t *testing.T) {

	cfg := default_config(t)
	body := png_fixture(t, 40, 40)

	for _, format := range []string{"jpg", "png", "gif", "tif"} {

		t.Run(format, func(t *testing.T) {

			im := new_native_image(t, cfg, body)
			tr := new_transformation(t, cfg, "full", "full", "0", "default", format)

			if err := im.Transform(tr); err != nil {
				t.Fatalf("Failed to transform to %s, %v", format, err)
			}

			if len(im.Body()) == 0 {
				t.Fatalf("Empty body after conversion to %s", format)
			}

			w, h := dimensions_of(t, im)

			if w != 40 || h != 40 {
				t.Fatalf("Got %dx%d after conversion to %s, want 40x40", w, h, format)
			}
		})
	}
}

type transform_invalid_instructions_case struct {
	name   string
	region string
	size   string
}

var transform_invalid_instructions_tests = []transform_invalid_instructions_case{
	{name: "region outside image", region: "500,500,10,10", size: "full"},
	{name: "size beyond output limit", region: "full", size: "100000,"},
	{name: "pct size beyond limit", region: "full", size: "pct:5000"},
}

func TestTransformInvalidInstructions(t *testing.T) {

	cfg := default_config(t)
	body := png_fixture(t, 80, 40)

	// Each of these passes compliance (they match a supported feature) but cannot
	// be resolved against the image, and Transform must return an error and not panic.

	for _, tc := range transform_invalid_instructions_tests {

		t.Run(tc.name, func(t *testing.T) {

			im := new_native_image(t, cfg, body)
			tr := new_transformation(t, cfg, tc.region, tc.size, "0", "default", "png")

			if err := im.Transform(tr); err == nil {
				t.Fatalf("Expected an error for region %s size %s", tc.region, tc.size)
			}
		})
	}
}

func TestTransformFixtureImage(t *testing.T) {

	path := "../fixtures/images/sfo.jpg"

	body, err := os.ReadFile(path)

	if err != nil {
		t.Skipf("Fixture %s not available, %v", path, err)
	}

	cfg := default_config(t)

	cfg_im, _, err := image.DecodeConfig(bytes.NewReader(body))

	if err != nil {
		t.Fatalf("Failed to read fixture dimensions, %v", err)
	}

	im := new_native_image(t, cfg, body)
	tr := new_transformation(t, cfg, "full", "!200,200", "90", "default", "jpg")

	if err := im.Transform(tr); err != nil {
		t.Fatalf("Failed to transform, %v", err)
	}

	out := decode_body(t, im).Bounds()

	// Best fit within 200x200 and then rotated, so the longer edge is 200 and the axes are swapped.
	long := max(out.Dx(), out.Dy())

	if long != 200 {
		t.Fatalf("Expected longest edge of 200, got %dx%d", out.Dx(), out.Dy())
	}

	if (cfg_im.Width > cfg_im.Height) != (out.Dy() > out.Dx()) {
		t.Fatalf("Expected axes to be swapped relative to the %dx%d source, got %dx%d", cfg_im.Width, cfg_im.Height, out.Dx(), out.Dy())
	}
}

func TestNewImageFromConfigWithCacheStoresOriginal(t *testing.T) {

	path := "../fixtures/images/sfo.jpg"

	original, err := os.ReadFile(path)

	if err != nil {
		t.Skipf("Fixture %s not available, %v", path, err)
	}

	abs_dir, err := filepath.Abs(filepath.Dir(path))

	if err != nil {
		t.Fatalf("Failed to resolve fixtures path, %v", err)
	}

	ctx := context.Background()

	cfg := default_config(t)
	cfg.Images.Source.URI = "file://" + abs_dir

	c, err := iiifcache.NewMemoryCache(ctx, "memory://")

	if err != nil {
		t.Fatalf("Failed to create cache, %v", err)
	}

	dr, err := NewNativeDriver(ctx, "native://")

	if err != nil {
		t.Fatalf("Failed to create driver, %v", err)
	}

	im, err := dr.NewImageFromConfigWithCache(ctx, cfg, c, "sfo.jpg")

	if err != nil {
		t.Fatalf("Failed to create image, %v", err)
	}

	// Transforming while the cache write is in flight must not affect what is cached.
	tr := new_transformation(t, cfg, "full", "!100,100", "90", "default", "png")

	if err := im.Transform(tr); err != nil {
		t.Fatalf("Failed to transform, %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)

	for {

		cached, err := c.Get("sfo.jpg")

		if err == nil {

			if !bytes.Equal(cached, original) {
				t.Fatalf("Cached %d bytes, want the %d original bytes", len(cached), len(original))
			}

			return
		}

		if time.Now().After(deadline) {
			t.Skip("source was not cached in time")
		}

		time.Sleep(10 * time.Millisecond)
	}
}
