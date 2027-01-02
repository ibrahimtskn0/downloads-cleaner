package main

import (
	"os"
	"path/filepath"
	"testing"
)

// fakeExeDir: uygulamanın exe'si geçici bir klasördeymiş gibi davranır ve
// çalışma klasörünü, Windows açılışındaki gibi, başka bir yere alır.
func fakeExeDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	old := executablePath
	executablePath = func() (string, error) { return filepath.Join(dir, "downloads-cleaner.exe"), nil }
	t.Cleanup(func() { executablePath = old })
	t.Chdir(t.TempDir())
	return dir
}

// TestCategoriesFoundFromOtherWorkingDir: exe'nin yanındaki categories.json,
// uygulama hangi klasörden başlatılırsa başlatılsın bulunmalı.
func TestCategoriesFoundFromOtherWorkingDir(t *testing.T) {
	withTempConfigDir(t)
	want := filepath.Join(fakeExeDir(t), "categories.json")
	if err := os.WriteFile(want, []byte(`{".jpg":"resimler"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if got := defaultCategoriesPath(); got != want {
		t.Fatalf("beklenen %q, alınan %q", want, got)
	}
}

// TestCategoriesSavedWithoutExistingFile: hiç dosya yokken yapılan değişiklik
// çalışma klasörüne değil ayar klasörüne yazılmalı ve sonraki açılışta
// bulunmalı.
func TestCategoriesSavedWithoutExistingFile(t *testing.T) {
	withTempConfigDir(t)
	fakeExeDir(t)

	a := NewApp()
	a.configPath = defaultCategoriesPath()
	a.cats = Categories{".jpg": "resimler"}
	if err := a.saveCategoriesFile(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("categories.json"); err == nil {
		t.Fatal("dosya çalışma klasörüne yazıldı")
	}
	cats, err := readCategories(defaultCategoriesPath())
	if err != nil {
		t.Fatal(err)
	}
	if cats[".jpg"] != "resimler" {
		t.Fatalf("kaydedilen kategori geri okunmadı: %q", cats[".jpg"])
	}
}
