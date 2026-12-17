package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	dir := filepath.Dir(exe)
	if len(os.Args) > 1 && (os.Args[1] == "--now" || os.Args[1] == "--cli") {
		os.Exit(run(dir))
	}
	os.Exit(serveUI(dir))
}

func run(dir string) int {
	fmt.Println("LanzyMart — export products from InstaData")
	message, err := exportCatalog(dir, publishWhenToken, func(line string) {
		fmt.Println(line)
	})
	if err != nil {
		fail(err.Error())
		return 1
	}
	fmt.Println(message)
	notify("LanzyMart export", message, false)
	return 0
}

func fail(message string) {
	fmt.Fprintln(os.Stderr, message)
	notify("LanzyMart export", message, true)
}
