package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLoggerWritesFileWithoutConsole: pencereli derlemede (-H windowsgui)
// stdout geçersizdir; satırlar yine de dosyaya yazılmalı.
func TestLoggerWritesFileWithoutConsole(t *testing.T) {
	closed, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	closed.Close()
	old := os.Stdout
	os.Stdout = closed
	defer func() { os.Stdout = old }()

	path := filepath.Join(t.TempDir(), "uygulama.log")
	logger, closer, err := openLogger(path)
	if err != nil {
		t.Fatal(err)
	}
	logger.Println("[TAŞINDI] foto.jpg")
	closer.Close()

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "[TAŞINDI] foto.jpg") {
		t.Fatalf("satır dosyaya yazılmadı: %q", b)
	}
}
