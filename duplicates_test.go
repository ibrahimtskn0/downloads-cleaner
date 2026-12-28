package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Kopyalar (duplicates.go) için testler. Hepsi t.TempDir() içinde çalışır.

func writeContent(t *testing.T, path, content string, mod time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if !mod.IsZero() {
		if err := os.Chtimes(path, mod, mod); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFindDuplicates(t *testing.T) {
	root := t.TempDir()
	base := time.Now().Add(-time.Hour)

	writeContent(t, filepath.Join(root, "rapor.pdf"), "AYNI ICERIK", base.Add(10*time.Minute))
	writeContent(t, filepath.Join(root, "rapor(1).pdf"), "AYNI ICERIK", base) // daha eski ama kopya adı
	writeContent(t, filepath.Join(root, "rapor - Kopya.pdf"), "AYNI ICERIK", base.Add(20*time.Minute))
	writeContent(t, filepath.Join(root, "farkli.pdf"), "FARKLI ICER", base) // aynı boyut, farklı içerik
	writeContent(t, filepath.Join(root, "tek.txt"), "yalniz", base)
	writeContent(t, filepath.Join(root, "bos1.txt"), "", base) // boş dosyalar kopya sayılmaz
	writeContent(t, filepath.Join(root, "bos2.txt"), "", base)
	// Zaten Duplicates klasöründe olanlar tekrar sayılmaz.
	writeContent(t, filepath.Join(root, DuplicatesFolder, "rapor.pdf"), "AYNI ICERIK", base)

	managed := managedSetWithRules(Categories{}, nil)
	groups, err := findDuplicates(root, true, managed, skipOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 1 {
		t.Fatalf("1 kopya grubu bekleniyordu, alınan %d: %+v", len(groups), groups)
	}
	g := groups[0]
	if len(g.Files) != 3 {
		t.Fatalf("grupta 3 dosya bekleniyordu: %+v", g.Files)
	}
	if g.Files[0].RelPath != "rapor.pdf" || !g.Files[0].Keep {
		t.Fatalf("kopya adı taşımayan 'rapor.pdf' asıl kalmalı: %+v", g.Files)
	}
	if g.Files[1].Keep || g.Files[2].Keep {
		t.Fatal("grupta sadece bir asıl dosya olmalı")
	}
	if g.Wasted != g.Size*2 {
		t.Fatalf("boşa giden alan 2 kopya kadar olmalı, alınan %d", g.Wasted)
	}
}

func TestKeepLessPrefersOlderWhenNamesSimilar(t *testing.T) {
	now := time.Now()
	a := DuplicateFile{RelPath: "foto.jpg", ModTime: now}
	b := DuplicateFile{RelPath: "eski/foto.jpg", ModTime: now.Add(-time.Hour)}
	if !keepLess(b, a) {
		t.Fatal("ikisi de kopya adı taşımıyorsa daha eski olan asıl kalmalı")
	}
}

func TestLooksLikeCopyName(t *testing.T) {
	yes := []string{"a(2).pdf", "a (1).pdf", "a - Kopya.pdf", "a - Copy.PDF", "klasor/b(10).zip"}
	no := []string{"a.pdf", "a(b).pdf", "(1)", "rapor2.pdf"}
	for _, n := range yes {
		if !looksLikeCopyName(n) {
			t.Errorf("%q kopya adı sayılmalı", n)
		}
	}
	for _, n := range no {
		if looksLikeCopyName(n) {
			t.Errorf("%q kopya adı sayılmamalı", n)
		}
	}
}

func TestDuplicateMovePlanNeverMovesKeptFile(t *testing.T) {
	root := t.TempDir()
	groups := []DuplicateGroup{{
		Size: 5,
		Files: []DuplicateFile{
			{RelPath: "a.txt", Keep: true},
			{RelPath: "a(1).txt"},
			{RelPath: "alt/a.txt"},
		},
	}}

	// Asıl dosya ve listede olmayan bir yol istense bile plana girmez.
	plan := duplicateMovePlan(root, groups, []string{"a.txt", "a(1).txt", "baska.txt"})
	if len(plan) != 1 || plan[0].RelPath != "a(1).txt" {
		t.Fatalf("sadece a(1).txt taşınmalı: %+v", plan)
	}
	if plan[0].DestPath != filepath.Join(root, DuplicatesFolder, "a(1).txt") {
		t.Fatalf("hedef Duplicates klasörü olmalı: %s", plan[0].DestPath)
	}

	all := duplicateMovePlan(root, groups, nil)
	if len(all) != 2 {
		t.Fatalf("liste boşsa tüm fazla kopyalar alınmalı: %+v", all)
	}
	if all[1].DestPath != filepath.Join(root, DuplicatesFolder, "alt", "a.txt") {
		t.Fatalf("alt klasör yapısı korunmalı: %s", all[1].DestPath)
	}
}

func TestMoveDuplicatesAndUndo(t *testing.T) {
	withTempConfigDir(t)
	root := t.TempDir()
	writeContent(t, filepath.Join(root, "x.bin"), "12345", time.Now().Add(-time.Hour))
	writeContent(t, filepath.Join(root, "x(1).bin"), "12345", time.Time{})

	groups, err := findDuplicates(root, false, managedSetWithRules(Categories{}, nil), skipOptions{})
	if err != nil || len(groups) != 1 {
		t.Fatalf("kopya grubu bulunmalı: %v %+v", err, groups)
	}
	plan := duplicateMovePlan(root, groups, nil)
	batch := HistoryBatch{Time: time.Now(), Root: root, Source: historySourceManual}
	for _, item := range plan {
		final, err := moveFile(root, item)
		if err != nil {
			t.Fatal(err)
		}
		batch.Entries = append(batch.Entries, HistoryEntry{Source: filepath.Join(root, item.RelPath), Dest: final})
	}
	if err := appendHistoryBatch(batch); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, DuplicatesFolder, "x(1).bin")); err != nil {
		t.Fatal("fazla kopya Duplicates klasörüne taşınmalı")
	}
	if _, err := os.Stat(filepath.Join(root, "x.bin")); err != nil {
		t.Fatal("asıl dosya yerinde kalmalı")
	}

	undone, failed, err := undoLastBatch()
	if err != nil || undone != 1 || len(failed) != 0 {
		t.Fatalf("geri alma çalışmalı: %d %v %v", undone, failed, err)
	}
	if _, err := os.Stat(filepath.Join(root, "x(1).bin")); err != nil {
		t.Fatal("geri alınınca kopya eski yerine dönmeli")
	}
}
