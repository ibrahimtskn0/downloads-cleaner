package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Bu dosya "Geçmiş" (Sayfa 06) sayfasını oluşturur: en son taşıma
// çalıştırmalarının listesi, her biri için (geri alınmamışsa) "Geri al".
//
// NOT: HistoryEntry yalnızca kaynak/hedef tam yolunu tutuyor; "kaç dosya
// yeniden adlandırıldı" bilgisi kaydedilmiyor, bu yüzden alt başlıkta
// gösterilmiyor. Kategori özeti ise hedef yoldan (ilk klasör adından)
// güvenilir biçimde çıkarılabiliyor.
func (gs *guiState) buildHistoryPage() fyne.CanvasObject {
	header := sectionTitle("Geçmiş", fmt.Sprintf("Son %d taşıma, otomatik olanlar dahil.", maxHistoryBatches))
	openBtn := widget.NewButton("Kayıt dosyasını aç", func() { openFolder(".") })
	headerRow := container.NewBorder(nil, nil, nil, openBtn, header)

	batches, err := loadHistory()
	if err != nil {
		return pad(24, 24, 28, 28, container.NewVBox(headerRow, widget.NewLabel("Geçmiş okunamadı: "+err.Error())))
	}

	rows := container.NewVBox()
	if len(batches) == 0 {
		rows.Add(widget.NewLabel("Henüz kayıtlı bir taşıma işlemi yok."))
	} else {
		for i := len(batches) - 1; i >= 0; i-- {
			rows.Add(gs.buildHistoryRow(batches, i))
			if i > 0 {
				rows.Add(divider())
			}
		}
	}

	note := newMutedText("Geri al, dosyaları eski yerine ve eski adına döndürür. Bu arada silinen ya da yeniden taşınan dosyalar atlanır ve listede gösterilir.", 12)

	body := container.NewVBox(headerRow, card(rows), note)
	return pad(24, 24, 28, 28, container.NewVScroll(body))
}

// buildHistoryRow: tek bir geçmiş kaydının satırı.
func (gs *guiState) buildHistoryRow(batches []HistoryBatch, idx int) fyne.CanvasObject {
	b := batches[idx]
	dark := isDarkNow(gs)

	var iconRes fyne.Resource
	var tint = themeColor(theme.ColorNameHeaderBackground)
	var title string
	switch {
	case b.Undone:
		iconRes = theme.NewColoredResource(theme.ContentUndoIcon(), theme.ColorNamePlaceHolder)
		title = fmt.Sprintf("%s taşındı", fileCountText(len(b.Entries)))
	case b.Source == historySourceAuto:
		iconRes = theme.NewColoredResource(theme.ViewRefreshIcon(), theme.ColorNamePrimary)
		tint = themeColor(theme.ColorNameHover)
		title = "Otomatik taşıma"
	default:
		iconRes = theme.NewColoredResource(theme.ConfirmIcon(), theme.ColorNameSuccess)
		tint = successTintColor(dark)
		title = fmt.Sprintf("%s taşındı", fileCountText(len(b.Entries)))
	}
	sq := iconSquare(iconRes, tint, 40, 10, 20)

	var subtitle string
	if b.Source == historySourceAuto {
		subtitle = categorySummaryText(batchCategoryCounts(b))
	} else {
		subtitle = fmt.Sprintf("%s · %s", b.Root, formatSize(batchTotalSize(b)))
	}

	titleText := newBoldText(title, 14)
	subtitleText := newMutedText(subtitle, 12)
	middle := container.NewVBox(titleText, subtitleText)

	ts := newMutedText(formatHistoryTime(b.Time), 13)

	var trailing fyne.CanvasObject
	if b.Undone {
		trailing = newMutedText("Geri alındı", 13)
	} else {
		trailing = widget.NewButton("Geri al", func() { gs.undoHistoryBatch(idx) })
	}

	right := container.NewHBox(ts, trailing)
	row := container.NewBorder(nil, nil, sq, right, pad(0, 0, 12, 12, container.New(&vCenterLayout{}, middle)))
	return pad(10, 10, 4, 4, row)
}

// batchCategoryCounts: bir HistoryBatch'in hedef yollarındaki ilk klasör
// adından (kategori) kaç dosya taşındığını çıkarır.
func batchCategoryCounts(b HistoryBatch) map[string]int {
	counts := map[string]int{}
	for _, e := range b.Entries {
		rel, err := filepath.Rel(b.Root, e.Dest)
		if err != nil {
			continue
		}
		parts := strings.Split(filepath.ToSlash(rel), "/")
		if len(parts) == 0 {
			continue
		}
		counts[parts[0]]++
	}
	return counts
}

// batchTotalSize: bir HistoryBatch'teki dosyaların (hâlâ hedefte duruyorsa)
// toplam boyutu; en iyi çaba ile hesaplanır, taşınan/silinen dosyalar atlanır.
func batchTotalSize(b HistoryBatch) int64 {
	var total int64
	for _, e := range b.Entries {
		if info, err := os.Stat(e.Dest); err == nil {
			total += info.Size()
		}
	}
	return total
}

func formatHistoryTime(t time.Time) string {
	return t.Format("02.01.2006 15:04")
}
