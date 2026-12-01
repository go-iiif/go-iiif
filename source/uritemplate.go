package source

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/jtacoma/uritemplates"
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

	client := &http.Client{}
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

	rsp, err := us.client.Do(req)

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

// Close is a no-op.
func (us *URITemplateSource) Close() error {
	return nil
}
