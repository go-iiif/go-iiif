package image

// https://iiif.io/api/image/2.1/#image-request-parameters

import (
	"errors"
	"fmt"
	_ "log"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	iiifcompliance "github.com/go-iiif/go-iiif/v8/compliance"
)

// ErrInvalidTransformation is wrapped by errors returned when transformation instructions cannot be applied to an image.
var ErrInvalidTransformation = errors.New("Invalid transformation")

// Limits on requested output size, to prevent resource exhaustion by crafted requests.
// They are variables so that applications may override them at startup, before serving requests.
var (
	// MAX_OUTPUT_DIMENSION is the maximum width or height in pixels of a transformed image.
	MAX_OUTPUT_DIMENSION int = 32768
	// MAX_OUTPUT_PIXELS is the maximum total number of pixels (width * height) of a transformed image.
	MAX_OUTPUT_PIXELS int = 100_000_000
	// MAX_SIZE_PERCENT is the maximum value of a "pct:n" size parameter.
	MAX_SIZE_PERCENT float64 = 1000.0
)

// RegionInstruction describes the area of the source image to extract.
type RegionInstruction struct {
	// X is the horizontal offset in pixels of the region.
	X int
	// Y is the vertical offset in pixels of the region.
	Y int
	// Height is the height in pixels of the region.
	Height int
	// Width is the width in pixels of the region.
	Width int
	// SmartCrop is true if the offset should be determined by the image implementation
	// (for the "square" region or when x or y is -1).
	SmartCrop bool
}

// SizeInstruction describes the dimensions to scale an image to.
type SizeInstruction struct {
	// Height is the target height in pixels.
	Height int
	// Width is the target width in pixels.
	Width int
	// Force is true if the image should be scaled to exactly Width and Height without preserving aspect ratio.
	Force bool
}

// RotationInstruction describes how to rotate and mirror an image.
type RotationInstruction struct {
	// Flip is true if the image should be mirrored (rotation prefixed with "!") before rotating.
	Flip bool
	// Angle is the clockwise rotation in degrees.
	Angle int64
	// NoAutoRotate is true if the rotation was "-1", meaning no EXIF-based automatic rotation should be applied.
	NoAutoRotate bool // see notes in image/vips.go for why we need to do this (20180607/thisisaaronland)
}

// FormatInstruction describes the output format of an image.
type FormatInstruction struct {
	// Format is the name of the matching format feature (for example "jpg").
	Format string
}

// Transformation is a validated set of IIIF Image API request parameters (region, size,
// rotation, quality and format) to apply to an image.
type Transformation struct {
	compliance iiifcompliance.Compliance
	// Region is the IIIF region parameter.
	Region string
	// Size is the IIIF size parameter.
	Size string
	// Rotation is the IIIF rotation parameter.
	Rotation string
	// Quality is the IIIF quality parameter. A value of "default" is replaced with the
	// default quality of the compliance level by NewTransformation.
	Quality string
	// Format is the requested output format.
	Format string
}

// NewTransformation returns a new Transformation after validating each parameter against
// compliance. It returns the validation error for the first invalid parameter, and replaces a
// quality of "default" with compliance.DefaultQuality.
func NewTransformation(compliance iiifcompliance.Compliance, region string, size string, rotation string, quality string, format string) (*Transformation, error) {

	var ok bool
	var err error

	ok, err = compliance.IsValidImageRegion(region)

	if !ok {
		return nil, err
	}

	ok, err = compliance.IsValidImageSize(size)

	if !ok {
		return nil, err
	}

	ok, err = compliance.IsValidImageRotation(rotation)

	if !ok {
		return nil, err
	}

	ok, err = compliance.IsValidImageQuality(quality)

	if !ok {
		return nil, err
	}

	ok, err = compliance.IsValidImageFormat(format)

	if !ok {
		return nil, err
	}

	// http://iiif.io/api/image/2.1/#canonical-uri-syntax (sigh...)

	if quality == "default" {

		quality, err = compliance.DefaultQuality()

		if err != nil {
			return nil, err
		}
	}

	t := Transformation{
		compliance: compliance,
		Region:     region,
		Size:       size,
		Rotation:   rotation,
		Quality:    quality,
		Format:     format,
	}

	return &t, nil
}

// Tranform (sic) is a placeholder that does nothing and always returns nil.
func (t *Transformation) Tranform(im Image) error {
	return nil
}

// ToURI returns the image request path for the transformation applied to the image id, in the
// form id/region/size/rotation/quality.format. Each component is URL-parsed and re-encoded.
func (t *Transformation) ToURI(id string) (string, error) {

	nodes := []string{
		id,
		t.Region,
		t.Size,
		t.Rotation,
		t.Quality,
	}

	// SOMETHING SOMETHING SOMETHING QUALITY HERE...

	for i, v := range nodes {

		// https://github.com/mrap/stringutil/blob/master/urlencode.go

		u, err := url.Parse(v)

		if err != nil {
			return "", err
		}

		nodes[i] = u.String()
	}

	uri := fmt.Sprintf("%s.%s", strings.Join(nodes, "/"), t.Format)
	return uri, nil
}

// HasTransformation returns true if the region is not "full", the size is not "full",
// the rotation is not "0" or the quality is not "default". Because NewTransformation replaces
// a quality of "default" with the level's default quality, this is generally true for
// transformations created that way.
func (t *Transformation) HasTransformation() bool {

	if t.Region != "full" {
		return true
	}

	if t.Size != "full" {
		return true
	}

	if t.Rotation != "0" {
		return true
	}

	if t.Quality != "default" {
		return true
	}

	return false
}

// RegionInstructions resolves the region parameter against the dimensions of im. It supports
// "full", "square", "x,y,w,h" in pixels (clamped to the image width and height) and
// "pct:x,y,w,h" in percentages. Any other value results in an error.
func (t *Transformation) RegionInstructions(im Image) (*RegionInstruction, error) {

	dims, err := im.Dimensions()

	if err != nil {
		return nil, err
	}

	width := dims.Width()
	height := dims.Height()

	if t.Region == "full" {

		instruction := RegionInstruction{
			X:         0,
			Y:         0,
			Width:     width,
			Height:    height,
			SmartCrop: false,
		}

		return &instruction, nil
	}

	if t.Region == "square" {

		// A centered square whose side is the shorter of the two dimensions.
		side := min(width, height)

		instruction := RegionInstruction{
			X:         (width - side) / 2,
			Y:         (height - side) / 2,
			Width:     side,
			Height:    side,
			SmartCrop: false,
		}

		return &instruction, nil
	}

	arr := strings.Split(t.Region, ":")

	if len(arr) == 1 {

		sizes := strings.Split(arr[0], ",")

		if len(sizes) != 4 {
			message := fmt.Sprintf("Invalid region")
			return nil, errors.New(message)
		}

		x, err := strconv.ParseInt(sizes[0], 10, 64)

		if err != nil {
			return nil, err
		}

		y, err := strconv.ParseInt(sizes[1], 10, 64)

		if err != nil {
			return nil, err
		}

		w, err := strconv.ParseInt(sizes[2], 10, 64)

		if err != nil {
			return nil, err
		}

		h, err := strconv.ParseInt(sizes[3], 10, 64)

		if err != nil {
			return nil, err
		}

		if w <= 0 || h <= 0 || x < -1 || y < -1 || x >= int64(width) || y >= int64(height) {
			return nil, errors.New("Invalid region")
		}

		instruction := RegionInstruction{
			Width:  int(w),
			Height: int(h),
			X:      int(x),
			Y:      int(y),
		}

		if x == -1 || y == -1 {
			instruction.SmartCrop = true
		}

		/*

			Because otherwise you end up with stuff like this:

			./bin/iiif-tile-seed -config config.json -scale-factor 4 184512_5f7f47e5b3c66207_x.jpg
			2016/09/11 07:35:18 184512_5f7f47e5b3c66207_x.jpg
			2016/09/11 07:35:18 184512_5f7f47e5b3c66207_x.jpg/3072,2048,1024,1024/full/0/default.jpg 5.125935ms extract_area: bad extract area
			2016/09/11 07:35:18 184512_5f7f47e5b3c66207_x.jpg/3072,0,1024,1024/full/0/default.jpg 2.667272ms extract_area: bad extract area
			2016/09/11 07:35:18 184512_5f7f47e5b3c66207_x.jpg/3072,1024,1024,1024/full/0/default.jpg 393.638µs extract_area: bad extract area

			It's possible this is best moved in to the specific packages (like vips.go) where this is
			actually a problem... (20160911/thisisaaronland)

		*/

		// An offset of -1 means "smart crop", so measure from 0 in that case.
		if max(instruction.X, 0)+instruction.Width > width {
			instruction.Width = width - max(instruction.X, 0)
		}

		if max(instruction.Y, 0)+instruction.Height > height {
			instruction.Height = height - max(instruction.Y, 0)
		}

		return &instruction, nil

	}

	if arr[0] == "pct" {

		sizes := strings.Split(arr[1], ",")

		if len(sizes) != 4 {
			message := fmt.Sprintf("Invalid region '%s'", t.Region)
			return nil, errors.New(message)
		}

		px, err := strconv.ParseFloat(sizes[0], 64)

		if err != nil {
			return nil, err
		}

		py, err := strconv.ParseFloat(sizes[1], 64)

		if err != nil {
			return nil, err
		}

		pw, err := strconv.ParseFloat(sizes[2], 64)

		if err != nil {
			return nil, err
		}

		ph, err := strconv.ParseFloat(sizes[3], 64)

		if err != nil {
			return nil, err
		}

		for _, v := range []float64{px, py, pw, ph} {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return nil, fmt.Errorf("Invalid region '%s'", t.Region)
			}
		}

		if px < 0 || py < 0 || px >= 100 || py >= 100 || pw <= 0 || ph <= 0 {
			return nil, fmt.Errorf("Invalid region '%s'", t.Region)
		}

		pw = math.Min(pw, 100-px)
		ph = math.Min(ph, 100-py)

		w := int(math.Ceil(float64(width) * pw / 100.))
		h := int(math.Ceil(float64(height) * ph / 100.))
		x := int(math.Ceil(float64(width) * px / 100.))
		y := int(math.Ceil(float64(height) * py / 100.))

		// Rounding up can push the region past the edge of small images.
		x = min(x, width-1)
		y = min(y, height-1)
		w = max(min(w, width-x), 1)
		h = max(min(h, height-y), 1)

		instruction := RegionInstruction{
			Width:  w,
			Height: h,
			X:      x,
			Y:      y,
		}

		return &instruction, nil

	} else {

	}

	message := fmt.Sprintf("Unrecognized region")
	return nil, errors.New(message)

}

// SizeInstructions resolves the size parameter against the dimensions of the region of im
// to be extracted (the whole image if the region is "full"). See SizeInstructionsWithDimensions.
func (t *Transformation) SizeInstructions(im Image) (*SizeInstruction, error) {

	var width int
	var height int

	if t.Region == "full" {

		dims, err := im.Dimensions()

		if err != nil {
			return nil, err
		}

		width = dims.Width()
		height = dims.Height()

	} else {

		rgi, err := t.RegionInstructions(im)

		if err != nil {
			return nil, err
		}

		width = rgi.Width
		height = rgi.Height
	}

	return t.SizeInstructionsWithDimensions(im, width, height)
}

// SizeInstructionsWithDimensions resolves the size parameter given the width and height in
// pixels of the image or region being scaled. It supports "full", "w," and ",h" (aspect ratio
// preserved), "w,h" (exact, so Force is true), "!w,h" (best fit within w by h) and "pct:n".
// Note that "pct:n" is applied to the dimensions of im rather than to width and height.
// Any other value results in an error.
func (t *Transformation) SizeInstructionsWithDimensions(im Image, width int, height int) (*SizeInstruction, error) {

	sizeError := "IIIF 2.1 `size` argument is not recognized: %#v"

	w := 0
	h := 0

	force := false

	if t.Size == "full" {

		instruction := SizeInstruction{
			Height: height,
			Width:  width,
			Force:  force,
		}

		return &instruction, nil
	}

	if width <= 0 || height <= 0 {
		return nil, errors.New("Invalid source dimensions")
	}

	arr := strings.Split(t.Size, ":")

	if len(arr) == 1 {

		best := strings.HasPrefix(t.Size, "!")
		sizes := strings.Split(strings.Trim(arr[0], "!"), ",")

		if len(sizes) != 2 {
			message := fmt.Sprintf(sizeError, t.Size)
			return nil, errors.New(message)
		}

		wi, err_w := strconv.ParseInt(sizes[0], 10, 64)
		hi, err_h := strconv.ParseInt(sizes[1], 10, 64)

		if err_w != nil && err_h != nil {
			message := fmt.Sprintf(sizeError, t.Size)
			return nil, errors.New(message)

		} else if err_w == nil && err_h == nil {

			// w,h

			w = int(wi)
			h = int(hi)

			if best {

				ratio_w := float64(w) / float64(width)
				ratio_h := float64(h) / float64(height)

				ratio := math.Min(ratio_w, ratio_h)

				w = int(float64(width) * ratio)
				h = int(float64(height) * ratio)

			} else {
				force = true
			}

		} else if err_h != nil {

			// w,

			ratio := float64(wi) / float64(width)
			w = int(wi)
			h = int(float64(height) * ratio)

		} else {

			// ,h

			ratio := float64(hi) / float64(height)
			w = int(float64(width) * ratio)
			h = int(hi)
		}

		if err := validate_output_size(w, h); err != nil {
			return nil, err
		}

		instruction := SizeInstruction{
			Height: h,
			Width:  w,
			Force:  force,
		}

		return &instruction, nil

	} else if arr[0] == "pct" {

		pct, err := strconv.ParseFloat(arr[1], 64)

		if err != nil || math.IsNaN(pct) || math.IsInf(pct, 0) || pct <= 0 || pct > MAX_SIZE_PERCENT {
			err := errors.New("invalid size")
			return nil, err
		}

		dims, err := im.Dimensions()

		if err != nil {
			return nil, err
		}

		width := dims.Width()
		height := dims.Height()

		w = int(math.Ceil(pct / 100 * float64(width)))
		h = int(math.Ceil(pct / 100 * float64(height)))

	} else {

		message := fmt.Sprintf(sizeError, t.Size)
		return nil, errors.New(message)
	}

	if err := validate_output_size(w, h); err != nil {
		return nil, err
	}

	instruction := SizeInstruction{
		Height: h,
		Width:  w,
		Force:  force,
	}

	return &instruction, nil

}

// validate_output_size returns an error if w by h is not a positive size within the output limits.
func validate_output_size(w int, h int) error {

	if w <= 0 || h <= 0 {
		return errors.New("Invalid size: dimensions must be greater than zero")
	}

	if w > MAX_OUTPUT_DIMENSION || h > MAX_OUTPUT_DIMENSION || w*h > MAX_OUTPUT_PIXELS {
		return errors.New("Invalid size: requested dimensions are too large")
	}

	return nil
}

// RotationInstructions parses the rotation parameter: a number of degrees clockwise,
// optionally prefixed with "!" to mirror the image. A value of -1 (a go-iiif extension)
// sets NoAutoRotate and an angle of 0. Any non-numeric value results in an error.
func (t *Transformation) RotationInstructions(im Image) (*RotationInstruction, error) {

	rotationError := "IIIF 2.1 `rotation` argument is not recognized: %#v"

	flip := strings.HasPrefix(t.Rotation, "!")
	angle, err := strconv.ParseInt(strings.Trim(t.Rotation, "!"), 10, 64)

	if err != nil {
		message := fmt.Sprintf(rotationError, t.Rotation)
		return nil, errors.New(message)

	}

	no_autorotate := false

	if angle == -1 {
		no_autorotate = true
		angle = 0
	}

	instruction := RotationInstruction{
		Flip:         flip,
		Angle:        angle,
		NoAutoRotate: no_autorotate,
	}

	return &instruction, nil
}

// FormatInstructions returns the name of the first format feature in the compliance spec
// whose match expression matches the format parameter, or an error if none does.
func (t *Transformation) FormatInstructions(im Image) (*FormatInstruction, error) {

	fmt := ""

	spec := t.compliance.Spec()

	for name, details := range spec.Image.Format {

		re, err := regexp.Compile(details.Match)

		if err != nil {
			return nil, err
		}

		if re.MatchString(t.Format) {
			fmt = name
			break
		}
	}

	if fmt == "" {
		return nil, errors.New("failed to determine format")
	}

	instruction := FormatInstruction{
		Format: fmt,
	}

	return &instruction, nil
}
