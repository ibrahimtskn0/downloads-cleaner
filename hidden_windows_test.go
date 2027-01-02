//go:build windows

package main

import (
	"path/filepath"
	"syscall"
	"testing"
)

// TestRunScanHiddenFiles: gizli dosyalar yalnızca ayar açıkken atlanır.
func TestRunScanHiddenFiles(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "gizli.jpg")
	writeSized(t, path, 12)
	p, _ := syscall.UTF16PtrFromString(path)
	if err := syscall.SetFileAttributes(p, syscall.FILE_ATTRIBUTE_HIDDEN); err != nil {
		t.Fatal(err)
	}

	res, err := runScan(root, false, false, defaultCategories, nil, skipOptions{SkipHidden: true})
	if err != nil || len(res.Plan) != 0 || res.SkippedCount != 1 || res.SkippedSize != 12 {
		t.Fatalf("SkipHidden açık: %+v, hata: %v", res, err)
	}
	res, err = runScan(root, false, false, defaultCategories, nil, skipOptions{})
	if err != nil || len(res.Plan) != 1 || res.SkippedCount != 0 {
		t.Fatalf("SkipHidden kapalı: %+v, hata: %v", res, err)
	}
}
