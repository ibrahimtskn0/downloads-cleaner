package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// buildSettingsPage: Sayfa 05 "Ayarlar". Tasarımdaki gibi bu sayfada Kaydet/
// İptal yok — her değişiklik anında kaydedilir ve gerekiyorsa ilgili
// davranışı (izleme, otomatik başlatma, tema) hemen uygular.
func (gs *guiState) buildSettingsPage() fyne.CanvasObject {
	header := sectionTitle("Ayarlar", "Değişiklikler hemen kaydedilir.")

	left := container.NewVBox(gs.buildAutomationCard(), gs.buildThemeCard())
	right := container.NewVBox(gs.buildScanSettingsCard(), gs.buildHistorySettingsCard())

	cols := container.NewGridWithColumns(2, left, right)
	body := container.NewVBox(header, cols)
	return pad(24, 24, 28, 28, container.NewVScroll(body))
}

// applySettingsChange: ayarları kaydeder ve sayfayı yeniden kurar (yeni
// anahtar değerlerini göstermek için).
func (gs *guiState) applySettingsChange() {
	if err := saveSettings(gs.settings); err != nil {
		gs.appendLog("[UYARI] Ayarlar kaydedilemedi: " + err.Error())
	}
	gs.refreshShell()
}

func (gs *guiState) buildAutomationCard() fyne.CanvasObject {
	titleRow := container.NewHBox(newBoldText("Otomatik çalışma", 15), newBadge("Yeni"))

	startRow := gs.buildToggleRow("Windows açılınca başlat",
		"Pencere açılmaz, sistem tepsisinde arka planda çalışır.",
		gs.settings.StartWithWindows, func(v bool) {
			gs.settings.StartWithWindows = v
			if err := setStartWithWindows(v); err != nil {
				gs.appendLog("[UYARI] Otomatik başlatma ayarlanamadı: " + err.Error())
			}
			gs.applySettingsChange()
		})

	autoMoveRow := gs.buildToggleRow("Yeni dosyaları otomatik taşı",
		"Klasöre gelen dosya, inmesi bitince kendi kategorisine taşınır.",
		gs.settings.AutoWatch, func(v bool) {
			gs.settings.AutoWatch = v
			if v {
				gs.folderPath = resolveOrDefault(gs.folderPath, gs.settings.DefaultDir)
				gs.startWatching()
			} else {
				gs.stopWatching()
			}
			gs.applySettingsChange()
		})

	delayOptions := make([]string, len(watchDelayOptions))
	for i, s := range watchDelayOptions {
		delayOptions[i] = watchDelayLabel(s)
	}
	delaySelect := widget.NewSelect(delayOptions, func(s string) {
		gs.settings.WatchDelaySeconds = parseWatchDelayLabel(s)
		gs.applySettingsChange()
	})
	delaySelect.SetSelected(watchDelayLabel(gs.settings.WatchDelaySeconds))

	notifyCheck := widget.NewCheck("Taşıyınca bildirim göster", func(v bool) {
		gs.settings.NotifyOnMove = v
		gs.applySettingsChange()
	})
	notifyCheck.SetChecked(gs.settings.NotifyOnMove)

	topLevelCheck := widget.NewCheck("Sadece en üst klasörü izle", func(v bool) {
		gs.settings.WatchTopLevelOnly = v
		if gs.watcher != nil {
			gs.stopWatching()
			gs.startWatching()
		}
		gs.applySettingsChange()
	})
	topLevelCheck.SetChecked(gs.settings.WatchTopLevelOnly)

	indented := pad(0, 0, 10, 0, container.NewVBox(
		container.NewBorder(nil, nil, newMutedText("Dosyayı taşımadan önce bekle", 13), delaySelect),
		notifyCheck,
		topLevelCheck,
	))

	info := card(newMutedText("Otomatik taşınanlar da Geçmiş'e yazılır ve geri alınabilir. Yarım inenler hiç taşınmaz.", 12))

	return card(container.NewVBox(titleRow, startRow, autoMoveRow, indented, info))
}

// buildToggleRow: başlık/alt açıklama ve sağda özel açma-kapama anahtarı
// olan bir ayar satırı.
func (gs *guiState) buildToggleRow(title, subtitle string, checked bool, onChanged func(bool)) fyne.CanvasObject {
	left := container.NewVBox(newBoldText(title, 14), newMutedText(subtitle, 12))
	sw := newToggleSwitch(checked, onChanged)
	return container.NewBorder(nil, nil, nil, sw, left)
}

func (gs *guiState) buildThemeCard() fyne.CanvasObject {
	options := []pillOption{{Value: "light", Label: "Açık"}, {Value: "dark", Label: "Koyu"}, {Value: "system", Label: "Sistem"}}
	selector := newPillSelector(options, gs.settings.Theme, func(v string) {
		gs.settings.Theme = v
		applyThemeSetting(gs.app, v)
		gs.applySettingsChange()
	})
	row := container.NewBorder(nil, nil, newBoldText("Tema", 15), selector)
	return card(row)
}

func (gs *guiState) buildScanSettingsCard() fyne.CanvasObject {
	pathEntry := widget.NewEntry()
	pathEntry.SetText(gs.settings.DefaultDir)
	pathEntry.Disable()
	changeBtn := widget.NewButton("Değiştir", func() {
		d := dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil || uri == nil {
				return
			}
			gs.settings.DefaultDir = uri.Path()
			gs.folderPath = uri.Path()
			gs.applySettingsChange()
		}, gs.win)
		if home, herr := os.UserHomeDir(); herr == nil {
			if l, lerr := storage.ListerForURI(storage.NewFileURI(home)); lerr == nil {
				d.SetLocation(l)
			}
		}
		d.Show()
	})
	pathRow := container.NewBorder(nil, nil, newMutedText("İzlenen ve varsayılan klasör", 12), changeBtn, newMonoText(gs.settings.DefaultDir, 13))

	autoScanCheck := widget.NewCheck("Açılışta otomatik tara", func(v bool) {
		gs.settings.AutoScanOnStartup = v
		gs.applySettingsChange()
	})
	autoScanCheck.SetChecked(gs.settings.AutoScanOnStartup)

	subdirsCheck := widget.NewCheck("Alt klasörleri de tara", func(v bool) {
		gs.settings.IncludeSubdirs = v
		gs.applySettingsChange()
	})
	subdirsCheck.SetChecked(gs.settings.IncludeSubdirs)

	hiddenCheck := widget.NewCheck("Gizli dosyaları atla", func(v bool) {
		gs.settings.SkipHidden = v
		gs.applySettingsChange()
	})
	hiddenCheck.SetChecked(gs.settings.SkipHidden)

	warnCheck := widget.NewCheck("Klasör bulunamazsa uyar", func(v bool) {
		gs.settings.WarnIfFolderMissing = v
		gs.applySettingsChange()
	})
	warnCheck.SetChecked(gs.settings.WarnIfFolderMissing)

	extraChips := container.NewHBox()
	for _, ext := range gs.settings.ExtraSkipExts {
		ext := ext
		extraChips.Add(newChip(ext, themeColor(theme.ColorNameWarning), themeColor(theme.ColorNameForegroundOnWarning), func() {
			gs.settings.ExtraSkipExts = removeString(gs.settings.ExtraSkipExts, ext)
			gs.applySettingsChange()
		}))
	}
	addExtBtn := widget.NewButton("+ Ekle", func() {
		gs.showAddExtensionDialog(func(ext string) {
			gs.settings.ExtraSkipExts = append(gs.settings.ExtraSkipExts, ext)
			gs.applySettingsChange()
		})
	})
	extraChips.Add(addExtBtn)

	body := container.NewVBox(
		newBoldText("Tarama", 15),
		pathRow,
		autoScanCheck, subdirsCheck, hiddenCheck, warnCheck,
		divider(),
		newBoldText("Hiç dokunulmayacak uzantılar", 13),
		extraChips,
	)
	return card(body)
}

func (gs *guiState) buildHistorySettingsCard() fyne.CanvasObject {
	logPath := widget.NewEntry()
	logPath.SetText(guiLogFilePath())
	logPath.Disable()
	openLogBtn := widget.NewButton("Aç", func() { openFolder(".") })
	logRow := container.NewBorder(nil, nil, nil, openLogBtn, newMonoText(guiLogFilePath(), 13))

	limitOptions := make([]string, len(historyLimitOptions))
	for i, n := range historyLimitOptions {
		limitOptions[i] = strconv.Itoa(n)
	}
	limitSelect := widget.NewSelect(limitOptions, func(s string) {
		n, err := strconv.Atoi(s)
		if err != nil {
			return
		}
		gs.settings.MaxHistoryBatches = n
		maxHistoryBatches = n
		gs.applySettingsChange()
	})
	limitSelect.SetSelected(strconv.Itoa(gs.settings.MaxHistoryBatches))
	limitRow := container.NewBorder(nil, nil, newMutedText("Geri alınabilir son işlem sayısı", 13), limitSelect)

	body := container.NewVBox(newBoldText("Kayıt ve geri alma", 15), logRow, limitRow)
	return card(body)
}

// showAddExtensionDialog: "ör. .rtf" girişiyle yeni bir uzantı eklemeyi
// ister; onAdd yalnızca geçerli (boş olmayan, noktayla başlayan) bir
// uzantı girildiğinde çağrılır.
func (gs *guiState) showAddExtensionDialog(onAdd func(string)) {
	entry := widget.NewEntry()
	entry.SetPlaceHolder("ör. .rtf")
	dialog.ShowCustomConfirm("Uzantı ekle", "Ekle", "İptal", entry, func(ok bool) {
		if !ok {
			return
		}
		ext := strings.ToLower(strings.TrimSpace(entry.Text))
		if ext == "" {
			return
		}
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		onAdd(ext)
	}, gs.win)
}

// newBadge: küçük "Yeni" gibi bir rozet (primaryTint zemin, birincil metin).
func newBadge(text string) fyne.CanvasObject {
	return newChip(text, themeColor(theme.ColorNameHover), themeColor(theme.ColorNamePrimary), nil)
}

func removeString(list []string, value string) []string {
	out := make([]string, 0, len(list))
	for _, v := range list {
		if v != value {
			out = append(out, v)
		}
	}
	return out
}

func resolveOrDefault(current, fallback string) string {
	if current != "" {
		return current
	}
	return fallback
}

func watchDelayLabel(seconds int) string {
	if seconds >= 60 {
		return fmt.Sprintf("%d dk", seconds/60)
	}
	return fmt.Sprintf("%d sn", seconds)
}

func parseWatchDelayLabel(label string) int {
	for _, s := range watchDelayOptions {
		if watchDelayLabel(s) == label {
			return s
		}
	}
	return 10
}
