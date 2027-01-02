//go:build !windows

package main

import "io/fs"

func isHiddenOrSystem(path string) bool {
	return false
}

func isHiddenOrSystemInfo(info fs.FileInfo) bool {
	return false
}
