package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeSized(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0644); err != nil {
		t.Fatal(err)
	}
}

// TestRunScanSummary: plan, toplam boyut ve "Atlanacak" özeti; desktop.ini
// hiçbir sayıma girmemeli, kategori klasörlerinin içine inilmemeli.
func TestRunScanSummary(t *testing.T) {
	root := t.TempDir()
	writeSized(t, filepath.Join(root, "foto.jpg"), 100)
	writeSized(t, filepath.Join(root, "yarim.crdownload"), 30)
	writeSized(t, filepath.Join(root, "dokunma.custom"), 7)
	writeSized(t, filepath.Join(root, "desktop.ini"), 500)
	writeSized(t, filepath.Join(root, "alt", "belge.pdf"), 20)
	writeSized(t, filepath.Join(root, "Images", "eski.jpg"), 900)
	skip := skipOptions{SkipHalfDownloads: true, SkipHidden: true, ExtraSkip: map[string]bool{".custom": true}}

	for _, tc := range []struct {
		subdirs bool
		plan    map[string]int64
		size    int64
	}{
		{false, map[string]int64{"foto.jpg": 100}, 100},
		{true, map[string]int64{"foto.jpg": 100, filepath.Join("alt", "belge.pdf"): 20}, 120},
	} {
		res, err := runScan(root, tc.subdirs, false, defaultCategories, nil, skip)
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Plan) != len(tc.plan) || res.TotalSize != tc.size {
			t.Fatalf("subdirs=%v: plan=%+v toplam=%d", tc.subdirs, res.Plan, res.TotalSize)
		}
		for _, p := range res.Plan {
			if want, ok := tc.plan[p.RelPath]; !ok || p.Size != want || !p.Include {
				t.Fatalf("subdirs=%v: beklenmeyen plan öğesi %+v", tc.subdirs, p)
			}
		}
		if res.SkippedCount != 2 || res.SkippedSize != 37 {
			t.Fatalf("subdirs=%v: atlanan=%d boyut=%d", tc.subdirs, res.SkippedCount, res.SkippedSize)
		}
	}
}
