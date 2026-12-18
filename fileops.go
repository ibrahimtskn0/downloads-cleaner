package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// skipExts: yarım inen (henüz tamamlanmamış) indirmelere ait, asla
// taşınmaması gereken uzantılar.
var skipExts = map[string]bool{
	".crdownload": true,
	".part":       true,
	".partial":    true,
	".download":   true,
	".tmp":        true,
}

func extLower(name string) string {
	return strings.ToLower(filepath.Ext(name))
}

// shouldSkip: bir dosyanın taşınmaması gerekip gerekmediğine karar verir.
// extra, kullanıcının ayarlardan eklediği ek "dokunulmayacak" uzantılardır.
func shouldSkip(path, name string, extra map[string]bool) bool {
	ext := extLower(name)
	if skipExts[ext] {
		return true
	}
	if extra != nil && extra[ext] {
		return true
	}
	lower := strings.ToLower(name)
	if lower == "desktop.ini" || lower == "thumbs.db" {
		return true
	}
	// Gizli/sistem dosyaları (Windows'ta FILE_ATTRIBUTE_HIDDEN/SYSTEM) atlanır.
	return isHiddenOrSystem(path)
}

// resolveDownloadsDir: kullanıcının girdiği yolu normalize eder.
// - Baştaki/sondaki boşluk ve tırnakları temizler.
// - Ortam değişkenlerini (%USERPROFILE% gibi) genişletir.
// - "~" ile başlıyorsa kullanıcı ev klasörüne çevirir.
// - Klasör gerçekten var mı diye kontrol eder.
func resolveDownloadsDir(input string) (string, error) {
	trimmed := strings.Trim(strings.TrimSpace(input), "\"'")
	if trimmed == "" {
		return "", fmt.Errorf("Klasör yolu boş olamaz.")
	}
	expanded := os.ExpandEnv(trimmed)

	if expanded == "~" || strings.HasPrefix(expanded, "~/") || strings.HasPrefix(expanded, `~\`) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		rest := strings.TrimLeft(strings.TrimPrefix(expanded, "~"), `\/`)
		expanded = filepath.Join(home, rest)
	}

	cleaned := filepath.Clean(expanded)
	info, err := os.Stat(cleaned)
	if err != nil {
		return "", fmt.Errorf("Klasör bulunamadı: %s", cleaned)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("Belirtilen yol bir klasör değil: %s", cleaned)
	}
	return cleaned, nil
}

// PlanItem: önizlemede gösterilen ve onaylanınca taşınacak tek bir dosya
// için planlanan işlemi temsil eder.
type PlanItem struct {
	RelPath  string // kaynak klasöre göre göreli yol (alt klasör dahil olabilir)
	Category string // hedef kategori klasörü (örn. "Images")
	DestPath string // önizlemede gösterilen tam hedef yol (gerçek taşımada çakışma varsa isim değişebilir)
	Include  bool   // kullanıcı bu dosyayı hariç tuttu mu (false ise taşınmaz)
}

// buildPlan: kaynak klasörü tarar ve taşınacak dosyaların planını çıkarır.
// includeSubdirs: alt klasörler de taransın mı.
// preserveStructure: true ise dosya, kategori klasörü ALTINDA kendi alt
// klasör yapısını korur (örn. "eski/foto.jpg" -> "Images/eski/foto.jpg").
// false ise tüm dosyalar düz biçimde kategori klasörünün köküne taşınır.
func buildPlan(root string, includeSubdirs, preserveStructure bool, cats Categories, manageDirs map[string]bool, extraSkip map[string]bool) ([]PlanItem, error) {
	rels, err := collectFiles(root, includeSubdirs, manageDirs, extraSkip)
	if err != nil {
		return nil, err
	}

	plan := make([]PlanItem, 0, len(rels))
	for _, rel := range rels {
		base := filepath.Base(rel)
		category := getTargetFolder(base, cats)

		var destRel string
		if preserveStructure {
			destRel = filepath.Join(category, rel)
		} else {
			destRel = filepath.Join(category, base)
		}

		plan = append(plan, PlanItem{
			RelPath:  rel,
			Category: category,
			DestPath: filepath.Join(root, destRel),
			Include:  true,
		})
	}
	return plan, nil
}

// collectFiles: kaynak klasördeki (ve isteğe bağlı alt klasörlerdeki)
// taşınabilir dosyaların köke göre göreli yollarını döndürür. Zaten
// kategori klasörü olan alt klasörlerin içine inmez (manageDirs).
func collectFiles(root string, includeSubdirs bool, manageDirs map[string]bool, extraSkip map[string]bool) ([]string, error) {
	var files []string

	if !includeSubdirs {
		entries, err := os.ReadDir(root)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if !e.IsDir() && !shouldSkip(filepath.Join(root, e.Name()), e.Name(), extraSkip) {
				files = append(files, e.Name())
			}
		}
		return files, nil
	}

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == root {
			return nil
		}

		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}

		if d.IsDir() {
			base := filepath.Base(path)
			if manageDirs[base] {
				return filepath.SkipDir
			}
			return nil
		}

		if shouldSkip(filepath.Join(root, rel), d.Name(), extraSkip) {
			return nil
		}
		files = append(files, rel)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}

// uniquePath: dir içinde baseName ile aynı isimde dosya varsa, veri kaybı
// olmaması için "(2)", "(3)" gibi bir sonek ekleyerek boş bir isim bulur.
func uniquePath(dir, baseName string) (string, error) {
	ext := filepath.Ext(baseName)
	nameOnly := strings.TrimSuffix(baseName, ext)

	candidate := filepath.Join(dir, baseName)
	counter := 2

	for {
		_, err := os.Stat(candidate)
		if os.IsNotExist(err) {
			return candidate, nil
		}

		newName := fmt.Sprintf("%s(%d)%s", nameOnly, counter, ext)
		candidate = filepath.Join(dir, newName)
		counter++
	}
}

// moveFile: tek bir dosyayı kaynaktan, kategori klasörü (gerekirse alt
// klasör yapısı korunarak) altına taşır. Hedefte isim çakışması varsa
// uniquePath ile otomatik olarak yeniden adlandırır. Gerçekleşen son
// (gerçek) hedef yolunu döndürür.
func moveFile(root string, item PlanItem) (string, error) {
	srcPath := filepath.Join(root, item.RelPath)
	destDir := filepath.Dir(item.DestPath)
	destBase := filepath.Base(item.DestPath)

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return "", err
	}
	finalDestPath, err := uniquePath(destDir, destBase)
	if err != nil {
		return "", err
	}
	if err := os.Rename(srcPath, finalDestPath); err != nil {
		return "", err
	}
	return finalDestPath, nil
}
