package main

import (
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Bu dosya "Klasör bulunamadı" (Dialog 07) iletişim kutusunu oluşturur:
// kayıtlı varsayılan klasör artık yoksa veya taşınmışsa gösterilir.
func (gs *guiState) showFolderNotFoundDialog(missingPath string) {
	icon := iconSquare(theme.NewColoredResource(theme.WarningIcon(), theme.ColorNameWarning), warningTintColor(isDarkNow(gs)), 44, 22, 22)

	title := newBoldText("Klasör bulunamadı", 18)
	msg := newMutedText("Kayıtlı klasör artık yok ya da taşınmış. Hiçbir dosyaya dokunulmadı.", 14)

	pathBox := cardWithPadding(10, newMonoText(missingPath, 13))

	var d *dialog.CustomDialog

	useDownloadsBtn := widget.NewButton("İndirilenler'i kullan", func() {
		d.Hide()
		home, err := os.UserHomeDir()
		if err != nil {
			return
		}
		candidate := home + string(os.PathSeparator) + "Downloads"
		if resolved, rerr := resolveDownloadsDir(candidate); rerr == nil {
			gs.folderPath = resolved
			gs.runScanAndRefresh()
		}
	})

	chooseBtn := widget.NewButtonWithIcon("Başka klasör seç", theme.FolderOpenIcon(), func() {
		d.Hide()
		gs.pickFolder()
	})
	chooseBtn.Importance = widget.HighImportance

	buttons := container.NewHBox(useDownloadsBtn, chooseBtn)

	body := container.NewVBox(
		container.NewCenter(icon),
		container.NewCenter(title),
		container.NewCenter(msg),
		pathBox,
		container.NewCenter(buttons),
	)

	d = dialog.NewCustomWithoutButtons("", padAll(24, body), gs.win)
	d.Resize(fyne.NewSize(440, 0))
	d.Show()
}
