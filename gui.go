package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// guiState: ana pencerenin ihtiyaç duyduğu, farklı geri çağrılar (buton
// tıklamaları, goroutine'ler) arasında paylaşılan durumu bir arada tutar.
// Fonksiyonlar arasında tek tek değişken taşımak yerine tek bir işaretçi
// dolaştırmayı kolaylaştırır.
type guiState struct {
	app fyne.App
	win fyne.Window

	settings   Settings
	cats       Categories
	configPath string

	root string
	plan []*PlanItem

	watcher   *Watcher
	watchRoot string

	trayMenu       *fyne.Menu
	trayStatusItem *fyne.MenuItem
	trayPauseItem  *fyne.MenuItem
	trayUndoItem   *fyne.MenuItem

	logBuf    []string
	logger    *log.Logger
	logCloser io.Closer

	dirEntry    *widget.Entry
	chkSub      *widget.Check
	chkPreserve *widget.Check
	previewArea *fyne.Container
	logLabel    *widget.Label
	status      *widget.Label
	btnUndo     *widget.Button
	btnPreview  *widget.Button
	btnRun      *widget.Button
	watchStatus *widget.Label
}

// startGUI: uygulamanın masaüstü arayüzünü oluşturur ve çalıştırır.
func startGUI() {
	// onUI()'nin "ana goroutine'de miyiz?" ayrımını doğru yapabilmesi için
	// bu, bir Fyne penceresi açılmadan/başka goroutine başlamadan önce,
	// en ilk satırda çağrılmalı.
	markMainGoroutine()

	a := app.NewWithID("com.feas.downloads-cleaner")
	// Tepsi menüsü varsayılan olarak bir simge ister; simge verilmezse
	// Fyne'ın "kırık görsel" simgesi (SVG) raster'a çevrilemediği için
	// hata loglar. Uygulamaya sabit bir simge atayarak bunu önlüyoruz.
	a.SetIcon(theme.FyneLogo())

	gs := &guiState{app: a}

	settings, err := loadSettings()
	if err != nil {
		settings = defaultSettings()
	}
	gs.settings = settings
	applyThemeSetting(a, settings.Theme)

	gs.configPath = defaultCategoriesPath()
	cats, catErr := readCategories(gs.configPath)
	gs.cats = cats

	logger, closer, logErr := openLogger(guiLogFilePath())
	if logErr == nil {
		gs.logger = logger
		gs.logCloser = closer
	}

	w := a.NewWindow("Downloads Cleaner")
	gs.win = w
	w.Resize(fyne.NewSize(960, 600))

	if catErr != nil && gs.configPath != "" {
		gs.appendLog("[UYARI] Kategori dosyası okunamadı, varsayılanlar kullanılıyor: " + catErr.Error())
	}

	content := gs.buildMainContent()
	w.SetContent(content)

	trayEnabled := setupTray(gs)

	// Varsayılan klasör ayarlanmışsa doldur; bulunamıyorsa kullanıcıyı
	// engelleyen bir diyalog değil, sessiz bir uyarı göster.
	if gs.settings.DefaultDir != "" {
		if resolved, err := resolveDownloadsDir(gs.settings.DefaultDir); err == nil {
			gs.dirEntry.SetText(resolved)
		} else {
			gs.status.SetText("Uyarı: kayıtlı varsayılan klasör bulunamadı, lütfen tekrar seçin.")
		}
	}

	if gs.settings.AutoWatch && gs.dirEntry.Text != "" {
		gs.startWatching()
	}

	if !trayEnabled {
		// Sistem tepsisi yoksa (ör. desteklenmeyen platform), pencere
		// kapatma düğmesi uygulamayı tamamen kapatır; tepsi varsa bu işi
		// zaten setupTray kendi içinde (gizleyerek) hallediyor.
		w.SetCloseIntercept(func() {
			gs.shutdown()
			w.Close()
		})
	}

	w.ShowAndRun()
	gs.shutdown()
}

func (gs *guiState) shutdown() {
	if gs.watcher != nil {
		gs.watcher.Stop()
	}
	if gs.logCloser != nil {
		gs.logCloser.Close()
	}
}

// defaultCategoriesPath: çalışma klasöründe categories.json varsa onun
// yolunu, yoksa boş dize (yalnızca kod içi varsayılanlar) döner.
func defaultCategoriesPath() string {
	if _, err := os.Stat("categories.json"); err == nil {
		return "categories.json"
	}
	return ""
}

// guiLogFilePath: GUI oturumunun log kayıtlarının yazıldığı dosya.
func guiLogFilePath() string {
	return "organizer.log"
}

func (gs *guiState) appendLog(line string) {
	ts := time.Now().Format("15:04:05")
	full := "[" + ts + "]" + line
	gs.logBuf = append(gs.logBuf, full)
	if gs.logger != nil {
		gs.logger.Println(line)
	}
	if gs.logLabel != nil {
		text := strings.Join(gs.logBuf, "\n")
		onUI(func() { gs.logLabel.SetText(text) })
	}
}

func (gs *guiState) buildMainContent() fyne.CanvasObject {
	gs.dirEntry = widget.NewEntry()
	gs.dirEntry.SetPlaceHolder(`Örn: C:\Users\user\Downloads`)

	btnPick := widget.NewButton("Klasör Seç", func() {
		d := dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil || uri == nil {
				return
			}
			gs.dirEntry.SetText(uri.Path())
		}, gs.win)

		if home, err := os.UserHomeDir(); err == nil {
			if l, err := storage.ListerForURI(storage.NewFileURI(home)); err == nil {
				d.SetLocation(l)
			}
		}
		d.Show()
	})

	gs.chkSub = widget.NewCheck("Alt klasörleri tarasın", nil)
	gs.chkSub.SetChecked(gs.settings.IncludeSubdirs)

	gs.chkPreserve = widget.NewCheck("Alt klasör yapısını koru", nil)
	gs.chkPreserve.SetChecked(gs.settings.PreserveStructure)

	btnSettings := widget.NewButton("Ayarlar", func() { gs.showSettingsDialog() })
	btnCategories := widget.NewButton("Kategoriler", func() { gs.showCategoryEditor() })
	btnHistory := widget.NewButton("Geçmiş", func() { gs.showHistoryDialog() })

	gs.previewArea = container.NewVBox(widget.NewLabel("Önizleme için bir klasör seçip \"Önizleme\" butonuna basın."))
	previewScroll := container.NewVScroll(gs.previewArea)

	gs.logLabel = widget.NewLabel("")
	gs.logLabel.Wrapping = fyne.TextWrapWord
	logScroll := container.NewVScroll(gs.logLabel)

	gs.status = widget.NewLabel("")
	gs.watchStatus = widget.NewLabel("")

	gs.btnPreview = widget.NewButton("Önizleme", func() { gs.onPreview() })
	gs.btnRun = widget.NewButton("Taşı", func() { gs.onRun() })
	gs.btnRun.Disable()

	gs.btnUndo = widget.NewButton("Son İşlemi Geri Al", func() { gs.onUndo() })
	gs.btnUndo.Disable()

	topRow := container.NewBorder(nil, nil, widget.NewLabel("Klasör:"), btnPick, gs.dirEntry)
	optsRow := container.NewHBox(gs.chkSub, gs.chkPreserve)
	toolsRow := container.NewHBox(btnSettings, btnCategories, btnHistory)
	actionsRow := container.NewHBox(gs.btnPreview, gs.btnRun, gs.btnUndo)

	left := container.NewVBox(topRow, optsRow, toolsRow, actionsRow, gs.status, gs.watchStatus)

	right := container.NewVSplit(previewScroll, logScroll)
	right.SetOffset(0.6)

	split := container.NewHSplit(left, right)
	split.Offset = 0.38
	return split
}

// onPreview: seçilen klasörü tarar, bir taşıma planı çıkarır ve kategoriye
// göre gruplanmış, her dosyanın hariç tutulabildiği bir önizleme gösterir.
func (gs *guiState) onPreview() {
	resolved, err := resolveDownloadsDir(gs.dirEntry.Text)
	if err != nil {
		dialog.ShowError(err, gs.win)
		return
	}
	gs.root = resolved
	managed := makeManagedSet(gs.cats)
	extraSkip := gs.settings.extraSkipSet()
	includeSub := gs.chkSub.Checked
	preserve := gs.chkPreserve.Checked

	gs.status.SetText("Önizleme hazırlanıyor...")
	gs.btnRun.Disable()
	gs.previewArea.Objects = []fyne.CanvasObject{widget.NewLabel("Taranıyor...")}
	gs.previewArea.Refresh()

	go func() {
		rawPlan, perr := buildPlan(resolved, includeSub, preserve, gs.cats, managed, extraSkip)
		if perr != nil {
			onUI(func() {
				gs.status.SetText("Hata: " + perr.Error())
			})
			return
		}

		plan := make([]*PlanItem, len(rawPlan))
		for i := range rawPlan {
			item := rawPlan[i]
			plan[i] = &item
		}
		gs.plan = plan

		onUI(func() {
			gs.renderPreview()
			gs.status.SetText(fmt.Sprintf("Toplam %d dosya bulundu.", len(plan)))
			gs.appendLog(fmt.Sprintf("[INFO] Toplam %d dosya bulundu.", len(plan)))
			if len(plan) > 0 {
				gs.btnRun.Enable()
			}
		})
	}()
}

// renderPreview: gs.plan içeriğini kategoriye göre gruplanmış bir
// Accordion olarak gösterir. Her satırdaki onay kutusu, o dosyanın
// taşınıp taşınmayacağını (Include) kontrol eder.
func (gs *guiState) renderPreview() {
	if len(gs.plan) == 0 {
		gs.previewArea.Objects = []fyne.CanvasObject{widget.NewLabel("Taşınacak dosya bulunamadı.")}
		gs.previewArea.Refresh()
		return
	}

	groups := map[string][]*PlanItem{}
	var order []string
	for _, item := range gs.plan {
		if _, ok := groups[item.Category]; !ok {
			order = append(order, item.Category)
		}
		groups[item.Category] = append(groups[item.Category], item)
	}

	acc := widget.NewAccordion()
	for _, cat := range order {
		items := groups[cat]
		box := container.NewVBox()
		for _, item := range items {
			it := item // closure için yerel kopya
			chk := widget.NewCheck(it.RelPath, func(checked bool) {
				it.Include = checked
			})
			chk.SetChecked(it.Include)
			box.Add(chk)
		}
		title := fmt.Sprintf("%s (%d dosya)", cat, len(items))
		accItem := widget.NewAccordionItem(title, box)
		accItem.Open = true
		acc.Append(accItem)
	}

	gs.previewArea.Objects = []fyne.CanvasObject{acc}
	gs.previewArea.Refresh()
}

// onRun: önizlemede "dahil" olarak işaretlenmiş dosyaları gerçekten taşır
// ve bu çalıştırmayı geri alınabilmesi için geçmişe kaydeder.
func (gs *guiState) onRun() {
	if gs.root == "" || len(gs.plan) == 0 {
		return
	}

	var toMove []PlanItem
	for _, item := range gs.plan {
		if item.Include {
			toMove = append(toMove, *item)
		}
	}
	if len(toMove) == 0 {
		gs.status.SetText("Taşınacak hiçbir dosya seçili değil.")
		return
	}

	root := gs.root
	gs.status.SetText("Dosyalar taşınıyor...")
	gs.btnRun.Disable()
	gs.btnPreview.Disable()

	go func() {
		moved, errs := gs.moveAndRecord(root, toMove)

		onUI(func() {
			gs.status.SetText(fmt.Sprintf("İşlem tamamlandı. %d taşındı, %d hata.", moved, errs))
			gs.btnPreview.Enable()
			gs.plan = nil
			gs.previewArea.Objects = []fyne.CanvasObject{widget.NewLabel("Önizleme için bir klasör seçip \"Önizleme\" butonuna basın.")}
			gs.previewArea.Refresh()
			if moved > 0 {
				gs.btnUndo.Enable()
			}
			gs.refreshTrayStatus()
		})
	}()
}

// moveAndRecord: verilen plandaki dosyaları taşır, her adımı loglar ve
// taşınanları tek bir HistoryBatch olarak geçmişe kaydeder. onRun ve
// scanNow (tepsi menüsü "Şimdi tara") arasında paylaşılan ortak taşıma
// mantığıdır; bir arka plan goroutine'i içinden çağrılmalıdır.
func (gs *guiState) moveAndRecord(root string, plan []PlanItem) (moved, errs int) {
	batch := HistoryBatch{Time: time.Now(), Root: root, Source: historySourceManual}

	for _, item := range plan {
		srcPath := filepath.Join(root, item.RelPath)
		finalPath, merr := moveFile(root, item)
		if merr != nil {
			errs++
			rel, errText := item.RelPath, merr.Error()
			onUI(func() { gs.appendLog("[ERROR] " + rel + " taşınamadı: " + errText) })
			continue
		}
		moved++
		batch.Entries = append(batch.Entries, HistoryEntry{Source: srcPath, Dest: finalPath})
		rel := item.RelPath
		onUI(func() { gs.appendLog("[MOVED] " + rel + " -> " + finalPath) })
	}

	if len(batch.Entries) > 0 {
		if herr := appendHistoryBatch(batch); herr != nil {
			onUI(func() { gs.appendLog("[UYARI] Geçmiş kaydedilemedi: " + herr.Error()) })
		}
	}

	return moved, errs
}

// scanNow: tepsi menüsündeki "Şimdi tara" seçeneğiyle, izlenen (veya arayüzde
// seçili) klasörü beklemeden hemen tarar ve eşleşen tüm dosyaları taşır.
func (gs *guiState) scanNow() {
	target := gs.watchRoot
	if target == "" {
		target = gs.dirEntry.Text
	}
	resolved, err := resolveDownloadsDir(target)
	if err != nil {
		gs.appendLog("[HATA] Şimdi tara: " + err.Error())
		return
	}

	managed := makeManagedSet(gs.cats)
	extraSkip := gs.settings.extraSkipSet()
	includeSub := gs.settings.IncludeSubdirs
	preserve := gs.settings.PreserveStructure
	if gs.chkSub != nil {
		includeSub = gs.chkSub.Checked
	}
	if gs.chkPreserve != nil {
		preserve = gs.chkPreserve.Checked
	}

	gs.appendLog("[İZLEME] Şimdi tara başlatıldı: " + resolved)

	go func() {
		plan, perr := buildPlan(resolved, includeSub, preserve, gs.cats, managed, extraSkip)
		if perr != nil {
			onUI(func() { gs.appendLog("[HATA] Şimdi tara: " + perr.Error()) })
			return
		}

		moved, errs := gs.moveAndRecord(resolved, plan)

		onUI(func() {
			gs.appendLog(fmt.Sprintf("[İZLEME] Şimdi tara tamamlandı: %d taşındı, %d hata.", moved, errs))
			if moved > 0 {
				gs.btnUndo.Enable()
			}
			gs.refreshTrayStatus()
		})
	}()
}

// onUndo: en son taşıma çalıştırmasını geri alır.
func (gs *guiState) onUndo() {
	undone, failed, err := undoLastBatch()
	if err != nil {
		dialog.ShowError(err, gs.win)
		return
	}
	gs.appendLog(fmt.Sprintf("[GERİ ALINDI] %d dosya eski konumuna döndürüldü.", undone))
	for _, f := range failed {
		gs.appendLog("[GERİ ALMA HATASI] " + f)
	}
	gs.btnUndo.Disable()
	gs.status.SetText(fmt.Sprintf("%d dosya geri alındı, %d dosya geri alınamadı.", undone, len(failed)))
	gs.refreshTrayStatus()
}

func (gs *guiState) startWatching() {
	if gs.watcher != nil {
		return
	}
	resolved, err := resolveDownloadsDir(gs.dirEntry.Text)
	if err != nil {
		gs.watchStatus.SetText("İzleme başlatılamadı: " + err.Error())
		return
	}
	watcher, err := startWatcher(resolved, gs.cats, gs.settings.extraSkipSet(), gs.chkPreserve.Checked, gs.appendLog)
	if err != nil {
		gs.watchStatus.SetText("İzleme başlatılamadı: " + err.Error())
		return
	}
	gs.watcher = watcher
	gs.watchRoot = resolved
	gs.watchStatus.SetText("İzleniyor: " + resolved)
	gs.refreshTrayStatus()
}

func (gs *guiState) stopWatching() {
	if gs.watcher == nil {
		return
	}
	gs.watcher.Stop()
	gs.watcher = nil
	gs.watchRoot = ""
	gs.watchStatus.SetText("")
	gs.refreshTrayStatus()
}

// onUI: verilen fonksiyonu Fyne'ın ana (UI) iş parçacığında çalıştırır.
// Zaten ana goroutine'deysek (ör. bir buton geri çağrısından çağrıldıysak)
// doğrudan çalıştırırız; aksi halde (arka plan goroutine'i) Fyne'ın
// DoFromGoroutine'i ile ana goroutine'e kuyruklarız. Fyne v2.7'nin kendisi
// "zaten ana goroutine'deyken DoFromGoroutine çağrıldı" durumunu dahili
// olarak algılayıp "*** Error in Fyne call thread ***" uyarısı bastığı için
// bu ayrımı burada, çağrıdan önce yapmak gerekiyor.
func onUI(f func()) {
	if isMainGoroutine() {
		f()
		return
	}
	if a := fyne.CurrentApp(); a != nil {
		if dr := a.Driver(); dr != nil {
			dr.DoFromGoroutine(f, true)
			return
		}
	}
	f()
}
