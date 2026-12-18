package main

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Bu dosya "Sonuç" (Sayfa 03) sayfasını oluşturur: taşıma devam ederken
// ilerleme çubuğu, bittiğinde özet istatistikler, yeniden adlandırılanlar
// ve "Geri al" / "Klasörü aç" / "Bitti".
func (gs *guiState) buildResultPage() fyne.CanvasObject {
	if gs.resultMoving {
		return gs.buildResultInProgress()
	}
	if gs.lastResult == nil {
		gs.editView = "scan"
		return gs.buildScanPage()
	}
	return gs.buildResultFinished(gs.lastResult)
}

func (gs *guiState) buildResultInProgress() fyne.CanvasObject {
	header := sectionTitle("Taşınıyor", "Dosyalar kategorilerine göre taşınıyor, lütfen bekleyin.")

	gs.resultProgressBar = widget.NewProgressBar()
	gs.resultCurrentFileLabel = widget.NewLabel("")

	body := card(container.NewVBox(gs.resultProgressBar, gs.resultCurrentFileLabel))
	content := container.NewVBox(header, body)
	return pad(24, 24, 28, 28, content)
}

func (gs *guiState) buildResultFinished(r *moveResult) fyne.CanvasObject {
	iconSq := iconSquare(theme.NewColoredResource(theme.ConfirmIcon(), theme.ColorNameSuccess), successTintColor(isDarkNow(gs)), 44, 22, 22)

	when := r.Started.Format("15:04")
	titleRow := container.NewBorder(nil, nil, iconSq, nil, pad(0, 0, 10, 0, container.New(&vCenterLayout{},
		container.NewVBox(
			newBoldText("Taşıma tamamlandı", 16),
			newMutedText(fmt.Sprintf("%s · bugün %s", r.Root, when), 12),
		))))

	statsRow := container.NewBorder(nil, nil, nil, newMutedText(fmt.Sprintf("%s · %s", formatSize(r.MovedSize), formatDuration(r.Duration)), 13),
		newBoldText(fmt.Sprintf("%d / %d dosya taşındı", r.Moved, r.Total), 14))

	summaryCard := card(statsRow)

	statGrid := container.NewGridWithColumns(4,
		buildStatCard(fmt.Sprintf("%d", r.Moved), "Taşındı", theme.ColorNameSuccess),
		buildStatCard(fmt.Sprintf("%d", r.Skipped), "Atlandı (yarım,gizli)", theme.ColorNameWarning),
		buildStatCard(fmt.Sprintf("%d", len(r.Renamed)), "Yeniden adlandırıldı", theme.ColorNamePrimary),
		buildStatCard(fmt.Sprintf("%d", r.Errors), "Hata", theme.ColorNameForeground),
	)

	blocks := []fyne.CanvasObject{titleRow, summaryCard, statGrid}

	if len(r.Renamed) > 0 {
		renameRows := container.NewVBox()
		for _, ren := range r.Renamed {
			line := canvas.NewText(ren.RelOriginal+" → ", themeColor(theme.ColorNameForeground))
			line.TextStyle = fyne.TextStyle{Monospace: true}
			line.TextSize = 13
			newName := canvas.NewText(ren.RelFinal, themeColor(theme.ColorNamePrimary))
			newName.TextStyle = fyne.TextStyle{Monospace: true}
			newName.TextSize = 13
			renameRows.Add(container.NewHBox(line, newName))
		}
		blocks = append(blocks, card(container.NewVBox(newBoldText("Aynı isim olduğu için yeniden adlandırılanlar", 13), renameRows)))
	}

	blocks = append(blocks, gs.buildResultLogRow())

	body := container.NewVBox(blocks...)
	scroll := container.NewVScroll(body)

	content := container.NewBorder(nil, gs.buildResultBottomBar(r), nil, nil, scroll)
	return pad(24, 24, 28, 28, content)
}

func buildStatCard(value, label string, colorName fyne.ThemeColorName) fyne.CanvasObject {
	v := canvas.NewText(value, themeColor(colorName))
	v.TextStyle = fyne.TextStyle{Bold: true}
	v.TextSize = 26
	l := newMutedText(label, 13)
	return card(container.NewVBox(v, l))
}

// formatDuration: "4 saniye" / "1 dakika 12 saniye" gibi basit bir süre metni.
func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	if d < time.Minute {
		return fmt.Sprintf("%d saniye", int(d.Seconds()))
	}
	m := int(d.Minutes())
	s := int(d.Seconds()) - m*60
	if s == 0 {
		return fmt.Sprintf("%d dakika", m)
	}
	return fmt.Sprintf("%d dakika %d saniye", m, s)
}

// buildResultLogRow: genişleyebilir "Ayrıntılı kayıt" satırı (gs.logBuf'ın
// son N satırını salt okunur gösterir).
func (gs *guiState) buildResultLogRow() fyne.CanvasObject {
	n := len(gs.logBuf)
	label := newBoldText(fmt.Sprintf("Ayrıntılı kayıt (%d satır)", n), 13)
	toggle := newTappableArea(
		card(container.NewBorder(nil, nil, label, newMutedText(guiLogFilePath(), 12))),
		func() {
			logText := strings.Join(gs.logBuf, "\n")
			area := widget.NewMultiLineEntry()
			area.SetText(logText)
			area.Disable()
			d := dialog.NewCustom("Ayrıntılı kayıt", "Kapat", container.NewVScroll(area), gs.win)
			d.Resize(fyne.NewSize(640, 420))
			d.Show()
		},
	)
	return toggle
}

// buildResultBottomBar: "Geri al", "Klasörü aç" ve "Bitti" düğmeleri.
func (gs *guiState) buildResultBottomBar(r *moveResult) fyne.CanvasObject {
	note := newMutedText(fmt.Sprintf("Geri al, bu işlemdeki %d dosyayı eski yerine ve eski adına döndürür.", r.Moved), 12)

	undoBtn := widget.NewButton("Geri al", func() {
		dialog.ShowConfirm("Geri al", "Bu taşıma işlemini geri almak istiyor musun?", func(ok bool) {
			if !ok {
				return
			}
			gs.onUndo()
		}, gs.win)
	})

	openBtn := widget.NewButton("Klasörü aç", func() { openFolder(r.Root) })

	doneBtn := widget.NewButtonWithIcon("Bitti", theme.ConfirmIcon(), func() {
		gs.lastResult = nil
		gs.editView = "scan"
		gs.runScanAndRefresh()
	})
	doneBtn.Importance = widget.HighImportance

	buttons := container.NewHBox(undoBtn, openBtn, doneBtn)
	bar := container.NewBorder(nil, nil, note, buttons)
	return pad(16, 0, 0, 0, bar)
}

// openFolder: Windows gezgininde verilen klasörü açar.
func openFolder(path string) {
	_ = exec.Command("explorer", path).Start()
}
