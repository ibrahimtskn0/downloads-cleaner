package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Settings: kullanıcının Ayarlar ekranından değiştirebildiği, oturumlar
// arasında kalıcı olan tercihler.
type Settings struct {
	Theme             string   `json:"theme"`             // "system", "light" veya "dark"
	DefaultDir        string   `json:"defaultDir"`        // uygulama açılışında otomatik doldurulacak klasör
	ExtraSkipExts     []string `json:"extraSkipExts"`     // kullanıcının eklediği "dokunulmayacak" uzantılar
	StartWithWindows  bool     `json:"startWithWindows"`  // Windows açılışında otomatik başlat
	AutoWatch         bool     `json:"autoWatch"`         // klasörü sürekli izleyip yeni dosyaları otomatik taşı
	PreserveStructure bool     `json:"preserveStructure"` // alt klasör yapısını koru
	IncludeSubdirs    bool     `json:"includeSubdirs"`
}

func defaultSettings() Settings {
	return Settings{
		Theme: "system",
	}
}

// settingsFilePath: ayarların saklandığı JSON dosyasının yolu.
func settingsFilePath() (string, error) {
	appDir, err := appConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(appDir, "settings.json"), nil
}

// loadSettings: kayıtlı ayarları okur. Dosya yoksa varsayılan ayarları
// döndürür (hata değildir).
func loadSettings() (Settings, error) {
	path, err := settingsFilePath()
	if err != nil {
		return defaultSettings(), err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return defaultSettings(), nil
		}
		return defaultSettings(), err
	}
	var s Settings
	if err := json.Unmarshal(b, &s); err != nil {
		return defaultSettings(), err
	}
	if s.Theme == "" {
		s.Theme = "system"
	}
	return s, nil
}

// saveSettings: ayarları diske yazar.
func saveSettings(s Settings) error {
	path, err := settingsFilePath()
	if err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0644)
}

// extraSkipSet: ayarlardaki ek uzantı listesini shouldSkip'in beklediği
// map[string]bool formuna çevirir.
func (s Settings) extraSkipSet() map[string]bool {
	set := make(map[string]bool, len(s.ExtraSkipExts))
	for _, e := range s.ExtraSkipExts {
		e = strings.ToLower(strings.TrimSpace(e))
		if e == "" {
			continue
		}
		if !strings.HasPrefix(e, ".") {
			e = "." + e
		}
		set[e] = true
	}
	return set
}
