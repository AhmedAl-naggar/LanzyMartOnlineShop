//go:build !windows

package main

import "fmt"

func notify(title, text string, isError bool) {
	if isError {
		fmt.Printf("%s\n%s\n", title, text)
		return
	}
	fmt.Printf("%s\n%s\n", title, text)
}
