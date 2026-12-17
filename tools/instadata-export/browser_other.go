//go:build !windows

package main

import (
	"os/exec"
	"runtime"
)

func openBrowser(page string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", page)
	default:
		cmd = exec.Command("xdg-open", page)
	}
	return cmd.Start()
}
