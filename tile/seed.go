package tile

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"math"
	"runtime"
	"sync"
	"time"

	iiifcache "github.com/go-iiif/go-iiif/v8/cache"
	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
	iiifdriver "github.com/go-iiif/go-iiif/v8/driver"
	iiifimage "github.com/go-iiif/go-iiif/v8/image"
	iiifinfo "github.com/go-iiif/go-iiif/v8/info"
	iiiflevel "github.com/go-iiif/go-iiif/v8/level"
	iiifsource "github.com/go-iiif/go-iiif/v8/source"
)

// TileSeedOnCompleteFunc is a callback invoked when seeding of an image completes. Its arguments
// are the config, the source and alternate identifiers, the number of tiles and any error.
type TileSeedOnCompleteFunc func(*iiifconfig.Config, string, string, int, error)

// TileSeed pre-generates IIIF tiles for images and stores them in the derivatives cache.
type TileSeed struct {
	config            *iiifconfig.Config
	driver            iiifdriver.Driver
	level             iiiflevel.Level
	images_cache      iiifcache.Cache
	derivatives_cache iiifcache.Cache
	// Endpoint is the IIIF endpoint used to create the level 0 compliance and info.json.
	Endpoint string
	// Height is the height in pixels of a tile at scale factor 1.
	Height int
	// Width is the width in pixels of a tile at scale factor 1.
	Width int
	// Quality is the IIIF quality of the tiles; "default" is replaced by the compliance's default quality.
	Quality string
	// Format is the IIIF format of the tiles.
	Format string
	procs  int
}

// NewTileSeed returns a new TileSeed producing tiles of 'w' by 'h' pixels, in the given quality
// and format, using the driver and caches defined in 'config'.
func NewTileSeed(ctx context.Context, config *iiifconfig.Config, h int, w int, endpoint string, quality string, format string) (*TileSeed, error) {

	driver, err := iiifdriver.NewDriver(ctx, config.Graphics.Driver)

	if err != nil {
		return nil, fmt.Errorf("Failed to create tileseed driver from config, %w", err)
	}

	level, err := iiiflevel.NewLevel0(config, endpoint)

	if err != nil {
		return nil, fmt.Errorf("Failed to create level0 instance, %w", err)
	}

	images_cache, err := iiifcache.NewCache(ctx, config.Images.Cache.URI)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive image cache from config, %w", err)
	}

	derivatives_cache, err := iiifcache.NewCache(ctx, config.Derivatives.Cache.URI)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive derivatives cache from config, %w", err)
	}

	compliance := level.Compliance()
	_, err = compliance.DefaultQuality()

	if err != nil {
		return nil, fmt.Errorf("Failed to ensure default quality for compliance, %w", err)
	}

	procs := runtime.NumCPU()

	ts := TileSeed{
		config:            config,
		driver:            driver,
		level:             level,
		images_cache:      images_cache,
		derivatives_cache: derivatives_cache,
		Endpoint:          endpoint,
		Height:            h,
		Width:             w,
		Quality:           quality,
		Format:            format,
		procs:             procs,
	}

	return &ts, nil
}

// SeedTiles generates tiles for the image 'src_id' at each of the scale factors in 'scales' and
// caches them under 'alt_id', followed by an info.json file. Existing tiles are skipped unless
// 'refresh' is true. It returns the number of tiles generated (including skipped tiles) and an error
// if the image or info.json could not be created; failures for individual tiles are only logged.
func (ts *TileSeed) SeedTiles(ctx context.Context, src_id string, alt_id string, scales []int, refresh bool) (int, error) {

	logger := slog.Default()
	logger = logger.With("source id", src_id)
	logger = logger.With("alt id", alt_id)

	logger.Debug("Seed tiles for image", "image cache", ts.images_cache, "derivatives cache", ts.derivatives_cache, "processes", ts.procs, "scales", scales)

	count := 0

	image, err := ts.driver.NewImageFromConfigWithCache(ctx, ts.config, ts.images_cache, src_id)

	if err != nil {
		return count, fmt.Errorf("Failed to create image for %s, %w", src_id, err)
	}

	// https://github.com/go-iiif/go-iiif/issues/25
	// https://github.com/go-iiif/go-iiif/issues/27

	// 191733_5755a1309e4d66a7_k.jpg,191733_5755a1309e4d66a7
	// means
	// store '191733_5755a1309e4d66a7_k.jpg' as 'CACHEROOT/191733_5755a1309e4d66a7'

	// 191733_5755a1309e4d66a7_k.jpg,191/733/191733_5755a1309e4d66a7_k.jpg
	// means
	// store '191733_5755a1309e4d66a7_k.jpg' as 'CACHEROOT/191/733/191733_5755a1309e4d66a7_k.jpg'

	// 191733_5755a1309e4d66a7_k.jpg,191/733/191733_5755a1309e4d66a7
	// means
	// store '191733_5755a1309e4d66a7_k.jpg' as 'CACHEROOT/191/733/191733_5755a1309e4d66a7'

	// the relevant part being that if basename(ALT_ID) != src_id then we need to signal
	// to iiifimage.Image that its Identifier() method needs to return basename(ALT_ID)
	// (20160925/thisisaaronland)

	if src_id != alt_id {

		err = image.Rename(alt_id)

		if err != nil {
			return count, fmt.Errorf("Failed to rename (%s as %s), %w", src_id, alt_id, err)
		}
	}

	source, err := iiifsource.NewMemorySourceWithKey(image.Identifier(), image.Body())

	if err != nil {
		return count, fmt.Errorf("Failed to create memory source from image, %w", err)
	}

	throttle := make(chan bool, ts.procs)

	for i := 0; i < ts.procs; i++ {
		throttle <- true
	}

	for _, scale := range scales {

		crops, err := ts.TileSizes(image, scale)

		if err != nil {
			logger.Warn("Unable to determine tile sizes", "id", image.Identifier(), "scale", scale, "error", err)
			continue
		}

		wg := new(sync.WaitGroup)

		for _, transformation := range crops {

			<-throttle

			wg.Add(1)

			go func(throttle chan bool, im iiifimage.Image, tr *iiifimage.Transformation, wg *sync.WaitGroup) {

				uri, _ := tr.ToURI(alt_id)
				t1 := time.Now()

				defer func() {
					logger.Debug("Time to seed tile", "uri", uri, "time", time.Since(t1))
					wg.Done()
					throttle <- true
				}()

				if !refresh {

					_, err := ts.derivatives_cache.Get(uri)

					if err == nil {
						// logger.Debug("Tile exists in cache, skipping", "uri", uri)
						return
					}
				}

				tmp, err := ts.driver.NewImageFromConfigWithSource(ctx, ts.config, source, im.Identifier())

				if err != nil {
					logger.Warn("Failed to derive new image from config", "identifier", im.Identifier(), "error", err)
					return
				}

				err = tmp.Transform(tr)

				if err != nil {
					logger.Warn("Failed to apply transformation", "identifier", im.Identifier(), "error", err)
					return
				}

				err = ts.derivatives_cache.Set(uri, tmp.Body())

				if err != nil {
					logger.Warn("Failed to save tile", "identifier", im.Identifier(), "error", err)
					return
				}

				return

			}(throttle, image, transformation, wg)
		}

		wg.Wait()

		// something something something using the channel above to increment count...

		count += len(crops)
	}

	// Generate info.json file

	level, err := iiiflevel.NewLevel0(ts.config, ts.Endpoint)

	if err != nil {
		return count, fmt.Errorf("Failed to create new level 0, %w", err)
	}

	info, err := iiifinfo.New(iiifinfo.IMAGE_V2_CONTEXT, level, image)

	if err != nil {
		return count, fmt.Errorf("Failed to create new info.json file, %w", err)
	}

	info.Tiles = []*iiifinfo.Tile{
		&iiifinfo.Tile{
			Width:        ts.Width,
			Height:       ts.Height,
			ScaleFactors: scales,
		},
	}

	var buf bytes.Buffer
	wr := bufio.NewWriter(&buf)

	err = info.MarshalJSON(wr)

	if err != nil {
		return count, fmt.Errorf("Failed to marshal info, %w", err)
	}

	wr.Flush()

	uri := fmt.Sprintf("%s/info.json", alt_id)
	ts.derivatives_cache.Set(uri, buf.Bytes())

	return count, nil
}

// TileSizes returns the transformations needed to cut the image 'im' into tiles at the scale
// factor 'sf'. It returns an error if tiles at that scale factor would each cover the whole image.
func (ts *TileSeed) TileSizes(im iiifimage.Image, sf int) ([]*iiifimage.Transformation, error) {

	logger := slog.Default()
	logger = logger.With("id", im.Identifier())

	dims, err := im.Dimensions()

	if err != nil {
		return nil, fmt.Errorf("Failed to derive dimensions for image, %w", err)
	}

	w := dims.Width()
	h := dims.Height()

	if sf*ts.Width >= w && sf*ts.Height >= h {
		return nil, fmt.Errorf("E_EXCESSIVE_SCALEFACTOR %d (%d,%d) (%d,%d)", sf, w, h, sf*ts.Width, sf*ts.Height)
	}

	quality := ts.Quality

	if quality == "default" {
		compliance := ts.level.Compliance()
		quality, _ = compliance.DefaultQuality()
	}

	format := ts.Format

	compliance := ts.level.Compliance()

	crops := make([]*iiifimage.Transformation, 0)

	// what follows was copied from
	// https://github.com/cmoa/iiif_s3/blob/master/lib/iiif_s3/builder.rb#L165-L199

	ty := int(math.Ceil(float64(h) / float64(ts.Height*sf)))
	tx := int(math.Ceil(float64(w) / float64(ts.Width*sf)))

	for ypos := range ty {

		for xpos := range tx {

			crop := make(map[string]int)

			crop["x"] = xpos * ts.Width * sf
			crop["y"] = ypos * ts.Height * sf
			crop["width"] = ts.Width * sf
			crop["height"] = ts.Height * sf

			if (crop["x"] + ts.Width) > w {
				crop["width"] = w - crop["x"]
				crop["xsize"] = int(math.Ceil(float64(crop["width"]) / float64(sf)))
			}

			if (crop["y"] + ts.Height) > h {

				crop["height"] = h - crop["y"]
				crop["ysize"] = int(math.Ceil(float64(crop["height"]) / float64(sf)))
			}

			/*

				this logic is repeated again in image/transformation.go but unlike there
				we are simply doing it here in order to generate a cache URI that works
				with the leaflet plugin... I think? (20160911/thisisaaronland)

			*/

			_x := crop["x"]
			_y := crop["y"]
			_w := crop["width"]
			_h := crop["height"]

			_s := ts.Width

			if _x+_w > w {
				_w = w - _x
			}

			if _y+_h > h {
				_h = h - _y
			}

			// this bit is cribbed from leaflet-iiif.js

			base := float64(ts.Width * sf)

			minx := float64(xpos) * base
			maxx := math.Min(minx+base, float64(w))

			diff := maxx - minx
			sz := math.Ceil(diff / float64(sf))

			_s = int(sz)

			region := fmt.Sprintf("%d,%d,%d,%d", _x, _y, _w, _h)
			size := fmt.Sprintf("%d,", _s) // but maybe some client will send 'full' or what...?
			rotation := "0"
			quality := quality
			format := format

			// logger.Debug("Create transformation (tile)", "region", region, "size", size, "rotation", rotation, "quality", quality, "format", format)
			transformation, err := iiifimage.NewTransformation(compliance, region, size, rotation, quality, format)

			if err != nil {
				return nil, fmt.Errorf("Failed to create new transformation, %w", err)
			}

			crops = append(crops, transformation)
		}

	}

	return crops, nil
}
