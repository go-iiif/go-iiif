// Package image defines the Image abstraction used by go-iiif and implements IIIF Image API
// transformations (region, size, rotation, quality and format) along with additional
// custom image processing functions.
package image

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"log/slog"
	"time"

	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"	
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	
	"github.com/aaronland/go-image/v2/colour"
	"github.com/aaronland/go-image/v2/decode"
	"github.com/aaronland/go-image/v2/encode"
	"github.com/dgraph-io/ristretto/v2"
)

// golang_image_cache holds decoded images, keyed by image identifier, to avoid repeated
// decoding. It is nil if the cache could not be created.
var golang_image_cache *ristretto.Cache[string, image.Image]

// init creates golang_image_cache, logging an error and leaving it nil on failure.
func init() {

	cache, err := ristretto.NewCache(&ristretto.Config[string, image.Image]{
		NumCounters: 1e7,     // number of keys to track frequency of (10M).
		MaxCost:     1 << 30, // maximum cost of cache (1GB).
		BufferItems: 64,      // number of keys per Get buffer.
	})

	if err != nil {
		slog.Error("Failed to set up golang image cache", "error", err)
		return
	}

	golang_image_cache = cache
}

// Image is the interface implemented by images that can be served and transformed.
type Image interface {
	// Identifier returns the identifier of the image.
	Identifier() string
	// Rename changes the identifier of the image.
	Rename(string) error
	// Transform applies a Transformation to the image, following the IIIF order of
	// implementation (http://iiif.io/api/image/2.1/#order-of-implementation).
	Transform(*Transformation) error
	// Update replaces the body of the image.
	Update([]byte) error
	// Body returns the encoded image bytes.
	Body() []byte
	// Format returns the format of the image (for example "jpg").
	Format() string
	// ContentType returns the MIME type of the image.
	ContentType() string
	// Dimensions returns the height and width of the image.
	Dimensions() (Dimensions, error)
	// ColourModel returns the colour model of the image.
	ColourModel() colour.Model
}

// Dimensions describes the size of an image in pixels.
type Dimensions interface {
	// Height returns the height in pixels.
	Height() int
	// Width returns the width in pixels.
	Width() int
}

// IIIFImageToGolangImage converts a go-iiif/image.Image instance to a Go language image.Image instance.
// Decoded images are cached for two minutes, keyed by the image identifier.
func IIIFImageToGolangImage(im Image) (image.Image, error) {

	logger := slog.Default()
	logger = logger.With("id", im.Identifier())

	t1 := time.Now()
	defer func() {
		logger.Debug("Time to transform image", "time", time.Since(t1))
	}()

	if golang_image_cache != nil {

		go_im, ok := golang_image_cache.Get(im.Identifier())

		if ok {
			logger.Debug("Cache HIT")
			return go_im, nil
		}

		logger.Debug("Cache MISS")
	}

	ctx := context.Background()

	im_buf := bytes.NewReader(im.Body())
	goimg, _, _, err := decode.DecodeImage(ctx, im_buf)

	if err != nil {
		logger.Error("Failed to convert image", "error", err)
		return nil, err
	}

	if golang_image_cache != nil {

		ttl := 2 * time.Minute
		ok := golang_image_cache.SetWithTTL(im.Identifier(), goimg, 1, ttl)

		if !ok {
			logger.Error("Failed to set cache for image", "error", err)
		}
	}

	return goimg, nil
}

// GolangImageToIIIFImage encodes a Go language image.Image instance using the content type
// of im and assigns the result to the body of im.
func GolangImageToIIIFImage(goimg image.Image, im Image) error {

	body, err := GolangImageToBytes(goimg, im.ContentType())

	if err != nil {
		return err
	}

	return im.Update(body)
}

// GolangImageToBytes encodes a Go language image.Image instance to a byte array. The
// content_type may be a format name or MIME type for JPEG, PNG, TIFF, BMP, HEIC or GIF;
// any other value results in an error.
func GolangImageToBytes(goimg image.Image, content_type string) ([]byte, error) {

	ctx := context.Background()
	wr := new(bytes.Buffer)
	var err error

	switch content_type {
	case "jpg", "jpeg", "image/jpeg":
		err = encode.EncodeJPEG(ctx, wr, goimg, nil, nil)
	case "png", "image/png":
		err = encode.EncodePNG(ctx, wr, goimg, nil)
	case "tiff", "image/tiff":
		err = encode.EncodeTIFF(ctx, wr, goimg, nil, nil)
	case "bmp", "image/bmp":
		err = encode.EncodeBMP(ctx, wr, goimg, nil)
	case "heic", "image/heic":
		err = encode.EncodeHEIC(ctx, wr, goimg, nil)
	case "gif", "image/gif":
		err = encode.EncodeGIF(ctx, wr, goimg, nil, nil)
	default:
		err = fmt.Errorf("Unsupported filetype (%s)", content_type)
	}

	if err != nil {
		return nil, err
	}

	return wr.Bytes(), nil
}

// ApplyColourModel converts im to the colour model (Display P3 or Adobe RGB). Unknown and sRGB
// models leave im unchanged, and other models are left unchanged with a logged warning.
func ApplyColourModel(im image.Image, model colour.Model) image.Image {

	switch model {
	case colour.AppleDisplayP3Model:
		im = colour.ToDisplayP3(im)
	case colour.AdobeRGBModel:
		im = colour.ToAdobeRGB(im)
	case colour.UnknownModel, colour.SRGBModel:
		// pass
	default:
		slog.Warn("Unknown or unsupported colour model", "model", model)
	}

	return im
}
