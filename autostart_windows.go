//go:build windows

package main

import (
	"os"

	"golang.org/x/sys/windows/registry"
)

// autostartRegistryValue: Windows başlangıç kayıtlarında (Run anahtarı)
// kullanılan değer adı.
const autostartRegistryValue = "DownloadsCleaner"

// setStartWithWindows: HKCU\...\Run altına uygulamanın exe yolunu
// yazar (true) ya da siler (false).
func setStartWithWindows(enabled bool) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.ALL_ACCESS)
	if err != nil {
		return err
	}
	defer key.Close()

	if !enabled {
		if err := key.DeleteValue(autostartRegistryValue); err != nil && err != registry.ErrNotExist {
			return err
		}
		return nil
	}

	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	return key.SetStringValue(autostartRegistryValue, `"`+exePath+`"`)
}

// isStartWithWindowsEnabled: Run anahtarında kaydımızın olup olmadığını
// kontrol eder.
func isStartWithWindowsEnabled() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	_, _, err = key.GetStringValue(autostartRegistryValue)
	return err == nil
}
