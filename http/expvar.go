// Package http provides net/http handlers and helpers for serving IIIF Image API requests.
package http

import (
	"expvar"
	"fmt"
	"log/slog"
	"net"
	gohttp "net/http"
)

// ExpvarHandler returns a handler that writes all published expvar variables as a JSON object.
// Requests are only served if the remote address is 127.0.0.1 or matches host; all others
// receive a 403 Forbidden response.
func ExpvarHandler(host string) (gohttp.HandlerFunc, error) {

	fn := func(rsp gohttp.ResponseWriter, req *gohttp.Request) {

		remote, _, err := net.SplitHostPort(req.RemoteAddr)

		if err != nil {
			remote = req.RemoteAddr
		}

		ip := net.ParseIP(remote)
		allowed := (ip != nil && ip.IsLoopback()) || (host != "" && remote == host)

		if !allowed {
			slog.Debug("Invalid host", "remote", remote, "allowed", host)
			gohttp.Error(rsp, "No soup for you!", gohttp.StatusForbidden)
			return
		}

		// This is copied wholesale from
		// https://golang.org/src/expvar/expvar.go

		rsp.Header().Set("Content-Type", "application/json; charset=utf-8")
		fmt.Fprintf(rsp, "{\n")

		first := true

		expvar.Do(func(kv expvar.KeyValue) {
			if !first {
				fmt.Fprintf(rsp, ",\n")
			}

			first = false
			fmt.Fprintf(rsp, "%q: %s", kv.Key, kv.Value)
		})

		fmt.Fprintf(rsp, "\n}\n")
	}

	h := gohttp.HandlerFunc(fn)
	return h, nil
}
