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
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// renamedEntry: "Taşı" sırasında hedefte aynı isimde dosya olduğu için
// otomatik olarak yeniden adlandırılan bir dosyanın kaydı (Sonuç sayfası
// için).
type renamedEntry struct {
	RelOriginal string
	RelFinal    string
}

// moveResult: bir "Taşı" çalıştırmasının Sonuç sayfasında gösterilecek
// tüm özeti.
type moveResult struct {
	Root        string
	Started     time.Time
	Duration    time.Duration
	Total       int
	Moved       int
	MovedSize   int64
	Errors      int
	Skipped     int // tarama sırasında atlanan (yarım indirme/gizli) dosya sayısı
	SkippedSize int64
	Renamed     []renamedEntry
}

// guiState: ana pencerenin ihtiyaç duyduğu, farklı geri çağrılar (buton
// tıklamaları, goroutine'ler) arasında paylaşılan durumu bir arada tutar.
type guiState struct {
	app fyne.App
	win fyne.Window

	settings   Settings
	cats       Categories
	configPath string

	folderPath string // Düzenle sayfasında seçili/yazılı klasör yolu
	root       string // en son başarıyla çözülen (var olduğu doğrulanmış) klasör
	plan       []*PlanItem

	scanning         bool
	scanErr          string
	scanSkippedCount int
	scanSkippedSize  int64

	watcher   *Watcher
	watchRoot string

	trayMenu       *fyne.Menu
	trayStatusItem *fyne.MenuItem
	trayPauseItem  *fyne.MenuItem
	trayUndoItem   *fyne.MenuItem

	logBuf    []string
	logger    *log.Logger
	logCloser io.Closer

	// Kabuk / sayfa durumu. page: "edit" | "categories" | "history" | "settings".
	// editView (yalnızca page == "edit" iken anlamlı): "scan" | "preview" | "result".
	page     string
	editView string

	searchText string

	resultMoving           bool
	resultProgressBar      *widget.ProgressBar
	resultCurrentFileLabel *widget.Label
	lastResult             *moveResult

	selectedCategory string // Kategoriler sayfasında seçili kategori adı

	previewExpanded   map[string]bool // Önizleme sayfasında hangi kategori gruplarının açık olduğu
	previewResultsBox *fyne.Container // arama kutusu odağını korumak için ayrı güncellenen sonuç listesi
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

	gs := &guiState{app: a, page: "edit", editView: "scan"}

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
	w.Resize(fyne.NewSize(1040, 680))

	if catErr != nil && gs.configPath != "" {
		gs.appendLog("[UYARI] Kategori dosyası okunamadı, varsayılanlar kullanılıyor: " + catErr.Error())
	}

	trayEnabled := setupTray(gs)

	folderMissing := false
	if gs.settings.DefaultDir != "" {
		if resolved, rerr := resolveDownloadsDir(gs.settings.DefaultDir); rerr == nil {
			gs.folderPath = resolved
		} else {
			folderMissing = true
		}
	}

	gs.refreshShell()

	if folderMissing && gs.settings.WarnIfFolderMissing {
		gs.showFolderNotFoundDialog(gs.settings.DefaultDir)
	} else if gs.folderPath != "" && gs.settings.AutoScanOnStartup {
		gs.runScanAndRefresh()
	}

	if gs.settings.AutoWatch && gs.folderPath != "" {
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
}

// setPage: sol menüden bir sayfaya geçer ve tüm pencere içeriğini o sayfaya
// göre yeniden kurar.
func (gs *guiState) setPage(page string) {
	gs.page = page
	if page == "edit" {
		gs.editView = "scan"
	}
	gs.refreshShell()
}

// refreshShell: tüm pencere içeriğini (sol menü + sağdaki geçerli sayfa)
// güncel duruma göre yeniden kurar. Bu uygulamada performans kaygısı
// olmadığından, her değişiklikte ince taneli güncelleme yerine bu daha
// basit ve hataya daha az açık yaklaşım tercih edildi — tek istisna,
// odağı korumak için Önizleme sayfasının arama kutusu (bkz. ui_preview.go).
func (gs *guiState) refreshShell() {
	gs.win.SetContent(gs.buildShell())
}

// buildShell: sol menü ile sağdaki geçerli sayfayı yan yana yerleştirir.
func (gs *guiState) buildShell() fyne.CanvasObject {
	sidebar := gs.buildSidebar()

	var page fyne.CanvasObject
	switch gs.page {
	case "categories":
		page = gs.buildCategoriesPage()
	case "history":
		page = gs.buildHistoryPage()
	case "settings":
		page = gs.buildSettingsPage()
	default:
		page = gs.buildEditAreaPage()
	}

	return container.NewBorder(nil, nil, sidebar, nil, page)
}

// runScanAndRefresh: gs.folderPath'i tarar (buildPlan + atlanan sayısı),
// sonucu gs.plan/gs.scan* alanlarına yazar ve pencereyi günceller.
// Taramanın kendisi büyük klasörlerde zaman alabileceğinden arka planda
// çalışır.
func (gs *guiState) runScanAndRefresh() {
	resolved, err := resolveDownloadsDir(gs.folderPath)
	if err != nil {
		gs.root = ""
		gs.plan = nil
		gs.scanErr = err.Error()
		gs.refreshShell()
		return
	}

	gs.scanning = true
	gs.scanErr = ""
	gs.refreshShell()

	includeSub := gs.settings.IncludeSubdirs
	preserve := gs.settings.PreserveStructure
	cats := gs.cats
	skip := gs.settings.skipOptions()

	go func() {
		res, serr := runScan(resolved, includeSub, preserve, cats, skip)
		onUI(func() {
			gs.scanning = false
			if serr != nil {
				gs.scanErr = serr.Error()
				gs.refreshShell()
				return
			}
			gs.root = resolved
			plan := make([]*PlanItem, len(res.Plan))
			for i := range res.Plan {
				item := res.Plan[i]
				plan[i] = &item
			}
			gs.plan = plan
			gs.previewExpanded = nil
			gs.searchText = ""
			gs.scanSkippedCount = res.SkippedCount
			gs.scanSkippedSize = res.SkippedSize
			gs.appendLog(fmt.Sprintf("[INFO] Tarama tamamlandı: %d dosya bulundu, %d atlandı.", len(plan), res.SkippedCount))
			gs.refreshShell()
		})
	}()
}

// startMove: Önizleme sayfasında işaretli (Include=true) dosyaları taşır.
// Sonuç sayfasına hemen geçer ve ilerlemeyi canlı günceller.
func (gs *guiState) startMove() {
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
		return
	}

	root := gs.root
	skippedCount := gs.scanSkippedCount
	skippedSize := gs.scanSkippedSize

	gs.resultMoving = true
	gs.editView = "result"
	gs.refreshShell()

	go func() {
		result := gs.moveAndRecord(root, toMove, historySourceManual, func(done, total int) {
			if gs.resultProgressBar != nil && total > 0 {
				gs.resultProgressBar.SetValue(float64(done) / float64(total))
			}
			if gs.resultCurrentFileLabel != nil && done-1 >= 0 && done-1 < len(toMove) {
				gs.resultCurrentFileLabel.SetText(toMove[done-1].RelPath)
			}
		})
		result.Skipped = skippedCount
		result.SkippedSize = skippedSize

		onUI(func() {
			gs.resultMoving = false
			gs.lastResult = &result
			gs.plan = nil
			gs.refreshTrayStatus()
			gs.refreshShell()
			if gs.settings.NotifyOnMove {
				gs.sendMoveNotification(result.Moved, nil)
			}
		})
	}()
}

// moveAndRecord: verilen plandaki dosyaları taşır, her adımı loglar ve
// taşınanları tek bir HistoryBatch olarak geçmişe kaydeder. onItem (nil
// olabilir) her dosyadan sonra (done, total) ile çağrılır; ana iş
// parçacığında çalıştırılır (ilerleme çubuğunu güncellemek için).
func (gs *guiState) moveAndRecord(root string, plan []PlanItem, source string, onItem func(done, total int)) moveResult {
	started := time.Now()
	batch := HistoryBatch{Time: started, Root: root, Source: source}
	result := moveResult{Root: root, Started: started, Total: len(plan)}

	for i, item := range plan {
		srcPath := filepath.Join(root, item.RelPath)
		finalPath, merr := moveFile(root, item)
		if merr != nil {
			result.Errors++
			rel, errText := item.RelPath, merr.Error()
			onUI(func() { gs.appendLog("[HATA] " + rel + " taşınamadı: " + errText) })
		} else {
			result.Moved++
			result.MovedSize += item.Size
			batch.Entries = append(batch.Entries, HistoryEntry{Source: srcPath, Dest: finalPath})
			if filepath.Base(finalPath) != filepath.Base(item.DestPath) {
				relOrig, _ := filepath.Rel(root, item.DestPath)
				relFinal, _ := filepath.Rel(root, finalPath)
				result.Renamed = append(result.Renamed, renamedEntry{RelOriginal: relOrig, RelFinal: relFinal})
			}
			rel := item.RelPath
			onUI(func() { gs.appendLog("[TAŞINDI] " + rel + " -> " + finalPath) })
		}
		if onItem != nil {
			done, total := i+1, len(plan)
			onUI(func() { onItem(done, total) })
		}
	}

	if len(batch.Entries) > 0 {
		if herr := appendHistoryBatch(batch); herr != nil {
			onUI(func() { gs.appendLog("[UYARI] Geçmiş kaydedilemedi: " + herr.Error()) })
		}
	}

	result.Duration = time.Since(started)
	return result
}

// scanNow: tepsi menüsündeki "Şimdi tara" seçeneğiyle, izlenen (veya
// arayüzde seçili) klasörü beklemeden hemen tarar ve eşleşen tüm dosyaları
// taşır (önizleme olmadan, doğrudan).
func (gs *guiState) scanNow() {
	target := gs.watchRoot
	if target == "" {
		target = gs.folderPath
	}
	resolved, err := resolveDownloadsDir(target)
	if err != nil {
		gs.appendLog("[HATA] Şimdi tara: " + err.Error())
		return
	}

	cats := gs.cats
	skip := gs.settings.skipOptions()
	includeSub := gs.settings.IncludeSubdirs
	preserve := gs.settings.PreserveStructure

	gs.appendLog("[İZLEME] Şimdi tara başlatıldı: " + resolved)

	go func() {
		managed := makeManagedSet(cats)
		plan, perr := buildPlan(resolved, includeSub, preserve, cats, managed, skip)
		if perr != nil {
			onUI(func() { gs.appendLog("[HATA] Şimdi tara: " + perr.Error()) })
			return
		}

		result := gs.moveAndRecord(resolved, plan, historySourceManual, nil)

		onUI(func() {
			gs.appendLog(fmt.Sprintf("[İZLEME] Şimdi tara tamamlandı: %d taşındı, %d hata.", result.Moved, result.Errors))
			gs.refreshTrayStatus()
			if gs.page == "edit" {
				gs.refreshShell()
			}
		})
	}()
}

// onUndo: en son geri alınabilir taşıma çalıştırmasını geri alır (tepsi
// menüsü ve Sonuç/Geçmiş sayfalarındaki "Geri al" düğmeleri için).
func (gs *guiState) onUndo() {
	undone, failed, err := undoLastBatch()
	if err != nil {
		gs.appendLog("[HATA] Geri alma: " + err.Error())
		gs.refreshShell()
		return
	}
	gs.appendLog(fmt.Sprintf("[GERİ ALINDI] %d dosya eski konumuna döndürüldü.", undone))
	for _, f := range failed {
		gs.appendLog("[GERİ ALMA HATASI] " + f)
	}
	gs.refreshTrayStatus()
	gs.refreshShell()
}

// undoHistoryBatch: Geçmiş sayfasından belirli bir kaydı (dizine göre)
// geri alır.
func (gs *guiState) undoHistoryBatch(idx int) {
	batches, err := loadHistory()
	if err != nil {
		gs.appendLog("[HATA] Geçmiş okunamadı: " + err.Error())
		gs.refreshShell()
		return
	}
	undone, failed, uerr := undoBatchAt(batches, idx)
	if uerr != nil {
		gs.appendLog("[HATA] Geri alma: " + uerr.Error())
		gs.refreshShell()
		return
	}
	gs.appendLog(fmt.Sprintf("[GERİ ALINDI] %d dosya eski konumuna döndürüldü.", undone))
	for _, f := range failed {
		gs.appendLog("[GERİ ALMA HATASI] " + f)
	}
	gs.refreshTrayStatus()
	gs.refreshShell()
}

func (gs *guiState) startWatching() {
	if gs.watcher != nil {
		return
	}
	resolved, err := resolveDownloadsDir(gs.folderPath)
	if err != nil {
		gs.appendLog("[İZLEME] Başlatılamadı: " + err.Error())
		return
	}
	watcher, err := startWatcher(watcherOptions{
		Root:              resolved,
		Cats:              gs.cats,
		Skip:              gs.settings.skipOptions(),
		PreserveStructure: gs.settings.PreserveStructure,
		Recursive:         !gs.settings.WatchTopLevelOnly,
		DelaySeconds:      gs.settings.WatchDelaySeconds,
		OnLog:             gs.appendLog,
		OnBatchMoved: func(total int, byCategory map[string]int) {
			onUI(func() {
				if gs.settings.NotifyOnMove {
					gs.sendMoveNotification(total, byCategory)
				}
				gs.refreshTrayStatus()
				if gs.page == "edit" || gs.page == "history" {
					gs.refreshShell()
				}
			})
		},
	})
	if err != nil {
		gs.appendLog("[İZLEME] Başlatılamadı: " + err.Error())
		return
	}
	gs.watcher = watcher
	gs.watchRoot = resolved
	gs.refreshTrayStatus()
}

func (gs *guiState) stopWatching() {
	if gs.watcher == nil {
		return
	}
	gs.watcher.Stop()
	gs.watcher = nil
	gs.watchRoot = ""
	gs.refreshTrayStatus()
}

// sendMoveNotification: otomatik taşıma sonrası sistem bildirimi gösterir.
// byCategory nil ise (manuel taşıma) kategori özeti yazılmaz.
func (gs *guiState) sendMoveNotification(total int, byCategory map[string]int) {
	if gs.app == nil || total == 0 {
		return
	}
	title := fmt.Sprintf("%d dosya taşındı", total)
	body := ""
	if len(byCategory) > 0 {
		body = categorySummaryText(byCategory)
	}
	gs.app.SendNotification(fyne.NewNotification(title, body))
}

// categorySummaryText: {"Images":2,"Documents":1} -> "Görseller 2, Belgeler 1".
func categorySummaryText(byCategory map[string]int) string {
	order := []string{"Images", "Videos", "Audio", "Documents", "Archives", "Installers", OthersFolder}
	seen := map[string]bool{}
	var parts []string
	for _, cat := range order {
		if n, ok := byCategory[cat]; ok && n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", categoryDisplayName(cat), n))
			seen[cat] = true
		}
	}
	for cat, n := range byCategory {
		if seen[cat] || n == 0 {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s %d", categoryDisplayName(cat), n))
	}
	return strings.Join(parts, ", ")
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
