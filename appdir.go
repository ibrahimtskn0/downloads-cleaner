package main

import (
	"os"
	"path/filepath"
)

// userConfigDir: işletim sisteminin kullanıcı config klasörünü döndürür.
// Testlerde gerçek config klasörüne yazmamak için değiştirilebilir bir
// paket değişkeni olarak tanımlanmıştır.
var userConfigDir = os.UserConfigDir

// appConfigDir: uygulamanın ayar/geçmiş dosyalarını sakladığı klasörü
// döndürür ve yoksa oluşturur.
func appConfigDir() (string, error) {
	dir, err := userConfigDir()
	if err != nil {
		home, herr := os.UserHomeDir()
		if herr != nil {
			return "", err
		}
		dir = home
	}
	appDir := filepath.Join(dir, "downloads-cleaner")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return "", err
	}
	return appDir, nil
}
