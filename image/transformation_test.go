package image

import (
	"testing"
)

type fake_dimensions struct {
	w int
	h int
}

func (d fake_dimensions) Width() int  { return d.w }
func (d fake_dimensions) Height() int { return d.h }

// fake_image only implements Dimensions; calling any other method panics (nil embedded interface).
type fake_image struct {
	Image
	dims fake_dimensions
}

func (im *fake_image) Dimensions() (Dimensions, error) {
	return im.dims, nil
}

func new_fake_image(w int, h int) *fake_image {
	return &fake_image{dims: fake_dimensions{w: w, h: h}}
}

var (
	landscape = new_fake_image(800, 600)
	portrait  = new_fake_image(600, 800)
)

type region_instructions_case struct {
	name     string
	im       *fake_image
	region   string
	want     RegionInstruction
	want_err bool
}

var region_instructions_tests = []region_instructions_case{
	{name: "full", im: landscape, region: "full", want: RegionInstruction{X: 0, Y: 0, Width: 800, Height: 600}},
	{name: "square landscape", im: landscape, region: "square", want: RegionInstruction{X: 100, Y: 0, Width: 600, Height: 600}},
	{name: "square portrait", im: portrait, region: "square", want: RegionInstruction{X: 0, Y: 100, Width: 600, Height: 600}},
	{name: "pixels", im: landscape, region: "10,20,100,50", want: RegionInstruction{X: 10, Y: 20, Width: 100, Height: 50}},
	{name: "pixels clamped to width", im: landscape, region: "700,0,500,100", want: RegionInstruction{X: 700, Y: 0, Width: 100, Height: 100}},
	{name: "pixels clamped to height", im: landscape, region: "0,500,100,500", want: RegionInstruction{X: 0, Y: 500, Width: 100, Height: 100}},
	{name: "pixels smart crop x", im: landscape, region: "-1,0,100,100", want: RegionInstruction{X: -1, Y: 0, Width: 100, Height: 100, SmartCrop: true}},
	{name: "pixels zero width", im: landscape, region: "0,0,0,100", want_err: true},
	{name: "pixels negative height", im: landscape, region: "0,0,100,-5", want_err: true},
	{name: "pixels x too negative", im: landscape, region: "-2,0,100,100", want_err: true},
	{name: "pixels x outside image", im: landscape, region: "800,0,100,100", want_err: true},
	{name: "pixels y outside image", im: landscape, region: "0,600,100,100", want_err: true},
	{name: "pixels not a number", im: landscape, region: "a,b,c,d", want_err: true},
	{name: "pixels wrong count", im: landscape, region: "1,2,3", want_err: true},
	{name: "pct", im: landscape, region: "pct:25,25,50,50", want: RegionInstruction{X: 200, Y: 150, Width: 400, Height: 300}},
	{name: "pct clamped", im: landscape, region: "pct:50,50,100,100", want: RegionInstruction{X: 400, Y: 300, Width: 400, Height: 300}},
	{name: "pct NaN", im: landscape, region: "pct:NaN,0,10,10", want_err: true},
	{name: "pct Inf", im: landscape, region: "pct:0,0,Inf,10", want_err: true},
	{name: "pct x at 100", im: landscape, region: "pct:100,0,10,10", want_err: true},
	{name: "pct negative x", im: landscape, region: "pct:-1,0,10,10", want_err: true},
	{name: "pct zero width", im: landscape, region: "pct:0,0,0,10", want_err: true},
	{name: "pct wrong count", im: landscape, region: "pct:1,2,3", want_err: true},
	{name: "unrecognized", im: landscape, region: "bogus:1", want_err: true},
}

func TestRegionInstructions(t *testing.T) {

	for _, tc := range region_instructions_tests {

		t.Run(tc.name, func(t *testing.T) {

			tr := &Transformation{Region: tc.region}
			got, err := tr.RegionInstructions(tc.im)

			if tc.want_err {

				if err == nil {
					t.Fatalf("Expected an error for region '%s', got %+v", tc.region, got)
				}

				return
			}

			if err != nil {
				t.Fatalf("Unexpected error for region '%s', %v", tc.region, err)
			}

			if *got != tc.want {
				t.Fatalf("Region '%s': got %+v, want %+v", tc.region, *got, tc.want)
			}
		})
	}
}

type size_instructions_case struct {
	name     string
	region   string
	size     string
	want     SizeInstruction
	want_err bool
}

var size_instructions_tests = []size_instructions_case{
	{name: "full", region: "full", size: "full", want: SizeInstruction{Width: 800, Height: 600}},
	{name: "width only", region: "full", size: "200,", want: SizeInstruction{Width: 200, Height: 150}},
	{name: "height only", region: "full", size: ",150", want: SizeInstruction{Width: 200, Height: 150}},
	{name: "exact", region: "full", size: "400,300", want: SizeInstruction{Width: 400, Height: 300, Force: true}},
	{name: "best fit", region: "full", size: "!400,400", want: SizeInstruction{Width: 400, Height: 300}},
	{name: "pct", region: "full", size: "pct:50", want: SizeInstruction{Width: 400, Height: 300}},
	{name: "pct rounds up", region: "full", size: "pct:12.5", want: SizeInstruction{Width: 100, Height: 75}},
	{name: "pct upscale within limit", region: "full", size: "pct:150", want: SizeInstruction{Width: 1200, Height: 900}},
	{name: "scales the region not the image", region: "10,10,100,50", size: "!50,50", want: SizeInstruction{Width: 50, Height: 25}},
	{name: "zero width", region: "full", size: "0,", want_err: true},
	{name: "negative width", region: "full", size: "-5,", want_err: true},
	{name: "zero exact", region: "full", size: "0,0", want_err: true},
	{name: "not numbers", region: "full", size: "abc,def", want_err: true},
	{name: "too many parts", region: "full", size: "1,2,3", want_err: true},
	{name: "too wide", region: "full", size: "1000000,", want_err: true},
	{name: "pct zero", region: "full", size: "pct:0", want_err: true},
	{name: "pct negative", region: "full", size: "pct:-10", want_err: true},
	{name: "pct NaN", region: "full", size: "pct:NaN", want_err: true},
	{name: "pct Inf", region: "full", size: "pct:Inf", want_err: true},
	{name: "pct not a number", region: "full", size: "pct:abc", want_err: true},
	{name: "pct over limit", region: "full", size: "pct:1000.5", want_err: true},
	{name: "unrecognized", region: "full", size: "foo:10", want_err: true},
}

func TestSizeInstructions(t *testing.T) {

	im := new_fake_image(800, 600)

	for _, tc := range size_instructions_tests {

		t.Run(tc.name, func(t *testing.T) {

			tr := &Transformation{Region: tc.region, Size: tc.size}
			got, err := tr.SizeInstructions(im)

			if tc.want_err {

				if err == nil {
					t.Fatalf("Expected an error for size '%s', got %+v", tc.size, got)
				}

				return
			}

			if err != nil {
				t.Fatalf("Unexpected error for size '%s', %v", tc.size, err)
			}

			if *got != tc.want {
				t.Fatalf("Size '%s': got %+v, want %+v", tc.size, *got, tc.want)
			}
		})
	}
}

func TestSizeInstructionsOutputLimits(t *testing.T) {

	orig_dimension := MAX_OUTPUT_DIMENSION
	orig_pixels := MAX_OUTPUT_PIXELS
	orig_percent := MAX_SIZE_PERCENT

	t.Cleanup(func() {
		MAX_OUTPUT_DIMENSION = orig_dimension
		MAX_OUTPUT_PIXELS = orig_pixels
		MAX_SIZE_PERCENT = orig_percent
	})

	im := new_fake_image(800, 600)

	try := func(size string) error {
		tr := &Transformation{Region: "full", Size: size}
		_, err := tr.SizeInstructions(im)
		return err
	}

	if err := try("1600,1200"); err != nil {
		t.Fatalf("Expected 1600,1200 to be allowed by the defaults, %v", err)
	}

	MAX_OUTPUT_DIMENSION = 1000

	if err := try("1600,1200"); err == nil {
		t.Fatalf("Expected 1600,1200 to exceed MAX_OUTPUT_DIMENSION")
	}

	if err := try("800,600"); err != nil {
		t.Fatalf("Expected 800,600 to be within MAX_OUTPUT_DIMENSION, %v", err)
	}

	MAX_OUTPUT_DIMENSION = orig_dimension
	MAX_OUTPUT_PIXELS = 1000

	if err := try("100,100"); err == nil {
		t.Fatalf("Expected 100,100 to exceed MAX_OUTPUT_PIXELS")
	}

	MAX_OUTPUT_PIXELS = orig_pixels
	MAX_SIZE_PERCENT = 100

	if err := try("pct:101"); err == nil {
		t.Fatalf("Expected pct:101 to exceed MAX_SIZE_PERCENT")
	}

	if err := try("pct:100"); err != nil {
		t.Fatalf("Expected pct:100 to be within MAX_SIZE_PERCENT, %v", err)
	}
}

type rotation_instructions_case struct {
	name     string
	rotation string
	want     RotationInstruction
	want_err bool
}

var rotation_instructions_tests = []rotation_instructions_case{
	{name: "none", rotation: "0", want: RotationInstruction{}},
	{name: "90", rotation: "90", want: RotationInstruction{Angle: 90}},
	{name: "mirrored 90", rotation: "!90", want: RotationInstruction{Angle: 90, Flip: true}},
	{name: "mirrored only", rotation: "!0", want: RotationInstruction{Flip: true}},
	{name: "no autorotate", rotation: "-1", want: RotationInstruction{NoAutoRotate: true}},
	{name: "over 360 is passed through", rotation: "450", want: RotationInstruction{Angle: 450}},
	{name: "not a number", rotation: "abc", want_err: true},
	{name: "empty", rotation: "", want_err: true},
	{name: "fractional", rotation: "22.5", want_err: true},
}

func TestRotationInstructions(t *testing.T) {

	im := new_fake_image(800, 600)

	for _, tc := range rotation_instructions_tests {

		t.Run(tc.name, func(t *testing.T) {

			tr := &Transformation{Rotation: tc.rotation}
			got, err := tr.RotationInstructions(im)

			if tc.want_err {

				if err == nil {
					t.Fatalf("Expected an error for rotation '%s', got %+v", tc.rotation, got)
				}

				return
			}

			if err != nil {
				t.Fatalf("Unexpected error for rotation '%s', %v", tc.rotation, err)
			}

			if *got != tc.want {
				t.Fatalf("Rotation '%s': got %+v, want %+v", tc.rotation, *got, tc.want)
			}
		})
	}
}

var fuzz_dimensions = []*fake_image{
	new_fake_image(800, 600),
	new_fake_image(600, 800),
	new_fake_image(1, 1),
	new_fake_image(40000, 30000),
}

func FuzzRegionInstructions(f *testing.F) {

	for _, tc := range region_instructions_tests {
		f.Add(tc.region, 0)
	}

	f.Fuzz(func(t *testing.T, region string, dims int) {

		im := fuzz_dimensions[uint(dims)%uint(len(fuzz_dimensions))]
		d, _ := im.Dimensions()

		tr := &Transformation{Region: region}
		ri, err := tr.RegionInstructions(im)

		if err != nil {
			return
		}

		if ri.Width <= 0 || ri.Height <= 0 {
			t.Fatalf("Region '%s' gave non-positive size %dx%d", region, ri.Width, ri.Height)
		}

		if ri.Width > d.Width() || ri.Height > d.Height() {
			t.Fatalf("Region '%s' gave size %dx%d larger than image %dx%d", region, ri.Width, ri.Height, d.Width(), d.Height())
		}

		if ri.SmartCrop {
			return
		}

		if ri.X < 0 || ri.Y < 0 || ri.X+ri.Width > d.Width() || ri.Y+ri.Height > d.Height() {
			t.Fatalf("Region '%s' gave %+v outside image %dx%d", region, *ri, d.Width(), d.Height())
		}
	})
}

func FuzzSizeInstructions(f *testing.F) {

	for _, tc := range size_instructions_tests {
		f.Add(tc.size, 0)
	}

	f.Fuzz(func(t *testing.T, size string, dims int) {

		im := fuzz_dimensions[uint(dims)%uint(len(fuzz_dimensions))]

		tr := &Transformation{Region: "full", Size: size}
		si, err := tr.SizeInstructions(im)

		if err != nil {
			return
		}

		if si.Width <= 0 || si.Height <= 0 {
			t.Fatalf("Size '%s' gave non-positive size %dx%d", size, si.Width, si.Height)
		}

		// The limits guard against upscaling; the unscaled source is never rejected.
		d, _ := im.Dimensions()

		if si.Width <= d.Width() && si.Height <= d.Height() {
			return
		}

		if si.Width > MAX_OUTPUT_DIMENSION || si.Height > MAX_OUTPUT_DIMENSION || si.Width*si.Height > MAX_OUTPUT_PIXELS {
			t.Fatalf("Size '%s' gave %dx%d which exceeds the output limits", size, si.Width, si.Height)
		}
	})
}

func FuzzRotationInstructions(f *testing.F) {

	for _, tc := range rotation_instructions_tests {
		f.Add(tc.rotation)
	}

	f.Fuzz(func(t *testing.T, rotation string) {

		tr := &Transformation{Rotation: rotation}
		// Angles are normalized by the caller, so the only property is that parsing does not panic.
		_, _ = tr.RotationInstructions(landscape)
	})
}
