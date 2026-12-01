// Command iiif-process processes multiple derivatives using the IIIF API for one or more images,
// optionally writing a report of the results. It can run from the command line, by watching a
// directory (fsnotify) or as an AWS Lambda function.
package main

import (
	"context"
	"log"

	_ "github.com/aaronland/gocloud/blob/s3"
	_ "github.com/go-iiif/go-iiif/v8/native"
	_ "gocloud.dev/blob/fileblob"
	_ "gocloud.dev/blob/memblob"
	_ "gocloud.dev/blob/s3blob"

	"github.com/go-iiif/go-iiif/v8/app/process"
)

func main() {

	ctx := context.Background()
	err := process.Run(ctx)

	if err != nil {
		log.Fatal(err)
	}
}
