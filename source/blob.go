package source

import (
	"context"
	"log/slog"

	"github.com/aaronland/gocloud/blob/bucket"
	"gocloud.dev/blob"
)

// BlobSource implements Source for files stored in a gocloud.dev/blob bucket.
type BlobSource struct {
	Source
	bucket     *blob.Bucket
	bucket_uri string
}

func init() {
	ctx := context.Background()
	err := RegisterBlobSourceSchemes(ctx)

	if err != nil {
		panic(err)
	}
}

// RegisterBlobSourceSchemes registers NewBlobSource for every bucket scheme known to the
// default gocloud.dev blob URL mux that has not already been registered.
func RegisterBlobSourceSchemes(ctx context.Context) error {

	register_mu.Lock()
	defer register_mu.Unlock()

	for _, scheme := range blob.DefaultURLMux().BucketSchemes() {

		slog.Debug("Register blob source scheme", "scheme", scheme)

		_, exists := register_map[scheme]

		if exists {
			continue
		}

		MustRegisterSource(ctx, scheme, NewBlobSource)

		register_map[scheme] = true
	}

	return nil
}

// NewBlobSource returns a new Source reading from the bucket identified by 'uri'.
func NewBlobSource(ctx context.Context, uri string) (Source, error) {

	b, err := bucket.OpenBucket(ctx, uri)

	if err != nil {
		return nil, err
	}

	bs := &BlobSource{
		bucket:     b,
		bucket_uri: uri,
	}

	return bs, nil
}

// String returns the URI the bucket was opened with.
func (bs *BlobSource) String() string {
	return bs.bucket_uri
}

// Read returns the contents of the blob whose key is 'uri'.
func (bs *BlobSource) Read(uri string) ([]byte, error) {

	ctx := context.Background()
	return bs.bucket.ReadAll(ctx, uri)
}

// Close closes the underlying bucket.
func (bs *BlobSource) Close() error {
	return bs.bucket.Close()
}
