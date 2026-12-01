package process

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"html/template"
	"path/filepath"
	"sort"
	"strings"

	iiifuri "github.com/go-iiif/go-iiif/v8/uri"
	"github.com/jtacoma/uritemplates"
	"github.com/tidwall/gjson"
)

// report_html is the HTML template used by GenerateProcessReportHTML.
//
//go:embed report.html
var report_html string

// REPORTNAME_TEMPLATE is the default URI template for process report names.
const REPORTNAME_TEMPLATE string = "process_{sha256_origin}.json"

// DeriveReportNameFromURI expands 'uri_template' to a report name for 'u'. The only variable
// supported is {sha256_origin}, the hex-encoded SHA-256 checksum of the origin of 'u'.
func DeriveReportNameFromURI(ctx context.Context, u iiifuri.URI, uri_template string) (string, error) {

	report_vars := make(map[string]any)

	if strings.Contains(uri_template, "{sha256_origin}") {

		origin := u.Origin()

		h := sha256.New()
		h.Write([]byte(origin))

		suffix := fmt.Sprintf("%x", h.Sum(nil))

		report_vars["sha256_origin"] = suffix
	}

	report_t, err := uritemplates.Parse(uri_template)

	if err != nil {
		return "", err
	}

	return report_t.Expand(report_vars)
}

// GenerateProcessReportHTML renders an HTML report of the derivatives listed in the JSON process
// report 'report_body', ordered from largest to smallest by area.
func GenerateProcessReportHTML(ctx context.Context, report_body []byte) ([]byte, error) {

	type Image struct {
		URI    string
		Height int
		Width  int
	}

	var images = make([]*Image, 0)

	uris_rsp := gjson.GetBytes(report_body, "uris")

	for label, u := range uris_rsp.Map() {

		uri := u.String()
		fname := filepath.Base(uri)

		dims_rsp := gjson.GetBytes(report_body, fmt.Sprintf("dimensions.%s", label))
		dims := dims_rsp.Array()

		w := dims[0].Int()
		h := dims[1].Int()

		im := &Image{
			URI:    fname,
			Height: int(h),
			Width:  int(w),
		}

		images = append(images, im)
	}

	sort.Slice(images, func(i, j int) bool {
		return (images[j].Height * images[j].Width) < (images[i].Height * images[i].Width)
	})

	type HTMLVars struct {
		Images []*Image
	}

	t := template.New("report")
	t, err := t.Parse(report_html)

	if err != nil {
		return nil, err
	}

	vars := HTMLVars{
		Images: images,
	}

	var buf bytes.Buffer
	wr := bufio.NewWriter(&buf)

	err = t.Execute(wr, vars)

	if err != nil {
		return nil, fmt.Errorf("Failed to render 'process_report' template, %w", err)
	}

	wr.Flush()

	return buf.Bytes(), nil
}
