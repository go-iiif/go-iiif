package image

import (
	"github.com/anthonynsimon/bild/effect"
)

// CrispImageOptions defines the parameters for sharpening an image with CrispImage.
type CrispImageOptions struct {
	// Radius is the radius of the unsharp mask.
	Radius float64
	// Amount is the strength of the unsharp mask.
	Amount float64
	// Median is the median filter radius applied after sharpening.
	Median float64
}

// DefaultCrispImageOptions returns CrispImageOptions with a radius of 2.0, an amount of 0.5 and a median of 0.025.
func DefaultCrispImageOptions() *CrispImageOptions {

	opts := &CrispImageOptions{
		Radius: 2.0,
		Amount: 0.5,
		Median: 0.025,
	}

	return opts
}

// CrispImage sharpens im in place by applying an unsharp mask followed by a median filter.
func CrispImage(im Image, opts *CrispImageOptions) error {

	new_im, err := IIIFImageToGolangImage(im)

	if err != nil {
		return err
	}

	new_im = effect.UnsharpMask(new_im, opts.Radius, opts.Amount)
	new_im = effect.Median(new_im, opts.Median)

	return GolangImageToIIIFImage(new_im, im)
}
