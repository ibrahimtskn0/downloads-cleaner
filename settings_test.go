package main

import "testing"

// Bu test de history_test.go'daki withTempConfigDir yardımcısını kullanır;
// gerçek kullanıcı config klasörüne asla yazmaz.

func TestSettingsLoadSave(t *testing.T) {
	withTempConfigDir(t)

	loaded, err := loadSettings()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Theme != "system" {
		t.Fatalf("kayıt yokken varsayılan tema 'system' olmalı, alınan: %q", loaded.Theme)
	}

	loaded.Theme = "dark"
	loaded.ExtraSkipExts = []string{"ini", ".log"}
	if err := saveSettings(loaded); err != nil {
		t.Fatal(err)
	}

	reloaded, err := loadSettings()
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Theme != "dark" {
		t.Fatalf("kaydedilen tema geri okunmalı, alınan: %q", reloaded.Theme)
	}

	set := reloaded.extraSkipSet()
	if !set[".ini"] || !set[".log"] {
		t.Fatalf("extraSkipSet başa nokta eklemeli, alınan: %v", set)
	}
}
