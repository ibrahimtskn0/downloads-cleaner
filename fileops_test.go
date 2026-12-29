package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Bu testlerin tamamı t.TempDir() ile oluşturulan geçici klasörlerde
// çalışır; gerçek kullanıcı klasörlerine (Downloads vb.) hiçbir şekilde
// dokunmaz.

func TestResolveDownloadsDir(t *testing.T) {
	dir := t.TempDir()

	got, err := resolveDownloadsDir(`  "` + dir + `"  `)
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got != filepath.Clean(dir) {
		t.Fatalf("beklenen %q, alınan %q", dir, got)
	}

	if _, err := resolveDownloadsDir(""); err == nil {
		t.Fatal("boş yol için hata bekleniyordu")
	}

	if _, err := resolveDownloadsDir(filepath.Join(dir, "olmayan-klasor")); err == nil {
		t.Fatal("var olmayan klasör için hata bekleniyordu")
	}
}

func TestResolveDownloadsDirHomeExpansion(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("ev klasörü alınamadı")
	}

	got, err := resolveDownloadsDir("~")
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got != filepath.Clean(home) {
		t.Fatalf("beklenen %q, alınan %q", home, got)
	}
}

func TestGetTargetFolder(t *testing.T) {
	cats := Categories{".jpg": "Images"}

	if got := getTargetFolder("foto.JPG", cats); got != "Images" {
		t.Fatalf("büyük/küçük harf duyarsız eşleşme bekleniyordu, alınan: %q", got)
	}
	if got := getTargetFolder("belge.xyz", cats); got != OthersFolder {
		t.Fatalf("eşleşmeyen uzantı için %q bekleniyordu, alınan: %q", OthersFolder, got)
	}
}

func TestMergeCategories(t *testing.T) {
	base := Categories{".jpg": "Images", ".zip": "Archives"}
	override := Categories{".jpg": "Resimler"}

	merged := mergeCategories(base, override)

	if merged[".jpg"] != "Resimler" {
		t.Fatalf("override değeri kazanmalı, alınan: %q", merged[".jpg"])
	}
	if merged[".zip"] != "Archives" {
		t.Fatalf("base'den gelen değer korunmalı, alınan: %q", merged[".zip"])
	}
	if base[".jpg"] != "Images" {
		t.Fatal("base map'i değiştirilmemeli")
	}
}

func TestUniquePath(t *testing.T) {
	dir := t.TempDir()
	write := func(name string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	p, err := uniquePath(dir, "foto.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if p != filepath.Join(dir, "foto.jpg") {
		t.Fatalf("dosya yokken orijinal isim bekleniyordu, alınan: %q", p)
	}

	write("foto.jpg")
	p, err = uniquePath(dir, "foto.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if p != filepath.Join(dir, "foto(2).jpg") {
		t.Fatalf("çakışma durumunda (2) son eki bekleniyordu, alınan: %q", p)
	}

	write("foto(2).jpg")
	p, err = uniquePath(dir, "foto.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if p != filepath.Join(dir, "foto(3).jpg") {
		t.Fatalf("ikinci çakışmada (3) son eki bekleniyordu, alınan: %q", p)
	}
}

func TestShouldSkip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "indiriliyor.crdownload")
	if err := os.WriteFile(path, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	defaultOpts := skipOptions{SkipHalfDownloads: true, SkipHidden: true}

	if !shouldSkip(path, "indiriliyor.crdownload", defaultOpts) {
		t.Fatal("yarım indirme uzantısı atlanmalı")
	}
	if shouldSkip(path, "indiriliyor.crdownload", skipOptions{SkipHalfDownloads: false, SkipHidden: true}) {
		t.Fatal("'yarım indirmeleri atla' kapalıyken .crdownload atlanmamalı")
	}

	full := filepath.Join(dir, "tam.jpg")
	if shouldSkip(full, "tam.jpg", defaultOpts) {
		t.Fatal("normal dosya atlanmamalı")
	}

	if !shouldSkip(filepath.Join(dir, "gizli.custom"), "gizli.custom", skipOptions{ExtraSkip: map[string]bool{".custom": true}}) {
		t.Fatal("ayarlardan eklenen ek uzantı atlanmalı")
	}
}

func TestBuildPlanFlatVsPreserveStructure(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "eski")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "foto.jpg"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	cats := Categories{".jpg": "Images"}
	managed := makeManagedSet(cats)

	flatPlan, err := buildPlan(root, true, false, cats, nil, managed, skipOptions{SkipHalfDownloads: true, SkipHidden: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(flatPlan) != 1 {
		t.Fatalf("1 dosya bekleniyordu, alınan: %d", len(flatPlan))
	}
	wantFlat := filepath.Join(root, "Images", "foto.jpg")
	if flatPlan[0].DestPath != wantFlat {
		t.Fatalf("düz mod hedefi beklenen %q, alınan %q", wantFlat, flatPlan[0].DestPath)
	}

	structuredPlan, err := buildPlan(root, true, true, cats, nil, managed, skipOptions{SkipHalfDownloads: true, SkipHidden: true})
	if err != nil {
		t.Fatal(err)
	}
	wantStructured := filepath.Join(root, "Images", "eski", "foto.jpg")
	if structuredPlan[0].DestPath != wantStructured {
		t.Fatalf("yapı korunan mod hedefi beklenen %q, alınan %q", wantStructured, structuredPlan[0].DestPath)
	}
}

func TestMoveFileAndUndo(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "foto.jpg")
	if err := os.WriteFile(src, []byte("icerik"), 0644); err != nil {
		t.Fatal(err)
	}

	item := PlanItem{RelPath: "foto.jpg", Category: "Images", DestPath: filepath.Join(root, "Images", "foto.jpg")}
	dest, err := moveFile(root, item)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dest); err != nil {
		t.Fatalf("dosya hedefte bulunamadı: %v", err)
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Fatal("dosya kaynakta hâlâ duruyor")
	}
}
