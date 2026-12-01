package service

import (
	"context"
	_ "log"

	"github.com/aaronland/go-image/v2/resize"
	"github.com/buckket/go-blurhash"
	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
	iiifimage "github.com/go-iiif/go-iiif/v8/image"
)

func init() {

	ctx := context.Background()
	err := RegisterService(ctx, "blurhash", initBlurHashService)

	if err != nil {
		panic(err)
	}
}

func initBlurHashService(ctx context.Context, cfg *iiifconfig.Config, im iiifimage.Image) (Service, error) {
	return NewBlurHashService(cfg.BlurHashServiceConfig, im)
}

// BlurHashService is a Service that exposes the BlurHash of an image.
type BlurHashService struct {
	Service         `json:",omitempty"`
	BlurHashContext string `json:"@context"`
	BlurHashProfile string `json:"profile"`
	BlurHashLabel   string `json:"label"`
	BlurHash        string `json:"hash,omitempty"`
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
