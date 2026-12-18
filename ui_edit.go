package main

import (
	"fmt"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Bu dosya "Düzenle" sayfasının üç alt görünümünü yönlendirir: tarama
// (varsayılan), önizleme (ui_preview.go) ve sonuç (ui_result.go). Sol
// menüde her zaman "Düzenle" seçili görünür.
func (gs *guiState) buildEditAreaPage() fyne.CanvasObject {
	switch gs.editView {
	case "preview":
		return gs.buildPreviewPage()
	case "result":
		return gs.buildResultPage()
	default:
		return gs.buildScanPage()
	}
}

// buildScanPage: Sayfa 01 "Düzenle" — taranacak klasör kartı, tarama
// seçenekleri ve kategoriye göre gruplanmış "Bulunanlar" kartları.
func (gs *guiState) buildScanPage() fyne.CanvasObject {
	rescanBtn := widget.NewButtonWithIcon("Yeniden tara", theme.ViewRefreshIcon(), func() { gs.runScanAndRefresh() })
	rescanBtn.Importance = widget.LowImportance
	headerRow := container.NewBorder(nil, nil, nil, rescanBtn, sectionTitle("Düzenle", "İndirilenler klasörünü dosya türüne göre kategorilere ayır."))

	blocks := []fyne.CanvasObject{headerRow, gs.buildFolderCard(), gs.buildScanOptionsRow(), divider()}

	foundHeader := container.NewBorder(nil, nil, nil, newMutedText("Kurallar: Kategoriler sayfası", 12),
		newBoldText("Bulunanlar", 18))
	blocks = append(blocks, foundHeader)

	switch {
	case gs.scanErr != "":
		blocks = append(blocks, widget.NewLabel("Hata: "+gs.scanErr))
	case gs.scanning:
		blocks = append(blocks, widget.NewLabel("Taranıyor..."))
	case gs.root == "":
		blocks = append(blocks, widget.NewLabel("Bir klasör seçildiğinde burada otomatik olarak taranır."))
	default:
		blocks = append(blocks, gs.buildCategoryGrid())
	}

	body := container.NewVBox(blocks...)
	scrollBody := container.NewVScroll(body)

	content := container.NewBorder(nil, gs.buildScanBottomBar(), nil, nil, scrollBody)
	return pad(24, 24, 28, 28, content)
}

// buildFolderCard: "Taranacak klasör" kartı — ikon, yol, özet ve "Değiştir".
func (gs *guiState) buildFolderCard() fyne.CanvasObject {
	folderIcon := theme.NewColoredResource(theme.FolderIcon(), theme.ColorNamePrimary)
	sq := iconSquare(folderIcon, themeColor(theme.ColorNameHover), 44, 10, 22)

	pathText := gs.folderPath
	if pathText == "" {
		pathText = "Henüz bir klasör seçilmedi."
	}
	pathLabel := newMonoText(pathText, 14)

	summary := "Taranacak klasörü seçin."
	if gs.root != "" && gs.scanErr == "" && !gs.scanning {
		total := len(gs.plan) + gs.scanSkippedCount
		var totalSize int64
		for _, item := range gs.plan {
			totalSize += item.Size
		}
		summary = fmt.Sprintf("%s · %s", fileCountText(total), formatSize(totalSize+gs.scanSkippedSize))
	}

	middle := container.NewVBox(newMutedText("Taranacak klasör", 12), pathLabel, newMutedText(summary, 12))

	changeBtn := widget.NewButtonWithIcon("Değiştir", theme.FolderOpenIcon(), func() { gs.pickFolder() })

	row := container.NewBorder(nil, nil, sq, changeBtn, pad(0, 0, 12, 12, container.New(&vCenterLayout{}, middle)))
	return card(row)
}

// pickFolder: klasör seçme diyaloğunu açar; seçim yapılınca otomatik tarar.
func (gs *guiState) pickFolder() {
	d := dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
		if err != nil || uri == nil {
			return
		}
		gs.folderPath = uri.Path()
		gs.runScanAndRefresh()
	}, gs.win)

	if home, err := os.UserHomeDir(); err == nil {
		if l, err := storage.ListerForURI(storage.NewFileURI(home)); err == nil {
			d.SetLocation(l)
		}
	}
	d.Show()
}

// buildScanOptionsRow: "Alt klasörleri de tara / Gizli dosyaları atla /
// Yarım indirmeleri atla / Alt klasör yapısını koru" onay kutuları.
// Her biri doğrudan gs.settings'e yazılıp kaydedilir ve yeniden tarama
// tetikler.
func (gs *guiState) buildScanOptionsRow() fyne.CanvasObject {
	chkSub := widget.NewCheck("Alt klasörleri de tara", func(v bool) {
		gs.settings.IncludeSubdirs = v
		gs.saveSettingsAndRescan()
	})
	chkSub.SetChecked(gs.settings.IncludeSubdirs)

	chkHidden := widget.NewCheck("Gizli dosyaları atla", func(v bool) {
		gs.settings.SkipHidden = v
		gs.saveSettingsAndRescan()
	})
	chkHidden.SetChecked(gs.settings.SkipHidden)

	chkHalf := widget.NewCheck("Yarım indirmeleri atla (.crdownload, .part)", func(v bool) {
		gs.settings.SkipHalfDownloads = v
		gs.saveSettingsAndRescan()
	})
	chkHalf.SetChecked(gs.settings.SkipHalfDownloads)

	chkPreserve := widget.NewCheck("Alt klasör yapısını koru", func(v bool) {
		gs.settings.PreserveStructure = v
		gs.saveSettingsAndRescan()
	})
	chkPreserve.SetChecked(gs.settings.PreserveStructure)

	return container.NewHBox(chkSub, chkHidden, chkHalf, chkPreserve)
}

// saveSettingsAndRescan: ayarları kaydeder ve (bir klasör seçiliyse)
// taramayı yeniler.
func (gs *guiState) saveSettingsAndRescan() {
	if err := saveSettings(gs.settings); err != nil {
		gs.appendLog("[UYARI] Ayarlar kaydedilemedi: " + err.Error())
	}
	if gs.folderPath != "" {
		gs.runScanAndRefresh()
	} else {
		gs.refreshShell()
	}
}

// buildCategoryGrid: kategoriye göre bulunan dosyaları 4 sütunlu kart
// ızgarası olarak gösterir; sonda "Atlanacak" kartı.
func (gs *guiState) buildCategoryGrid() fyne.CanvasObject {
	groups := groupPlanByCategory(gs.plan)
	grid := container.NewGridWithColumns(4)
	for _, g := range groups {
		grid.Add(gs.buildCategoryCard(g))
	}
	if gs.scanSkippedCount > 0 {
		grid.Add(gs.buildSkippedCard())
	}
	if len(groups) == 0 && gs.scanSkippedCount == 0 {
		return widget.NewLabel("Taşınacak dosya bulunamadı.")
	}
	return grid
}

func (gs *guiState) buildCategoryCard(g categoryGroup) fyne.CanvasObject {
	dark := isDarkNow(gs)
	sq := iconSquare(categoryIcon(g.Category), categoryIconTint(g.Category, dark), 36, 9, 18)
	count := newBoldText(fmt.Sprintf("%d", g.Count), 22)
	topRow := container.NewBorder(nil, nil, sq, count)

	name := newBoldText(categoryDisplayName(g.Category), 14)
	sub := newMutedText(fmt.Sprintf("%s · %s/", formatSize(g.Size), g.Category), 12)

	return card(container.NewVBox(topRow, name, sub))
}

func (gs *guiState) buildSkippedCard() fyne.CanvasObject {
	dark := isDarkNow(gs)
	sq := iconSquare(skippedIcon(), skippedIconTint(dark), 36, 9, 18)
	count := newBoldText(fmt.Sprintf("%d", gs.scanSkippedCount), 22)
	topRow := container.NewBorder(nil, nil, sq, count)

	name := newBoldText("Atlanacak", 14)
	sub := newMutedText("Yarım indirme ve gizli dosya", 12)

	return card(container.NewVBox(topRow, name, sub))
}

// buildScanBottomBar: sayfanın alt çubuğu — özet metni ve "Önizle" düğmesi.
func (gs *guiState) buildScanBottomBar() fyne.CanvasObject {
	readyCount := 0
	for _, item := range gs.plan {
		if item.Include {
			readyCount++
		}
	}
	title := newBoldText(fmt.Sprintf("%s taşınmaya hazır", fileCountText(readyCount)), 14)
	subtitle := newMutedText("Taşımadan önce listeyi görüp istemediklerini çıkarabilirsin.", 12)
	left := container.NewVBox(title, subtitle)

	previewBtn := widget.NewButtonWithIcon("Önizle", theme.VisibilityIcon(), func() {
		if len(gs.plan) == 0 {
			return
		}
		gs.editView = "preview"
		gs.refreshShell()
	})
	previewBtn.Importance = widget.HighImportance
	if len(gs.plan) == 0 {
		previewBtn.Disable()
	}

	bar := container.NewBorder(nil, nil, left, previewBtn)
	return pad(16, 0, 0, 0, bar)
}

// isDarkNow: etkin temanın (Ayarlar'da zorlanmış Açık/Koyu ya da Sistem
// takip ediliyorsa işletim sisteminin) koyu olup olmadığını döner
// (kategori ikon zemin saydamlığı için). a.Settings().ThemeVariant() OS'in
// ham tercihini verir; Açık/Koyu zorlandığında onu değil, bu zorlamayı
// esas almalıyız.
func isDarkNow(gs *guiState) bool {
	switch gs.settings.Theme {
	case "light":
		return false
	case "dark":
		return true
	default:
		if gs.app == nil {
			return false
		}
		return gs.app.Settings().ThemeVariant() == theme.VariantDark
	}
}

func newMutedText(s string, size float32) *canvas.Text {
	t := canvas.NewText(s, themeColor(theme.ColorNamePlaceHolder))
	t.TextSize = size
	return t
}

func newBoldText(s string, size float32) *canvas.Text {
	t := canvas.NewText(s, themeColor(theme.ColorNameForeground))
	t.TextStyle = fyne.TextStyle{Bold: true}
	t.TextSize = size
	return t
}

func newMonoText(s string, size float32) *canvas.Text {
	t := canvas.NewText(s, themeColor(theme.ColorNameForeground))
	t.TextStyle = fyne.TextStyle{Monospace: true}
	t.TextSize = size
	return t
}
