package image

// "primitive": { "syntax": "primitive:mode,iterations,alpha", "required": false, "supported": true, "match": "^primitive\:[0-4]\,\d+,\d+$" }
// mode: 0=combo, 1=triangle, 2=rect, 3=ellipse, 4=circle, 5=rotatedrect

import (
	"bytes"
	goimage "image"
	"image/color/palette"
	"image/draw"
	"image/gif"
	"math"
	"runtime"

	"github.com/fogleman/primitive/primitive"
)

// PrimitiveOptions defines the parameters for recreating an image from geometric shapes with PrimitiveImage.
type PrimitiveOptions struct {
	// Alpha is the alpha (opacity) value of the shapes, from 0 to 255.
	Alpha int
	// Mode is the primitive shape type (0=combo, 1=triangle, 2=rect, 3=ellipse, 4=circle, 5=rotatedrect).
	Mode int
	// Iterations is the number of shapes to add.
	Iterations int
	// Size is the size in pixels of the longest side of the working image; if 0 the longest side of the source image is used.
	Size int
	// Animated, if true, produces an animated GIF built from the frames recorded while adding shapes instead of a single still image.
	Animated bool
}

// PrimitiveImage replaces the body of im with a representation of it composed of geometric
// shapes, as produced by github.com/fogleman/primitive. If opts.Animated is true the result is an animated GIF.
func PrimitiveImage(im Image, opts PrimitiveOptions) error {

	dims, err := im.Dimensions()

	if err != nil {
		return err
	}

	goimg, err := IIIFImageToGolangImage(im)

	if err != nil {
		return err
	}

	alpha := opts.Alpha
	mode := opts.Mode
	size := opts.Size

	if size == 0 {
		h := float64(dims.Height())
		w := float64(dims.Width())
		max := math.Max(h, w)
		size = int(max)
	}

	workers := runtime.NumCPU()

	bg := primitive.MakeColor(primitive.AverageImageColor(goimg))
	model := primitive.NewModel(goimg, bg, size, workers)

	for i := 1; i <= opts.Iterations; i++ {
		model.Step(primitive.ShapeType(mode), alpha, workers)
	}

	if opts.Animated {

		g := gif.GIF{}

		frames := model.Frames(0.001)

		delay := 25
		lastDelay := delay * 10

		for i, src := range frames {

			// the original code in primitive/utils.go
			// dst := image.NewPaletted(src.Bounds(), palette.Plan9)
			// draw.Draw(dst, dst.Rect, src, image.ZP, draw.Src)

			// https://groups.google.com/forum/#!topic/golang-nuts/28Kk1FfG5XE
			// https://github.com/golang/go/blob/master/src/image/gif/writer.go#L358-L366

			opts := gif.Options{
				NumColors: 256,
				Drawer:    draw.FloydSteinberg,
				Quantizer: nil,
			}

			dst := goimage.NewPaletted(src.Bounds(), palette.Plan9[:opts.NumColors])
			opts.Drawer.Draw(dst, dst.Rect, src, goimage.ZP)

			g.Image = append(g.Image, dst)

			if i == len(frames)-1 {
				g.Delay = append(g.Delay, lastDelay)
			} else {
				g.Delay = append(g.Delay, delay)
			}
		}

		out := new(bytes.Buffer)
		err := gif.EncodeAll(out, &g)

		if err != nil {
			return err
		}

		return im.Update(out.Bytes())

	} else {
		goimg := model.Context.Image()
		return GolangImageToIIIFImage(goimg, im)
	}

}
