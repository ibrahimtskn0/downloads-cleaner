package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Bu dosya "Kurallar" özelliğini içerir: uzantıya ek olarak dosyanın
// ADINA, BOYUTUNA ve YAŞINA bakan kurallar. Bir kural eşleşirse dosya
// uzantı kategorisine değil, kuralın klasörüne gider.
//
// Örnekler:
//   - Adında "fatura" geçen her şey        -> "Faturalar"
//   - 500 MB'tan büyük dosyalar            -> "Büyük Dosyalar"
//   - 30 günden eski kurulum dosyaları     -> "Eski Kurulumlar"
//
// Kurallar yukarıdan aşağıya denenir, ilk eşleşen kazanır. Hiçbiri
// eşleşmezse eskisi gibi uzantıya göre kategori seçilir (getTargetFolder).

// Rule: tek bir kural. Boş bırakılan koşul "bakılmaz" anlamına gelir; dolu
// olan TÜM koşullar sağlanırsa kural eşleşir (VE mantığı).
type Rule struct {
	ID      string `json:"id"`      // arayüzde satırı tanımak için; boşsa otomatik üretilir
	Name    string `json:"name"`    // kullanıcının verdiği ad (ör. "Faturalar")
	Enabled bool   `json:"enabled"` // kapalı kurallar hiç denenmez

	// NamePattern: dosya adı deseni. "*" ve "?" joker karakterleri
	// kullanılabilir ([abc] gibi karakter kümeleri de), büyük/küçük harf
	// fark etmez. Joker yoksa "adında bu geçiyor mu" diye bakılır
	// (ör. "fatura" == "*fatura*").
	NamePattern string `json:"namePattern"`

	// Exts: sadece bu uzantılara uygula (ör. [".exe", ".msi"]). Boşsa tüm
	// uzantılar.
	Exts []string `json:"exts"`

	// MinSizeMB: dosya en az bu kadar MB ise eşleşir. 0 = bakılmaz.
	MinSizeMB float64 `json:"minSizeMB"`

	// OlderThanDays: dosyanın son değişme tarihi bu kadar günden eskiyse
	// eşleşir. 0 = bakılmaz.
	OlderThanDays int `json:"olderThanDays"`

	// Folder: eşleşen dosyanın taşınacağı klasör (seçilen klasörün içinde).
	Folder string `json:"folder"`
}

// hasCondition: kuralın en az bir koşulu var mı? Koşulsuz bir kural her
// dosyayı yakalayıp uzantı kategorilerini anlamsız hale getirirdi, o yüzden
// böyle kurallar hiç uygulanmaz (ve kaydedilirken reddedilir).
func (r Rule) hasCondition() bool {
	return strings.TrimSpace(r.NamePattern) != "" || len(r.Exts) > 0 || r.MinSizeMB > 0 || r.OlderThanDays > 0
}

// needsStat: kuralı denemek için dosyanın boyut/tarih bilgisi gerekiyor mu?
func (r Rule) needsStat() bool {
	return r.MinSizeMB > 0 || r.OlderThanDays > 0
}

// matchName: NamePattern'i dosya adına uygular.
func matchName(pattern, name string) bool {
	p := strings.ToLower(strings.TrimSpace(pattern))
	if p == "" {
		return true
	}
	n := strings.ToLower(name)
	if !strings.ContainsAny(p, "*?[") {
		return strings.Contains(n, p)
	}
	ok, err := filepath.Match(p, n)
	if err != nil {
		// Bozuk desen (ör. "[" ile başlayan) hiçbir şeyle eşleşmesin.
		return false
	}
	return ok
}

// matches: kural bu dosyaya uyuyor mu? info nil olabilir (dosya stat
// edilemediyse); o durumda boyut/yaş koşulu olan kurallar eşleşmez.
func (r Rule) matches(name string, info os.FileInfo, now time.Time) bool {
	if !r.Enabled || !r.hasCondition() || strings.TrimSpace(r.Folder) == "" {
		return false
	}
	if !matchName(r.NamePattern, name) {
		return false
	}
	if len(r.Exts) > 0 {
		ext := extLower(name)
		found := false
		for _, e := range r.Exts {
			if normalizeExt(e) == ext {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	if r.needsStat() {
		if info == nil {
			return false
		}
		if r.MinSizeMB > 0 && float64(info.Size()) < r.MinSizeMB*1024*1024 {
			return false
		}
		if r.OlderThanDays > 0 {
			limit := now.Add(-time.Duration(r.OlderThanDays) * 24 * time.Hour)
			if !info.ModTime().Before(limit) {
				return false
			}
		}
	}
	return true
}

// resolveCategory: bir dosyanın gideceği klasörü seçer. Önce kurallar
// (sırayla), sonra uzantı kategorileri. info, boyut/yaş kuralları için
// kullanılır; nil verilirse ve gerekiyorsa burada stat edilir.
func resolveCategory(fullPath, name string, info os.FileInfo, cats Categories, rules []Rule, now time.Time) string {
	for _, r := range rules {
		if r.needsStat() && info == nil {
			if st, err := os.Stat(fullPath); err == nil {
				info = st
			}
		}
		if r.matches(name, info, now) {
			return cleanFolderName(r.Folder)
		}
	}
	return getTargetFolder(name, cats)
}

// cleanFolderName: kural klasörünü tek bir klasör adına indirger. "..",
// "C:\..." ya da "a/b" gibi değerler seçilen klasörün dışına taşımaya yol
// açmasın diye sadece son parça alınır.
func cleanFolderName(folder string) string {
	f := strings.TrimSpace(folder)
	f = strings.ReplaceAll(f, `\`, "/")
	f = strings.Trim(f, "/")
	if i := strings.LastIndex(f, "/"); i >= 0 {
		f = f[i+1:]
	}
	if f == "." || f == ".." {
		return ""
	}
	return f
}

// managedSetWithRules: makeManagedSet'e kural klasörlerini ve kopyalar
// klasörünü de ekler; böylece alt klasör taramasında bu klasörlerin içine
// girilip dosyalar tekrar tekrar taşınmaz.
func managedSetWithRules(cats Categories, rules []Rule) map[string]bool {
	set := makeManagedSet(cats)
	set[DuplicatesFolder] = true
	for _, r := range rules {
		if f := cleanFolderName(r.Folder); f != "" {
			set[f] = true
		}
	}
	return set
}

// normalizeRules: kaydetmeden önce kuralları temizler ve denetler. Hatalı
// bir kural varsa hangisi olduğunu söyleyen Türkçe bir hata döner.
func normalizeRules(in []Rule) ([]Rule, error) {
	out := make([]Rule, 0, len(in))
	for i, r := range in {
		r.Name = strings.TrimSpace(r.Name)
		r.NamePattern = strings.TrimSpace(r.NamePattern)
		r.Folder = cleanFolderName(r.Folder)
		label := r.Name
		if label == "" {
			label = fmt.Sprintf("%d. kural", i+1)
		}
		if r.Folder == "" {
			return nil, fmt.Errorf("%s: hedef klasör boş olamaz", label)
		}
		if r.MinSizeMB < 0 || r.OlderThanDays < 0 {
			return nil, fmt.Errorf("%s: boyut ve gün negatif olamaz", label)
		}
		var exts []string
		seen := map[string]bool{}
		for _, e := range r.Exts {
			n := normalizeExt(e)
			if n != "" && !seen[n] {
				seen[n] = true
				exts = append(exts, n)
			}
		}
		r.Exts = exts
		if !r.hasCondition() {
			return nil, fmt.Errorf("%s: en az bir koşul (ad, uzantı, boyut ya da yaş) gerekli", label)
		}
		if strings.ContainsAny(r.NamePattern, "*?[") {
			if _, err := filepath.Match(strings.ToLower(r.NamePattern), "deneme"); err != nil {
				return nil, fmt.Errorf("%s: ad deseni geçersiz", label)
			}
		}
		if r.ID == "" {
			r.ID = fmt.Sprintf("r%d", time.Now().UnixNano()+int64(i))
		}
		if r.Name == "" {
			r.Name = r.Folder
		}
		out = append(out, r)
	}
	return out, nil
}
