package source

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/jtacoma/uritemplates"
)

// Limits applied when fetching images over HTTP.
const (
	uri_template_timeout       = 30 * time.Second
	max_uri_template_body_size = 256 << 20 // 256MB
)

// URITemplateSource implements Source by fetching images over HTTP from URLs
// built by expanding an RFC 6570 URI template.
type URITemplateSource struct {
	Source
	template *uritemplates.UriTemplate
	client   *http.Client
	uri      string
}

func init() {
	ctx := context.Background()
	err := RegisterSource(ctx, "rfc6570", NewURITemplateSource)

	if err != nil {
		panic(err)
	}
}

// NewURITemplateSource returns a new Source using the RFC 6570 template given by the
// "template" query parameter of 'uri'. The template is expanded with a single "id" variable.
func NewURITemplateSource(ctx context.Context, uri string) (Source, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	q := u.Query()
	t := q.Get("template")

	client := &http.Client{Timeout: uri_template_timeout}
	template, err := uritemplates.Parse(t)

	if err != nil {
		return nil, err
	}

	us := URITemplateSource{
		template: template,
		client:   client,
	}

	return &us, nil
}

// String returns the source's URI field, which NewURITemplateSource does not populate,
// so the result is currently an empty string.
func (us *URITemplateSource) String() string {
	return us.uri
}

// Read expands the URI template with 'id' and returns the body of the HTTP GET response for the result.
func (us *URITemplateSource) Read(id string) ([]byte, error) {

	values := make(map[string]any)
	values["id"] = id

	uri, err := us.template.Expand(values)

	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("GET", uri, nil)

	if err != nil {
		return nil, err
	}

	rsp, err := us.client.Do(req)

	if err != nil {
		return nil, err
	}

	defer rsp.Body.Close()

	if rsp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Unexpected status fetching image: %s", rsp.Status)
	}

	body, err := io.ReadAll(io.LimitReader(rsp.Body, max_uri_template_body_size+1))

	if err != nil {
		return nil, err
	}

	if int64(len(body)) > max_uri_template_body_size {
		return nil, fmt.Errorf("Response body exceeds %d bytes", max_uri_template_body_size)
	}

	return body, nil
}

// Close is a no-op.
func (us *URITemplateSource) Close() error {
	return nil
}
