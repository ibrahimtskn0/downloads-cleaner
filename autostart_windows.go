//go:build windows

package main

import (
	"strings"

	"golang.org/x/sys/windows/registry"
)

// autostartRegistryValue: Windows başlangıç kayıtlarında (Run anahtarı)
// kullanılan değer adı.
const autostartRegistryValue = "DownloadsCleaner"

// autostartKeyPath: testlerde gerçek Run anahtarına yazmamak için
// değiştirilebilir.
var autostartKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`

// autostartCommand: Windows açılışında uygulama yalnızca tepside başlar;
// pencere (ve WebView2) ancak istenince açılır.
func autostartCommand(exePath string) string {
	return `"` + exePath + `" -` + trayFlag
}

// setStartWithWindows: HKCU\...\Run altına uygulamanın başlatma komutunu
// yazar (true) ya da siler (false).
func setStartWithWindows(enabled bool) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, autostartKeyPath, registry.ALL_ACCESS)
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

	exePath, err := executablePath()
	if err != nil {
		return err
	}
	return key.SetStringValue(autostartRegistryValue, autostartCommand(exePath))
}

// upgradeStartWithWindows: eski sürümlerin yazdığı parametresiz kaydı yeni
// komuta çevirir. Kayıt yoksa ya da başka bir exe'yi gösteriyorsa dokunmaz.
func upgradeStartWithWindows() error {
	exePath, err := executablePath()
	if err != nil {
		return err
	}
	key, err := registry.OpenKey(registry.CURRENT_USER, autostartKeyPath, registry.QUERY_VALUE|registry.SET_VALUE)
	if err == registry.ErrNotExist {
		return nil
	}
	if err != nil {
		return err
	}
	defer key.Close()
	current, _, err := key.GetStringValue(autostartRegistryValue)
	if err != nil || !strings.EqualFold(current, `"`+exePath+`"`) {
		return nil
	}
	return key.SetStringValue(autostartRegistryValue, autostartCommand(exePath))
}

// isStartWithWindowsEnabled: Run anahtarında kaydımızın olup olmadığını
// kontrol eder.
func isStartWithWindowsEnabled() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, autostartKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	_, _, err = key.GetStringValue(autostartRegistryValue)
	return err == nil
}
