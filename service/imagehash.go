package service

import (
	"context"

	"github.com/corona10/goimagehash"
	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
	iiifimage "github.com/go-iiif/go-iiif/v8/image"
)

// init registers the "imagehash" service scheme.
func init() {
	MustRegisterService(context.Background(), "imagehash", initImageHashService)
}

// initImageHashService is the ServiceInitializationFunc for the "imagehash" scheme.
// initImageHashService is the ServiceInitializationFunc registered for the "imagehash" scheme.
func initImageHashService(ctx context.Context, cfg *iiifconfig.Config, im iiifimage.Image) (Service, error) {
	return NewImageHashService(cfg.ImageHashServiceConfig, im)
}

// ImageHashService is a Service that exposes the perceptual (average and difference) hashes of an image.
type ImageHashService struct {
	// Service is the embedded Service interface; it is omitted from JSON output.
	Service `json:",omitempty"`
	// ImageHashContext is the JSON-LD "@context" of the service.
	ImageHashContext string `json:"@context"`
	// ImageHashProfile is the profile URI of the service.
	ImageHashProfile string `json:"profile"`
	// ImageHashLabel is the label of the service.
	ImageHashLabel string `json:"label"`
	// ImageHashAvg is the string form of the average hash.
	ImageHashAvg string `json:"average,omitempty"`
	// ImageHashDiff is the string form of the difference hash.
	ImageHashDiff string `json:"difference,omitempty"`
}

// Context returns the JSON-LD context of the service.
func (s *ImageHashService) Context() string {
	return s.ImageHashContext
}

// Profile returns the profile of the service.
func (s *ImageHashService) Profile() string {
	return s.ImageHashProfile
}

// Label returns the label of the service.
func (s *ImageHashService) Label() string {
	return s.ImageHashLabel
}

// Value returns a map with "average" and "difference" hash strings.
func (s *ImageHashService) Value() any {
	return map[string]string{
		"average":    s.ImageHashAvg,
		"difference": s.ImageHashDiff,
	}
}

// NewImageHashService returns a Service containing the average and difference hashes of 'image'.
func NewImageHashService(cfg iiifconfig.ImageHashServiceConfig, image iiifimage.Image) (Service, error) {

	im, err := iiifimage.IIIFImageToGolangImage(image)

	if err != nil {
		return nil, err
	}

	// please do these concurrently

	avg_hash, err := goimagehash.AverageHash(im)

	if err != nil {
		return nil, err
	}

	diff_hash, err := goimagehash.DifferenceHash(im)

	if err != nil {
		return nil, err
	}

	s := ImageHashService{
		ImageHashContext: "x-urn:service:go-iiif#imagehash",
		ImageHashProfile: "x-urn:service:go-iiif#imagehash",
		ImageHashLabel:   "x-urn:service:go-iiif#imagehash",
		ImageHashAvg:     avg_hash.ToString(),
		ImageHashDiff:    diff_hash.ToString(),
	}

	return &s, nil
}
