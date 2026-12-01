// Package process implements the application behind the iiif-process tool, which
// produces multiple derivatives of one or more images according to an instructions set.
package process

/*

go run cmd/iiif-process/main.go \
	-config-images-source-uri file:///usr/local/src/go-iiif/static/example/images \
	-config-derivatives-cache-uri file:///usr/local/src/go-iiif/work \
	-report \
	-report-bucket-uri file:///usr/local/src/go-iiif/work \
	-report-html \
	-verbose \
	'idsecret:///spanking-cat.jpg?id=9998&secret=abc&secret_o=def&format=jpg&label=x'

*/

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/url"
	"path/filepath"
	"strings"
	"sync"

	"github.com/aaronland/gocloud/blob/bucket"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/fsnotify/fsnotify"
	iiifaws "github.com/go-iiif/go-iiif/v8/aws"
	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
	iiifdriver "github.com/go-iiif/go-iiif/v8/driver"
	iiifprocess "github.com/go-iiif/go-iiif/v8/process"
	iiifuri "github.com/go-iiif/go-iiif/v8/uri"
	"gocloud.dev/blob"
)

// ProcessResultsReport maps the origin of each processed URI to the results of processing it.
type ProcessResultsReport map[string]any

// ProcessOptions defines the options used by ProcessMany and GenerateReports.
type ProcessOptions struct {
	// Config is the go-iiif config.
	Config *iiifconfig.Config
	// Driver is the graphics driver used to process images.
	Driver iiifdriver.Driver
	// Processor is the IIIF processor used to produce derivatives.
	Processor iiifprocess.Processor
	// Instructions is the set of processing instructions to apply to each URI.
	Instructions iiifprocess.IIIFInstructionSet
	// Report enables writing a JSON process report for each URI.
	Report bool
	// ReportTemplate is the URI template used to derive report filenames.
	ReportTemplate string
	// ReportBucket is the bucket JSON reports are written to. If nil reports are written to the derivatives cache.
	ReportBucket *blob.Bucket
	// GenerateReportHTML enables writing an HTML page listing the images in each report to the derivatives cache.
	GenerateReportHTML bool
}

// Run parses the default flag set (see DefaultFlagSet) and processes images accordingly.
func Run(ctx context.Context) error {
	fs := DefaultFlagSet()
	return RunWithFlagSet(ctx, fs)
}

// RunWithFlagSet derives RunOptions from fs and processes images accordingly.
func RunWithFlagSet(ctx context.Context, fs *flag.FlagSet) error {

	opts, err := RunOptionsFromFlagSet(ctx, fs)

	if err != nil {
		return err
	}

	return RunWithOptions(ctx, opts)
}

// RunWithOptions processes images according to opts.Mode. In "cli" mode the URIs in opts.Paths
// are processed and the function returns. In "fsnotify" mode the (file://) images source is watched
// and newly created files are processed until the process is stopped. In "lambda" mode a
// Lambda handler is started which processes the S3 objects named in each incoming event.
// Any other mode returns an error. If opts.ReportHTML is true then opts.Report is set to true.
func RunWithOptions(ctx context.Context, opts *RunOptions) error {

	if opts.Verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	var report_bucket *blob.Bucket

	if opts.ReportBucketURI != "" {

		b, err := bucket.OpenBucket(ctx, opts.ReportBucketURI)

		if err != nil {
			return fmt.Errorf("Failed to open report bucket, %w", err)
		}

		report_bucket = b
		defer report_bucket.Close()
	}

	driver, err := iiifdriver.NewDriver(ctx, opts.Config.Graphics.Driver)

	if err != nil {
		return fmt.Errorf("Failed to create new driver from config, %w", err)
	}

	pr, err := iiifprocess.NewIIIFProcessor(ctx, opts.Config, driver)

	if err != nil {
		return fmt.Errorf("Failed to create new IIIF processor, %w", err)
	}

	if opts.ReportHTML {
		slog.Info("-generate-html flag is true so automatically setting -report=true")
		opts.Report = true
	}

	process_opts := &ProcessOptions{
		Config:             opts.Config,
		Processor:          pr,
		Driver:             driver,
		Instructions:       opts.Instructions,
		Report:             opts.Report,
		ReportTemplate:     opts.ReportTemplate,
		ReportBucket:       report_bucket,
		GenerateReportHTML: opts.ReportHTML,
	}

	switch opts.Mode {

	case "cli":

		to_process := make([]iiifuri.URI, 0)

		for _, str_uri := range opts.Paths {

			u, err := opts.URIFunc(ctx, str_uri)

			if err != nil {
				return fmt.Errorf("URI Func for '%s' failed: %w", str_uri, err)
			}

			to_process = append(to_process, u)
		}

		_, err = ProcessMany(ctx, process_opts, to_process...)

		if err != nil {
			return fmt.Errorf("Failed to process many, %w", err)
		}

	case "fsnotify":

		images_source := opts.Config.Images.Source.URI

		u, err := url.Parse(images_source)

		if err != nil {
			return err
		}

		if u.Scheme != "file" {
			return fmt.Errorf("Invalid image source for -mode fsnotify")
		}

		root := u.Path

		logger := slog.Default()
		logger = logger.With("root", root)

		logger.Info("Watching filesystem")

		watcher, err := fsnotify.NewWatcher()

		if err != nil {
			return err
		}

		defer watcher.Close()

		done := make(chan bool)
		wg := new(sync.WaitGroup)

		go func() {

			for {
				select {
				case event, ok := <-watcher.Events:

					if !ok {
						return
					}

					if event.Op == fsnotify.Create {

						abs_path := event.Name

						rel_path := strings.Replace(abs_path, root, "", 1)
						rel_path = strings.TrimLeft(rel_path, "/")

						u, err := opts.URIFunc(ctx, rel_path)

						if err != nil {
							logger.Warn("Failed to parse path", "rel path", rel_path, "abs path", abs_path, "error", err)
							continue
						}

						_, err = ProcessMany(ctx, process_opts, u)

						if err != nil {
							logger.Warn("Failed to process path", "rel path", rel_path, "uri", u, "error", err)
							continue
						}
					}

				case err, ok := <-watcher.Errors:

					if !ok {
						return
					}

					logger.Error("Watch error", "error", err)
				}
			}
		}()

		err = watcher.Add(root)

		if err != nil {
			return err
		}

		<-done

		wg.Wait()

	case "lambda":

		handler := func(ctx context.Context, ev iiifaws.Event) error {

			to_process := make([]iiifuri.URI, 0)

			for _, r := range ev.Records {

				s3_entity := r.S3
				s3_obj := s3_entity.Object
				s3_key := s3_obj.Key

				s3_fname := filepath.Base(s3_key)

				u, err := opts.URIFunc(ctx, s3_fname)

				if err != nil {
					return err
				}

				to_process = append(to_process, u)
			}

			_, err = ProcessMany(ctx, process_opts, to_process...)

			if err != nil {
				return err
			}

			return nil
		}

		lambda.Start(handler)

	default:
		return fmt.Errorf("Unsupported mode")
	}

	return nil
}

// ProcessMany processes each of uris using the instructions in opts and returns a report
// mapping each URI's origin to its processing results. Processing stops at the first error, in which
// case the results gathered so far are returned alongside the error. If opts.Report is true a report
// is written for each URI; failures to write reports are logged but not returned.
func ProcessMany(ctx context.Context, opts *ProcessOptions, uris ...iiifuri.URI) (*ProcessResultsReport, error) {

	results := make(ProcessResultsReport)

	wg := new(sync.WaitGroup)

	for _, uri := range uris {

		origin := uri.Origin()

		logger := slog.Default()
		logger = logger.With("origin", origin)

		rsp, err := iiifprocess.ParallelProcessURIWithInstructionSet(ctx, opts.Config, opts.Driver, opts.Processor, opts.Instructions, uri)

		if err != nil {
			return &results, err
		}

		if opts.Report {

			uri_opts := &url.Values{}
			uri_opts.Set("format", "jpg") // this is made up (and not necessarily part of the instructions file)
			uri_opts.Set("label", "x")    // this is made up (and not necessarily part of the instructions file)

			target, err := uri.Target(uri_opts)

			if err != nil {
				logger.Error("Unable to generate target URL for report", "error", err)
			} else {

				report_name, err := iiifprocess.DeriveReportNameFromURI(ctx, uri, opts.ReportTemplate)

				if err == nil {

					var root string

					switch uri.(type) {
					case *iiifuri.IdSecretURI:
						root = filepath.Dir(target)
					default:
						root = target
					}

					key := filepath.Join(root, report_name)

					wg.Go(func() {

						err := GenerateReports(ctx, opts, key, rsp)

						if err != nil {
							logger.Error("Unable to write process report", "key", key, "error", err)
						}
					})

				} else {
					logger.Error("Unable to generate report name", "error", err)
				}
			}
		}

		results[origin] = rsp
	}

	wg.Wait()

	return &results, nil
}
