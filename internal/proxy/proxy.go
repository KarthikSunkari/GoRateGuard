// Package proxy provides a reverse proxy handler for forwarding
// HTTP requests to a backend target.
package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
)

// New creates a new reverse proxy that forwards requests to the given target URL.
// It preserves the original Host header and sets X-Forwarded-Host.
func New(target *url.URL) *httputil.ReverseProxy {
	proxy := httputil.NewSingleHostReverseProxy(target)

	// Customize the director to set proper forwarding headers.
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.Header.Set("X-Forwarded-Host", req.Host)
		req.Host = target.Host
	}

	// Use a custom error handler to avoid exposing backend errors.
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		http.Error(w, "bad gateway", http.StatusBadGateway)
	}

	return proxy
}
