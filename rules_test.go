package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Kurallar (rules.go) için testler. Hepsi t.TempDir() içinde çalışır.

func writeFile(t *testing.T, path string, size int, mod time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0644); err != nil {
		t.Fatal(err)
	}
	if !mod.IsZero() {
		if err := os.Chtimes(path, mod, mod); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMatchName(t *testing.T) {
	cases := []struct {
		pattern, name string
		want          bool
	}{
		{"fatura", "Ocak_FATURA_2026.pdf", true}, // joker yoksa "içinde geçiyor mu"
		{"fatura", "makbuz.pdf", false},
		{"*.iso", "ubuntu.ISO", true},
		{"setup*", "SetupTool.exe", true},
		{"setup*", "my-setup.exe", false},
		{"rapor-??.pdf", "rapor-01.pdf", true},
		{"*[", "a[b", false}, // bozuk desen hiçbir şeyle eşleşmez
		{"", "herhangi.txt", true},
	}
	for _, c := range cases {
		if got := matchName(c.pattern, c.name); got != c.want {
			t.Errorf("matchName(%q, %q) = %v, beklenen %v", c.pattern, c.name, got, c.want)
		}
	}
}

func TestRuleMatchesSizeAndAge(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	old := now.Add(-40 * 24 * time.Hour)

	big := filepath.Join(dir, "film.mkv")
	writeFile(t, big, 2*1024*1024, time.Time{})
	oldSetup := filepath.Join(dir, "kurulum.exe")
	writeFile(t, oldSetup, 10, old)
	newSetup := filepath.Join(dir, "yeni.exe")
	writeFile(t, newSetup, 10, time.Time{})

	stat := func(p string) os.FileInfo {
		st, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		return st
	}

	bigRule := Rule{Enabled: true, MinSizeMB: 1, Folder: "Büyük"}
	if !bigRule.matches("film.mkv", stat(big), now) {
		t.Error("2 MB dosya, 1 MB sınırlı kurala uymalı")
	}
	if bigRule.matches("kurulum.exe", stat(oldSetup), now) {
		t.Error("10 baytlık dosya boyut kuralına uymamalı")
	}

	oldRule := Rule{Enabled: true, Exts: []string{"exe"}, OlderThanDays: 30, Folder: "Eski Kurulumlar"}
	if !oldRule.matches("kurulum.exe", stat(oldSetup), now) {
		t.Error("40 günlük .exe, 30 gün kuralına uymalı")
	}
	if oldRule.matches("yeni.exe", stat(newSetup), now) {
		t.Error("yeni .exe yaş kuralına uymamalı")
	}
	if oldRule.matches("film.mkv", stat(big), now) {
		t.Error("uzantısı farklı dosya uymamalı")
	}

	// stat bilgisi yoksa boyut/yaş kuralı eşleşmez.
	if oldRule.matches("kurulum.exe", nil, now) {
		t.Error("info nil iken yaş kuralı eşleşmemeli")
	}

	// Kapalı kural ve koşulsuz kural hiç eşleşmez.
	off := oldRule
	off.Enabled = false
	if off.matches("kurulum.exe", stat(oldSetup), now) {
		t.Error("kapalı kural eşleşmemeli")
	}
	empty := Rule{Enabled: true, Folder: "Hepsi"}
	if empty.matches("film.mkv", stat(big), now) {
		t.Error("koşulsuz kural eşleşmemeli")
	}
}

func TestBuildPlanRulesBeforeExtensions(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "ocak-fatura.pdf"), 10, time.Time{})
	writeFile(t, filepath.Join(root, "kitap.pdf"), 10, time.Time{})
	writeFile(t, filepath.Join(root, "eski-kurulum.exe"), 10, time.Now().Add(-60*24*time.Hour))
	// Kural klasöründeki dosya alt klasör taramasında tekrar taşınmamalı.
	writeFile(t, filepath.Join(root, "Faturalar", "subat-fatura.pdf"), 10, time.Time{})

	cats := Categories{".pdf": "Documents", ".exe": "Installers"}
	rules := []Rule{
		{Enabled: true, NamePattern: "fatura", Folder: "Faturalar"},
		{Enabled: true, Exts: []string{".exe"}, OlderThanDays: 30, Folder: "Eski Kurulumlar"},
	}
	managed := managedSetWithRules(cats, rules)

	plan, err := buildPlan(root, true, false, cats, rules, managed, skipOptions{})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, p := range plan {
		got[p.RelPath] = p.Category
	}
	want := map[string]string{
		"ocak-fatura.pdf":  "Faturalar",
		"kitap.pdf":        "Documents",
		"eski-kurulum.exe": "Eski Kurulumlar",
	}
	if len(got) != len(want) {
		t.Fatalf("plan beklenenden farklı: %v", got)
	}
	for rel, cat := range want {
		if got[rel] != cat {
			t.Errorf("%s için kategori %q bekleniyordu, alınan %q", rel, cat, got[rel])
		}
	}
}

func TestCleanFolderName(t *testing.T) {
	cases := map[string]string{
		"Faturalar":         "Faturalar",
		"  Büyük Dosyalar ": "Büyük Dosyalar",
		`..\..\Windows`:     "Windows",
		"a/b":               "b",
		"..":                "",
		"":                  "",
	}
	for in, want := range cases {
		if got := cleanFolderName(in); got != want {
			t.Errorf("cleanFolderName(%q) = %q, beklenen %q", in, got, want)
		}
	}
}

func TestNormalizeRules(t *testing.T) {
	out, err := normalizeRules([]Rule{{Enabled: true, NamePattern: " fatura ", Exts: []string{"PDF", ".pdf", ""}, Folder: "Faturalar"}})
	if err != nil {
		t.Fatal(err)
	}
	r := out[0]
	if r.ID == "" || r.Name != "Faturalar" || r.NamePattern != "fatura" {
		t.Fatalf("kural temizlenmeli: %+v", r)
	}
	if len(r.Exts) != 1 || r.Exts[0] != ".pdf" {
		t.Fatalf("uzantılar tekilleştirilip küçük harfe çevrilmeli: %v", r.Exts)
	}

	bad := [][]Rule{
		{{Enabled: true, NamePattern: "x"}},                     // klasör yok
		{{Enabled: true, Folder: "Hepsi"}},                      // koşul yok
		{{Enabled: true, MinSizeMB: -1, Folder: "X"}},           // negatif boyut
		{{Enabled: true, NamePattern: "[abc", Folder: "Bozuk"}}, // bozuk desen
	}
	for i, rules := range bad {
		if _, err := normalizeRules(rules); err == nil {
			t.Errorf("%d. hatalı kural listesi reddedilmeliydi", i+1)
		}
	}
}

func TestReadRulesFileDefaultsEnabled(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "kurallar.json")
	content := `[
  {"name": "Faturalar", "namePattern": "fatura", "folder": "Faturalar"},
  {"name": "Kapalı", "minSizeMB": 100, "folder": "Büyük", "enabled": false}
]`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	rules, err := readRulesFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 2 || !rules[0].Enabled || rules[1].Enabled {
		t.Fatalf("'enabled' yazılmayan kural açık, false yazılan kapalı olmalı: %+v", rules)
	}
	if r, err := readRulesFile(""); err != nil || r != nil {
		t.Fatal("boş yol için kural olmamalı")
	}
}

func TestSettingsKeepRules(t *testing.T) {
	withTempConfigDir(t)
	s := defaultSettings()
	s.Rules = []Rule{{ID: "r1", Name: "Faturalar", Enabled: true, NamePattern: "fatura", Folder: "Faturalar"}}
	if err := saveSettings(s); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadSettings()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Rules) != 1 || loaded.Rules[0].Folder != "Faturalar" {
		t.Fatalf("kurallar ayar dosyasından geri okunmalı: %+v", loaded.Rules)
	}
}
