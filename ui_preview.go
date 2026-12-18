package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Bu dosya "Önizleme" (Sayfa 02) sayfasını oluşturur: kategoriye göre
// gruplanmış, her dosyanın işareti kaldırılabilen (yerinde bırakılabilen)
// bir liste, üstte canlı arama kutusu.

// buildPreviewPage: gs.plan boşsa Düzenle'ye geri döner (savunma amaçlı).
func (gs *guiState) buildPreviewPage() fyne.CanvasObject {
	if len(gs.plan) == 0 {
		gs.editView = "scan"
		return gs.buildScanPage()
	}

	if gs.previewExpanded == nil {
		gs.previewExpanded = map[string]bool{}
		for i, g := range groupPlanByCategory(gs.plan) {
			gs.previewExpanded[g.Category] = i < 2
		}
	}

	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder("Dosya ara")
	searchEntry.SetText(gs.searchText)
	searchEntry.OnChanged = func(s string) {
		gs.searchText = s
		gs.refreshPreviewResultsBox()
	}
	searchWrap := container.New(&fixedWidthLayout{width: 220}, searchEntry)

	header := container.NewBorder(nil, nil, nil, searchWrap,
		sectionTitle("Önizleme", "İşaretini kaldırdığın dosyalar yerinde kalır."))

	gs.previewResultsBox = container.NewVBox()
	gs.refreshPreviewResultsBox()
	scroll := container.NewVScroll(gs.previewResultsBox)

	content := container.NewBorder(header, gs.buildPreviewBottomBar(), nil, nil, scroll)
	return pad(24, 24, 28, 28, content)
}

// refreshPreviewResultsBox: arama kutusuna yazıldıkça, sayfanın geri
// kalanını (ve en önemlisi arama kutusunun kendisini/odağını) yeniden
// kurmadan sadece sonuç listesini günceller.
func (gs *guiState) refreshPreviewResultsBox() {
	if gs.previewResultsBox == nil {
		return
	}
	groups := gs.filteredPreviewGroups()
	objs := make([]fyne.CanvasObject, 0, len(groups)*2)
	if len(groups) == 0 {
		objs = append(objs, widget.NewLabel("Aramayla eşleşen dosya yok."))
	}
	for _, fg := range groups {
		objs = append(objs, gs.buildPreviewGroupHeader(fg))
		if gs.previewExpanded[fg.group.Category] {
			for _, item := range fg.items {
				objs = append(objs, gs.buildPreviewFileRow(item))
			}
		}
	}
	gs.previewResultsBox.Objects = objs
	gs.previewResultsBox.Refresh()
}

// filteredGroup: arama filtresinden sonra bir kategoriye ait görünür öğeler.
type filteredGroup struct {
	group categoryGroup
	items []*PlanItem
	size  int64
}

func (gs *guiState) filteredPreviewGroups() []filteredGroup {
	needle := strings.ToLower(strings.TrimSpace(gs.searchText))
	var out []filteredGroup
	for _, g := range groupPlanByCategory(gs.plan) {
		var items []*PlanItem
		var size int64
		for _, item := range g.Items {
			if needle != "" && !strings.Contains(strings.ToLower(item.RelPath), needle) {
				continue
			}
			items = append(items, item)
			size += item.Size
		}
		if len(items) == 0 {
			continue
		}
		out = append(out, filteredGroup{group: g, items: items, size: size})
	}
	return out
}

// buildPreviewGroupHeader: bir kategori grubunun başlık satırı — açma/
// kapama, tümünü seç onay kutusu, ikon, ad, dosya/boyut özeti ve hedef.
func (gs *guiState) buildPreviewGroupHeader(fg filteredGroup) fyne.CanvasObject {
	cat := fg.group.Category
	expanded := gs.previewExpanded[cat]
	dark := isDarkNow(gs)

	arrowIcon := theme.MenuDropUpIcon()
	if expanded {
		arrowIcon = theme.MenuDropDownIcon()
	}
	arrowImg := canvas.NewImageFromResource(arrowIcon)
	arrowImg.FillMode = canvas.ImageFillContain
	arrowImg.SetMinSize(fyne.NewSize(14, 14))

	allChecked := true
	for _, item := range fg.items {
		if !item.Include {
			allChecked = false
			break
		}
	}
	items := fg.items
	selectAll := widget.NewCheck("", func(v bool) {
		for _, item := range items {
			item.Include = v
		}
		gs.refreshShell()
	})
	selectAll.SetChecked(allChecked)

	sq := iconSquare(categoryIcon(cat), categoryIconTint(cat, dark), 26, 7, 14)

	name := newBoldText(categoryDisplayName(cat), 14)
	sub := newMutedText(fmt.Sprintf("%s · %s", fileCountText(len(fg.items)), formatSize(fg.size)), 12)
	nameCol := container.NewVBox(name, sub)

	left := container.NewHBox(arrowImg, selectAll, sq, nameCol)

	dest := canvas.NewText("→ "+cat+"/", themeColor(theme.ColorNamePlaceHolder))
	dest.TextStyle = fyne.TextStyle{Monospace: true}
	dest.TextSize = 12

	headerContent := pad(0, 0, 10, 10, container.NewBorder(nil, nil, left, dest))

	bg := canvas.NewRectangle(themeColor(theme.ColorNameHeaderBackground))
	bg.SetMinSize(fyne.NewSize(1, 44))
	visual := container.NewStack(bg, headerContent)

	return newTappableArea(visual, func() {
		gs.previewExpanded[cat] = !expanded
		gs.refreshShell()
	})
}

// buildPreviewFileRow: tek bir dosya satırı (işaret, ad, boyut, hedef).
func (gs *guiState) buildPreviewFileRow(item *PlanItem) fyne.CanvasObject {
	chk := widget.NewCheck("", func(v bool) {
		item.Include = v
		gs.refreshShell()
	})
	chk.SetChecked(item.Include)

	nameColor := themeColor(theme.ColorNameForeground)
	if !item.Include {
		nameColor = themeColor(theme.ColorNamePlaceHolder)
	}
	name := canvas.NewText(filepath.Base(item.RelPath), nameColor)
	name.TextSize = 13

	size := canvas.NewText(formatSize(item.Size), themeColor(theme.ColorNamePlaceHolder))
	size.TextSize = 12

	destStr := item.Category + "/"
	destColor := themeColor(theme.ColorNamePlaceHolder)
	if !item.Include {
		destStr = "yerinde kalır"
		destColor = themeColor(theme.ColorNameWarning)
	}
	dest := canvas.NewText(destStr, destColor)
	dest.TextStyle = fyne.TextStyle{Monospace: true}
	dest.TextSize = 12

	right := container.NewHBox(size, dest)
	row := container.NewBorder(nil, nil, chk, right, name)
	indented := pad(6, 6, 42, 10, row)

	line := canvas.NewRectangle(themeColor(theme.ColorNameSeparator))
	line.SetMinSize(fyne.NewSize(1, 1))

	return container.NewVBox(line, indented)
}

// buildPreviewBottomBar: seçili dosya/boyut özeti ve "Geri"/"Taşı" düğmeleri.
func (gs *guiState) buildPreviewBottomBar() fyne.CanvasObject {
	var selected int
	var size int64
	for _, item := range gs.plan {
		if item.Include {
			selected++
			size += item.Size
		}
	}
	title := newBoldText(fmt.Sprintf("%d / %d dosya seçili · %s", selected, len(gs.plan), formatSize(size)), 14)
	subtitle := newMutedText("Aynı isimde dosya varsa sonuna (2) eklenir; hiçbir şey silinmez.", 12)
	left := container.NewVBox(title, subtitle)

	backBtn := widget.NewButton("Geri", func() {
		gs.editView = "scan"
		gs.refreshShell()
	})

	moveBtn := widget.NewButtonWithIcon(fmt.Sprintf("Taşı (%d)", selected), theme.NavigateNextIcon(), func() {
		gs.startMove()
	})
	moveBtn.Importance = widget.HighImportance
	if selected == 0 {
		moveBtn.Disable()
	}

	buttons := container.NewHBox(backBtn, moveBtn)
	bar := container.NewBorder(nil, nil, left, buttons)
	return pad(16, 0, 0, 0, bar)
}
