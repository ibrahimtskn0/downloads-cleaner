//go:build windows

package main

import (
	"io/fs"
	"syscall"
)

func isHiddenOrSystem(path string) bool {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	attrs, err := syscall.GetFileAttributes(p)
	if err != nil {
		return false
	}
	return attrs&(syscall.FILE_ATTRIBUTE_HIDDEN|syscall.FILE_ATTRIBUTE_SYSTEM) != 0
}

// isHiddenOrSystemInfo: isHiddenOrSystem'in, klasör listesinden zaten gelmiş
// bilgiyi kullanan (diske yeniden sormayan) hali.
func isHiddenOrSystemInfo(info fs.FileInfo) bool {
	data, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return ok && data.FileAttributes&(syscall.FILE_ATTRIBUTE_HIDDEN|syscall.FILE_ATTRIBUTE_SYSTEM) != 0
}
