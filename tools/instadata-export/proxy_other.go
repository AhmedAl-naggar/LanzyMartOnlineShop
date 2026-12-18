//go:build !windows

package main

import "net/url"

func systemProxy(*url.URL) (*url.URL, error) {
	return nil, nil
}
