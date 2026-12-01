// Command iiif-transform applies a IIIF Image API transformation (region, size, rotation,
// quality and format) to one or more images and writes the results to the derivatives cache.
package main

// Example usage (flag names are those defined in app/transform):
//
// ./bin/iiif-transform -quality dither -size ,300 image.jpg

import (
	"context"
	"log"

	_ "github.com/aaronland/gocloud/blob/s3"
	_ "github.com/go-iiif/go-iiif/v8/native"
	_ "gocloud.dev/blob/fileblob"
	_ "gocloud.dev/blob/memblob"
	_ "gocloud.dev/blob/s3blob"

	"github.com/go-iiif/go-iiif/v8/app/transform"
)

func main() {

	ctx := context.Background()
	err := transform.Run(ctx)

	if err != nil {
		log.Fatal(err)
	}
}
