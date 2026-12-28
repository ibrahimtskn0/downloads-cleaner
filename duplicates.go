package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Bu dosya "Kopyalar" özelliğini içerir: aynı içeriğe sahip dosyaları
// (ör. "rapor.pdf" ve "rapor(1).pdf") bulur. Hiçbir dosya SİLİNMEZ;
// fazla kopyalar seçilen klasördeki "Duplicates" klasörüne taşınır ve
// Geçmiş'e yazılır, yani istenirse tek tıkla geri alınabilir.

// DuplicatesFolder: fazla kopyaların taşındığı klasör.
const DuplicatesFolder = "Duplicates"

// DuplicateFile: bir kopya grubundaki tek dosya.
type DuplicateFile struct {
	RelPath string    `json:"relPath"`
	ModTime time.Time `json:"modTime"`
	Keep    bool      `json:"keep"` // true: asıl dosya, yerinde kalır
}

// DuplicateGroup: içeriği birebir aynı olan dosyalar.
type DuplicateGroup struct {
	Hash   string          `json:"hash"`
	Size   int64           `json:"size"`   // tek bir dosyanın boyutu
	Wasted int64           `json:"wasted"` // fazla kopyaların kapladığı toplam alan
	Files  []DuplicateFile `json:"files"`
}

// hashFile: dosyanın SHA-256 özetini döner.
func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// findDuplicates: root'taki (isteğe bağlı alt klasörler dahil) dosyalar
// arasında içeriği aynı olanları gruplar.
//
// Hızlı olsun diye iki aşamalı çalışır: önce boyuta göre gruplar (boyutu
// farklı iki dosya zaten aynı olamaz), sonra sadece aynı boyuttakilerin
// özetini (hash) hesaplar. Boş (0 bayt) dosyalar atlanır.
//
// Her grupta hangi dosyanın "asıl" kalacağına keepScore karar verir.
func findDuplicates(root string, includeSubdirs bool, manageDirs map[string]bool, skip skipOptions) ([]DuplicateGroup, error) {
	rels, err := collectFiles(root, includeSubdirs, manageDirs, skip)
	if err != nil {
		return nil, err
	}

	type fileInfo struct {
		rel string
		mod time.Time
	}
	bySize := map[int64][]fileInfo{}
	for _, rel := range rels {
		st, statErr := os.Stat(filepath.Join(root, rel))
		if statErr != nil || st.Size() == 0 {
			continue
		}
		bySize[st.Size()] = append(bySize[st.Size()], fileInfo{rel: rel, mod: st.ModTime()})
	}

	var groups []DuplicateGroup
	for size, files := range bySize {
		if len(files) < 2 {
			continue
		}
		byHash := map[string][]fileInfo{}
		for _, f := range files {
			sum, hErr := hashFile(filepath.Join(root, f.rel))
			if hErr != nil {
				continue // okunamayan dosyayı (ör. kilitli) sessizce atla
			}
			byHash[sum] = append(byHash[sum], f)
		}
		for sum, same := range byHash {
			if len(same) < 2 {
				continue
			}
			g := DuplicateGroup{Hash: sum, Size: size, Wasted: size * int64(len(same)-1)}
			for _, f := range same {
				g.Files = append(g.Files, DuplicateFile{RelPath: f.rel, ModTime: f.mod})
			}
			sort.Slice(g.Files, func(i, j int) bool {
				return keepLess(g.Files[i], g.Files[j])
			})
			g.Files[0].Keep = true
			groups = append(groups, g)
		}
	}

	// En çok yer kaplayan grup en üstte.
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].Wasted != groups[j].Wasted {
			return groups[i].Wasted > groups[j].Wasted
		}
		return groups[i].Files[0].RelPath < groups[j].Files[0].RelPath
	})
	return groups, nil
}

// looksLikeCopyName: "rapor(2).pdf", "rapor (1).pdf", "rapor - Kopya.pdf",
// "rapor - Copy.pdf" gibi tarayıcı/Windows'un verdiği kopya adlarını tanır.
func looksLikeCopyName(rel string) bool {
	base := strings.ToLower(filepath.Base(rel))
	name := strings.TrimSuffix(base, filepath.Ext(base))
	if strings.HasSuffix(name, " - kopya") || strings.HasSuffix(name, " - copy") {
		return true
	}
	if strings.HasSuffix(name, ")") {
		if i := strings.LastIndex(name, "("); i > 0 {
			inside := name[i+1 : len(name)-1]
			if inside != "" && strings.Trim(inside, "0123456789") == "" {
				return true
			}
		}
	}
	return false
}

// keepLess: a, b'den önce mi gelmeli (yani asıl dosya olmaya daha mı
// uygun)? Sıra: kopya adı taşımayan > daha eski > daha kısa yol > alfabetik.
func keepLess(a, b DuplicateFile) bool {
	ac, bc := looksLikeCopyName(a.RelPath), looksLikeCopyName(b.RelPath)
	if ac != bc {
		return !ac
	}
	if !a.ModTime.Equal(b.ModTime) {
		return a.ModTime.Before(b.ModTime)
	}
	if len(a.RelPath) != len(b.RelPath) {
		return len(a.RelPath) < len(b.RelPath)
	}
	return a.RelPath < b.RelPath
}

// duplicateMovePlan: seçilen fazla kopyalar için taşıma planı çıkarır.
// relPaths boşsa gruplardaki tüm "Keep=false" dosyalar alınır. Asıl dosya
// (Keep=true) ve gruplarda olmayan yollar asla plana girmez; böylece
// arayüzden yanlış bir yol gelse bile başka bir dosyaya dokunulmaz.
func duplicateMovePlan(root string, groups []DuplicateGroup, relPaths []string) []PlanItem {
	allowed := map[string]bool{}
	for _, g := range groups {
		for _, f := range g.Files {
			if !f.Keep {
				allowed[f.RelPath] = true
			}
		}
	}
	var want map[string]bool
	if len(relPaths) > 0 {
		want = map[string]bool{}
		for _, r := range relPaths {
			want[r] = true
		}
	}

	var plan []PlanItem
	for _, g := range groups {
		for _, f := range g.Files {
			if !allowed[f.RelPath] || (want != nil && !want[f.RelPath]) {
				continue
			}
			plan = append(plan, PlanItem{
				RelPath:  f.RelPath,
				Category: DuplicatesFolder,
				// Alt klasör yapısı korunur ki aynı adlı kopyalar karışmasın.
				DestPath: filepath.Join(root, DuplicatesFolder, f.RelPath),
				Include:  true,
				Size:     g.Size,
			})
		}
	}
	return plan
}
