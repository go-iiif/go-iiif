package transform

import (
	"context"
	"flag"
	"fmt"
	"log/slog"

	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
	"github.com/sfomuseum/go-flags/flagset"
)

// RunOptions defines the options for transforming images.
type RunOptions struct {
	// Config is the go-iiif config.
	Config *iiifconfig.Config `json:"config"`
	// Mode is how images are transformed: "cli" or "lambda".
	Mode string `json:"mode"`
	// Region is the IIIF region parameter.
	Region string `json:"region"`
	// Size is the IIIF size parameter.
	Size string `json:"size"`
	// Rotation is the IIIF rotation parameter.
	Rotation string `json:"rotation"`
	// Quality is the IIIF quality parameter.
	Quality string `json:"quality"`
	// Format is the IIIF format parameter.
	Format string `json:"format"`
	// Paths are the URIs of the images to transform (in "cli" mode).
	Paths []string `json:"paths"`
	// Verbose enables verbose (debug) logging.
	Verbose bool `json:"verbose"`
}

// RunOptionsFromFlagSet parses fs, assigns unset flags from "IIIF"-prefixed environment variables,
// loads the config, applies the -config-images-source-uri and -config-derivatives-cache-uri overrides,
// if present, and uses the remaining arguments as Paths.
func RunOptionsFromFlagSet(ctx context.Context, fs *flag.FlagSet) (*RunOptions, error) {

	flagset.Parse(fs)

	err := flagset.SetFlagsFromEnvVars(fs, "IIIF")

	if err != nil {
		return nil, fmt.Errorf("Failed to assign tileseed tool flags from environment variables, %w", err)
	}

	cfg, err := iiifconfig.LoadConfig(ctx, config_source, config_name)

	if err != nil {
		return nil, err
	}

	if config_images_source_uri != "" {
		slog.Debug("Reassign images source", "uri", config_images_source_uri)
		cfg.Images.Source.URI = config_images_source_uri
	}

	if config_derivatives_cache_uri != "" {
		slog.Debug("Reassign derivatives cache", "uri", config_derivatives_cache_uri)
		cfg.Derivatives.Cache.URI = config_derivatives_cache_uri
	}

	// Do something with source and target here - mostly just a lot of CLI syntactic sugar
	// make it easier to quickly transform an image on disk

	paths := fs.Args()

	opts := &RunOptions{
		Mode:     mode,
		Config:   cfg,
		Region:   region,
		Size:     size,
		Rotation: rotation,
		Quality:  quality,
		Format:   format,
		Paths:    paths,
		Verbose:  verbose,
	}

	return opts, nil
}
