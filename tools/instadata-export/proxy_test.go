package main

import (
	"errors"
	"net"
	"net/url"
	"strings"
	"testing"
)

func TestChooseProxyUsesTheHTTPSEntry(t *testing.T) {
	got, err := chooseProxy("http=10.0.0.1:8080;https=10.0.0.2:8443", "<local>", "https://api.github.com/repos/AhmedAl-naggar/LanzyMartOnlineShop/contents/lanzy-products-IMPORT-READY.csv?ref=main")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.String() != "http://10.0.0.2:8443" {
		t.Fatalf("proxy = %v", got)
	}
}

func TestChooseProxyAcceptsASingleProxy(t *testing.T) {
	got, err := chooseProxy("http://proxy.store.local:3128", "", "https://api.github.com/")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.String() != "http://proxy.store.local:3128" {
		t.Fatalf("proxy = %v", got)
	}
}

func TestChooseProxySkipsLoopbackOnly(t *testing.T) {
	got, err := chooseProxy("10.0.0.5:8080", "<-loopback>;localhost", "https://api.github.com/")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.Host != "10.0.0.5:8080" {
		t.Fatalf("api proxy = %v", got)
	}
	direct, err := chooseProxy("10.0.0.5:8080", "<-loopback>;localhost", "http://127.0.0.1:48721/")
	if err != nil {
		t.Fatal(err)
	}
	if direct != nil {
		t.Fatalf("loopback should be direct, got %v", direct)
	}
}

func TestAnnotateProxyErrorNamesTheRoute(t *testing.T) {
	direct := annotateProxyError(nil, errors.New("dial tcp 140.82.121.5:443: i/o timeout"))
	if !strings.Contains(direct.Error(), "no Windows proxy is configured") {
		t.Fatalf("direct = %v", direct)
	}
	proxy := &url.URL{Scheme: "http", Host: "10.0.0.8:8080"}
	through := annotateProxyError(proxy, errors.New("proxy connect refused"))
	if !strings.Contains(through.Error(), "proxy 10.0.0.8:8080") {
		t.Fatalf("through = %v", through)
	}
	hint := githubFailureHint(direct, "AhmedAl-naggar", "LanzyMartOnlineShop")
	if strings.Contains(hint, "Contents: Read and write") {
		t.Fatal(hint)
	}
}

func TestGitHubNetworkErrorIsNotATokenProblem(t *testing.T) {
	err := &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connectex: A connection attempt failed because the connected party did not properly respond after a period of time")}
	if !githubNetworkError(err) {
		t.Fatal("expected a network error")
	}
	hint := githubFailureHint(err, "AhmedAl-naggar", "LanzyMartOnlineShop")
	if hint == "The token needs Contents: Read and write on AhmedAl-naggar/LanzyMartOnlineShop." {
		t.Fatal("network failure was blamed on the token")
	}
	if githubFailureHint(errors.New("Bad credentials"), "AhmedAl-naggar", "LanzyMartOnlineShop") != "The token needs Contents: Read and write on AhmedAl-naggar/LanzyMartOnlineShop." {
		t.Fatal("token hint changed")
	}
}
