package process

import (
	"context"
	"flag"
	"fmt"
	"log/slog"

	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
	iiifprocess "github.com/go-iiif/go-iiif/v8/process"
	iiifuri "github.com/go-iiif/go-iiif/v8/uri"
	"github.com/sfomuseum/go-flags/flagset"
)

// RunOptions defines the options for processing images.
type RunOptions struct {
	// Config is the go-iiif config.
	Config *iiifconfig.Config `json:"config"`
	// Instructions is the set of processing instructions to apply to each URI.
	Instructions iiifprocess.IIIFInstructionSet `json:"instructions"`
	// Mode is how images are processed: "cli", "fsnotify" or "lambda".
	Mode string `json:"mode"`
	// Paths are the URIs to process (in "cli" mode).
	Paths []string `json:"paths"`
	// Report enables writing a JSON process report for each URI.
	Report bool `json:"report"`
	// ReportBucketURI is the Go Cloud bucket URI reports are written to. If empty reports are written alongside derivatives.
	ReportBucketURI string `json:"report_bucket_uri"`
	// ReportTemplate is the URI template used to derive report filenames.
	ReportTemplate string `json:"report_template"`
	// ReportHTML enables writing an HTML page listing the images in each report. It implies Report.
	ReportHTML bool `json:"report_html"`
	// URIFunc is the function used to turn a string into an iiifuri.URI.
	URIFunc iiifuri.URIInitializeFunc `json:",omitempty"`
	// Verbose enables verbose (debug) logging.
	Verbose bool `json:"verbose"`
}

// RunOptionsFromFlagSet parses fs, assigns unset flags from "IIIF"-prefixed environment variables,
// loads the config and instructions files, applies the -config-images-source-uri and
// -config-derivatives-cache-uri overrides, if present, and uses the remaining arguments as Paths.
func RunOptionsFromFlagSet(ctx context.Context, fs *flag.FlagSet) (*RunOptions, error) {

	flagset.Parse(fs)

	err := flagset.SetFlagsFromEnvVars(fs, "IIIF")

	if err != nil {
		return nil, fmt.Errorf("Failed to assign tileseed tool flags from environment variables, %w", err)
	}

	cfg, err := iiifconfig.LoadConfig(ctx, config_source, config_name)

	if err != nil {
		return nil, fmt.Errorf("Failed to load config source: %s name: %s, %w", config_source, config_name, err)
	}

	if config_images_source_uri != "" {
		slog.Debug("Reassign images source", "uri", config_images_source_uri)
		cfg.Images.Source.URI = config_images_source_uri
	}

	if config_derivatives_cache_uri != "" {
		slog.Debug("Reassign derivatives cache", "uri", config_derivatives_cache_uri)
		cfg.Derivatives.Cache.URI = config_derivatives_cache_uri
	}

	instructions, err := iiifprocess.LoadInstructions(ctx, instructions_source, instructions_name)

	if err != nil {
		return nil, err
	}

	paths := fs.Args()

	opts := &RunOptions{
		Mode:            mode,
		Config:          cfg,
		Instructions:    instructions,
		Report:          report,
		ReportHTML:      report_html,
		ReportBucketURI: report_bucket_uri,
		ReportTemplate:  report_template,
		Paths:           paths,
		URIFunc:         iiifuri.NewURI,
		Verbose:         verbose,
	}

	return opts, nil
}
