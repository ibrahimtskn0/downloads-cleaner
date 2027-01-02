package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Bu dosya, Wails arayüzünün Go tarafını oluşturur: App struct'ı hem
// uygulamanın yaşam döngüsünü (start/shutdown, OnStartup/OnBeforeClose) hem de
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
	window *windowManager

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

	// Kopyalar sayfasının son tarama sonucu. MoveDuplicates sadece bu
	// listedeki fazla kopyaları taşır.
	dupRoot   string
	dupGroups []DuplicateGroup
}

func NewApp() *App {
	return &App{}
}

// ---------------------------------------------------------------------
// Yaşam döngüsü
// ---------------------------------------------------------------------

// start: ayarları yükler, tepsiyi ve izlemeyi başlatır. Uygulama ömründe bir
// kez çalışır; pencere kapanıp açılsa da bunlar çalışmaya devam eder.
func (a *App) start() {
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

	if a.settings.DefaultDir != "" {
		if resolved, rerr := resolveDownloadsDir(a.settings.DefaultDir); rerr == nil {
			a.folderPath = resolved
		}
	}

	if err := upgradeStartWithWindows(); err != nil {
		a.appendLog("[UYARI] Otomatik başlatma kaydı güncellenemedi: " + err.Error())
	}

	a.tray = newTrayController(a)
	a.tray.start()

	// NOT: açılıştaki otomatik tarama burada değil, frontend'in kendi init()
	// akışında yapılıyor (bkz. app.js) — aynı anda hem burada hem orada
	// a.Scan() çağrılırsa a.plan üzerinde veri yarışı oluşurdu.

	if a.settings.AutoWatch && a.folderPath != "" {
		a.startWatching()
	}
}

// shutdown: tepsiden "Çıkış" seçilince, süreç kapanmadan önce çalışır.
func (a *App) shutdown() {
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

// OnStartup/OnBeforeClose: pencere her açılıp kapandığında Wails çağırır.
func (a *App) OnStartup(ctx context.Context) {
	a.window.opened(ctx)
}

func (a *App) OnBeforeClose(ctx context.Context) bool {
	a.window.closing()
	return false
}

// emit: pencere açıksa arayüze olay gönderir, kapalıysa hiçbir şey yapmaz.
func (a *App) emit(name string, data ...interface{}) {
	if ctx := a.window.current(); ctx != nil {
		runtime.EventsEmit(ctx, name, data...)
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
	a.emit("log", full)
}

func guiLogFilePath() string {
	dir, err := appConfigDir()
	if err != nil {
		return "downloads-cleaner.log"
	}
	return filepath.Join(dir, "downloads-cleaner.log")
}

// executablePath: testlerde değiştirilebilsin diye paket değişkeni.
var executablePath = os.Executable

// defaultCategoriesPath: kullanıcının kategori dosyasını sırayla exe'nin
// yanında, çalışma klasöründe ve ayar klasöründe arar; hiçbiri yoksa boş
// döner. Windows açılışında çalışma klasörü exe'nin klasörü olmadığından
// sadece oraya bakmak yetmez.
func defaultCategoriesPath() string {
	var candidates []string
	if exe, err := executablePath(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "categories.json"))
	}
	if abs, err := filepath.Abs("categories.json"); err == nil {
		candidates = append(candidates, abs)
	}
	if dir, err := appConfigDir(); err == nil {
		candidates = append(candidates, filepath.Join(dir, "categories.json"))
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

// ---------------------------------------------------------------------
// JS'den çağrılan metotlar: ilk durum / klasör / tarama
// ---------------------------------------------------------------------

// AppState: frontend açılışta ve her önemli değişiklikte bu bütünü okur.
type AppState struct {
	Settings   Settings `json:"settings"`
	FolderPath string   `json:"folderPath"`
	LogPath    string   `json:"logPath"`
	// FolderMissing: kayıtlı klasör artık yoksa yolu ("Klasör bulunamadı"
	// diyaloğu için), aksi halde boş.
	FolderMissing string `json:"folderMissing"`
}

func (a *App) GetState() AppState {
	state := AppState{
		Settings:   a.settings,
		FolderPath: a.folderPath,
		LogPath:    guiLogFilePath(),
	}
	if a.folderPath == "" && a.settings.WarnIfFolderMissing {
		state.FolderMissing = a.settings.DefaultDir
	}
	return state
}

// GetCategories: Kategoriler sayfasının sol listesi.
func (a *App) GetCategories() []CategoryListItem {
	return a.categoryList()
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
	ctx := a.window.current()
	if ctx == nil {
		return "", nil
	}
	return runtime.OpenDirectoryDialog(ctx, runtime.OpenDialogOptions{Title: "Klasör seç"})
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

	res, serr := runScan(resolved, a.settings.IncludeSubdirs, a.settings.PreserveStructure, a.cats, a.settings.Rules, a.settings.skipOptions())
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
	// Taşıma sürerken pencere kapatılıp açılırsa yeni taramanın planı
	// silinmesin diye plan baştan boşaltılıyor.
	a.plan = nil

	result := a.moveAndRecord(root, toMove, historySourceManual, func(done, total int, relPath string) {
		a.emit("move-progress", MoveProgress{Done: done, Total: total, RelPath: relPath})
	})
	result.Skipped = skippedCount
	result.SkippedSize = skippedSize

	a.lastResult = &result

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
	themeChanged := s.Theme != a.settings.Theme || !slices.Equal(s.CustomPalette, a.settings.CustomPalette)
	watchRelated := s.AutoWatch != a.settings.AutoWatch ||
		s.WatchTopLevelOnly != a.settings.WatchTopLevelOnly ||
		s.WatchDelaySeconds != a.settings.WatchDelaySeconds
	startupChanged := s.StartWithWindows != a.settings.StartWithWindows

	// Kurallar sadece SaveRules ile değişir. Arayüzdeki ayar nesnesi eski
	// bir kural listesi taşıyor olabilir; onun kuralları ezmesini önlüyoruz.
	s.Rules = a.settings.Rules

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
	if themeChanged {
		updateWindowTheme(a.window.current(), a.settings)
	}
	return a.settings, nil
}

// ---------------------------------------------------------------------
// Kurallar (ad / boyut / yaş) — mantık rules.go'da
// ---------------------------------------------------------------------

// GetRules: Kurallar sayfasının listesi.
func (a *App) GetRules() []Rule {
	if a.settings.Rules == nil {
		return []Rule{}
	}
	return a.settings.Rules
}

// SaveRules: Kurallar sayfasındaki tüm listeyi (sırasıyla) kaydeder.
// Hatalı bir kural varsa hiçbir şey kaydedilmez ve hata döner.
func (a *App) SaveRules(rules []Rule) ([]Rule, error) {
	clean, err := normalizeRules(rules)
	if err != nil {
		return a.GetRules(), err
	}
	a.settings.Rules = clean
	if err := saveSettings(a.settings); err != nil {
		return a.GetRules(), err
	}
	// Otomatik izleme açıksa yeni kurallarla yeniden başlat.
	if a.watcher != nil {
		a.stopWatching()
		a.startWatching()
	}
	return a.GetRules(), nil
}

// ---------------------------------------------------------------------
// Kopyalar — mantık duplicates.go'da
// ---------------------------------------------------------------------

// DuplicateScan: Kopyalar sayfasının ihtiyaç duyduğu tarama sonucu.
type DuplicateScan struct {
	Root        string           `json:"root"`
	Groups      []DuplicateGroup `json:"groups"`
	TotalWasted int64            `json:"totalWasted"`
	ExtraCount  int              `json:"extraCount"` // taşınabilecek fazla kopya sayısı
	Error       string           `json:"error,omitempty"`
}

// FindDuplicates: seçili klasörde içeriği aynı olan dosyaları arar.
func (a *App) FindDuplicates() DuplicateScan {
	resolved, err := resolveDownloadsDir(a.folderPath)
	if err != nil {
		return DuplicateScan{Error: err.Error()}
	}
	managed := managedSetWithRules(a.cats, a.settings.Rules)
	groups, ferr := findDuplicates(resolved, a.settings.IncludeSubdirs, managed, a.settings.skipOptions())
	if ferr != nil {
		return DuplicateScan{Root: resolved, Error: ferr.Error()}
	}
	a.dupRoot = resolved
	a.dupGroups = groups

	res := DuplicateScan{Root: resolved, Groups: groups}
	if res.Groups == nil {
		res.Groups = []DuplicateGroup{}
	}
	for _, g := range groups {
		res.TotalWasted += g.Wasted
		res.ExtraCount += len(g.Files) - 1
	}
	a.appendLog(fmt.Sprintf("[KOPYA] Tarama tamamlandı: %d grup, %d fazla kopya.", len(groups), res.ExtraCount))
	return res
}

// MoveDuplicates: işaretli fazla kopyaları "Duplicates" klasörüne taşır
// (silmez) ve Geçmiş'e yazar. relPaths, son FindDuplicates sonucundaki
// fazla kopyalardan seçilenlerdir.
func (a *App) MoveDuplicates(relPaths []string) (*moveResult, error) {
	if a.dupRoot == "" || len(a.dupGroups) == 0 {
		return nil, fmt.Errorf("önce kopyaları tara")
	}
	if len(relPaths) == 0 {
		return nil, fmt.Errorf("işaretli kopya yok")
	}
	plan := duplicateMovePlan(a.dupRoot, a.dupGroups, relPaths)
	if len(plan) == 0 {
		return nil, fmt.Errorf("işaretli kopya yok")
	}
	result := a.moveAndRecord(a.dupRoot, plan, historySourceManual, nil)
	a.lastResult = &result
	a.dupGroups = nil
	a.tray.refreshStatus()
	return &result, nil
}

// ---------------------------------------------------------------------
// Kategoriler
// ---------------------------------------------------------------------

// CategoryListItem: Kategoriler sayfasının sol listesindeki tek bir satır.
type CategoryListItem struct {
	Folder      string `json:"folder"`
	DisplayName string `json:"displayName"`
	ColorIndex  int    `json:"colorIndex"`
	Count       int    `json:"count"`
}

// CategoryDetail: Kategoriler sayfasının editör panelinin ihtiyaç duyduğu
// tüm veri.
type CategoryDetail struct {
	Folder      string   `json:"folder"`
	DisplayName string   `json:"displayName"`
	ColorIndex  int      `json:"colorIndex"`
	Extensions  []string `json:"extensions"`
	IsBuiltin   bool     `json:"isBuiltin"`
	IsOthers    bool     `json:"isOthers"`
}

// builtinCategoryColorIndex: 7 yerleşik kategorinin colorPickerPresets
// içindeki varsayılan renk sırası (theme.go'daki eski categoryStyles ile
// aynı sıra).
var builtinCategoryColorIndex = map[string]int{
	"Images":     0,
	"Videos":     1,
	"Audio":      2,
	"Documents":  3,
	"Archives":   4,
	"Installers": 5,
	OthersFolder: 6,
}

// categoryColorIndex: bir kategorinin etkin renk indeksini döner — önce
// kullanıcının Ayarlar'dan kalıcı olarak seçtiği renge, yoksa yerleşik
// kategorilerin kendi rengine, o da yoksa (özel kategori) "Diğer" grisine
// bakar.
func (a *App) categoryColorIndex(folder string) int {
	if idx, ok := a.settings.CategoryColorIndex[folder]; ok {
		return idx
	}
	if idx, ok := builtinCategoryColorIndex[folder]; ok {
		return idx
	}
	return 6
}

// categoryDisplayNameFor: Ayarlar'da kalıcı olarak kaydedilmiş özel adı,
// yoksa ui_format.go'daki yerleşik Türkçe adı döner.
func (a *App) categoryDisplayNameFor(folder string) string {
	if name, ok := a.settings.CategoryDisplayNames[folder]; ok && name != "" {
		return name
	}
	return categoryDisplayName(folder)
}

// SetCategoryColor: Kategoriler sayfasındaki renk noktalarından biri
// seçildiğinde çağrılır; kalıcıdır.
func (a *App) SetCategoryColor(folder string, colorIndex int) (CategoryDetail, error) {
	if a.settings.CategoryColorIndex == nil {
		a.settings.CategoryColorIndex = map[string]int{}
	}
	a.settings.CategoryColorIndex[folder] = colorIndex
	if err := saveSettings(a.settings); err != nil {
		return a.GetCategoryDetail(folder), err
	}
	return a.GetCategoryDetail(folder), nil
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

// categoryList: Kategoriler sayfasının sol listesi için ad/renk/uzantı
// sayısıyla birlikte tüm kategorileri döner.
func (a *App) categoryList() []CategoryListItem {
	names := a.categoryFolderNames()
	counts := map[string]int{}
	for _, f := range a.cats {
		counts[f]++
	}
	out := make([]CategoryListItem, len(names))
	for i, f := range names {
		out[i] = CategoryListItem{
			Folder:      f,
			DisplayName: a.categoryDisplayNameFor(f),
			ColorIndex:  a.categoryColorIndex(f),
			Count:       counts[f],
		}
	}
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
		Folder:      folder,
		DisplayName: a.categoryDisplayNameFor(folder),
		ColorIndex:  a.categoryColorIndex(folder),
		Extensions:  exts,
		IsBuiltin:   isBuiltinCategory(folder),
		IsOthers:    folder == OthersFolder,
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

// SaveCategoryFields: Kategoriler sayfasındaki "Ad" ve "Hedef klasör adı"
// alanlarının "Kaydet" düğmesi — ikisini birden kalıcı olarak kaydeder.
// Hedef klasör adı değişirse, o kategoriye ait tüm uzantılar ve kayıtlı
// ad/renk de yeni anahtara taşınır.
func (a *App) SaveCategoryFields(oldFolder, newFolder, displayName string) (CategoryDetail, error) {
	target := oldFolder
	newFolder = strings.TrimSpace(newFolder)
	if newFolder != "" && newFolder != oldFolder && oldFolder != OthersFolder {
		for ext, f := range a.cats {
			if f == oldFolder {
				a.cats[ext] = newFolder
			}
		}
		if a.settings.CategoryDisplayNames != nil {
			if v, ok := a.settings.CategoryDisplayNames[oldFolder]; ok {
				delete(a.settings.CategoryDisplayNames, oldFolder)
				if a.settings.CategoryDisplayNames == nil {
					a.settings.CategoryDisplayNames = map[string]string{}
				}
				a.settings.CategoryDisplayNames[newFolder] = v
			}
		}
		if a.settings.CategoryColorIndex != nil {
			if v, ok := a.settings.CategoryColorIndex[oldFolder]; ok {
				delete(a.settings.CategoryColorIndex, oldFolder)
				a.settings.CategoryColorIndex[newFolder] = v
			}
		}
		target = newFolder
		if err := a.saveCategoriesFile(); err != nil {
			return a.GetCategoryDetail(target), err
		}
	}

	name := strings.TrimSpace(displayName)
	if a.settings.CategoryDisplayNames == nil {
		a.settings.CategoryDisplayNames = map[string]string{}
	}
	if name == "" {
		delete(a.settings.CategoryDisplayNames, target)
	} else {
		a.settings.CategoryDisplayNames[target] = name
	}
	if err := saveSettings(a.settings); err != nil {
		return a.GetCategoryDetail(target), err
	}
	return a.GetCategoryDetail(target), nil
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

func (a *App) DeleteCategory(folder string) ([]CategoryListItem, error) {
	if folder == OthersFolder {
		return a.categoryList(), nil
	}
	for ext, f := range a.cats {
		if f == folder {
			delete(a.cats, ext)
		}
	}
	delete(a.settings.CategoryDisplayNames, folder)
	delete(a.settings.CategoryColorIndex, folder)
	_ = saveSettings(a.settings)
	if err := a.saveCategoriesFile(); err != nil {
		return a.categoryList(), err
	}
	return a.categoryList(), nil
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
	delete(a.settings.CategoryDisplayNames, folder)
	delete(a.settings.CategoryColorIndex, folder)
	_ = saveSettings(a.settings)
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
	if a.configPath == "" {
		dir, err := appConfigDir()
		if err != nil {
			return err
		}
		a.configPath = filepath.Join(dir, "categories.json")
	}
	return saveCategoriesFile(a.configPath, a.cats)
}

// ImportCategories/ExportCategories: dosya iletişim kutuları.
func (a *App) ImportCategories() ([]CategoryListItem, error) {
	ctx := a.window.current()
	if ctx == nil {
		return a.categoryList(), nil
	}
	path, err := runtime.OpenFileDialog(ctx, runtime.OpenDialogOptions{
		Title:   "Kategorileri içe aktar",
		Filters: []runtime.FileFilter{{DisplayName: "JSON", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return a.categoryList(), err
	}
	imported, err := readCategories(path)
	if err != nil {
		return a.categoryList(), err
	}
	a.cats = mergeCategories(a.cats, imported)
	if err := a.saveCategoriesFile(); err != nil {
		return a.categoryList(), err
	}
	return a.categoryList(), nil
}

func (a *App) ExportCategories() error {
	ctx := a.window.current()
	if ctx == nil {
		return nil
	}
	path, err := runtime.SaveFileDialog(ctx, runtime.SaveDialogOptions{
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
		Rules:             a.settings.Rules,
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
			a.emit("auto-move", total)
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

	managed := managedSetWithRules(a.cats, a.settings.Rules)
	plan, perr := buildPlan(resolved, a.settings.IncludeSubdirs, a.settings.PreserveStructure, a.cats, a.settings.Rules, managed, a.settings.skipOptions())
	if perr != nil {
		a.appendLog("[HATA] Şimdi tara: " + perr.Error())
		return
	}
	result := a.moveAndRecord(resolved, plan, historySourceManual, nil)
	a.appendLog(fmt.Sprintf("[İZLEME] Şimdi tara tamamlandı: %d taşındı, %d hata.", result.Moved, result.Errors))
	a.tray.refreshStatus()
	a.emit("rescan-needed", nil)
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
	a.emit("notify", map[string]string{"title": title, "body": body})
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
