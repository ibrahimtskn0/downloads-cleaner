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
	Theme             string   `json:"theme"`             // "system", "light", "dark" veya "sistem-..." (bkz. theme.go)
	DefaultDir        string   `json:"defaultDir"`        // uygulama açılışında otomatik doldurulacak klasör
	ExtraSkipExts     []string `json:"extraSkipExts"`     // kullanıcının eklediği "dokunulmayacak" uzantılar
	StartWithWindows  bool     `json:"startWithWindows"`  // Windows açılışında otomatik başlat
	AutoWatch         bool     `json:"autoWatch"`         // klasörü sürekli izleyip yeni dosyaları otomatik taşı
	PreserveStructure bool     `json:"preserveStructure"` // alt klasör yapısını koru
	IncludeSubdirs    bool     `json:"includeSubdirs"`
	SkipHidden        bool     `json:"skipHidden"`        // gizli/sistem dosyalarını atla
	SkipHalfDownloads bool     `json:"skipHalfDownloads"` // .crdownload/.part gibi yarım indirmeleri atla

	// Aşağıdakiler Ayarlar sayfasının yeni tasarımı için eklendi.
	NotifyOnMove        bool `json:"notifyOnMove"`        // otomatik taşıma sonrası sistem bildirimi göster
	WatchDelaySeconds   int  `json:"watchDelaySeconds"`   // izlemede dosyayı taşımadan önce bekleme süresi (sn): 5/10/30/60
	WatchTopLevelOnly   bool `json:"watchTopLevelOnly"`   // sadece en üst klasörü izle (false = alt klasörleri de izle)
	WarnIfFolderMissing bool `json:"warnIfFolderMissing"` // kayıtlı klasör artık yoksa "Klasör bulunamadı" uyarısı göster
	AutoScanOnStartup   bool `json:"autoScanOnStartup"`   // uygulama açılışında klasörü otomatik tara
	MaxHistoryBatches   int  `json:"maxHistoryBatches"`   // geri alınabilir son işlem sayısı: 5/10/20

	// CustomPalette: "Kendi renklerin" teması: zemin, vurgu, parlak ("#rrggbb").
	CustomPalette []string `json:"customPalette,omitempty"`

	// Kategoriler sayfasının "Ad" ve "Renk" alanları için kalıcı depolama.
	// Anahtar, kategorinin hedef klasör adı (Categories map'indeki değer).
	CategoryDisplayNames map[string]string `json:"categoryDisplayNames,omitempty"`
	// Değer, colorPickerPresets dizisindeki 7 renk noktasının indeksi (0-6).
	// Bir kategori burada yoksa, varsayılan (yerleşik kategoriler için
	// kendi rengi, özel kategoriler için "Diğer" grisi) kullanılır.
	CategoryColorIndex map[string]int `json:"categoryColorIndex,omitempty"`

	// Rules: Kurallar sayfasındaki ad/boyut/yaş kuralları (bkz. rules.go).
	// Sıra önemlidir: ilk eşleşen kural kazanır.
	Rules []Rule `json:"rules,omitempty"`
}

// Ayarlar sayfasındaki seçim listelerinin izin verdiği değerler.
var watchDelayOptions = []int{5, 10, 30, 60}
var historyLimitOptions = []int{5, 10, 20}

func defaultSettings() Settings {
	return Settings{
		Theme:               "system",
		SkipHidden:          true,
		SkipHalfDownloads:   true,
		WatchDelaySeconds:   10,
		WatchTopLevelOnly:   true,
		WarnIfFolderMissing: true,
		AutoScanOnStartup:   true,
		MaxHistoryBatches:   20,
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
	// Eski (bu alanlar eklenmeden önce kaydedilmiş) bir settings.json'da bu
	// sayısal alanlar sıfır gelir; 0 hiçbir zaman geçerli bir seçim
	// olmadığından bunu "ayarlanmamış" sinyali olarak kullanıp varsayılana
	// çekiyoruz.
	if s.WatchDelaySeconds == 0 {
		s.WatchDelaySeconds = 10
	}
	if s.MaxHistoryBatches == 0 {
		s.MaxHistoryBatches = 20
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

// skipOptions: ayarlardaki "Gizli dosyaları atla" / "Yarım indirmeleri
// atla" tercihlerini ve ek uzantı listesini shouldSkip/buildPlan'ın
// beklediği skipOptions'a çevirir.
func (s Settings) skipOptions() skipOptions {
	return skipOptions{
		ExtraSkip:         s.extraSkipSet(),
		SkipHalfDownloads: s.SkipHalfDownloads,
		SkipHidden:        s.SkipHidden,
	}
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
