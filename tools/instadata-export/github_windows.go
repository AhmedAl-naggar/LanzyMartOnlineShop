//go:build windows

package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	winHTTPAccessTypeAutomaticProxy = 4
	winHTTPFlagSecure               = 0x00800000
	winHTTPFlagEscapeDisable        = 0x00000040
	winHTTPAddReqFlagAdd            = 0x20000000
	winHTTPAddReqFlagReplace        = 0x80000000
	winHTTPQueryStatusCode          = 19
	winHTTPQueryFlagNumber          = 0x20000000
	winHTTPOptionAutologonPolicy    = 77
	winHTTPAutologonSecurityLow     = 1
	winHTTPOptionRedirectPolicy     = 88
	winHTTPRedirectPolicyNever      = 2
)

var (
	procWinHttpConnect           = winHTTP.NewProc("WinHttpConnect")
	procWinHttpOpenRequest       = winHTTP.NewProc("WinHttpOpenRequest")
	procWinHttpAddRequestHeaders = winHTTP.NewProc("WinHttpAddRequestHeaders")
	procWinHttpSendRequest       = winHTTP.NewProc("WinHttpSendRequest")
	procWinHttpReceiveResponse   = winHTTP.NewProc("WinHttpReceiveResponse")
	procWinHttpQueryHeaders      = winHTTP.NewProc("WinHttpQueryHeaders")
	procWinHttpReadData          = winHTTP.NewProc("WinHttpReadData")
	procWinHttpSetOption         = winHTTP.NewProc("WinHttpSetOption")
	procWinHttpSetTimeouts       = winHTTP.NewProc("WinHttpSetTimeouts")
)

func githubRoundTripper() http.RoundTripper {
	fallback := http.DefaultTransport.(*http.Transport).Clone()
	fallback.Proxy = http.ProxyFromEnvironment
	return winHTTPTransport{fallback: fallback}
}

// winHTTPTransport sends GitHub requests through WinHTTP so Windows can apply
// the browser proxy, a PAC direct result, and the signed-in user's proxy login.
type winHTTPTransport struct {
	fallback http.RoundTripper
}

func (t winHTTPTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req == nil || req.URL == nil {
		return nil, fmt.Errorf("the Windows proxy could not send the request")
	}
	if configured, err := http.ProxyFromEnvironment(req); err != nil {
		return nil, err
	} else if configured != nil && t.fallback != nil {
		return t.fallback.RoundTrip(req)
	}
	return winHTTPRoundTrip(req)
}

func winHTTPRoundTrip(req *http.Request) (*http.Response, error) {
	payload, err := readRequestBody(req)
	if err != nil {
		return nil, err
	}
	host := req.URL.Hostname()
	if host == "" {
		return nil, fmt.Errorf("the Windows proxy could not send the request")
	}
	port, err := winHTTPPort(req)
	if err != nil {
		return nil, err
	}
	userAgent, _ := syscall.UTF16PtrFromString("LanzyMart Export")
	session, _, openErr := procWinHttpOpen.Call(
		uintptr(unsafe.Pointer(userAgent)),
		winHTTPAccessTypeAutomaticProxy,
		0, 0, 0,
	)
	if session == 0 {
		session, _, openErr = procWinHttpOpen.Call(
			uintptr(unsafe.Pointer(userAgent)),
			0,
			0, 0, 0,
		)
	}
	if session == 0 {
		return nil, fmt.Errorf("the Windows proxy could not open a session: %v", openErr)
	}
	defer procWinHttpCloseHandle.Call(session)
	setWinHTTPTimeouts(session, req.Context())

	hostPtr, err := syscall.UTF16PtrFromString(host)
	if err != nil {
		return nil, err
	}
	connect, _, connectErr := procWinHttpConnect.Call(session, uintptr(unsafe.Pointer(hostPtr)), uintptr(port), 0)
	if connect == 0 {
		return nil, fmt.Errorf("the Windows proxy could not connect to %s: %v", host, connectErr)
	}
	defer procWinHttpCloseHandle.Call(connect)

	verb, _ := syscall.UTF16PtrFromString(req.Method)
	objectName, _ := syscall.UTF16PtrFromString(req.URL.RequestURI())
	flags := uint32(winHTTPFlagEscapeDisable)
	if req.URL.Scheme == "https" {
		flags |= winHTTPFlagSecure
	}
	request, _, requestErr := procWinHttpOpenRequest.Call(
		connect,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(objectName)),
		0, 0, 0,
		uintptr(flags),
	)
	if request == 0 {
		return nil, fmt.Errorf("the Windows proxy could not open a request to %s: %v", host, requestErr)
	}
	stopCancel := abortWinHTTPOnCancel(req.Context(), request)
	defer stopCancel()

	if err := addWinHTTPHeaders(request, req.Header); err != nil {
		return nil, err
	}
	setWinHTTPU32(request, winHTTPOptionAutologonPolicy, winHTTPAutologonSecurityLow)
	setWinHTTPU32(request, winHTTPOptionRedirectPolicy, winHTTPRedirectPolicyNever)

	var bodyPtr uintptr
	if len(payload) > 0 {
		bodyPtr = uintptr(unsafe.Pointer(&payload[0]))
	}
	sent, _, sendErr := procWinHttpSendRequest.Call(
		request,
		0, 0,
		bodyPtr,
		uintptr(len(payload)),
		uintptr(len(payload)),
		0,
	)
	runtime.KeepAlive(payload)
	if sent == 0 {
		if req.Context().Err() != nil {
			return nil, req.Context().Err()
		}
		return nil, fmt.Errorf("the Windows proxy could not send the request to %s: %v", host, sendErr)
	}
	received, _, receiveErr := procWinHttpReceiveResponse.Call(request, 0)
	if received == 0 {
		if req.Context().Err() != nil {
			return nil, req.Context().Err()
		}
		return nil, fmt.Errorf("the Windows proxy could not receive a response from %s: %v", host, receiveErr)
	}
	status, err := winHTTPStatus(request)
	if err != nil {
		return nil, err
	}
	if status == http.StatusProxyAuthRequired {
		return nil, fmt.Errorf("the Windows proxy refused the signed-in user for %s", host)
	}
	body, err := readWinHTTPBody(request)
	if err != nil {
		return nil, err
	}
	return &http.Response{
		StatusCode:    status,
		Status:        strconv.Itoa(status),
		Proto:         "HTTP/1.1",
		ProtoMajor:    1,
		ProtoMinor:    1,
		Header:        make(http.Header),
		Body:          io.NopCloser(bytes.NewReader(body)),
		ContentLength: int64(len(body)),
		Request:       req,
	}, nil
}

func readRequestBody(req *http.Request) ([]byte, error) {
	if req.Body == nil {
		return nil, nil
	}
	defer req.Body.Close()
	return io.ReadAll(req.Body)
}

func winHTTPPort(req *http.Request) (uint16, error) {
	if port := req.URL.Port(); port != "" {
		parsed, err := strconv.Atoi(port)
		if err != nil || parsed < 1 || parsed > 65535 {
			return 0, fmt.Errorf("the Windows proxy could not use port %q", port)
		}
		return uint16(parsed), nil
	}
	if req.URL.Scheme == "http" {
		return 80, nil
	}
	return 443, nil
}

func setWinHTTPTimeouts(session uintptr, ctx context.Context) {
	resolve, connect, send, receive := 30000, 30000, 120000, 120000
	if deadline, ok := ctx.Deadline(); ok {
		ms := int(time.Until(deadline) / time.Millisecond)
		if ms < 1000 {
			ms = 1000
		}
		resolve, connect, send, receive = ms, ms, ms, ms
	}
	procWinHttpSetTimeouts.Call(session, uintptr(resolve), uintptr(connect), uintptr(send), uintptr(receive))
}

func setWinHTTPU32(handle uintptr, option, value uint32) {
	procWinHttpSetOption.Call(handle, uintptr(option), uintptr(unsafe.Pointer(&value)), unsafe.Sizeof(value))
}

func addWinHTTPHeaders(request uintptr, header http.Header) error {
	var b strings.Builder
	for name, values := range header {
		if skipWinHTTPHeader(name) {
			continue
		}
		for _, value := range values {
			b.WriteString(name)
			b.WriteString(": ")
			b.WriteString(value)
			b.WriteString("\r\n")
		}
	}
	if b.Len() == 0 {
		return nil
	}
	text, err := syscall.UTF16PtrFromString(b.String())
	if err != nil {
		return err
	}
	ok, _, callErr := procWinHttpAddRequestHeaders.Call(
		request,
		uintptr(unsafe.Pointer(text)),
		0xFFFFFFFF, // -1 as a 32-bit length: the header string is null-terminated
		winHTTPAddReqFlagAdd|winHTTPAddReqFlagReplace,
	)
	if ok == 0 {
		return fmt.Errorf("the Windows proxy could not add the request headers: %v", callErr)
	}
	return nil
}

func skipWinHTTPHeader(name string) bool {
	switch strings.ToLower(name) {
	case "host", "content-length", "connection", "proxy-connection", "proxy-authorization", "transfer-encoding":
		return true
	default:
		return false
	}
}

func winHTTPStatus(request uintptr) (int, error) {
	var status uint32
	size := uint32(unsafe.Sizeof(status))
	ok, _, callErr := procWinHttpQueryHeaders.Call(
		request,
		uintptr(winHTTPQueryStatusCode|winHTTPQueryFlagNumber),
		0,
		uintptr(unsafe.Pointer(&status)),
		uintptr(unsafe.Pointer(&size)),
		0,
	)
	if ok == 0 {
		return 0, fmt.Errorf("the Windows proxy returned no status: %v", callErr)
	}
	return int(status), nil
}

func readWinHTTPBody(request uintptr) ([]byte, error) {
	var out bytes.Buffer
	buf := make([]byte, 32*1024)
	for out.Len() < 32<<20 {
		var read uint32
		ok, _, callErr := procWinHttpReadData.Call(
			request,
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)),
			uintptr(unsafe.Pointer(&read)),
		)
		if ok == 0 {
			return nil, fmt.Errorf("the Windows proxy could not read the response: %v", callErr)
		}
		if read == 0 {
			return out.Bytes(), nil
		}
		out.Write(buf[:read])
	}
	return nil, fmt.Errorf("the Windows proxy response was larger than 32MB")
}

func abortWinHTTPOnCancel(ctx context.Context, request uintptr) func() {
	done := make(chan struct{})
	var once sync.Once
	closeHandle := func() {
		once.Do(func() { procWinHttpCloseHandle.Call(request) })
	}
	go func() {
		select {
		case <-ctx.Done():
			closeHandle()
		case <-done:
		}
	}()
	return func() {
		close(done)
		closeHandle()
	}
}
