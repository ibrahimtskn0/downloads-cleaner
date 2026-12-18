package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// showHistoryDialog: geçmiş taşıma çalıştırmalarını (en yeni en üstte)
// listeler ve en son çalıştırmayı geri alma imkânı sunar.
func (gs *guiState) showHistoryDialog() {
	batches, err := loadHistory()
	if err != nil {
		dialog.ShowError(err, gs.win)
		return
	}

	box := container.NewVBox()
	if len(batches) == 0 {
		box.Add(widget.NewLabel("Henüz kayıtlı bir taşıma işlemi yok."))
	} else {
		for i := len(batches) - 1; i >= 0; i-- {
			b := batches[i]
			text := fmt.Sprintf("%s — %s — %d dosya", b.Time.Format("2006-01-02 15:04:05"), b.Root, len(b.Entries))
			box.Add(widget.NewLabel(text))
		}
	}

	scroll := container.NewVScroll(box)
	scroll.SetMinSize(fyne.NewSize(480, 320))

	var d dialog.Dialog
	undoBtn := widget.NewButton("Son İşlemi Geri Al", func() {
		gs.onUndo()
		d.Hide()
	})
	content := container.NewBorder(nil, undoBtn, nil, nil, scroll)

	d = dialog.NewCustom("Geçmiş", "Kapat", content, gs.win)
	d.Resize(fyne.NewSize(520, 420))
	d.Show()
}
