package main

import (
	"encoding/json"
	"os"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// categoryRow: kategori düzenleyicide tek bir "uzantı -> klasör" satırını
// temsil eden alanlar.
type categoryRow struct {
	ext    *widget.Entry
	folder *widget.Entry
}

// showCategoryEditor: mevcut (varsayılan + categories.json) kategori
// eşleşmelerini düzenlenebilir bir liste olarak gösterir. Kaydedildiğinde
// categories.json dosyasına yazılır ve gs.cats güncellenir.
func (gs *guiState) showCategoryEditor() {
	rowsBox := container.NewVBox()
	var rows []*categoryRow

	addRow := func(ext, folder string) {
		extEntry := widget.NewEntry()
		extEntry.SetText(ext)
		extEntry.SetPlaceHolder(".uzanti")

		folderEntry := widget.NewEntry()
		folderEntry.SetText(folder)
		folderEntry.SetPlaceHolder("Klasör adı")

		row := &categoryRow{ext: extEntry, folder: folderEntry}
		rows = append(rows, row)

		var rowBox *fyne.Container
		removeBtn := widget.NewButton("Sil", func() {
			for i, r := range rows {
				if r == row {
					rows = append(rows[:i], rows[i+1:]...)
					break
				}
			}
			rowsBox.Remove(rowBox)
		})
		rowBox = container.NewBorder(nil, nil, nil, removeBtn, container.NewGridWithColumns(2, extEntry, folderEntry))
		rowsBox.Add(rowBox)
	}

	// Mevcut (varsayılan + dosyadan birleştirilmiş) kategorileri, uzantıya
	// göre sıralı biçimde satır olarak ekle.
	exts := make([]string, 0, len(gs.cats))
	for ext := range gs.cats {
		exts = append(exts, ext)
	}
	sort.Strings(exts)
	for _, ext := range exts {
		addRow(ext, gs.cats[ext])
	}

	btnAdd := widget.NewButton("Yeni Uzantı Ekle", func() {
		addRow("", "")
	})

	scroll := container.NewVScroll(rowsBox)
	scroll.SetMinSize(fyne.NewSize(420, 360))
	content := container.NewBorder(nil, btnAdd, nil, nil, scroll)

	d := dialog.NewCustomConfirm("Kategoriler", "Kaydet", "İptal", content, func(ok bool) {
		if !ok {
			return
		}
		newCats := Categories{}
		for _, r := range rows {
			ext := strings.ToLower(strings.TrimSpace(r.ext.Text))
			folder := strings.TrimSpace(r.folder.Text)
			if ext == "" || folder == "" {
				continue
			}
			if !strings.HasPrefix(ext, ".") {
				ext = "." + ext
			}
			newCats[ext] = folder
		}
		if err := saveCategoriesFile("categories.json", newCats); err != nil {
			dialog.ShowError(err, gs.win)
			return
		}
		gs.cats = newCats
		gs.configPath = "categories.json"
		gs.appendLog("[INFO] Kategoriler güncellendi (categories.json).")
	}, gs.win)
	d.Resize(fyne.NewSize(480, 480))
	d.Show()
}

// saveCategoriesFile: verilen kategori eşleşmelerini JSON olarak diske
// yazar.
func saveCategoriesFile(path string, cats Categories) error {
	b, err := json.MarshalIndent(cats, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0644)
}
