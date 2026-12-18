package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Bu dosya, Wails arayüzünün Go tarafını oluşturur: App struct'ı hem
// uygulamanın yaşam döngüsünü (OnStartup/OnBeforeClose/OnShutdown) hem de
// JS tarafının window.go.main.App.<Metot>(...) ile çağırabileceği tüm
// dışa açık metotları barındırır. fileops.go/categories.go/settings.go/
// history.go/watcher.go (saf Go mantığı) hiç değişmeden aynen kullanılıyor;
// burada sadece bunları bir araya getiren orkestrasyon var.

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
	Skipped     int
	SkippedSize int64
	Renamed     []renamedEntry
}

type App struct {
	ctx context.Context

	settings   Settings
	cats       Categories
	configPath string

	folderPath string
	root       string
	plan       []*PlanItem

	scanSkippedCount int
	scanSkippedSize  int64

	watcher   *Watcher
	watchRoot string

	tray *trayController

	logBuf    []string
	logger    *log.Logger
	logCloser io.Closer

	lastResult *moveResult
}

func NewApp() *App {
	return &App{}
}

// ---------------------------------------------------------------------
// Yaşam döngüsü
// ---------------------------------------------------------------------

func (a *App) OnStartup(ctx context.Context) {
	a.ctx = ctx

	settings, err := loadSettings()
	if err != nil {
		settings = defaultSettings()
	}
	a.settings = settings

	a.configPath = defaultCategoriesPath()
	cats, catErr := readCategories(a.configPath)
	a.cats = cats

	logger, closer, logErr := openLogger(guiLogFilePath())
	if logErr == nil {
		a.logger = logger
		a.logCloser = closer
	}
	if catErr != nil && a.configPath != "" {
		a.appendLog("[UYARI] Kategori dosyası okunamadı, varsayılanlar kullanılıyor: " + catErr.Error())
	}

	a.tray = newTrayController(a)
	a.tray.start()

	folderMissing := false
	if a.settings.DefaultDir != "" {
		if resolved, rerr := resolveDownloadsDir(a.settings.DefaultDir); rerr == nil {
			a.folderPath = resolved
		} else {
			folderMissing = true
		}
	}

	if folderMissing && a.settings.WarnIfFolderMissing {
		runtime.EventsEmit(a.ctx, "folder-missing", a.settings.DefaultDir)
	}
	// NOT: açılıştaki otomatik tarama burada değil, frontend'in kendi init()
	// akışında yapılıyor (bkz. app.js) — aynı anda hem burada hem orada
	// a.Scan() çağrılırsa a.plan üzerinde veri yarışı oluşurdu.

	if a.settings.AutoWatch && a.folderPath != "" {
		a.startWatching()
	}
}

// OnBeforeClose: pencere kapatma (X) düğmesi varsayılan olarak
// options.App{HideWindowOnClose:true} ile zaten "gizle"ye çevriliyor;
// tepsiden "Çıkış" ise doğrudan runtime.Quit çağırıp bunu atlıyor.
func (a *App) OnShutdown(ctx context.Context) {
	if a.watcher != nil {
		a.watcher.Stop()
	}
	if a.tray != nil {
		a.tray.stop()
	}
	if a.logCloser != nil {
		a.logCloser.Close()
	}
}

func (a *App) appendLog(line string) {
	ts := time.Now().Format("15:04:05")
	full := ts + " " + line
	a.logBuf = append(a.logBuf, full)
	if len(a.logBuf) > 500 {
		a.logBuf = a.logBuf[len(a.logBuf)-500:]
	}
	if a.logger != nil {
		a.logger.Println(line)
	}
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "log", full)
	}
}

func guiLogFilePath() string {
	dir, err := appConfigDir()
	if err != nil {
		return "downloads-cleaner.log"
	}
	return filepath.Join(dir, "downloads-cleaner.log")
}

func defaultCategoriesPath() string {
	if _, err := os.Stat("categories.json"); err == nil {
		return "categories.json"
	}
	return ""
}

// ---------------------------------------------------------------------
// JS'den çağrılan metotlar: ilk durum / klasör / tarama
// ---------------------------------------------------------------------

// AppState: frontend açılışta ve her önemli değişiklikte bu bütünü okur.
type AppState struct {
	Settings   Settings `json:"settings"`
	Categories []string `json:"categories"` // benzersiz hedef klasör adları (Kategoriler sayfası için)
	FolderPath string   `json:"folderPath"`
	LogPath    string   `json:"logPath"`
}

func (a *App) GetState() AppState {
	return AppState{
		Settings:   a.settings,
		Categories: a.categoryFolderNames(),
		FolderPath: a.folderPath,
		LogPath:    guiLogFilePath(),
	}
}

func (a *App) GetLog() []string {
	return a.logBuf
}

// ScanState: Düzenle/Önizleme sayfalarının ihtiyaç duyduğu tüm tarama
// sonucu (gruplu görünüm dahil).
type ScanState struct {
	Root         string          `json:"root"`
	FolderPath   string          `json:"folderPath"`
	Groups       []categoryGroup `json:"groups"`
	SkippedCount int             `json:"skippedCount"`
	SkippedSize  int64           `json:"skippedSize"`
	TotalCount   int             `json:"totalCount"`
	TotalSize    int64           `json:"totalSize"`
	Error        string          `json:"error,omitempty"`
}

func (a *App) buildScanState() ScanState {
	groups := groupPlanByCategory(a.plan)
	var totalCount int
	var totalSize int64
	for _, g := range groups {
		totalCount += g.Count
		totalSize += g.Size
	}
	return ScanState{
		Root:         a.root,
		FolderPath:   a.folderPath,
		Groups:       groups,
		SkippedCount: a.scanSkippedCount,
		SkippedSize:  a.scanSkippedSize,
		TotalCount:   totalCount,
		TotalSize:    totalSize,
	}
}

// PickFolder: klasör seçme iletişim kutusunu açar; kullanıcı vazgeçerse
// boş dize döner.
func (a *App) PickFolder() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Klasör seç"})
}

// UseDownloads: "İndirilenler'i kullan" düğmesi — gerçek kullanıcı
// İndirilenler klasörünü çözer.
func (a *App) UseDownloads() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return resolveDownloadsDir(filepath.Join(home, "Downloads"))
}

// SetFolder: seçili klasörü değiştirir ve hemen tarar.
func (a *App) SetFolder(path string) (ScanState, error) {
	resolved, err := resolveDownloadsDir(path)
	if err != nil {
		return ScanState{Error: err.Error()}, nil
	}
	a.folderPath = resolved
	return a.Scan()
}

// Scan: güncel klasörü, güncel ayar/kategorilerle tarar.
func (a *App) Scan() (ScanState, error) {
	resolved, err := resolveDownloadsDir(a.folderPath)
	if err != nil {
		a.root = ""
		a.plan = nil
		return ScanState{Error: err.Error()}, nil
	}

	res, serr := runScan(resolved, a.settings.IncludeSubdirs, a.settings.PreserveStructure, a.cats, a.settings.skipOptions())
	if serr != nil {
		return ScanState{Error: serr.Error()}, nil
	}

	a.root = resolved
	plan := make([]*PlanItem, len(res.Plan))
	for i := range res.Plan {
		item := res.Plan[i]
		plan[i] = &item
	}
	a.plan = plan
	a.scanSkippedCount = res.SkippedCount
	a.scanSkippedSize = res.SkippedSize

	a.appendLog(fmt.Sprintf("[INFO] Tarama tamamlandı: %d dosya bulundu, %d atlandı.", len(plan), res.SkippedCount))
	return a.buildScanState(), nil
}

// SetItemIncluded: Önizleme sayfasında tek bir dosyanın işaretini değiştirir.
func (a *App) SetItemIncluded(relPath string, include bool) ScanState {
	for _, item := range a.plan {
		if item.RelPath == relPath {
			item.Include = include
			break
		}
	}
	return a.buildScanState()
}

// SetCategoryIncluded: bir kategori grubundaki tüm dosyaların işaretini
// toptan değiştirir (grup başlığındaki "tümünü seç" kutusu).
func (a *App) SetCategoryIncluded(category string, include bool) ScanState {
	for _, item := range a.plan {
		if item.Category == category {
			item.Include = include
		}
	}
	return a.buildScanState()
}

// ---------------------------------------------------------------------
// Taşıma
// ---------------------------------------------------------------------

type MoveProgress struct {
	Done    int    `json:"done"`
	Total   int    `json:"total"`
	RelPath string `json:"relPath"`
}

// Move: Önizleme sayfasında işaretli (Include=true) dosyaları taşır ve
// ilerlemeyi "move-progress" olayıyla canlı yayınlar. Sonucu döner.
func (a *App) Move() (*moveResult, error) {
	if a.root == "" || len(a.plan) == 0 {
		return nil, fmt.Errorf("taşınacak dosya yok")
	}
	var toMove []PlanItem
	for _, item := range a.plan {
		if item.Include {
			toMove = append(toMove, *item)
		}
	}
	if len(toMove) == 0 {
		return nil, fmt.Errorf("işaretli dosya yok")
	}

	root := a.root
	skippedCount := a.scanSkippedCount
	skippedSize := a.scanSkippedSize

	result := a.moveAndRecord(root, toMove, historySourceManual, func(done, total int, relPath string) {
		runtime.EventsEmit(a.ctx, "move-progress", MoveProgress{Done: done, Total: total, RelPath: relPath})
	})
	result.Skipped = skippedCount
	result.SkippedSize = skippedSize

	a.lastResult = &result
	a.plan = nil

	a.tray.refreshStatus()
	if a.settings.NotifyOnMove {
		a.sendMoveNotification(result.Moved, nil)
	}

	return &result, nil
}

// moveAndRecord: verilen plandaki dosyaları taşır, her adımı loglar ve
// taşınanları tek bir HistoryBatch olarak geçmişe kaydeder.
func (a *App) moveAndRecord(root string, plan []PlanItem, source string, onItem func(done, total int, relPath string)) moveResult {
	started := time.Now()
	batch := HistoryBatch{Time: started, Root: root, Source: source}
	result := moveResult{Root: root, Started: started, Total: len(plan)}

	for i, item := range plan {
		srcPath := filepath.Join(root, item.RelPath)
		finalPath, merr := moveFile(root, item)
		if merr != nil {
			result.Errors++
			a.appendLog("[HATA] " + item.RelPath + " taşınamadı: " + merr.Error())
		} else {
			result.Moved++
			result.MovedSize += item.Size
			batch.Entries = append(batch.Entries, HistoryEntry{Source: srcPath, Dest: finalPath})
			if filepath.Base(finalPath) != filepath.Base(item.DestPath) {
				relOrig, _ := filepath.Rel(root, item.DestPath)
				relFinal, _ := filepath.Rel(root, finalPath)
				result.Renamed = append(result.Renamed, renamedEntry{RelOriginal: relOrig, RelFinal: relFinal})
			}
			a.appendLog("[TAŞINDI] " + item.RelPath + " -> " + finalPath)
		}
		if onItem != nil {
			onItem(i+1, len(plan), item.RelPath)
		}
	}

	if len(batch.Entries) > 0 {
		if herr := appendHistoryBatch(batch); herr != nil {
			a.appendLog("[UYARI] Geçmiş kaydedilemedi: " + herr.Error())
		}
	}

	result.Duration = time.Since(started)
	return result
}

// GetLastResult: Sonuç sayfası, taşıma bitince bunu okur.
func (a *App) GetLastResult() *moveResult {
	return a.lastResult
}

// ---------------------------------------------------------------------
// Geçmiş / geri alma
// ---------------------------------------------------------------------

func (a *App) GetHistory() ([]HistoryBatch, error) {
	return loadHistory()
}

// UndoBatch: Geçmiş sayfasından belirli bir kaydı (dizine göre) geri alır.
func (a *App) UndoBatch(idx int) (int, error) {
	batches, err := loadHistory()
	if err != nil {
		return 0, err
	}
	undone, failed, uerr := undoBatchAt(batches, idx)
	if uerr != nil {
		return 0, uerr
	}
	a.appendLog(fmt.Sprintf("[GERİ ALINDI] %d dosya eski konumuna döndürüldü.", undone))
	for _, f := range failed {
		a.appendLog("[GERİ ALMA HATASI] " + f)
	}
	a.tray.refreshStatus()
	return undone, nil
}

// UndoLast: tepsi menüsündeki "Son taşımayı geri al" için.
func (a *App) UndoLast() (int, error) {
	undone, failed, err := undoLastBatch()
	if err != nil {
		return 0, err
	}
	a.appendLog(fmt.Sprintf("[GERİ ALINDI] %d dosya eski konumuna döndürüldü.", undone))
	for _, f := range failed {
		a.appendLog("[GERİ ALMA HATASI] " + f)
	}
	a.tray.refreshStatus()
	return undone, nil
}

// ---------------------------------------------------------------------
// Ayarlar
// ---------------------------------------------------------------------

func (a *App) GetSettings() Settings {
	return a.settings
}

// SaveSettings: Ayarlar sayfasındaki her değişiklikte anında çağrılır.
func (a *App) SaveSettings(s Settings) (Settings, error) {
	themeChanged := s.Theme != a.settings.Theme
	watchRelated := s.AutoWatch != a.settings.AutoWatch ||
		s.WatchTopLevelOnly != a.settings.WatchTopLevelOnly ||
		s.WatchDelaySeconds != a.settings.WatchDelaySeconds
	startupChanged := s.StartWithWindows != a.settings.StartWithWindows

	a.settings = s
	if err := saveSettings(a.settings); err != nil {
		return a.settings, err
	}
	maxHistoryBatches = a.settings.MaxHistoryBatches

	if startupChanged {
		if err := setStartWithWindows(a.settings.StartWithWindows); err != nil {
			a.appendLog("[UYARI] Otomatik başlatma ayarlanamadı: " + err.Error())
		}
	}
	if watchRelated {
		a.stopWatching()
		if a.settings.AutoWatch && a.folderPath != "" {
			a.startWatching()
		}
	}
	_ = themeChanged
	return a.settings, nil
}

// ---------------------------------------------------------------------
// Kategoriler
// ---------------------------------------------------------------------

// CategoryDetail: Kategoriler sayfasının editör panelinin ihtiyaç duyduğu
// tüm veri.
type CategoryDetail struct {
	Folder     string   `json:"folder"`
	Extensions []string `json:"extensions"`
	IsBuiltin  bool     `json:"isBuiltin"`
	IsOthers   bool     `json:"isOthers"`
}

func (a *App) categoryFolderNames() []string {
	set := map[string]bool{}
	for _, folder := range a.cats {
		set[folder] = true
	}
	set[OthersFolder] = true

	known := []string{"Images", "Videos", "Audio", "Documents", "Archives", "Installers"}
	var out []string
	for _, k := range known {
		if set[k] {
			out = append(out, k)
			delete(set, k)
		}
	}
	delete(set, OthersFolder)
	var rest []string
	for k := range set {
		rest = append(rest, k)
	}
	for i := 0; i < len(rest); i++ {
		for j := i + 1; j < len(rest); j++ {
			if rest[j] < rest[i] {
				rest[i], rest[j] = rest[j], rest[i]
			}
		}
	}
	out = append(out, rest...)
	out = append(out, OthersFolder)
	return out
}

func (a *App) GetCategoryDetail(folder string) CategoryDetail {
	var exts []string
	for ext, f := range a.cats {
		if f == folder {
			exts = append(exts, ext)
		}
	}
	for i := 0; i < len(exts); i++ {
		for j := i + 1; j < len(exts); j++ {
			if exts[j] < exts[i] {
				exts[i], exts[j] = exts[j], exts[i]
			}
		}
	}
	return CategoryDetail{
		Folder:     folder,
		Extensions: exts,
		IsBuiltin:  isBuiltinCategory(folder),
		IsOthers:   folder == OthersFolder,
	}
}

func isBuiltinCategory(folder string) bool {
	switch folder {
	case "Images", "Videos", "Audio", "Documents", "Archives", "Installers":
		return true
	default:
		return false
	}
}

// RenameCategory: "Hedef klasör adı" alanı — kalıcı olarak categories.json'a
// yazılır.
func (a *App) RenameCategory(oldFolder, newFolder string) ([]string, error) {
	newFolder = strings.TrimSpace(newFolder)
	if newFolder == "" || newFolder == oldFolder || oldFolder == OthersFolder {
		return a.categoryFolderNames(), nil
	}
	for ext, f := range a.cats {
		if f == oldFolder {
			a.cats[ext] = newFolder
		}
	}
	if err := a.saveCategoriesFile(); err != nil {
		return a.categoryFolderNames(), err
	}
	return a.categoryFolderNames(), nil
}

// CreateCategory: "Yeni kategori" — benzersiz bir ad üretir, henüz hiçbir
// uzantısı yoktur (ilk uzantı eklenene kadar listede görünmez; bu yüzden
// doğrudan seçili hale getirilir).
func (a *App) CreateCategory() (string, error) {
	base := "YeniKategori"
	name := base
	existing := map[string]bool{}
	for _, f := range a.categoryFolderNames() {
		existing[f] = true
	}
	for i := 2; existing[name]; i++ {
		name = fmt.Sprintf("%s%d", base, i)
	}
	return name, nil
}

func (a *App) DeleteCategory(folder string) ([]string, error) {
	if folder == OthersFolder {
		return a.categoryFolderNames(), nil
	}
	for ext, f := range a.cats {
		if f == folder {
			delete(a.cats, ext)
		}
	}
	if err := a.saveCategoriesFile(); err != nil {
		return a.categoryFolderNames(), err
	}
	return a.categoryFolderNames(), nil
}

func (a *App) ResetCategoryToDefault(folder string) (CategoryDetail, error) {
	if !isBuiltinCategory(folder) {
		return a.GetCategoryDetail(folder), nil
	}
	for ext, f := range a.cats {
		if f == folder {
			delete(a.cats, ext)
		}
	}
	for ext, f := range defaultCategories {
		if f == folder {
			a.cats[ext] = folder
		}
	}
	if err := a.saveCategoriesFile(); err != nil {
		return a.GetCategoryDetail(folder), err
	}
	return a.GetCategoryDetail(folder), nil
}

// AddExtension: bir uzantıyı bir kategoriye ekler; başka bir kategoride
// zaten varsa hatayla döner (çakışma uyarısı).
func (a *App) AddExtension(folder, ext string) (CategoryDetail, error) {
	ext = normalizeExt(ext)
	if ext == "" {
		return a.GetCategoryDetail(folder), fmt.Errorf("geçersiz uzantı")
	}
	if conflict, has := a.cats[ext]; has && conflict != folder {
		return a.GetCategoryDetail(folder), fmt.Errorf("%s zaten %s kategorisinde", ext, categoryDisplayName(conflict))
	}
	a.cats[ext] = folder
	if err := a.saveCategoriesFile(); err != nil {
		return a.GetCategoryDetail(folder), err
	}
	return a.GetCategoryDetail(folder), nil
}

func (a *App) RemoveExtension(ext string) error {
	delete(a.cats, ext)
	return a.saveCategoriesFile()
}

func normalizeExt(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return ""
	}
	if !strings.HasPrefix(s, ".") {
		s = "." + s
	}
	return s
}

func (a *App) saveCategoriesFile() error {
	path := a.configPath
	if path == "" {
		path = "categories.json"
	}
	return saveCategoriesFile(path, a.cats)
}

// ImportCategories/ExportCategories: dosya iletişim kutuları.
func (a *App) ImportCategories() ([]string, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Kategorileri içe aktar",
		Filters: []runtime.FileFilter{{DisplayName: "JSON", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return a.categoryFolderNames(), err
	}
	imported, err := readCategories(path)
	if err != nil {
		return a.categoryFolderNames(), err
	}
	a.cats = mergeCategories(a.cats, imported)
	if err := a.saveCategoriesFile(); err != nil {
		return a.categoryFolderNames(), err
	}
	return a.categoryFolderNames(), nil
}

func (a *App) ExportCategories() error {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Kategorileri dışa aktar",
		DefaultFilename: "categories.json",
	})
	if err != nil || path == "" {
		return err
	}
	return saveCategoriesFile(path, a.cats)
}

// ---------------------------------------------------------------------
// Klasör/izleme yardımcıları
// ---------------------------------------------------------------------

func (a *App) OpenFolder(path string) {
	if path == "" {
		path = "."
	}
	_ = exec.Command("explorer", path).Start()
}

func (a *App) OpenLogFile() {
	a.OpenFolder(filepath.Dir(guiLogFilePath()))
}

func (a *App) startWatching() {
	if a.watcher != nil {
		return
	}
	resolved, err := resolveDownloadsDir(a.folderPath)
	if err != nil {
		a.appendLog("[İZLEME] Başlatılamadı: " + err.Error())
		return
	}
	watcher, werr := startWatcher(watcherOptions{
		Root:              resolved,
		Cats:              a.cats,
		Skip:              a.settings.skipOptions(),
		PreserveStructure: a.settings.PreserveStructure,
		Recursive:         !a.settings.WatchTopLevelOnly,
		DelaySeconds:      a.settings.WatchDelaySeconds,
		OnLog:             a.appendLog,
		OnBatchMoved: func(total int, byCategory map[string]int) {
			if a.settings.NotifyOnMove {
				a.sendMoveNotification(total, byCategory)
			}
			a.tray.refreshStatus()
			runtime.EventsEmit(a.ctx, "auto-move", total)
		},
	})
	if werr != nil {
		a.appendLog("[İZLEME] Başlatılamadı: " + werr.Error())
		return
	}
	a.watcher = watcher
	a.watchRoot = resolved
	a.tray.refreshStatus()
}

func (a *App) stopWatching() {
	if a.watcher == nil {
		return
	}
	a.watcher.Stop()
	a.watcher = nil
	a.watchRoot = ""
	a.tray.refreshStatus()
}

// ScanNow: tepsi menüsündeki "Şimdi tara" — önizleme olmadan doğrudan taşır.
func (a *App) ScanNow() {
	target := a.watchRoot
	if target == "" {
		target = a.folderPath
	}
	resolved, err := resolveDownloadsDir(target)
	if err != nil {
		a.appendLog("[HATA] Şimdi tara: " + err.Error())
		return
	}
	a.appendLog("[İZLEME] Şimdi tara başlatıldı: " + resolved)

	managed := makeManagedSet(a.cats)
	plan, perr := buildPlan(resolved, a.settings.IncludeSubdirs, a.settings.PreserveStructure, a.cats, managed, a.settings.skipOptions())
	if perr != nil {
		a.appendLog("[HATA] Şimdi tara: " + perr.Error())
		return
	}
	result := a.moveAndRecord(resolved, plan, historySourceManual, nil)
	a.appendLog(fmt.Sprintf("[İZLEME] Şimdi tara tamamlandı: %d taşındı, %d hata.", result.Moved, result.Errors))
	a.tray.refreshStatus()
	runtime.EventsEmit(a.ctx, "rescan-needed", nil)
}

func (a *App) sendMoveNotification(total int, byCategory map[string]int) {
	if total == 0 {
		return
	}
	title := fmt.Sprintf("%d dosya taşındı", total)
	body := ""
	if len(byCategory) > 0 {
		body = categorySummaryText(byCategory)
	}
	showSystemNotification(title, body)
	runtime.EventsEmit(a.ctx, "notify", map[string]string{"title": title, "body": body})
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

// categoryDisplayName/formatSize/fileCountText: ui_format.go içinde.
