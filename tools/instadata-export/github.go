package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type gitHubPublisher struct {
	base   string
	owner  string
	repo   string
	branch string
	token  string
	client *http.Client
}

func publisherFrom(settings Settings) gitHubPublisher {
	return gitHubPublisher{
		base:   "https://api.github.com",
		owner:  settings.GitHubOwner,
		repo:   settings.GitHubRepo,
		branch: settings.GitHubBranch,
		token:  strings.TrimSpace(settings.GitHubToken),
		client: githubHTTPClient(),
	}
}

// githubHTTPClient sends the catalog through the proxy configured for the
// browser. A direct connection to GitHub is what the whitelist blocks. The
// earlier publish happened while this PC had open internet, so it does not
// show that a direct connection works here.
func githubHTTPClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = proxyForRequest
	transport.TLSHandshakeTimeout = 20 * time.Second
	return &http.Client{Timeout: 2 * time.Minute, Transport: reportingTransport{base: transport}}
}

type reportingTransport struct {
	base http.RoundTripper
}

func (t reportingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	proxy, err := proxyForRequest(req)
	if err != nil {
		return nil, err
	}
	resp, err := t.base.RoundTrip(req)
	if err != nil {
		return nil, annotateProxyError(proxy, err)
	}
	return resp, nil
}

func annotateProxyError(proxy *url.URL, err error) error {
	if err == nil {
		return nil
	}
	if proxy == nil || proxy.Host == "" {
		return fmt.Errorf("no Windows proxy is configured, so the program contacted GitHub directly and the whitelist did not answer: %w", err)
	}
	return fmt.Errorf("the program sent the catalog through proxy %s and that connection failed: %w", proxy.Host, err)
}

// githubFailureHint explains a publish error without blaming the token for a
// network block.
func githubFailureHint(err error, owner, repo string) string {
	if githubNetworkError(err) {
		if strings.Contains(err.Error(), "no Windows proxy is configured") {
			return "Windows Internet Settings has no proxy for this program. In Internet Options, set the same proxy the browser uses for https://api.github.com, then export again."
		}
		if strings.Contains(err.Error(), "through proxy") {
			return "The program used the proxy named above. That proxy must allow https://api.github.com on port 443."
		}
		return "This PC could not reach https://api.github.com through the Windows proxy. Allow that host on port 443."
	}
	return fmt.Sprintf("The token needs Contents: Read and write on %s/%s.", owner, repo)
}

func githubNetworkError(err error) bool {
	if err == nil {
		return false
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}
	msg := strings.ToLower(err.Error())
	for _, part := range []string{
		"tls handshake",
		"connectex",
		"connection attempt failed",
		"i/o timeout",
		"no such host",
		"connection refused",
		"dial tcp",
		"windows proxy",
	} {
		if strings.Contains(msg, part) {
			return true
		}
	}
	return false
}

// publishCatalog writes the shop CSV and products.json on the repository branch.
// A push to main starts the Pages build, which is what the phones then load.
func publishCatalog(ctx context.Context, settings Settings, rows [][]string) error {
	pub := publisherFrom(settings)
	if pub.token == "" {
		return errGitHubTokenMissing
	}
	csvBody, err := catalogCSV(rows)
	if err != nil {
		return err
	}
	jsonBody, err := productsJSON(rows)
	if err != nil {
		return err
	}
	stamp := time.Now().Format("2006-01-02 15:04")
	if err := pub.putFile(ctx, settings.GitHubCsvPath, csvBody, "chore: sync product catalog from store export ("+stamp+")"); err != nil {
		return err
	}
	return pub.putFile(ctx, settings.GitHubProductsPath, jsonBody, "chore: sync products.json from store export ("+stamp+")")
}

var errGitHubTokenMissing = fmt.Errorf("github token is empty")

type gitHubContent struct {
	SHA     string `json:"sha"`
	Message string `json:"message"`
}

type gitHubPut struct {
	Message string `json:"message"`
	Content string `json:"content"`
	Branch  string `json:"branch"`
	SHA     string `json:"sha,omitempty"`
}

func (p gitHubPublisher) putFile(ctx context.Context, path string, content []byte, message string) error {
	var last error
	for attempt := 0; attempt < 3; attempt++ {
		sha, err := p.fileSHA(ctx, path)
		if err != nil {
			return err
		}
		body, err := json.Marshal(gitHubPut{
			Message: message,
			Content: base64.StdEncoding.EncodeToString(content),
			Branch:  p.branch,
			SHA:     sha,
		})
		if err != nil {
			return err
		}
		status, msg, err := p.request(ctx, http.MethodPut, p.contentsURL(path, ""), bytes.NewReader(body))
		if err != nil {
			return err
		}
		if status >= 200 && status < 300 {
			return nil
		}
		last = fmt.Errorf("GitHub could not update %s (%d): %s", path, status, msg)
		if status != http.StatusConflict || attempt == 2 {
			return last
		}
	}
	return last
}

func (p gitHubPublisher) fileSHA(ctx context.Context, path string) (string, error) {
	status, raw, err := p.request(ctx, http.MethodGet, p.contentsURL(path, "ref="+url.QueryEscape(p.branch)), nil)
	if err != nil {
		return "", err
	}
	if status == http.StatusNotFound {
		return "", nil
	}
	if status < 200 || status >= 300 {
		return "", fmt.Errorf("GitHub could not read %s (%d): %s", path, status, raw)
	}
	var body gitHubContent
	if err := json.Unmarshal([]byte(raw), &body); err != nil {
		return "", err
	}
	return body.SHA, nil
}

func (p gitHubPublisher) contentsURL(path, query string) string {
	parts := strings.Split(path, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	u := strings.TrimRight(p.base, "/") + "/repos/" + url.PathEscape(p.owner) + "/" + url.PathEscape(p.repo) + "/contents/" + strings.Join(parts, "/")
	if query != "" {
		u += "?" + query
	}
	return u
}

func (p gitHubPublisher) request(ctx context.Context, method, target string, body io.Reader) (int, string, error) {
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+p.token)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "LanzyMart-Export")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := p.client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer res.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return res.StatusCode, "", err
	}
	msg := gitHubErrorMessage(payload)
	if msg == "" {
		msg = strings.TrimSpace(string(payload))
	}
	return res.StatusCode, msg, nil
}

func gitHubErrorMessage(payload []byte) string {
	var body struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(payload, &body) != nil {
		return ""
	}
	return body.Message
}
