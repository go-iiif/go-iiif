// Package transform implements the application behind the iiif-transform tool, which
// applies a single IIIF Image API transformation to one or more images.
package transform

/*

go run cmd/iiif-transform/main.go \
	-config-images-source-uri file:///usr/local/src/go-iiif/static/example/images \
	-config-derivatives-cache-uri file:///usr/local/src/go-iiif/ \
	-region -1,-1,320,320 \
	spanking-cat.jpg

*/

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"path/filepath"

	aws_lambda "github.com/aws/aws-lambda-go/lambda"
	iiifaws "github.com/go-iiif/go-iiif/v8/aws"
	iiifcache "github.com/go-iiif/go-iiif/v8/cache"
	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
	iiifdriver "github.com/go-iiif/go-iiif/v8/driver"
	iiifimage "github.com/go-iiif/go-iiif/v8/image"
	iiiflevel "github.com/go-iiif/go-iiif/v8/level"
	iiifuri "github.com/go-iiif/go-iiif/v8/uri"
)

// Run parses the default flag set (see DefaultFlagSet) and transforms images accordingly.
func Run(ctx context.Context) error {
	fs := DefaultFlagSet()
	return RunWithFlagSet(ctx, fs)
}

// RunWithFlagSet derives RunOptions from fs and transforms images accordingly.
func RunWithFlagSet(ctx context.Context, fs *flag.FlagSet) error {

	opts, err := RunOptionsFromFlagSet(ctx, fs)

	if err != nil {
		return err
	}

	return RunWithOptions(ctx, opts)
}

// RunWithOptions builds a transformation from the region, size, rotation, quality and format in opts,
// validated against the compliance level of opts.Config, and applies it to images according to opts.Mode.
// In "cli" mode the URIs in opts.Paths are transformed. In "lambda" mode a Lambda handler is started which
// transforms the images named (by the base name of the S3 object key) in each incoming event record. Any other mode (including "fsnotify", although
// the -mode flag lists it) returns an error.
func RunWithOptions(ctx context.Context, opts *RunOptions) error {

	if opts.Verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	driver, err := iiifdriver.NewDriver(ctx, opts.Config.Graphics.Driver)

	if err != nil {
		return err
	}

	level, err := iiiflevel.NewLevelFromConfig(opts.Config, "http://127.0.0.1")

	if err != nil {
		return err
	}

	compliance := level.Compliance()

	transformation, err := iiifimage.NewTransformation(compliance, opts.Region, opts.Size, opts.Rotation, opts.Quality, opts.Format)

	if err != nil {
		return err
	}

	transform_opts := &TransformOptions{
		Config:         opts.Config,
		Driver:         driver,
		Transformation: transformation,
	}

	switch opts.Mode {

	case "cli":

		ctx := context.Background()
		to_transform := make([]iiifuri.URI, 0)

		for _, str_uri := range opts.Paths {

			u, err := iiifuri.NewURI(ctx, str_uri)

			if err != nil {
				return err
			}

			to_transform = append(to_transform, u)
		}

		err = TransformMany(ctx, transform_opts, to_transform...)

		if err != nil {
			return err
		}

	case "lambda":

		handler := func(ctx context.Context, ev iiifaws.Event) error {

			to_transform := make([]iiifuri.URI, 0)

			for _, r := range ev.Records {

				s3_entity := r.S3
				s3_obj := s3_entity.Object
				s3_key := s3_obj.Key

				s3_fname := filepath.Base(s3_key)

				u, err := iiifuri.NewURI(ctx, s3_fname)

				if err != nil {
					return err
				}

				to_transform = append(to_transform, u)
			}

			err := TransformMany(ctx, transform_opts, to_transform...)

			if err != nil {
				return err
			}

			return nil
		}

		aws_lambda.Start(handler)

	default:
		return fmt.Errorf("Unsupported mode")
	}

	return nil
}

// TransformOptions defines the options used by Transform and TransformMany.
type TransformOptions struct {
	// Config is the go-iiif config.
	Config *iiifconfig.Config
	// Driver is the graphics driver used to open and transform images.
	Driver iiifdriver.Driver
	// Transformation is the IIIF transformation to apply to each image.
	Transformation *iiifimage.Transformation
}

// TransformMany applies the transformation in opts to each of uris in turn, stopping at the first error.
func TransformMany(ctx context.Context, opts *TransformOptions, uris ...iiifuri.URI) error {

	for _, uri := range uris {

		err := Transform(ctx, opts, uri)

		if err != nil {
			return err
		}
	}

	return nil
}

// Transform applies the transformation in opts to the image at the origin of uri and writes the result
// to the derivatives cache using the target of uri. It returns an error if the transformation is empty.
func Transform(ctx context.Context, opts *TransformOptions, uri iiifuri.URI) error {

	origin := uri.Origin()
	target, err := uri.Target(nil)

	if err != nil {
		return err
	}

	if !opts.Transformation.HasTransformation() {
		return fmt.Errorf("No transformation")
	}

	iiif_image, err := opts.Driver.NewImageFromConfig(ctx, opts.Config, origin)

	if err != nil {
		return err
	}

	err = iiif_image.Transform(opts.Transformation)

	if err != nil {
		return err
	}

	cache, err := iiifcache.NewCache(ctx, opts.Config.Derivatives.Cache.URI)

	if err != nil {
		return err
	}

	err = cache.Set(target, iiif_image.Body())

	if err != nil {
		return err
	}

	return nil
}
