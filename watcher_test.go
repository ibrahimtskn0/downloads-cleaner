package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestWatcherMovesFilesWhileNewOnesArrive: dosyalar taşınırken yenileri
// gelmeye devam ettiğinde hepsi taşınmalı. "go test -race" ile, bekleyen
// dosya kümesine iki goroutine'in kilitsiz erişmediğini de doğrular.
func TestWatcherMovesFilesWhileNewOnesArrive(t *testing.T) {
	withTempConfigDir(t)
	root := t.TempDir()

	w, err := startWatcher(watcherOptions{Root: root, Cats: defaultCategories, DelaySeconds: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer w.Stop()

	const total = 60
	for i := 0; i < total; i++ {
		name := filepath.Join(root, fmt.Sprintf("foto%02d.jpg", i))
		if err := os.WriteFile(name, []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
		time.Sleep(30 * time.Millisecond)
	}

	deadline := time.Now().Add(5 * time.Second)
	for {
		moved, _ := os.ReadDir(filepath.Join(root, "Images"))
		if len(moved) == total {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d dosyadan %d tanesi taşındı", total, len(moved))
		}
		time.Sleep(50 * time.Millisecond)
	}
}
