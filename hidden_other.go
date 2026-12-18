//go:build !windows

package main

func isHiddenOrSystem(path string) bool {
	return false
}
