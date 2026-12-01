package process

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/aaronland/gocloud/blob/bucket"
	iiifdefaults "github.com/go-iiif/go-iiif/v8/defaults"
	"gocloud.dev/blob"
)

// IIIFInstructionSet maps labels to the IIIF instructions used to produce a derivative.
type IIIFInstructionSet map[Label]IIIFInstructions

// IIIFInstructions holds the IIIF Image API parameters for a single transformation.
type IIIFInstructions struct {
	// Region is the IIIF region parameter, for example "full" or "x,y,w,h".
	Region string `json:"region"`
	// Size is the IIIF size parameter, for example "full" or "w,".
	Size string `json:"size"`
	// Rotation is the IIIF rotation parameter, for example "0".
	Rotation string `json:"rotation"`
	// Quality is the IIIF quality parameter, for example "default".
	Quality string `json:"quality"`
	// Format is the IIIF format parameter, for example "jpg".
	Format string `json:"format"`
}

// ReadInstructionsFromBucket reads and decodes the instruction set stored in the file 'fname' in 'bucket'.
func ReadInstructionsFromBucket(ctx context.Context, bucket *blob.Bucket, fname string) (IIIFInstructionSet, error) {

	instructions_r, err := bucket.NewReader(ctx, fname, nil)

	if err != nil {
		return nil, err
	}

	defer instructions_r.Close()

	return ReadInstructionsReader(instructions_r)
}

// ReadInstructions decodes an instruction set from 'str_instructions', which is either a JSON
// string (if it starts with "{") or the path to a JSON file.
func ReadInstructions(str_instructions string) (IIIFInstructionSet, error) {

	var raw_instructions []byte

	if strings.HasPrefix(str_instructions, "{") {

		raw_instructions = []byte(str_instructions)
		return ReadInstructionsBytes(raw_instructions)
	}

	path := str_instructions
	fh, err := os.Open(path)

	if err != nil {
		return nil, err
	}

	defer fh.Close()

	return ReadInstructionsReader(fh)

}

// ReadInstructionsReader decodes an instruction set from the JSON read from 'r'.
func ReadInstructionsReader(r io.Reader) (IIIFInstructionSet, error) {

	body, err := io.ReadAll(r)

	if err != nil {
		return nil, err
	}

	return ReadInstructionsBytes(body)
}

// ReadInstructionsBytes decodes an instruction set from JSON in 'body'.
func ReadInstructionsBytes(body []byte) (IIIFInstructionSet, error) {

	var instruction_set IIIFInstructionSet

	err := json.Unmarshal(body, &instruction_set)

	if err != nil {
		return nil, err
	}

	return instruction_set, nil
}

// LoadInstructions reads the instruction set stored at 'key' in the bucket identified by 'bucket_uri'.
// If 'bucket_uri' is the defaults URI then 'key' is ignored and the embedded default instructions.json is used instead.
func LoadInstructions(ctx context.Context, bucket_uri string, key string) (IIIFInstructionSet, error) {

	if bucket_uri == iiifdefaults.URI {

		key = "instructions.json"

		r, err := iiifdefaults.FS.Open(key)

		if err != nil {
			return nil, fmt.Errorf("Failed to load config (%s) from defaults, %w", key, err)
		}

		return ReadInstructionsReader(r)
	}

	instructions_bucket, err := bucket.OpenBucket(ctx, bucket_uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to open instructions bucket, %w", err)
	}

	defer instructions_bucket.Close()

	return ReadInstructionsFromBucket(ctx, instructions_bucket, key)
}

// EnsureInstructions returns a copy of 'i' with empty fields set to their defaults:
// region "full", size "full", rotation "0", quality "default" and format "jpg".
func EnsureInstructions(i IIIFInstructions) IIIFInstructions {

	if i.Region == "" {
		i.Region = "full"
	}

	if i.Size == "" {
		i.Size = "full"
	}

	if i.Rotation == "" {
		i.Rotation = "0"
	}

	if i.Quality == "" {
		i.Quality = "default"
	}

	if i.Format == "" {
		i.Format = "jpg"
	}

	return i
}
