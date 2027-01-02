package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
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

// skipOptions: shouldSkip'in hangi kuralları uygulayacağını belirler.
// ExtraSkip (Ayarlar'daki "Hiç dokunulmayacak uzantılar" listesi) her zaman
// uygulanır; SkipHalfDownloads ve SkipHidden ise Düzenle sayfasındaki ilgili
// onay kutularıyla açılıp kapatılabilir.
type skipOptions struct {
	ExtraSkip         map[string]bool
	SkipHalfDownloads bool
	SkipHidden        bool
}

// shouldSkip: bir dosyanın taşınmaması gerekip gerekmediğine karar verir.
func shouldSkip(path, name string, opts skipOptions) bool {
	// Gizli/sistem dosyaları: Windows'ta FILE_ATTRIBUTE_HIDDEN/SYSTEM.
	return isFolderMetadata(name) || skipByExt(name, opts) || (opts.SkipHidden && isHiddenOrSystem(path))
}

func skipByExt(name string, opts skipOptions) bool {
	ext := extLower(name)
	return (opts.SkipHalfDownloads && skipExts[ext]) || opts.ExtraSkip[ext]
}

// isFolderMetadata: Windows'un kendi klasör dosyaları; hiçbir sayıma girmez.
func isFolderMetadata(name string) bool {
	lower := strings.ToLower(name)
	return lower == "desktop.ini" || lower == "thumbs.db"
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
	Size     int64  // dosya boyutu (bayt); "166 dosya · 3,1 GB" gibi özetler için
}

// buildPlan: kaynak klasörü tarar ve taşınacak dosyaların planını çıkarır.
// includeSubdirs: alt klasörler de taransın mı.
// preserveStructure: true ise dosya, kategori klasörü ALTINDA kendi alt
// klasör yapısını korur (örn. "eski/foto.jpg" -> "Images/eski/foto.jpg").
// false ise tüm dosyalar düz biçimde kategori klasörünün köküne taşınır.
// rules: Kurallar sayfasındaki ad/boyut/yaş kuralları (bkz. rules.go);
// eşleşen ilk kural uzantı kategorisinden önce gelir. nil verilebilir.
func buildPlan(root string, includeSubdirs, preserveStructure bool, cats Categories, rules []Rule, manageDirs map[string]bool, skip skipOptions) ([]PlanItem, error) {
	files, err := scanFiles(root, includeSubdirs, manageDirs, skip)
	if err != nil {
		return nil, err
	}
	return planFiles(root, files, preserveStructure, cats, rules), nil
}

// planFiles: taranan dosyalardan, atlanacaklar dışındakilerin planını çıkarır.
func planFiles(root string, files []scannedFile, preserveStructure bool, cats Categories, rules []Rule) []PlanItem {
	now := time.Now()
	plan := make([]PlanItem, 0, len(files))
	for _, f := range files {
		if f.Skip {
			continue
		}
		base := filepath.Base(f.RelPath)
		category := resolveCategory(filepath.Join(root, f.RelPath), base, f.Info, cats, rules, now)

		var destRel string
		if preserveStructure {
			destRel = filepath.Join(category, f.RelPath)
		} else {
			destRel = filepath.Join(category, base)
		}

		plan = append(plan, PlanItem{
			RelPath:  f.RelPath,
			Category: category,
			DestPath: filepath.Join(root, destRel),
			Include:  true,
			Size:     f.Size,
		})
	}
	return plan
}

// scannedFile: taramada bulunan tek bir dosya.
type scannedFile struct {
	RelPath string // kaynak klasöre göre göreli yol
	Size    int64
	Info    os.FileInfo // boyut/yaş kuralları için; okunamadıysa nil
	Skip    bool        // gizli/yarım indirme/dokunulmayacak uzantı: taşınmaz
}

// scanFiles: kaynak klasördeki (ve isteğe bağlı alt klasörlerdeki) dosyaları
// tek geçişte listeler. Zaten kategori klasörü olan alt klasörlerin içine
// inmez (manageDirs). Boyut ve gizlilik bilgisi klasör listesiyle birlikte
// geldiğinden dosya başına ayrıca diske sorulmaz.
func scanFiles(root string, includeSubdirs bool, manageDirs map[string]bool, skip skipOptions) ([]scannedFile, error) {
	var files []scannedFile

	add := func(rel string, d fs.DirEntry) {
		if isFolderMetadata(d.Name()) {
			return
		}
		f := scannedFile{RelPath: rel, Skip: skipByExt(d.Name(), skip)}
		if info, err := d.Info(); err == nil {
			f.Skip = f.Skip || (skip.SkipHidden && isHiddenOrSystemInfo(info))
			if !info.Mode().IsRegular() {
				// Sembolik bağlantı vb.: hedefin boyutu gerekiyor.
				if target, statErr := os.Stat(filepath.Join(root, rel)); statErr == nil {
					info = target
				}
			}
			f.Info = info
			f.Size = info.Size()
		}
		files = append(files, f)
	}

	if !includeSubdirs {
		entries, err := os.ReadDir(root)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if !e.IsDir() {
				add(e.Name(), e)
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
		if d.IsDir() {
			if manageDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		add(rel, d)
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
