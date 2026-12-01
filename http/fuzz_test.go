package http

import (
	gohttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func FuzzGetIIIFParameter(f *testing.F) {

	for _, tc := range image_handler_status_tests {
		for _, part := range strings.Split(strings.Trim(tc.path, "/"), "/") {
			f.Add(part)
		}
	}

	for _, seed := range []string{"../etc/passwd", "%2e%2e%2f", "%252e%252e%252f", "..%2f", "a/../b", "%", "%zz", "\x00"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, raw string) {

		req := httptest.NewRequest(gohttp.MethodGet, "/", nil)
		req.SetPathValue("identifier", raw)

		value, err := GetIIIFParameter(req, "identifier")

		if err != nil {
			return
		}

		if strings.Contains(value, "../") {
			t.Fatalf("Value %q from %q contains a traversal sequence", value, raw)
		}
	})
}
