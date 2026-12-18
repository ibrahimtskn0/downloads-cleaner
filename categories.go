package main

import (
	"encoding/json"
	"os"
)

// Categories: dosya uzantısını hedef kategori klasörüne eşler. Örn: ".jpg" -> "Images"
type Categories map[string]string

// OthersFolder: hiçbir kategoriye uymayan dosyaların gideceği klasör.
const OthersFolder = "Others"

// defaultCategories: kullanıcı bir config dosyası vermezse veya config'te
// bulunmayan bir uzantı için kullanılan varsayılan eşleşmeler.
// categories.json ile aynı isimlendirmeyi (büyük harfle başlayan klasör adları)
// kullanır ki iki kaynak birbiriyle çelişmesin.
var defaultCategories = Categories{
	".jpg":  "Images",
	".jpeg": "Images",
	".png":  "Images",
	".gif":  "Images",
	".bmp":  "Images",
	".webp": "Images",

	".mp4": "Videos",
	".mkv": "Videos",
	".avi": "Videos",
	".mov": "Videos",

	".mp3":  "Audio",
	".wav":  "Audio",
	".flac": "Audio",

	".pdf":  "Documents",
	".txt":  "Documents",
	".doc":  "Documents",
	".docx": "Documents",
	".xlsx": "Documents",
	".pptx": "Documents",

	".zip": "Archives",
	".rar": "Archives",
	".7z":  "Archives",

	".exe": "Installers",
	".msi": "Installers",
}

// readCategories: verilen yoldaki JSON dosyasını okur. Yol boşsa sadece
// varsayılanları döndürür. Dosya varsa, varsayılanların üzerine yazılarak
// (merge) birleştirilir; böylece kullanıcı sadece değiştirmek istediği
// uzantıları tanımlayabilir, geri kalanı varsayılanlardan gelir.
func readCategories(path string) (Categories, error) {
	if path == "" {
		return cloneCategories(defaultCategories), nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		// Dosya okunamazsa varsayılanlara geri dön.
		return cloneCategories(defaultCategories), err
	}
	var override Categories
	if err := json.Unmarshal(b, &override); err != nil {
		// JSON bozuksa varsayılanlara geri dön.
		return cloneCategories(defaultCategories), err
	}
	return mergeCategories(defaultCategories, override), nil
}

// saveCategoriesFile: Categories'i verilen yola JSON olarak yazar (Kategoriler
// sayfasındaki değişiklikleri kalıcı hale getirmek için).
func saveCategoriesFile(path string, cats Categories) error {
	b, err := json.MarshalIndent(cats, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0644)
}

// mergeCategories: base üzerine override'ı uygulayarak yeni bir Categories
// döndürür. base değiştirilmez (kopyalanır).
func mergeCategories(base, override Categories) Categories {
	merged := cloneCategories(base)
	for ext, folder := range override {
		merged[ext] = folder
	}
	return merged
}

func cloneCategories(src Categories) Categories {
	dst := make(Categories, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// makeManagedSet: taramada atlanması gereken (zaten organizasyon tarafından
// yönetilen) klasör adlarının kümesini döndürür. Alt klasör taramasında bu
// klasörlerin içine tekrar tekrar girip dosyaları yeniden taşımayı önler.
func makeManagedSet(cats Categories) map[string]bool {
	set := map[string]bool{OthersFolder: true}
	for _, v := range cats {
		set[v] = true
	}
	return set
}

// getTargetFolder: dosya adının uzantısına göre hedef kategori klasörünü
// döndürür. Eşleşme yoksa OthersFolder döner.
func getTargetFolder(fileName string, cats Categories) string {
	ext := extLower(fileName)
	if folder, ok := cats[ext]; ok {
		return folder
	}
	return OthersFolder
}
