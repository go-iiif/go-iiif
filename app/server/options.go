package server

import (
	"context"
	"flag"
	"fmt"
	"log/slog"

	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
	"github.com/sfomuseum/go-flags/flagset"
)

// RunOptions defines the options for running the IIIF server.
type RunOptions struct {
	// Config is the go-iiif config.
	Config *iiifconfig.Config `json:"config"`
	// Host is the host name used when creating the IIIF level. It is not assigned by RunOptionsFromFlagSet.
	Host string `json:"host"`
	// ServerURI is a registered aaronland/go-http-server.Server URI describing where the server listens.
	ServerURI string `json:"server_uri"`
	// Example adds an example viewer endpoint (at /) to the server.
	Example bool `json:"example"`
	// Verbose enables verbose (debug) logging.
	Verbose bool `json:"verbose"`
}

// RunOptionsFromFlagSet parses fs, assigns unset flags from "IIIF"-prefixed environment variables,
// loads the config and applies the -config-images-source-uri and -config-derivatives-cache-uri
// overrides, if present.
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

	opts := &RunOptions{
		Config:    cfg,
		ServerURI: server_uri,
		Example:   example,
		Verbose:   verbose,
	}

	return opts, nil
}
