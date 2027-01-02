//go:build windows

package main

import (
	"fmt"
	"os"
	"testing"
	"time"

	"golang.org/x/sys/windows/registry"
)

// withTempAutostartKey: gerçek Run anahtarı yerine geçici bir anahtar kullanır.
func withTempAutostartKey(t *testing.T) registry.Key {
	t.Helper()
	path := fmt.Sprintf(`Software\DownloadsCleanerTest%d`, os.Getpid())
	key, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.ALL_ACCESS)
	if err != nil {
		t.Fatal(err)
	}
	old := autostartKeyPath
	autostartKeyPath = path
	t.Cleanup(func() {
		autostartKeyPath = old
		key.Close()
		_ = registry.DeleteKey(registry.CURRENT_USER, path)
	})
	return key
}

func TestAutostartStartsInTray(t *testing.T) {
	key := withTempAutostartKey(t)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	want := `"` + exe + `" -tray`

	// Kayıt yokken yükseltme kendiliğinden açmamalı.
	if err := upgradeStartWithWindows(); err != nil || isStartWithWindowsEnabled() {
		t.Fatalf("kayıt yokken oluşturuldu (hata: %v)", err)
	}
	if err := setStartWithWindows(true); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ before, after string }{
		{want, want},
		{`"` + exe + `"`, want},
		{`"C:\baska\downloads-cleaner.exe"`, `"C:\baska\downloads-cleaner.exe"`},
	} {
		if got, _, _ := key.GetStringValue(autostartRegistryValue); tc.before == want && got != want {
			t.Fatalf("yazılan komut %q, beklenen %q", got, want)
		}
		if err := key.SetStringValue(autostartRegistryValue, tc.before); err != nil {
			t.Fatal(err)
		}
		if err := upgradeStartWithWindows(); err != nil {
			t.Fatal(err)
		}
		if got, _, _ := key.GetStringValue(autostartRegistryValue); got != tc.after {
			t.Fatalf("%q yükseltilince %q oldu, beklenen %q", tc.before, got, tc.after)
		}
	}
	if err := setStartWithWindows(false); err != nil || isStartWithWindowsEnabled() {
		t.Fatalf("kayıt silinmedi (hata: %v)", err)
	}
}

func TestSecondInstanceShowsFirst(t *testing.T) {
	name := fmt.Sprintf("DownloadsCleanerTest%d", os.Getpid())
	shown := make(chan struct{}, 4)
	onShow := func() { shown <- struct{}{} }

	if !claimSingleInstance(name, true, onShow) {
		t.Fatal("ilk kopya başlamadı")
	}
	// Tepside başlatılan ikinci kopya sessizce çıkar.
	if claimSingleInstance(name, false, nil) {
		t.Fatal("ikinci kopya başladı")
	}
	select {
	case <-shown:
		t.Fatal("pencere istenmeden açıldı")
	case <-time.After(100 * time.Millisecond):
	}
	for i := 0; i < 2; i++ {
		if claimSingleInstance(name, true, nil) {
			t.Fatal("ikinci kopya başladı")
		}
		waitFor(t, shown, "açık kopyanın penceresi istenmedi")
	}
}
