package main

import (
	"os"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

// showSettingsDialog: tema, varsayılan klasör, dokunulmayacak uzantılar,
// Windows'ta otomatik başlatma ve otomatik izleme ayarlarını düzenleyen
// diyaloğu açar.
func (gs *guiState) showSettingsDialog() {
	themeOptions := []string{"Sistem", "Açık", "Koyu"}
	themeRadio := widget.NewRadioGroup(themeOptions, nil)
	switch gs.settings.Theme {
	case "light":
		themeRadio.SetSelected("Açık")
	case "dark":
		themeRadio.SetSelected("Koyu")
	default:
		themeRadio.SetSelected("Sistem")
	}

	defaultDirEntry := widget.NewEntry()
	defaultDirEntry.SetText(gs.settings.DefaultDir)
	pickDefaultDir := widget.NewButton("Seç", func() {
		d := dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil || uri == nil {
				return
			}
			defaultDirEntry.SetText(uri.Path())
		}, gs.win)
		if home, err := os.UserHomeDir(); err == nil {
			if l, err := storage.ListerForURI(storage.NewFileURI(home)); err == nil {
				d.SetLocation(l)
			}
		}
		d.Show()
	})
	defaultDirRow := container.NewBorder(nil, nil, nil, pickDefaultDir, defaultDirEntry)

	extraExtsEntry := widget.NewEntry()
	extraExtsEntry.SetText(strings.Join(gs.settings.ExtraSkipExts, ", "))
	extraExtsEntry.SetPlaceHolder("örn: .ini, .log")

	startWithWindowsCheck := widget.NewCheck("Windows açılışında otomatik başlat", nil)
	startWithWindowsCheck.SetChecked(gs.settings.StartWithWindows)

	autoWatchCheck := widget.NewCheck("Klasörü otomatik izle ve yeni dosyaları otomatik taşı", nil)
	autoWatchCheck.SetChecked(gs.settings.AutoWatch)

	form := widget.NewForm(
		widget.NewFormItem("Tema", themeRadio),
		widget.NewFormItem("Varsayılan klasör", defaultDirRow),
		widget.NewFormItem("Dokunulmayacak uzantılar", extraExtsEntry),
		widget.NewFormItem("", startWithWindowsCheck),
		widget.NewFormItem("", autoWatchCheck),
	)

	d := dialog.NewCustomConfirm("Ayarlar", "Kaydet", "İptal", form, func(ok bool) {
		if !ok {
			return
		}

		switch themeRadio.Selected {
		case "Açık":
			gs.settings.Theme = "light"
		case "Koyu":
			gs.settings.Theme = "dark"
		default:
			gs.settings.Theme = "system"
		}
		gs.settings.DefaultDir = defaultDirEntry.Text
		gs.settings.ExtraSkipExts = splitAndTrim(extraExtsEntry.Text)
		gs.settings.StartWithWindows = startWithWindowsCheck.Checked
		gs.settings.AutoWatch = autoWatchCheck.Checked
		gs.settings.IncludeSubdirs = gs.chkSub.Checked
		gs.settings.PreserveStructure = gs.chkPreserve.Checked

		if err := saveSettings(gs.settings); err != nil {
			dialog.ShowError(err, gs.win)
		}

		applyThemeSetting(gs.app, gs.settings.Theme)

		if err := setStartWithWindows(gs.settings.StartWithWindows); err != nil {
			gs.appendLog("[UYARI] Otomatik başlatma ayarlanamadı: " + err.Error())
		}

		if gs.settings.AutoWatch {
			gs.startWatching()
		} else {
			gs.stopWatching()
		}
	}, gs.win)
	d.Resize(fyne.NewSize(480, 360))
	d.Show()
}

// splitAndTrim: "a, b,, c" gibi virgülle ayrılmış bir dizeyi boş
// girdileri atlayarak bir dilime çevirir.
func splitAndTrim(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
