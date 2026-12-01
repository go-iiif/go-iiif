package service

import (
	"context"
	_ "log"

	"github.com/aaronland/go-image/v2/resize"
	"github.com/buckket/go-blurhash"
	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
	iiifimage "github.com/go-iiif/go-iiif/v8/image"
)

// init registers the "blurhash" service scheme.
func init() {
	MustRegisterService(context.Background(), "blurhash", initBlurHashService)
}

// initBlurHashService is the ServiceInitializationFunc for the "blurhash" scheme.
// initBlurHashService is the ServiceInitializationFunc registered for the "blurhash" scheme.
func initBlurHashService(ctx context.Context, cfg *iiifconfig.Config, im iiifimage.Image) (Service, error) {
	return NewBlurHashService(cfg.BlurHashServiceConfig, im)
}

// BlurHashService is a Service that exposes the BlurHash of an image.
type BlurHashService struct {
	// Service is the embedded Service interface; it is omitted from JSON output.
	Service `json:",omitempty"`
	// BlurHashContext is the JSON-LD "@context" of the service.
	BlurHashContext string `json:"@context"`
	// BlurHashProfile is the profile URI of the service.
	BlurHashProfile string `json:"profile"`
	// BlurHashLabel is the label of the service.
	BlurHashLabel string `json:"label"`
	// BlurHash is the encoded BlurHash string.
	BlurHash string `json:"hash,omitempty"`
}

// Context returns the JSON-LD context of the service.
func (s *BlurHashService) Context() string {
	return s.BlurHashContext
}

// Profile returns the profile of the service.
func (s *BlurHashService) Profile() string {
	return s.BlurHashProfile
}

// Label returns the label of the service.
func (s *BlurHashService) Label() string {
	return s.BlurHashLabel
}

// Value returns the BlurHash string.
func (s *BlurHashService) Value() any {
	return s.BlurHash
}

// NewBlurHashService returns a Service containing the BlurHash of 'image'. The image is resized
// to cfg.Size and encoded with cfg.X by cfg.Y components.
func NewBlurHashService(cfg iiifconfig.BlurHashServiceConfig, image iiifimage.Image) (Service, error) {

	im, err := iiifimage.IIIFImageToGolangImage(image)

	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	im, err = resize.ResizeImage(ctx, im, cfg.Size)

	if err != nil {
		return nil, err
	}

	hash, err := blurhash.Encode(cfg.X, cfg.Y, im)

	if err != nil {
		return nil, err
	}

	s := BlurHashService{
		BlurHashContext: "x-urn:service:go-iiif#blurhash",
		BlurHashProfile: "x-urn:service:go-iiif#blurhash",
		BlurHashLabel:   "x-urn:service:go-iiif#blurhash",
		BlurHash:        hash,
	}

	return &s, nil
}
