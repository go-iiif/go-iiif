package source

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/aaronland/go-flickr-api/client"
	iiifcache "github.com/go-iiif/go-iiif/v8/cache"
)

// FlickrSource implements Source for photos hosted on Flickr, where the identifier
// passed to Read is a Flickr photo ID.
type FlickrSource struct {
	Source
	cache         iiifcache.Cache
	http_client   *http.Client
	flickr_client client.Client
	uri           string
	safe_uri      string
}

func init() {
	ctx := context.Background()
	err := RegisterSource(ctx, "flickr", NewFlickrSource)
	if err != nil {
		panic(err)
	}
}

// PhotoRsp is the response of the flickr.photos.getSizes API method.
type PhotoRsp struct {
	// Sizes lists the sizes of the photo.
	Sizes PhotoSizes `json:"sizes"`
}

// PhotoSizes lists the available sizes of a photo and the permission flags returned with them.
type PhotoSizes struct {
	CanBlog     int         `json:"canblog"`
	CanPrint    int         `json:"canprint"`
	CanDownload int         `json:"candownload"`
	Size        []PhotoSize `json:"size"`
}

// PhotoSize describes a single size (identified by Label) of a Flickr photo.
type PhotoSize struct {
	// Label is the size label, for example "Original" or "Large 1600".
	Label string `json:"label"`
	// it turns out these get returned as both strings and ints and
	// that makes Go sad but we don't really care either way so...
	// (20160920/thisisaaronland)
	// Width  int    `json:"width"`
	// Height int    `json:"height"`
	// Source is the URL of the image file of this size.
	Source string `json:"source"`
	// Url is the URL of the Flickr photo page for this size.
	Url string `json:"url"`
	// Media is the media type, for example "photo" or "video".
	Media string `json:"media"`
}

// NewFlickrSource returns a new Source for Flickr. The "client-uri" query parameter of 'uri'
// is used to create the Flickr API client. Photo size lookups are cached in memory.
func NewFlickrSource(ctx context.Context, uri string) (Source, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, err
	}

	q := u.Query()

	client_uri := q.Get("client-uri")
	flickr_client, err := client.NewClient(ctx, client_uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to create new Flickr client, %w", err)
	}

	cache_uri := "memory://?ttl=3600&limit=1"
	cache, err := iiifcache.NewCache(ctx, cache_uri)

	if err != nil {
		return nil, err
	}

	//

	client_u, err := url.Parse(client_uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse Flickr client URI, %w", err)
	}

	client_q := url.Values{}
	client_q.Set("consumer_key", "{KEY}")
	client_q.Set("consumer_secret", "{SECRET}")
	client_q.Set("oauth_token", "{TOKEN}")
	client_q.Set("oauth_token_secret", "{SECRET}")

	client_u.RawQuery = client_q.Encode()

	safe_q := url.Values{}
	safe_q.Set("client-uri", client_u.String())

	safe_u, _ := url.Parse(uri)
	safe_u.RawQuery = safe_q.Encode()

	safe_uri := safe_u.String()

	//

	http_client := &http.Client{}

	fs := FlickrSource{
		flickr_client: flickr_client,
		http_client:   http_client,
		cache:         cache,
		uri:           uri,
		safe_uri:      safe_uri,
	}

	return &fs, nil
}

// String returns the source URI with the Flickr API credentials replaced by placeholders.
func (fs *FlickrSource) String() string {
	return fs.safe_uri
}

// Read fetches the image data for the Flickr photo ID 'id' from the URL returned by GetSource.
func (fs *FlickrSource) Read(id string) ([]byte, error) {

	source, err := fs.GetSource(id)

	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("GET", source, nil)

	if err != nil {
		return nil, err
	}

	rsp, err := fs.http_client.Do(req)

	if err != nil {
		return nil, err
	}

	defer rsp.Body.Close()
	body, err := io.ReadAll(rsp.Body)

	if err != nil {
		return nil, err
	}

	return body, nil

}

// GetSource returns the URL of the largest available image for the photo 'id', preferring
// the "Original", "Large 2048", "Large 1600" and "Large" sizes in that order. Results are cached.
// It returns an error if none of those sizes exist.
func (fs *FlickrSource) GetSource(id string) (string, error) {

	cached, err := fs.cache.Get(id)

	if err == nil {
		return string(cached), nil
	}

	url := "https://api.flickr.com/services/rest/"

	req, err := http.NewRequest("GET", url, nil)

	if err != nil {
		return "", err
	}

	values := req.URL.Query()
	values.Add("photo_id", id)
	values.Add("method", "flickr.photos.getSizes")
	values.Add("nojsoncallback", "1")

	ctx := context.Background()

	rsp, err := fs.flickr_client.ExecuteMethod(ctx, &values)

	if err != nil {
		return "", err
	}

	defer rsp.Close()

	body, err := io.ReadAll(rsp)

	if err != nil {
		return "", err
	}

	var data PhotoRsp
	err = json.Unmarshal(body, &data)

	if err != nil {
		return "", err
	}

	by_label := make(map[string]PhotoSize)

	for _, sz := range data.Sizes.Size {
		by_label[sz.Label] = sz
	}

	possible := []string{"Original", "Large 2048", "Large 1600", "Large"}

	var source string

	for _, k := range possible {

		sz, ok := by_label[k]

		if ok {
			source = sz.Source
			break
		}
	}

	if source == "" {
		return source, errors.New("Unable to determine photo source")
	}

	go func() {
		fs.cache.Set(id, []byte(source))
	}()

	return source, nil
}

// Close is a no-op.
func (fs *FlickrSource) Close() error {
	return nil
}
