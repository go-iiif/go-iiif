// Package config defines the configuration types used by go-iiif and functions for loading them
// from files, environment variables, strings, readers and blob buckets.
package config

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/aaronland/gocloud/blob/bucket"
	"github.com/brunoga/deep"
	iiifdefaults "github.com/go-iiif/go-iiif/v8/defaults"
	"gocloud.dev/blob"
)

// Config is a struct containing configuration details for IIIF processes and services.
type Config struct {
	// Level is a `LevelConfig` instance detailing the IIIF level in use.
	Level LevelConfig `json:"level"`
	// Profile is a `ProfileConfig` instance detailing the IIIF profile in use.
	Profile ProfileConfig `json:"profile"`
	// Graphics is a `GraphicsConfig` instance detailing the graphics processor used for IIIF processes.
	Graphics GraphicsConfig `json:"graphics"`
	// Features is a `FeaturesConfig` instance detailing the IIIF features in use.
	Features FeaturesConfig `json:"features"`
	// Images is a `ImagesConfig` detailing how and where IIIF source images are stored.
	Images ImagesConfig `json:"images"`
	// Derivatives is a `DerivativesConfig` detailing how and where IIIF derivative images are stored.
	Derivatives DerivativesConfig `json:"derivatives"`
	// Primitive is a `PrimitiveConfig` detailing how `fogleman/primitive` images are generated.
	Primitive PrimitiveConfig `json:"primitive"`
	// PaletteServiceConfig details the colour palette extraction service.
	PaletteServiceConfig PaletteServiceConfig `json:"palette_service"`
	// BlurHashServiceConfig details the blurhash generation service.
	BlurHashServiceConfig BlurHashServiceConfig `json:"blurhash_service"`
	// ImageHashServiceConfig details the image hash service.
	ImageHashServiceConfig ImageHashServiceConfig `json:"imagehash_service"`
	// Custom holds optional application-specific configuration data.
	Custom any `json:"custom,omitempty"`
}

// Clone returns a deep copy of 'c'.
func (c *Config) Clone() (*Config, error) {

	new_c, err := deep.Copy(c)

	if err != nil {
		return nil, err
	}

	return new_c, nil
}

// ProfileConfig defines configuration details for the IIIF profile in use.
type ProfileConfig struct {
	// Services is a `ServicesConfig` instance detailing IIIF services in use.
	Services ServicesConfig `json:"services"`
}

// ServicesConfig defines configuration details for the IIIF services in use.
type ServicesConfig struct {
	// Enable is a list of service names to enable for IIIF processing.
	Enable ServicesToggle `json:"enable"`
}

// ServicesToggle is a list of IIIF service names.
type ServicesToggle []string

// PaletteServiceConfig details configuration details for colour palette extraction services.
// Under the hood this service uses the `aaronland/go-colours` package to do colour extraction.
type PaletteServiceConfig struct {
	// URI is the URI of the palette service.
	URI string `json:"uri"`
	// Extruders are the colour extruders used to extract colours.
	Extruders []ExtruderConfig `json:"extruders"`
	// Grid is the colour grid used to match extracted colours.
	Grid GridConfig `json:"grid"`
	// Palettes are the colour palettes used to match extracted colours.
	Palettes []PaletteConfig `json:"palettes"`
}

// ExtruderConfig defines configuration details for a colour extruder.
type ExtruderConfig struct {
	// A registered `aaronland/go-colours/extruder.Extruder` URI.
	URI string `json:"uri"`
	// The maximum number of colours for the extruder to return.
	Count int `json:"count"`
}

// GridConfig defines configuration details for a colour grid.
type GridConfig struct {
	// A registered `aaronland/go-colours/grid.Grid` URI.
	URI string `json:"uri"`
}

// PaletteConfig defines configuration details for a colour palette.
type PaletteConfig struct {
	// A registered `aaronland/go-colours/palette.Palette` URI.
	URI string `json:"uri"`
}

// BlurHashServiceConfig defines configuration details for blurhash generation services.
type BlurHashServiceConfig struct {
	// X is the number of blurhash components along the horizontal axis.
	X int `json:"x"`
	// Y is the number of blurhash components along the vertical axis.
	Y int `json:"y"`
	// Size is the size to which images are resized before the blurhash is computed.
	Size int `json:"size"`
}

// ImageHashServiceConfig defines configuration details for image hash services. It currently has no options.
type ImageHashServiceConfig struct {
}

// LevelConfig defines configuration details for the IIIF compliance level in use.
type LevelConfig struct {
	// Compliance is the IIIF compliance level, for example "2".
	Compliance string `json:"compliance"`
}

// FeaturesConfig defines configuration details for toggling and extending IIIF features.
type FeaturesConfig struct {
	// Enable maps feature categories to the features to enable.
	Enable FeaturesToggle `json:"enable"`
	// Disable maps feature categories to the features to disable.
	Disable FeaturesToggle `json:"disable"`
	// Append maps feature categories and names to additional feature definitions.
	Append FeaturesAppend `json:"append"`
}

// FeaturesToggle maps feature categories to lists of feature names.
type FeaturesToggle map[string][]string

// FeaturesAppend maps feature categories, then feature names, to additional feature definitions.
type FeaturesAppend map[string]map[string]FeaturesDetails

// FeaturesDetails describes a single IIIF feature.
type FeaturesDetails struct {
	// Syntax is the syntax of the feature in an IIIF request.
	Syntax string `json:"syntax"`
	// Required indicates whether the feature is required.
	Required bool `json:"required"`
	// Supported indicates whether the feature is supported.
	Supported bool `json:"supported"`
	// Match is an optional pattern used to match the feature.
	Match string `json:"match,omitempty"`
}

// ImagesConfig defines configuration details for source images.
type ImagesConfig struct {
	// Source details where source images are read from.
	Source SourceConfig `json:"source"`
	// Cache details how source images are cached.
	Cache CacheConfig `json:"cache"`
}

// DerivativesConfig defines configuration details for derivative images.
type DerivativesConfig struct {
	// Cache details how derivative images are cached.
	Cache CacheConfig `json:"cache"`
}

// GraphicsConfig defines configuration details for the graphics processor.
type GraphicsConfig struct {
	// Driver is the name of the graphics driver to use.
	Driver string `json:"driver"`
}

// SourceConfig defines configuration details for the location of source images.
type SourceConfig struct {
	// A valid go-iiif/source.Source URI.
	URI string `json:"uri"`
}

// PrimitiveConfig defines configuration details for using the `fogleman/primitive` package.
type PrimitiveConfig struct {
	// MaxIterations is the maximum number of iterations to perform when generating `fogleman/primitive` images.
	MaxIterations int `json:"max_iterations"`
}

// CacheConfig defines configuration details for caching objects.
type CacheConfig struct {
	// A valid go-iiif/cache.Cache URI.
	URI string `json:"uri"`
}

// NewConfigFromFlag is DEPRECATED and will simply hand off to the `NewConfigFromString` method.
func NewConfigFromFlag(flag string) (*Config, error) {
	slog.Warn("NewConfigFromFlag has been DEPRECATED. Please use NewConfigFromString instead.")
	return NewConfigFromString(flag)
}

// NewConfigFromString returns a new `Config` instance derived from 'str'. If 'str' starts with "env:" then the remainder
// of the string will be used as the environment variable to derive config data from. If 'str' starts with "{" then the entire
// string will be used to derive config data from. Otherwise 'str' is assumed to be the path of a local configuration file.
func NewConfigFromString(str string) (*Config, error) {

	if strings.HasPrefix(str, "env:") {

		env := strings.Replace(str, "env:", "", 1)
		env = strings.Trim(env, " ")

		if env == "" {
			return nil, errors.New("Invalid environment variable")
		}

		return NewConfigFromEnv(env)
	}

	if strings.HasPrefix(str, "{") {
		return NewConfigFromBytes([]byte(str))
	}

	return NewConfigFromFile(str)
}

// NewConfigFromFile returns a new `Config` instance derived from 'file' which is assumed to be a local file on disk.
func NewConfigFromFile(file string) (*Config, error) {

	body, err := os.ReadFile(file)

	if err != nil {
		return nil, err
	}

	return NewConfigFromBytes(body)
}

// NewConfigFromReader returns a new `Config` instance derived from 'r'.
func NewConfigFromReader(r io.Reader) (*Config, error) {

	body, err := io.ReadAll(r)

	if err != nil {
		return nil, fmt.Errorf("Failed to read config body, %w", err)
	}

	return NewConfigFromBytes(body)
}

// NewConfigFromBucket returns a new `Config` instance derived from the key 'key' in the `gocloud.dev/blob.Bucket` 'bucket'.
func NewConfigFromBucket(ctx context.Context, bucket *blob.Bucket, key string) (*Config, error) {

	r, err := bucket.NewReader(ctx, key, nil)

	if err != nil {
		return nil, fmt.Errorf("Failed to create new reader for '%s', %w", key, err)
	}

	defer r.Close()

	return NewConfigFromReader(r)
}

// NewConfigFromEnv returns a new `Config` instance derived from the JSON in the environment variable 'name'.
func NewConfigFromEnv(name string) (*Config, error) {

	env, ok := os.LookupEnv(name)

	if !ok {
		return nil, errors.New("Missing environment variable by that name")
	}

	return NewConfigFromBytes([]byte(env))
}

// NewConfigFromBytes returns a new `Config` instance derived from the JSON in 'body'.
func NewConfigFromBytes(body []byte) (*Config, error) {

	c := Config{}

	err := json.Unmarshal(body, &c)

	if err != nil {
		return nil, fmt.Errorf("Failed to unmarshal config, %w", err)
	}

	return &c, nil
}

// LoadConfig returns a new `Config` instance read from the key 'key' in the bucket identified by 'bucket_uri'.
// If 'bucket_uri' is the `defaults.URI` value then the embedded default "config.json" is used and 'key' is ignored.
func LoadConfig(ctx context.Context, bucket_uri string, key string) (*Config, error) {

	if bucket_uri == iiifdefaults.URI {

		key = "config.json"

		r, err := iiifdefaults.FS.Open(key)

		if err != nil {
			return nil, fmt.Errorf("Failed to load config (%s) from defaults, %w", key, err)
		}

		return NewConfigFromReader(r)
	}

	config_bucket, err := bucket.OpenBucket(ctx, bucket_uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to open config bucket, %w", err)
	}

	defer config_bucket.Close()

	return NewConfigFromBucket(ctx, config_bucket, key)
}
