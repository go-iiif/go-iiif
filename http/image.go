package http

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	gohttp "net/http"
	"strings"
	"sync/atomic"
	"time"

	iiifcache "github.com/go-iiif/go-iiif/v8/cache"
	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
	iiifdriver "github.com/go-iiif/go-iiif/v8/driver"
	iiifimage "github.com/go-iiif/go-iiif/v8/image"
	iiiflevel "github.com/go-iiif/go-iiif/v8/level"
)

// ImageHandler returns a handler that serves IIIF Image API image requests.
// It validates the requested transformation against the configured compliance level and
// serves the result from derivatives_cache if present. Otherwise the source image is
// loaded using images_cache, transformed, cached in derivatives_cache and returned.
// Invalid requests yield 400, unknown images 404 and other failures 500.
func ImageHandler(config *iiifconfig.Config, driver iiifdriver.Driver, images_cache iiifcache.Cache, derivatives_cache iiifcache.Cache) (gohttp.HandlerFunc, error) {

	fn := func(rsp gohttp.ResponseWriter, req *gohttp.Request) {

		ctx := req.Context()
		logger := LoggerWithRequest(req, nil)

		t1 := time.Now()

		defer func() {
			logger.Debug("Time to process request", "time", time.Since(t1))
		}()

		params, err := GetIIIFParameters(req)

		if err != nil {
			logger.Error("Failed to derive IIIF parameters", "error", err)
			gohttp.Error(rsp, "Bad request", gohttp.StatusBadRequest)
			return
		}

		logger = logger.With("identifier", params.Identifier)

		endpoint := EndpointFromRequest(req)
		logger = logger.With("endpoint", endpoint)

		level, err := iiiflevel.NewLevelFromConfig(config, endpoint)

		if err != nil {
			logger.Error("Failed to derive level from config", "error", err)
			gohttp.Error(rsp, "Internal server error", gohttp.StatusInternalServerError)
			return
		}

		compliance := level.Compliance()

		transformation, err := iiifimage.NewTransformation(compliance, params.Region, params.Size, params.Rotation, params.Quality, params.Format)

		if err != nil {
			logger.Error("Failed to derive new transformation", "error", err)
			gohttp.Error(rsp, "Bad request", gohttp.StatusBadRequest)
			return
		}

		if !transformation.HasTransformation() {
			logger.Error("Transformation is missing.. transformation")
			gohttp.Error(rsp, "Internal server error", gohttp.StatusInternalServerError)
			return
		}

		key := derivative_cache_key(config.Images.Source.URI, params.Identifier, transformation)
		body, err := derivatives_cache.Get(key)

		if err == nil {

			logger.Debug("Derivative cache hit", "key", key)
			cacheHit.Add(1)

			rsp.Header().Set("Content-Type", content_type_for_body(params.Format, body))
			rsp.Write(body)
			return
		}

		logger.Info("Derivative cache miss", "key", key)
		cacheMiss.Add(1)

		image, err := driver.NewImageFromConfigWithCache(ctx, config, images_cache, params.Identifier)

		if err != nil {
			logger.Warn("Failed to retrieve image", "error", err)
			gohttp.Error(rsp, "Not found", gohttp.StatusNotFound)
			return
		}

		tr1 := time.Now()
		err = image.Transform(transformation)
		tr2 := time.Since(tr1)

		if err != nil {
			logger.Error("Failed to apply transformation", "error", err)

			if errors.Is(err, iiifimage.ErrInvalidTransformation) {
				gohttp.Error(rsp, "Bad request", gohttp.StatusBadRequest)
				return
			}

			gohttp.Error(rsp, "Internal server error", gohttp.StatusInternalServerError)
			return
		}

		go func(t time.Duration) {

			logger.Debug("Time to transform", "time", t)

			ns := t.Nanoseconds()
			ms := ns / (int64(time.Millisecond) / int64(time.Nanosecond))

			timers_mu.Lock()

			counter := atomic.AddInt64(&transforms_counter, 1)
			timer := atomic.AddInt64(&transforms_timer, ms)

			avg := float64(timer) / float64(counter)

			transformsCount.Add(1)
			transformsAvgTime.Set(avg)

			timers_mu.Unlock()
		}(tr2)

		out := image.Body()

		if len(out) == 0 {
			logger.Error("Transformed image has an empty body")
			gohttp.Error(rsp, "Internal server error", gohttp.StatusInternalServerError)
			return
		}

		go func(k string, b []byte) {
			logger.Debug("Set cache for image")
			derivatives_cache.Set(k, b)
			cacheSet.Add(1)

		}(key, out)

		rsp.Header().Set("Content-Type", image.ContentType())
		rsp.Write(out)
		return
	}

	h := gohttp.HandlerFunc(fn)
	return h, nil
}

func derivative_cache_key(source_uri, identifier string, t *iiifimage.Transformation) string {
	fields := [...]string{source_uri, identifier, t.Region, t.Size, t.Rotation, t.Quality, t.Format}

	// Length prefixes preserve field boundaries and the exact bytes of the source identifier.
	var encoded []byte
	for _, field := range fields {
		encoded = binary.AppendUvarint(encoded, uint64(len(field)))
		encoded = append(encoded, field...)
	}

	digest := sha256.Sum256(encoded)
	return "iiif-derivative-v1-" + hex.EncodeToString(digest[:])
}

// content_type_for_body returns the MIME type for 'format' (a file extension such as "jpg"),
// falling back to sniffing 'body' for formats that are not known.
func content_type_for_body(format string, body []byte) string {

	switch strings.ToLower(format) {
	case "jpg", "jpeg":
		return "image/jpeg"
	case "png":
		return "image/png"
	case "gif":
		return "image/gif"
	case "tif", "tiff":
		return "image/tiff"
	case "bmp":
		return "image/bmp"
	case "webp":
		return "image/webp"
	case "heic":
		return "image/heic"
	default:
		return gohttp.DetectContentType(body)
	}
}
