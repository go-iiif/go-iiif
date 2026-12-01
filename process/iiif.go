package process

import (
	"context"
	"log/slog"

	iiifcache "github.com/go-iiif/go-iiif/v8/cache"
	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
	iiifdriver "github.com/go-iiif/go-iiif/v8/driver"
	iiifimage "github.com/go-iiif/go-iiif/v8/image"
	iiifuri "github.com/go-iiif/go-iiif/v8/uri"
)

// IIIFProcessor is a Processor that transforms images using a driver and reads and writes
// them through source and destination caches.
type IIIFProcessor struct {
	Processor
	config       *iiifconfig.Config
	driver       iiifdriver.Driver
	source_cache iiifcache.Cache
	dest_cache   iiifcache.Cache
}

// NewIIIFProcessor returns a new Processor whose caches are created from the images and
// derivatives cache URIs in 'config'.
func NewIIIFProcessor(ctx context.Context, config *iiifconfig.Config, driver iiifdriver.Driver) (Processor, error) {
	return NewIIIFProcessorWithCaches(ctx, config, driver, nil, nil)
}

// NewIIIFProcessorWithCaches returns a new Processor using the given caches. A nil 'source_cache'
// or 'dest_cache' is created from the images or derivatives cache URI in 'config', respectively.
func NewIIIFProcessorWithCaches(ctx context.Context, config *iiifconfig.Config, driver iiifdriver.Driver, source_cache iiifcache.Cache, dest_cache iiifcache.Cache) (Processor, error) {

	logger := slog.Default()
	logger.Debug("New IIIF processor with caches", "source", source_cache, "destination", dest_cache)

	if source_cache == nil {

		c, err := iiifcache.NewCache(ctx, config.Images.Cache.URI)

		if err != nil {
			return nil, err
		}

		logger.Debug("Created new IIIF processor source cache", "source", c)
		source_cache = c
	}

	if dest_cache == nil {

		c, err := iiifcache.NewCache(ctx, config.Derivatives.Cache.URI)

		if err != nil {
			return nil, err
		}

		logger.Debug("Created new IIIF processor destination cache", "destination", c)
		dest_cache = c
	}

	pr := IIIFProcessor{
		config:       config,
		driver:       driver,
		source_cache: source_cache,
		dest_cache:   dest_cache,
	}

	return &pr, nil
}

// ProcessURIWithInstructions transforms the image for 'u' according to 'i' using TransformURIWithInstructions.
// The 'label' is not used.
func (pr *IIIFProcessor) ProcessURIWithInstructions(ctx context.Context, u iiifuri.URI, label Label, i IIIFInstructions) (iiifuri.URI, iiifimage.Image, error) {
	return TransformURIWithInstructions(ctx, u, i, pr.config, pr.driver, pr.source_cache, pr.dest_cache)
}
