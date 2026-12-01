// Package native provides a pure-Go IIIF image driver, registered as "native",
// built on the standard library image packages and anthonynsimon/bild.
package native

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"

	"github.com/aaronland/go-image/v2/colour"
	"github.com/aaronland/go-image/v2/decode"
	iiifcache "github.com/go-iiif/go-iiif/v8/cache"
	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
	iiifdriver "github.com/go-iiif/go-iiif/v8/driver"
	iiifimage "github.com/go-iiif/go-iiif/v8/image"
	iiifsource "github.com/go-iiif/go-iiif/v8/source"
)

func init() {

	err := iiifdriver.RegisterDriver(context.Background(), "native", NewNativeDriver)

	if err != nil {
		panic(err)
	}
}

// NativeDriver is an iiifdriver.Driver that creates NativeImage instances.
type NativeDriver struct {
	iiifdriver.Driver
}

// NewNativeDriver returns a new NativeDriver. The 'uri' is ignored.
func NewNativeDriver(ctx context.Context, uri string) (iiifdriver.Driver, error) {
	dr := &NativeDriver{}
	return dr, nil
}

// NewImageFromConfigWithSource reads the image 'id' from 'src', decodes it (applying any EXIF
// rotation), derives its colour model, converts Display P3 and Adobe RGB images accordingly,
// and returns the result as a NativeImage.
func (dr *NativeDriver) NewImageFromConfigWithSource(ctx context.Context, config *iiifconfig.Config, src iiifsource.Source, id string) (iiifimage.Image, error) {

	logger := slog.Default()
	logger = logger.With("source", src)
	logger = logger.With("id", id)

	// logger.Debug("New image from config with source")

	// New a src.NewReader(id) method...
	body, err := src.Read(id)

	if err != nil {
		return nil, fmt.Errorf("Failed to read body for '%s', %w", id, err)
	}

	buf := bytes.NewReader(body)

	decode_opts := &decode.DecodeImageOptions{
		Rotate: true,
	}

	img, img_fmt, _, err := decode.DecodeImageWithOptions(ctx, buf, decode_opts)

	if err != nil {
		return nil, fmt.Errorf("Failed to decode image, %w", err)
	}

	_, err = buf.Seek(0, 0)

	if err != nil {
		return nil, fmt.Errorf("Failed to rewind buffer, %w", err)
	}

	model, err := colour.DeriveModel(buf)

	if err != nil {
		slog.Debug("Unable to derive model for image, default to unknown", "id", id, "error", err)
		model = colour.UnknownModel
	}

	// logger.Debug("New Golang image", "format", img_fmt, "model", model)

	switch model {
	case colour.AppleDisplayP3Model:
		img = colour.ToDisplayP3(img)
	case colour.AdobeRGBModel:
		img = colour.ToAdobeRGB(img)
	case colour.UnknownModel, colour.SRGBModel:
		// pass
	default:
		// pass
	}

	im := NativeImage{
		config:    config,
		source:    src,
		source_id: id,
		id:        id,
		img:       img,
		format:    img_fmt,
		model:     model,
	}

	return &im, nil
}

// NewImageFromConfigWithCache returns the image 'id', using the body stored in 'cache' if present.
// Otherwise the image is created from the source defined in 'config' and its body is
// written to 'cache' in the background.
func (dr *NativeDriver) NewImageFromConfigWithCache(ctx context.Context, config *iiifconfig.Config, cache iiifcache.Cache, id string) (iiifimage.Image, error) {

	var image iiifimage.Image

	body, err := cache.Get(id)

	if err == nil {

		source, err := iiifsource.NewMemorySourceWithKey(id, body)

		if err != nil {
			return nil, fmt.Errorf("Failed to derive memory source for '%s', %w", id, err)
		}

		image, err = dr.NewImageFromConfigWithSource(ctx, config, source, id)

		if err != nil {
			return nil, fmt.Errorf("Failed to derive image from source for '%s', %w", id, err)
		}

	} else {

		src, err := iiifsource.NewSource(ctx, config.Images.Source.URI)

		if err != nil {
			return nil, fmt.Errorf("Failed to create source for '%s', %w", id, err)
		}

		body, err := src.Read(id)

		if err != nil {
			return nil, fmt.Errorf("Failed to read body for '%s', %w", id, err)
		}

		mem_src, err := iiifsource.NewMemorySourceWithKey(id, body)

		if err != nil {
			return nil, fmt.Errorf("Failed to derive memory source for '%s', %w", id, err)
		}

		image, err = dr.NewImageFromConfigWithSource(ctx, config, mem_src, id)

		if err != nil {
			return nil, fmt.Errorf("Failed to derive image from config for '%s', %w", id, err)
		}

		// Cache the original bytes rather than re-encoding the decoded image, which is
		// slow, lossy, and races with any transformation applied to it.
		go func() {
			slog.Debug("Cache image source", "id", id)
			cache.Set(id, body)
		}()
	}

	return image, nil
}

// NewImageFromConfig returns the image 'id' read from the source defined by cfg.Images.Source.URI.
func (dr *NativeDriver) NewImageFromConfig(ctx context.Context, cfg *iiifconfig.Config, id string) (iiifimage.Image, error) {

	source, err := iiifsource.NewSource(ctx, cfg.Images.Source.URI)

	if err != nil {
		return nil, err
	}

	return dr.NewImageFromConfigWithSource(ctx, cfg, source, id)
}
