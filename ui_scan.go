package main

// scanResult: bir klasör taramasının Düzenle ve Önizleme sayfalarında
// gösterilecek tüm özeti: taşınacak dosyaların planı, atlanan (yarım
// indirme/gizli) dosya sayısı ve boyutu.
type scanResult struct {
	Plan         []PlanItem
	TotalSize    int64
	SkippedCount int
	SkippedSize  int64
}

// runScan: root klasörünü bir kez tarar; hem taşınacak dosyaların planını
// hem de "Atlanacak" kartının sayısını ve boyutunu çıkarır.
func runScan(root string, includeSubdirs, preserveStructure bool, cats Categories, rules []Rule, skip skipOptions) (scanResult, error) {
	files, err := scanFiles(root, includeSubdirs, managedSetWithRules(cats, rules), skip)
	if err != nil {
		return scanResult{}, err
	}

	res := scanResult{Plan: planFiles(root, files, preserveStructure, cats, rules)}
	for _, f := range files {
		if f.Skip {
			res.SkippedCount++
			res.SkippedSize += f.Size
		} else {
			res.TotalSize += f.Size
		}
	}
	return res, nil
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
