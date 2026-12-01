package http

import (
	"expvar"
	"fmt"
	"log/slog"
	gohttp "net/http"
	gourl "net/url"
	"path/filepath"
	"strings"
	"sync"

	"github.com/whosonfirst/go-sanitize"
)

// Expvar counters for derivative cache hits, misses and writes.
var cacheHit *expvar.Int
var cacheMiss *expvar.Int
var cacheSet *expvar.Int

// Expvar metrics for the number of transformations and their average duration in milliseconds.
var transformsCount *expvar.Int
var transformsAvgTime *expvar.Float

// Running totals (count and cumulative milliseconds) used to compute transformsAvgTime.
var transforms_counter int64
var transforms_timer int64

// timers_mu guards updates to the transformation timing metrics.
var timers_mu *sync.Mutex

// sanitize_opts are the options used to sanitize IIIF path parameters.
var sanitize_opts = sanitize.DefaultOptions()

// IIIFParameters holds the components of an IIIF Image API request URI,
// {identifier}/{region}/{size}/{rotation}/{quality}.{format}.
type IIIFParameters struct {
	// Identifier is the identifier of the source image.
	Identifier string
	// Region is the region parameter (for example "full", "square" or "x,y,w,h").
	Region string
	// Size is the size parameter (for example "full", "w," or "pct:n").
	Size string
	// Rotation is the rotation parameter, optionally prefixed with "!" to mirror.
	Rotation string
	// Quality is the quality parameter (for example "default", "color", "gray" or "bitonal").
	Quality string
	// Format is the output format extension without the leading dot (for example "jpg").
	Format string
}

// init registers the expvar metrics and initializes the timing state.
func init() {

	cacheHit = expvar.NewInt("CacheHit")
	cacheMiss = expvar.NewInt("CacheMiss")
	cacheSet = expvar.NewInt("CacheSet")

	transformsCount = expvar.NewInt("TransformsCount")
	transformsAvgTime = expvar.NewFloat("TransformsAvgTimeMS")

	transforms_counter = 0
	transforms_timer = 0

	timers_mu = new(sync.Mutex)
}

// LoggerWithRequest returns a logger annotated with the method, path and remote address of req.
// If logger is nil, slog.Default is used.
func LoggerWithRequest(req *gohttp.Request, logger *slog.Logger) *slog.Logger {

	if logger == nil {
		logger = slog.Default()
	}

	logger = logger.With("method", req.Method)
	// logger = logger.With("user agent", req.Header.Get("User-Agent"))
	logger = logger.With("path", req.URL.Path)
	logger = logger.With("remote addr", req.RemoteAddr)

	return logger
}

// EndpointFromRequest returns the scheme and host ("http://host" or "https://host", depending
// on whether the request used TLS) of req.
func EndpointFromRequest(req *gohttp.Request) string {

	scheme := "http"

	if req.TLS != nil {
		scheme = "https"
	}

	endpoint := fmt.Sprintf("%s://%s", scheme, req.Host)
	return endpoint
}

// GetIIIFParameter returns the sanitized and URL-unescaped value of the named path
// wildcard in req. It returns an error if sanitizing or unescaping fails, or if the
// value contains "../".
func GetIIIFParameter(req *gohttp.Request, key string) (string, error) {

	raw := req.PathValue(key)

	value, err := sanitize.SanitizeString(raw, sanitize_opts)

	if err != nil {
		return "", err
	}

	value, err = gourl.QueryUnescape(value)

	if err != nil {
		return "", err
	}

	// This should be already be stripped out by the time we get here but just
	// in case... (20160926/thisisaaronland)

	if strings.Contains(value, "../") {
		return "", fmt.Errorf("Invalid key %s", key)
	}

	return value, nil
}

// GetIIIFParameters derives the IIIF Image API parameters from the path wildcards of req
// ("identifier", "region", "size", "rotation" and "quality_dot_format"). The last is split
// on its file extension into quality and format.
func GetIIIFParameters(req *gohttp.Request) (*IIIFParameters, error) {

	id, err := GetIIIFParameter(req, "identifier")

	if err != nil {
		return nil, err
	}

	region, err := GetIIIFParameter(req, "region")

	if err != nil {
		return nil, err
	}

	size, err := GetIIIFParameter(req, "size")

	if err != nil {
		return nil, err
	}

	rotation, err := GetIIIFParameter(req, "rotation")

	if err != nil {
		return nil, err
	}

	// START OF UNFORTUNATE but net/http URL pattern-mux stuff doesn't allow {foo}.{bar}

	quality_dot_format, err := GetIIIFParameter(req, "quality_dot_format")

	if err != nil {
		return nil, err
	}

	dot_format := filepath.Ext(quality_dot_format)
	format := strings.TrimLeft(dot_format, ".")

	quality := strings.Replace(quality_dot_format, dot_format, "", 1)

	// END OF UNFORTUNATE but net/http URL pattern-mux stuff doesn't allow {foo}.{bar}

	params := IIIFParameters{
		Identifier: id,
		Region:     region,
		Size:       size,
		Rotation:   rotation,
		Quality:    quality,
		Format:     format,
	}

	return &params, nil
}
