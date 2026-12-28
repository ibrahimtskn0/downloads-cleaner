package main

import (
	"os"
	"path/filepath"
)

// scanResult: bir klasör taramasının Düzenle ve Önizleme sayfalarında
// gösterilecek tüm özeti: taşınacak dosyaların planı, atlanan (yarım
// indirme/gizli) dosya sayısı ve boyutu.
type scanResult struct {
	Plan         []PlanItem
	TotalSize    int64
	SkippedCount int
	SkippedSize  int64
}

// runScan: root klasörünü tarar. buildPlan ile taşınacak dosyaların
// planını çıkarır; ayrıca shouldSkip filtresi uygulanmadan TÜM dosyaları
// da sayıp plandakilerle farkını alarak "Atlanacak" kartının sayısını ve
// boyutunu hesaplar.
func runScan(root string, includeSubdirs, preserveStructure bool, cats Categories, rules []Rule, skip skipOptions) (scanResult, error) {
	managed := managedSetWithRules(cats, rules)

	plan, err := buildPlan(root, includeSubdirs, preserveStructure, cats, rules, managed, skip)
	if err != nil {
		return scanResult{}, err
	}

	allRels, err := collectAllFiles(root, includeSubdirs, managed)
	if err != nil {
		return scanResult{}, err
	}

	inPlan := make(map[string]bool, len(plan))
	var totalSize int64
	for _, p := range plan {
		inPlan[p.RelPath] = true
		totalSize += p.Size
	}

	var skippedCount int
	var skippedSize int64
	for _, rel := range allRels {
		if inPlan[rel] {
			continue
		}
		skippedCount++
		if info, statErr := os.Stat(filepath.Join(root, rel)); statErr == nil {
			skippedSize += info.Size()
		}
	}

	return scanResult{Plan: plan, TotalSize: totalSize, SkippedCount: skippedCount, SkippedSize: skippedSize}, nil
}

// collectAllFiles: collectFiles ile aynı klasör/alt klasör tarama
// mantığını kullanır ama shouldSkip filtresini uygulamaz (sadece
// desktop.ini/thumbs.db hariç); "Atlanacak" sayısını (taranan toplam -
// taşınacak) hesaplamak için kullanılır.
func collectAllFiles(root string, includeSubdirs bool, manageDirs map[string]bool) ([]string, error) {
	return collectFiles(root, includeSubdirs, manageDirs, skipOptions{})
}

// categoryGroup: Düzenle/Önizleme sayfalarında kategoriye göre gruplanmış
// plan öğeleri.
type categoryGroup struct {
	Category string
	Items    []*PlanItem
	Count    int
	Size     int64
}

// groupPlanByCategory: gs.plan'ı kategoriye göre gruplar; sıralama, 7
// bilinen kategori için sabit tasarım sırası, bilinmeyen (kullanıcı
// tanımlı) kategoriler için ise alfabetiktir ve en sonda "Others" gelir.
func groupPlanByCategory(plan []*PlanItem) []categoryGroup {
	order := []string{"Images", "Videos", "Audio", "Documents", "Archives", "Installers"}
	index := map[string]int{}
	for i, c := range order {
		index[c] = i
	}

	groups := map[string]*categoryGroup{}
	var keys []string
	for _, item := range plan {
		g, ok := groups[item.Category]
		if !ok {
			g = &categoryGroup{Category: item.Category}
			groups[item.Category] = g
			keys = append(keys, item.Category)
		}
		g.Items = append(g.Items, item)
		g.Count++
		g.Size += item.Size
	}

	// Sabit tasarım sırası + bilinmeyenler alfabetik + Others en sonda.
	rank := func(cat string) int {
		if cat == OthersFolder {
			return len(order) + 1
		}
		if i, ok := index[cat]; ok {
			return i
		}
		return len(order)
	}
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if rank(keys[j]) < rank(keys[i]) || (rank(keys[j]) == rank(keys[i]) && keys[j] < keys[i]) {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}

	result := make([]categoryGroup, 0, len(keys))
	for _, k := range keys {
		result = append(result, *groups[k])
	}
	return result
}
