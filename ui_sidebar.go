package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

// Bu dosya, tasarımdaki sabit sol menüyü (220px, üstte logo, altında 4
// sayfa, en altta sürüm bilgisi) oluşturur.

// sidebarNavItem: sol menüdeki tek bir sayfa girişi.
type sidebarNavItem struct {
	id    string
	label string
	icon  fyne.Resource
}

// sidebarNavItemList: theme.GridIcon() gibi fonksiyonlar bir Fyne app'in
// başlamış olmasını istediğinden, bunu paket yüklenirken çalışacak bir
// package-level var yerine, ilk gerçek kullanımda (pencere kurulurken)
// çağrılan bir fonksiyona taşıyoruz (bkz. theme.go'daki categoryStyles()
// ile aynı gerekçe).
func sidebarNavItemList() []sidebarNavItem {
	return []sidebarNavItem{
		{id: "edit", label: "Düzenle", icon: theme.GridIcon()},
		{id: "categories", label: "Kategoriler", icon: theme.ColorPaletteIcon()},
		{id: "history", label: "Geçmiş", icon: theme.HistoryIcon()},
		{id: "settings", label: "Ayarlar", icon: theme.SettingsIcon()},
	}
}

// buildSidebar: sol menüyü oluşturur. "Düzenle" sayfası, Önizleme/Sonuç
// alt görünümlerindeyken de seçili gösterilir (tasarımda menü değişmiyor).
func (gs *guiState) buildSidebar() fyne.CanvasObject {
	logoSquare := iconSquare(theme.FolderIcon(), themeColor(theme.ColorNamePrimary), 34, 9, 18)
	title := canvas.NewText("Downloads", themeColor(theme.ColorNameForeground))
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.TextSize = 14
	subtitle := canvas.NewText("Cleaner", themeColor(theme.ColorNamePlaceHolder))
	subtitle.TextSize = 12
	logoText := container.NewVBox(title, subtitle)
	logoRow := container.NewBorder(nil, nil, logoSquare, nil, pad(0, 0, 10, 0, container.New(&vCenterLayout{}, logoText)))

	navBox := container.NewVBox()
	for _, item := range sidebarNavItemList() {
		item := item
		selected := gs.page == item.id
		row := navRow(item.icon, item.label, "", selected, 40)
		navBox.Add(newTappableArea(row, func() { gs.setPage(item.id) }))
	}

	version := canvas.NewText("v2.0 · Go + Fyne", themeColor(theme.ColorNamePlaceHolder))
	version.TextSize = 11

	top := container.NewVBox(logoRow, padAll(6, canvas.NewRectangle(color.Transparent)), navBox)
	content := container.NewBorder(top, version, nil, nil)

	inner := pad(14, 14, 14, 14, content)

	bg := canvas.NewRectangle(themeColor(theme.ColorNameButton))
	border := canvas.NewRectangle(themeColor(theme.ColorNameInputBorder))
	border.SetMinSize(fyne.NewSize(1, 1))
	sideBorder := container.NewBorder(nil, nil, nil, border)

	sidebar := container.NewStack(bg, sideBorder, inner)

	wrapper := container.New(&fixedWidthLayout{width: 220}, sidebar)
	return wrapper
}

// fixedWidthLayout: tek bir alt objeyi sabit bir genişliğe, yüksekliği
// kapsayıcıya göre serbest bırakarak zorlar (sol menünün 220px sabit
// genişliği için).
type fixedWidthLayout struct {
	width float32
}

func (l *fixedWidthLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var h float32
	for _, o := range objects {
		if mh := o.MinSize().Height; mh > h {
			h = mh
		}
	}
	return fyne.NewSize(l.width, h)
}

func (l *fixedWidthLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objects {
		o.Resize(fyne.NewSize(l.width, size.Height))
		o.Move(fyne.NewPos(0, 0))
	}
}
