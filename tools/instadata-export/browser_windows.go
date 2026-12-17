//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

func openBrowser(page string) error {
	shell32 := syscall.NewLazyDLL("shell32.dll")
	shellExecute := shell32.NewProc("ShellExecuteW")
	verb, err := syscall.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	target, err := syscall.UTF16PtrFromString(page)
	if err != nil {
		return err
	}
	// SW_SHOWNORMAL is 1. A return value above 32 means the browser opened.
	result, _, callErr := shellExecute.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(target)), 0, 0, 1)
	if result > 32 {
		return nil
	}
	if callErr != nil {
		return callErr
	}
	return fmt.Errorf("could not open the browser (%d)", result)
}
