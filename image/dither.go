package image

import (
	"github.com/koyachi/go-atkinson"
)

// DitherImage replaces the body of im with a version dithered using the Atkinson algorithm.
func DitherImage(im Image) error {

	goimg, err := IIIFImageToGolangImage(im)

	if err != nil {
		return err
	}

	dithered, err := atkinson.Dither(goimg)

	if err != nil {
		return err
	}

	return GolangImageToIIIFImage(dithered, im)
}
