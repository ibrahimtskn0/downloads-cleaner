package main

import "fmt"

// Bu dosya, yeni sayfalarda tekrar tekrar kullanılan küçük biçimlendirme
// yardımcılarını içerir: dosya boyutu, kategori görünen adı ve basit
// Türkçe çoğul/özet metinleri.

// formatSize: baytı "3,1 GB" / "318 MB" / "42 KB" gibi, Türkçe ondalık
// virgülle okunur bir dizgeye çevirir.
func formatSize(bytes int64) string {
	const (
		kb = 1024
		mb = kb * 1024
		gb = mb * 1024
	)
	switch {
	case bytes >= gb:
		return formatDecimal(float64(bytes)/float64(gb)) + " GB"
	case bytes >= mb:
		return formatDecimal(float64(bytes)/float64(mb)) + " MB"
	case bytes >= kb:
		return formatDecimal(float64(bytes)/float64(kb)) + " KB"
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

// formatDecimal: bir ondalık basamakla, nokta yerine virgülle yazar (3,1).
// Değer tam sayıya çok yakınsa (ör. 4.0) basamağı yine de gösterir, çünkü
// tasarımdaki örnekler hep tek basamaklı ondalık kullanıyor (3,1 GB).
func formatDecimal(v float64) string {
	s := fmt.Sprintf("%.1f", v)
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			return s[:i] + "," + s[i+1:]
		}
	}
	return s
}

// categoryDisplayNames: 7 yerleşik kategorinin (klasör adı -> arayüzde
// gösterilen Türkçe ad) eşlemesi. Kullanıcının Kategoriler sayfasından
// eklediği özel bir kategori burada yoksa, kendi klasör adı olduğu gibi
// gösterilir.
var categoryDisplayNames = map[string]string{
	"Images":     "Görseller",
	"Videos":     "Videolar",
	"Audio":      "Müzik",
	"Documents":  "Belgeler",
	"Archives":   "Arşivler",
	"Installers": "Kurulum Dosyaları",
	OthersFolder: "Diğer",
}

// categoryDisplayName: bir kategori klasör adının arayüzde gösterilecek adı.
func categoryDisplayName(folder string) string {
	if name, ok := categoryDisplayNames[folder]; ok {
		return name
	}
	return folder
}

// setCategoryDisplayName: Kategoriler sayfasındaki "Ad" alanından, bir
// kategorinin görünen adını değiştirir. NOT: bu yalnızca bu oturum için
// bellekte tutulur; ayrı bir kalıcı depolaması olmadığından uygulama
// yeniden başlatıldığında sıfırlanır (bkz. oturum sonu raporu).
func setCategoryDisplayName(folder, name string) {
	categoryDisplayNames[folder] = name
}

// fileCountText: "1 dosya" / "42 dosya" gibi basit bir sayaç metni.
func fileCountText(n int) string {
	return fmt.Sprintf("%d dosya", n)
}
