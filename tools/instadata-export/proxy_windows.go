//go:build windows

package main

import (
	"net/url"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	winHTTP                                   = syscall.NewLazyDLL("winhttp.dll")
	kernel32                                  = syscall.NewLazyDLL("kernel32.dll")
	procWinHttpOpen                           = winHTTP.NewProc("WinHttpOpen")
	procWinHttpCloseHandle                    = winHTTP.NewProc("WinHttpCloseHandle")
	procWinHttpGetIEProxyConfigForCurrentUser = winHTTP.NewProc("WinHttpGetIEProxyConfigForCurrentUser")
	procWinHttpGetProxyForUrl                 = winHTTP.NewProc("WinHttpGetProxyForUrl")
	procGlobalFree                            = kernel32.NewProc("GlobalFree")
)

const (
	winHTTPAccessTypeNoProxy   = 1
	winHTTPAutoProxyAutoDetect = 1
	winHTTPAutoProxyConfigURL  = 2
	winHTTPAutoDetectDHCP      = 1
	winHTTPAutoDetectDNS       = 2
)

// winHTTPCurrentUserIEProxyConfig matches WINHTTP_CURRENT_USER_IE_PROXY_CONFIG.
// The padding keeps the pointers aligned on 64-bit Windows.
type winHTTPCurrentUserIEProxyConfig struct {
	fAutoDetect       int32
	_                 int32
	lpszAutoConfigUrl *uint16
	lpszProxy         *uint16
	lpszProxyBypass   *uint16
}

// winHTTPAutoProxyOptions matches WINHTTP_AUTOPROXY_OPTIONS.
type winHTTPAutoProxyOptions struct {
	dwFlags                uint32
	dwAutoDetectFlags      uint32
	lpszAutoConfigUrl      *uint16
	lpvReserved            uintptr
	dwReserved             uint32
	fAutoLogonIfChallenged int32
}

// winHTTPProxyInfo matches WINHTTP_PROXY_INFO.
type winHTTPProxyInfo struct {
	dwAccessType    uint32
	_               uint32
	lpszProxy       *uint16
	lpszProxyBypass *uint16
}

func systemProxy(target *url.URL) (*url.URL, error) {
	if target == nil {
		return nil, nil
	}
	list, bypass := winHTTPProxy(target.String())
	if strings.TrimSpace(list) == "" {
		return nil, nil
	}
	return chooseProxy(list, bypass, target.String())
}

// winHTTPProxy asks Windows which proxy the browser would use for target.
// A failed automatic lookup uses the manual proxy. A successful direct
// result stays direct, even when a manual proxy is also configured.
func winHTTPProxy(target string) (list, bypass string) {
	var cfg winHTTPCurrentUserIEProxyConfig
	ok, _, _ := procWinHttpGetIEProxyConfigForCurrentUser.Call(uintptr(unsafe.Pointer(&cfg)))
	if ok == 0 {
		return "", ""
	}
	defer globalFree(cfg.lpszAutoConfigUrl)
	defer globalFree(cfg.lpszProxy)
	defer globalFree(cfg.lpszProxyBypass)

	staticProxy := utf16PtrToString(cfg.lpszProxy)
	staticBypass := utf16PtrToString(cfg.lpszProxyBypass)
	autoURL := utf16PtrToString(cfg.lpszAutoConfigUrl)
	// The manual proxy is the browser's "Use a proxy server" setting.
	// Automatic detection on a whitelist network can hang or return a direct
	// connection, which this firewall then drops.
	if strings.TrimSpace(staticProxy) != "" {
		return staticProxy, staticBypass
	}
	if cfg.fAutoDetect == 0 && autoURL == "" {
		return "", staticBypass
	}
	resolved, resolvedBypass, found := winHTTPResolve(target, cfg.fAutoDetect != 0, autoURL)
	if !found {
		return staticProxy, staticBypass
	}
	if resolvedBypass == "" {
		resolvedBypass = staticBypass
	}
	return resolved, resolvedBypass
}

func winHTTPResolve(target string, autoDetect bool, autoURL string) (list, bypass string, found bool) {
	userAgent, err := syscall.UTF16PtrFromString("LanzyMart Export")
	if err != nil {
		return "", "", false
	}
	session, _, _ := procWinHttpOpen.Call(
		uintptr(unsafe.Pointer(userAgent)),
		winHTTPAccessTypeNoProxy,
		0, 0, 0,
	)
	if session == 0 {
		return "", "", false
	}
	var closeOnce sync.Once
	closeSession := func() {
		closeOnce.Do(func() { procWinHttpCloseHandle.Call(session) })
	}
	defer closeSession()

	targetPtr, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		return "", "", false
	}
	opts := winHTTPAutoProxyOptions{fAutoLogonIfChallenged: 1}
	if autoDetect {
		opts.dwFlags |= winHTTPAutoProxyAutoDetect
		opts.dwAutoDetectFlags = winHTTPAutoDetectDHCP | winHTTPAutoDetectDNS
	}
	if autoURL != "" {
		autoPtr, err := syscall.UTF16PtrFromString(autoURL)
		if err != nil {
			return "", "", false
		}
		opts.dwFlags |= winHTTPAutoProxyConfigURL
		opts.lpszAutoConfigUrl = autoPtr
	}
	if opts.dwFlags == 0 {
		return "", "", false
	}
	type lookup struct {
		list, bypass string
		found        bool
	}
	done := make(chan lookup, 1)
	go func() {
		list, bypass, found := winHTTPQueryProxy(session, targetPtr, &opts)
		done <- lookup{list: list, bypass: bypass, found: found}
	}()
	// The publish deadline does not interrupt this Windows call. Close the
	// session so a stalled automatic lookup cannot leave the export running.
	timer := time.NewTimer(8 * time.Second)
	defer timer.Stop()
	select {
	case res := <-done:
		return res.list, res.bypass, res.found
	case <-timer.C:
		closeSession()
		<-done
		return "", "", false
	}
}

func winHTTPQueryProxy(session uintptr, target *uint16, opts *winHTTPAutoProxyOptions) (list, bypass string, found bool) {
	var info winHTTPProxyInfo
	ok, _, _ := procWinHttpGetProxyForUrl.Call(
		session,
		uintptr(unsafe.Pointer(target)),
		uintptr(unsafe.Pointer(opts)),
		uintptr(unsafe.Pointer(&info)),
	)
	if ok == 0 {
		return "", "", false
	}
	defer globalFree(info.lpszProxy)
	defer globalFree(info.lpszProxyBypass)
	bypass = utf16PtrToString(info.lpszProxyBypass)
	if info.dwAccessType == winHTTPAccessTypeNoProxy {
		return "", bypass, true
	}
	return utf16PtrToString(info.lpszProxy), bypass, true
}

func globalFree(ptr *uint16) {
	if ptr == nil {
		return
	}
	procGlobalFree.Call(uintptr(unsafe.Pointer(ptr)))
}

func utf16PtrToString(ptr *uint16) string {
	if ptr == nil {
		return ""
	}
	var chars []uint16
	for p := uintptr(unsafe.Pointer(ptr)); ; p += 2 {
		c := *(*uint16)(unsafe.Pointer(p))
		if c == 0 {
			return syscall.UTF16ToString(chars)
		}
		chars = append(chars, c)
		if len(chars) > 4096 {
			return syscall.UTF16ToString(chars)
		}
	}
}
