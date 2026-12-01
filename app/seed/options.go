package seed

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
	iiifuri "github.com/go-iiif/go-iiif/v8/uri"
	"github.com/sfomuseum/go-flags/flagset"
)

// TileSeedOnCompleteFunc is a callback invoked after tiles for an image have been seeded (or seeding failed).
// It is passed the (possibly per-image) config, the source and target identifiers, the number of tiles
// seeded and the error, if any, returned by seeding. A returned error is logged but otherwise ignored.
type TileSeedOnCompleteFunc func(*iiifconfig.Config, string, string, int, error) error

// RunOptions defines the options for seeding tiles.
type RunOptions struct {
	// Config is the go-iiif config.
	Config *iiifconfig.Config `json:"config"`
	// Mode is how images are seeded: "cli", "csv", "fsnotify" or "lambda".
	Mode string `json:"mode"`
	// Endpoint is the endpoint (scheme, host and optionally port) that will serve the tiles; it is used to generate an info.json for each image.
	Endpoint string `json:"endpoint"`
	// Quality is the IIIF quality parameter of the tiles; "default" selects the configured default.
	Quality string `json:"quality"`
	// Format is the IIIF format parameter of the tiles.
	Format string `json:"format"`
	// Paths are the URIs (or, in "csv" mode, CSV file paths) to seed.
	Paths []string `json:"paths"`
	// ScaleFactors are the scale factors to seed tiles for.
	ScaleFactors []int `json:"scale_factors"`
	// Refresh re-creates tiles that already exist. It is not assigned from a flag by RunOptionsFromFlagSet.
	Refresh bool `json:"refresh"`
	// Workers is the number of images tiled concurrently (the -processes flag).
	Workers int `json:"workers"`
	// NoExtension removes any file extension from the target folder name. It is not assigned from a flag by RunOptionsFromFlagSet.
	NoExtension bool `json:"no_extension"`
	// GenerateHTML writes HTML/JavaScript/CSS assets alongside the tiles to display them as a "slippy" map.
	GenerateHTML bool `json:"generate_html"`
	// OnCompleteFuncs are callbacks invoked after each image has been seeded.
	OnCompleteFuncs []TileSeedOnCompleteFunc `json:",omitempty"`
	// URIFunc is the function used to turn a string into an iiifuri.URI.
	URIFunc iiifuri.URIInitializeFunc `json:",omitempty"`
	// Verbose enables verbose (debug) logging.
	Verbose bool `json:"verbose"`
}

// AddOnCompleteFunc appends fn to the callbacks invoked after each image has been seeded.
func (o *RunOptions) AddOnCompleteFunc(fn TileSeedOnCompleteFunc) {
	o.OnCompleteFuncs = append(o.OnCompleteFuncs, fn)
}

// RunOptionsFromFlagSet parses fs, assigns unset flags from "IIIF"-prefixed environment variables,
// loads the config, applies the -config-images-source-uri and -config-derivatives-cache-uri overrides,
// if present, parses the comma-separated -scale-factors and uses the remaining arguments as Paths.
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

	scales := make([]int, 0)

	for s := range strings.SplitSeq(scale_factors, ",") {

		s = strings.Trim(s, " ")
		scale, err := strconv.Atoi(s)

		if err != nil {
			return nil, fmt.Errorf("Failed to parse scale factor, %w", err)
		}

		scales = append(scales, scale)
	}

	paths := fs.Args()

	opts := &RunOptions{
		Mode:         mode,
		Config:       cfg,
		Endpoint:     endpoint,
		Quality:      quality,
		Format:       format,
		ScaleFactors: scales,
		Paths:        paths,
		Workers:      processes,
		GenerateHTML: generate_html,
		URIFunc:      iiifuri.NewURI,
		Verbose:      verbose,
	}

	return opts, nil
}

// TiledImageFromString creates a TiledImage from id using o.URIFunc and o.NoExtension.
func (o *RunOptions) TiledImageFromString(ctx context.Context, id string) (*TiledImage, error) {

	tile_uri, err := o.URIFunc(ctx, id)

	if err != nil {
		return nil, err
	}

	return TiledImageFromURI(tile_uri, o.NoExtension)
}
