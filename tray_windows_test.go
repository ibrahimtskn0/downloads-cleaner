//go:build windows

package main

import (
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// TestTrayIconLoads: gömülü tepsi simgesini, systray'in kullandığı
// LoadImage çağrısıyla Windows'un gerçekten yükleyebildiğini doğrular.
func TestTrayIconLoads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tray.ico")
	if err := os.WriteFile(path, trayIcon, 0644); err != nil {
		t.Fatal(err)
	}
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	const imageIcon, loadFromFile = 1, 0x10
	for _, size := range []uintptr{16, 20, 24, 32, 48} {
		h, _, callErr := user32.NewProc("LoadImageW").Call(0, uintptr(unsafe.Pointer(p)), imageIcon, size, size, loadFromFile)
		if h == 0 {
			t.Fatalf("%d piksellik simge yüklenemedi: %v", size, callErr)
		}
		user32.NewProc("DestroyIcon").Call(h)
	}
}
