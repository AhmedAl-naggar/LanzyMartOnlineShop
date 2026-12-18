package main

import (
	"net/http"
	"net/url"
	"path"
	"strings"
)

// proxyForRequest prefers HTTPS_PROXY or HTTP_PROXY, then the operating
// system proxy. A nil URL means connect directly.
func proxyForRequest(req *http.Request) (*url.URL, error) {
	if req == nil {
		return nil, nil
	}
	configured, err := http.ProxyFromEnvironment(req)
	if err != nil || configured != nil {
		return configured, err
	}
	return systemProxy(req.URL)
}

// chooseProxy selects the proxy entry for one URL. list is the Windows proxy
// string, for example "http=10.0.0.1:8080;https=10.0.0.2:8080" or "10.0.0.1:8080".
// An empty result means a direct connection.
func chooseProxy(list, bypass, rawURL string) (*url.URL, error) {
	target, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	if proxyBypassed(bypass, target.Hostname()) {
		return nil, nil
	}
	scheme := strings.ToLower(target.Scheme)
	var generic, specific, fallback string
	for _, part := range splitProxyList(list) {
		key, value, keyed := strings.Cut(part, "=")
		if !keyed {
			if generic == "" {
				generic = part
			}
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if key == scheme {
			specific = value
		} else if fallback == "" && (key == "http" || key == "https") {
			fallback = value
		}
	}
	chosen := specific
	if chosen == "" {
		chosen = generic
	}
	if chosen == "" {
		chosen = fallback
	}
	return parseProxyEndpoint(chosen)
}

func parseProxyEndpoint(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return nil, err
	}
	return parsed, nil
}

func splitProxyList(list string) []string {
	var out []string
	for _, part := range strings.FieldsFunc(list, func(r rune) bool {
		return r == ';' || r == ' ' || r == '\n' || r == '\r' || r == '\t'
	}) {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func proxyBypassed(bypass, host string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	host = strings.Trim(host, "[]")
	if host == "" {
		return false
	}
	for _, part := range splitProxyList(bypass) {
		part = strings.ToLower(part)
		switch part {
		case "<local>":
			if !strings.Contains(host, ".") {
				return true
			}
		case "<-loopback>":
			if host == "localhost" || host == "127.0.0.1" || host == "::1" {
				return true
			}
		default:
			if part == host {
				return true
			}
			if strings.Contains(part, "*") {
				if ok, err := path.Match(part, host); err == nil && ok {
					return true
				}
			}
		}
	}
	return false
}
