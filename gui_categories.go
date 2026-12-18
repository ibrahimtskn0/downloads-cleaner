package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Bu dosya "Kategoriler" (Sayfa 04) sayfasını oluşturur: solda kategori
// listesi, sağda seçili kategorinin düzenleyicisi (ad, hedef klasör, renk,
// uzantılar).
//
// NOT (veri modeli sadeleştirmesi): Uygulamanın mevcut verisi yalnızca
// "uzantı -> hedef klasör" eşlemesini (categories.json) saklıyor; ayrı bir
// "görünen ad" ya da "kategori rengi" deposu yok. Bu yüzden "Ad" ve renk
// seçimi bu oturum boyunca geçerlidir (bellekte tutulur, bkz. theme.go/
// ui_format.go) ama kalıcı değildir; "Hedef klasör adı" ise gerçekten
// categories.json'a yazılan, kalıcı kategori kimliğidir.

func (gs *guiState) buildCategoriesPage() fyne.CanvasObject {
	names := gs.categoryFolderNames()
	if gs.selectedCategory == "" || !containsString(names, gs.selectedCategory) {
		if len(names) > 0 {
			gs.selectedCategory = names[0]
		}
	}

	header := sectionTitle("Kategoriler", "Hangi uzantının hangi klasöre gideceğini buradan ayarla.")
	importBtn := widget.NewButton("İçe aktar", func() { gs.importCategories() })
	exportBtn := widget.NewButton("Dışa aktar", func() { gs.exportCategories() })
	headerRow := container.NewBorder(nil, nil, nil, container.NewHBox(importBtn, exportBtn), header)

	list := gs.buildCategoryList(names)
	editor := gs.buildCategoryEditor(gs.selectedCategory)

	cols := container.NewBorder(nil, nil, container.New(&fixedWidthLayout{width: 232}, list), nil, editor)
	body := container.NewVBox(headerRow, cols)
	return pad(24, 24, 28, 28, body)
}

// categoryFolderNames: gs.cats içindeki benzersiz hedef klasör adlarını,
// tasarım sırasına göre (7 bilinen + alfabetik özel + en sonda Others) döner.
func (gs *guiState) categoryFolderNames() []string {
	set := map[string]bool{}
	for _, folder := range gs.cats {
		set[folder] = true
	}
	set[OthersFolder] = true

	known := []string{"Images", "Videos", "Audio", "Documents", "Archives", "Installers"}
	var out []string
	for _, k := range known {
		if set[k] {
			out = append(out, k)
			delete(set, k)
		}
	}
	delete(set, OthersFolder)
	var rest []string
	for k := range set {
		rest = append(rest, k)
	}
	sort.Strings(rest)
	out = append(out, rest...)
	out = append(out, OthersFolder)
	return out
}

func (gs *guiState) buildCategoryList(names []string) fyne.CanvasObject {
	box := container.NewVBox()
	for _, name := range names {
		name := name
		trailing := fmt.Sprintf("%d uzantı", gs.extensionCountFor(name))
		if name == OthersFolder {
			trailing = "geri kalan"
		}
		row := navRow(categoryIcon(name), categoryDisplayName(name), trailing, name == gs.selectedCategory, 48)
		box.Add(newTappableArea(row, func() {
			gs.selectedCategory = name
			gs.refreshShell()
		}))
	}

	newBtn := widget.NewButton("+ Yeni kategori", func() { gs.createCategory() })
	newBtn.Importance = widget.LowImportance

	return card(container.NewVBox(box, newBtn))
}

func (gs *guiState) extensionCountFor(folder string) int {
	n := 0
	for _, f := range gs.cats {
		if f == folder {
			n++
		}
	}
	return n
}

func (gs *guiState) buildCategoryEditor(folder string) fyne.CanvasObject {
	if folder == "" {
		return card(widget.NewLabel("Bir kategori seçin."))
	}
	isOthers := folder == OthersFolder

	nameEntry := widget.NewEntry()
	nameEntry.SetText(categoryDisplayName(folder))
	nameEntry.Disable() // "Ad" sadece gösterim amaçlı (bkz. dosya başı not); Kaydet ile uygulanır.

	folderEntry := widget.NewEntry()
	folderEntry.SetText(folder)
	if isOthers {
		folderEntry.Disable()
	}

	fieldsRow := container.NewGridWithColumns(2,
		container.NewVBox(newMutedText("Ad", 12), nameEntry),
		container.NewVBox(newMutedText("Hedef klasör adı", 12), folderEntry),
	)

	dark := isDarkNow(gs)
	colorRow := container.NewHBox()
	for _, preset := range colorPickerPresets {
		preset := preset
		dot := coloredDot(hex(pickHex(preset.Light, preset.Dark, dark)), 32)
		colorRow.Add(newTappableArea(dot, func() {
			setCategoryColor(folder, preset.Light, preset.Dark)
			gs.refreshShell()
		}))
	}

	exts := gs.extensionsFor(folder)
	chips := container.NewHBox()
	for _, ext := range exts {
		ext := ext
		chips.Add(newChip(ext, categoryIconTint(folder, dark), themeColor(theme.ColorNameForeground), func() {
			delete(gs.cats, ext)
			gs.refreshShell()
		}))
	}

	addExtEntry := widget.NewEntry()
	addExtEntry.SetPlaceHolder("Uzantı ekle, ör. .rtf")
	addExtBtn := widget.NewButton("Ekle", func() {
		ext := normalizeExt(addExtEntry.Text)
		if ext == "" {
			return
		}
		conflictFolder, has := gs.cats[ext]
		if has && conflictFolder != folder {
			dialog.ShowInformation("Çakışma",
				fmt.Sprintf("%s zaten %s kategorisinde. Bir uzantı tek kategoride olabilir.", ext, categoryDisplayName(conflictFolder)), gs.win)
			return
		}
		gs.cats[ext] = folder
		gs.refreshShell()
	})
	addRow := container.NewBorder(nil, nil, nil, addExtBtn, addExtEntry)

	body := container.NewVBox(
		fieldsRow,
		newMutedText("Renk", 13),
		colorRow,
		newMutedText(fmt.Sprintf("Uzantılar (%d)", len(exts)), 13),
		chips,
		addRow,
	)

	bottomLeft := widget.NewButton("Kategoriyi sil", func() { gs.deleteCategory(folder) })
	bottomLeft.Importance = widget.DangerImportance
	if isOthers {
		bottomLeft.Disable()
	}

	resetBtn := widget.NewButton("Varsayılana dön", func() { gs.resetCategoryToDefault(folder) })
	if isOthers || !isBuiltinCategory(folder) {
		resetBtn.Disable()
	}

	saveBtn := widget.NewButtonWithIcon("Kaydet", theme.ConfirmIcon(), func() {
		gs.saveCategoryEdits(folder, nameEntry.Text, folderEntry.Text)
	})
	saveBtn.Importance = widget.HighImportance

	bottomBar := container.NewBorder(nil, nil, bottomLeft, container.NewHBox(resetBtn, saveBtn))

	return card(container.NewVBox(body, divider(), bottomBar))
}

func (gs *guiState) extensionsFor(folder string) []string {
	var exts []string
	for ext, f := range gs.cats {
		if f == folder {
			exts = append(exts, ext)
		}
	}
	sort.Strings(exts)
	return exts
}

// saveCategoryEdits: "Ad" değişikliğini (oturum içi) ve "Hedef klasör adı"
// değişikliğini (kalıcı, categories.json) uygular.
func (gs *guiState) saveCategoryEdits(oldFolder, newName, newFolder string) {
	newName = strings.TrimSpace(newName)
	if newName != "" {
		setCategoryDisplayName(oldFolder, newName)
	}

	newFolder = strings.TrimSpace(newFolder)
	if newFolder != "" && newFolder != oldFolder && oldFolder != OthersFolder {
		for ext, f := range gs.cats {
			if f == oldFolder {
				gs.cats[ext] = newFolder
			}
		}
		if name, ok := categoryDisplayNames[oldFolder]; ok {
			delete(categoryDisplayNames, oldFolder)
			categoryDisplayNames[newFolder] = name
		}
		categoryStylesOnce.Do(initCategoryStyles)
		if s, ok := categoryStylesMap[oldFolder]; ok {
			delete(categoryStylesMap, oldFolder)
			categoryStylesMap[newFolder] = s
		}
		gs.selectedCategory = newFolder
	}

	if err := saveCategoriesFile(gs.categoriesSavePath(), gs.cats); err != nil {
		gs.appendLog("[HATA] Kategoriler kaydedilemedi: " + err.Error())
	} else {
		gs.appendLog("[INFO] Kategoriler güncellendi.")
	}
	gs.refreshShell()
}

func (gs *guiState) createCategory() {
	base := "YeniKategori"
	name := base
	for i := 2; containsString(gs.categoryFolderNames(), name); i++ {
		name = fmt.Sprintf("%s%d", base, i)
	}
	gs.selectedCategory = name
	gs.refreshShell()
}

func (gs *guiState) deleteCategory(folder string) {
	if folder == OthersFolder {
		return
	}
	dialog.ShowConfirm("Kategoriyi sil", fmt.Sprintf("%s kategorisini silmek istiyor musun? Bu kategoriye eşlenmiş uzantılar \"Diğer\"e düşer.", categoryDisplayName(folder)), func(ok bool) {
		if !ok {
			return
		}
		for ext, f := range gs.cats {
			if f == folder {
				delete(gs.cats, ext)
			}
		}
		delete(categoryDisplayNames, folder)
		categoryStylesOnce.Do(initCategoryStyles)
		delete(categoryStylesMap, folder)
		gs.selectedCategory = OthersFolder
		if err := saveCategoriesFile(gs.categoriesSavePath(), gs.cats); err != nil {
			gs.appendLog("[HATA] Kategoriler kaydedilemedi: " + err.Error())
		}
		gs.refreshShell()
	}, gs.win)
}

func (gs *guiState) resetCategoryToDefault(folder string) {
	if !isBuiltinCategory(folder) {
		return
	}
	for ext, f := range gs.cats {
		if f == folder {
			delete(gs.cats, ext)
		}
	}
	for ext, f := range defaultCategories {
		if f == folder {
			gs.cats[ext] = folder
		}
	}
	delete(categoryDisplayNames, folder)
	categoryStylesOnce.Do(initCategoryStyles)
	delete(categoryStylesMap, folder)
	if err := saveCategoriesFile(gs.categoriesSavePath(), gs.cats); err != nil {
		gs.appendLog("[HATA] Kategoriler kaydedilemedi: " + err.Error())
	}
	gs.refreshShell()
}

func (gs *guiState) categoriesSavePath() string {
	if gs.configPath != "" {
		return gs.configPath
	}
	return "categories.json"
}

func (gs *guiState) importCategories() {
	d := dialog.NewFileOpen(func(uri fyne.URIReadCloser, err error) {
		if err != nil || uri == nil {
			return
		}
		defer uri.Close()
		b, rerr := os.ReadFile(uri.URI().Path())
		if rerr != nil {
			gs.appendLog("[HATA] İçe aktarma: " + rerr.Error())
			return
		}
		var imported Categories
		if jerr := json.Unmarshal(b, &imported); jerr != nil {
			gs.appendLog("[HATA] İçe aktarma: geçersiz JSON: " + jerr.Error())
			return
		}
		gs.cats = mergeCategories(gs.cats, imported)
		if serr := saveCategoriesFile(gs.categoriesSavePath(), gs.cats); serr != nil {
			gs.appendLog("[HATA] Kategoriler kaydedilemedi: " + serr.Error())
		}
		gs.refreshShell()
	}, gs.win)
	d.SetFilter(storage.NewExtensionFileFilter([]string{".json"}))
	d.Show()
}

func (gs *guiState) exportCategories() {
	d := dialog.NewFileSave(func(uri fyne.URIWriteCloser, err error) {
		if err != nil || uri == nil {
			return
		}
		defer uri.Close()
		b, merr := json.MarshalIndent(gs.cats, "", "  ")
		if merr != nil {
			gs.appendLog("[HATA] Dışa aktarma: " + merr.Error())
			return
		}
		if _, werr := uri.Write(b); werr != nil {
			gs.appendLog("[HATA] Dışa aktarma: " + werr.Error())
		}
	}, gs.win)
	d.SetFileName("categories.json")
	d.Show()
}

// saveCategoriesFile: verilen kategori eşleşmelerini JSON olarak diske yazar.
func saveCategoriesFile(path string, cats Categories) error {
	b, err := json.MarshalIndent(cats, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0644)
}

func isBuiltinCategory(folder string) bool {
	switch folder {
	case "Images", "Videos", "Audio", "Documents", "Archives", "Installers":
		return true
	default:
		return false
	}
}

func containsString(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func normalizeExt(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return ""
	}
	if !strings.HasPrefix(s, ".") {
		s = "." + s
	}
	return s
}

func pickHex(light, dark string, isDark bool) string {
	if isDark {
		return dark
	}
	return light
}
