//go:build !windows

package main

import (
	"net/http"
	"net/url"
)

func systemProxy(*url.URL) (*url.URL, error) {
	return nil, nil
}

func githubRoundTripper() http.RoundTripper {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = proxyForRequest
	return transport
}
