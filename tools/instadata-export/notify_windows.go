//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

func notify(title, text string, isError bool) {
	user32 := syscall.NewLazyDLL("user32.dll")
	messageBox := user32.NewProc("MessageBoxW")
	titlePtr, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return
	}
	textPtr, err := syscall.UTF16PtrFromString(text)
	if err != nil {
		return
	}
	const (
		mbIconError = 0x10
		mbIconInfo  = 0x40
	)
	flags := uintptr(mbIconInfo)
	if isError {
		flags = mbIconError
	}
	_, _, _ = messageBox.Call(0, uintptr(unsafe.Pointer(textPtr)), uintptr(unsafe.Pointer(titlePtr)), flags)
}
