package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Watcher: bir klasörü izleyip yeni/değişen dosyaları belirli bir
// bekleme süresinden sonra otomatik olarak organize eden yapı.
type Watcher struct {
	stop     chan struct{}
	stopOnce sync.Once
	paused   atomic.Bool
	batcher  *moveBatcher
}

// SetPaused: true verilirse, izleme açık kalır (olaylar hâlâ görülür) ama
// yeni dosyalar otomatik taşınmaz; false verilirse taşımaya devam eder.
func (w *Watcher) SetPaused(paused bool) {
	if w == nil {
		return
	}
	w.paused.Store(paused)
}

// Paused: izlemenin şu an duraklatılmış olup olmadığını döner.
func (w *Watcher) Paused() bool {
	if w == nil {
		return false
	}
	return w.paused.Load()
}

// watcherOptions: startWatcher'a verilen tüm ayarlar. Alan sayısı arttıkça
// tek tek parametre yerine bir seçenekler yapısı kullanmak çağrı yerlerini
// okunur tutuyor.
type watcherOptions struct {
	Root              string
	Cats              Categories
	Rules             []Rule // ad/boyut/yaş kuralları (rules.go); uzantıdan önce denenir
	Skip              skipOptions
	PreserveStructure bool
	Recursive         bool // true: alt klasörleri de izle; false: sadece en üst klasör
	DelaySeconds      int  // dosyayı taşımadan önce bekleme süresi (indirme bitsin diye)
	OnLog             func(string)
	// OnBatchMoved: bir "sessiz dönem" sonunda, o dönemde otomatik taşınan
	// dosyaların toplam sayısı ve kategoriye göre dağılımıyla çağrılır
	// (bildirim göstermek için). nil bırakılabilir.
	OnBatchMoved func(total int, byCategory map[string]int)
}

// moveBatcher: otomatik taşınan dosyaları, taşımalar arasında kısa bir
// sessiz dönem geçene kadar tek bir HistoryBatch'te biriktirir. Böylece
// aynı anda biten birkaç indirme, Geçmiş'te ve bildirimde tek bir grup
// olarak görünür (ör. "Otomatik taşıma: Görseller 2, Belgeler 1").
type moveBatcher struct {
	mu      sync.Mutex
	root    string
	quiet   time.Duration
	batch   HistoryBatch
	counts  map[string]int
	timer   *time.Timer
	onFlush func(total int, byCategory map[string]int)
}

func newMoveBatcher(root string, quiet time.Duration, onFlush func(int, map[string]int)) *moveBatcher {
	return &moveBatcher{
		root:    root,
		quiet:   quiet,
		counts:  make(map[string]int),
		onFlush: onFlush,
	}
}

func (b *moveBatcher) add(entry HistoryEntry, category string) {
	b.mu.Lock()
	if len(b.batch.Entries) == 0 {
		b.batch = HistoryBatch{Time: time.Now(), Root: b.root, Source: historySourceAuto}
	}
	b.batch.Entries = append(b.batch.Entries, entry)
	b.counts[category]++
	if b.timer != nil {
		b.timer.Stop()
	}
	b.timer = time.AfterFunc(b.quiet, b.flush)
	b.mu.Unlock()
}

// flush: birikmiş grubu geçmişe tek seferde yazar ve varsa onFlush'ı çağırır.
func (b *moveBatcher) flush() {
	b.mu.Lock()
	batch := b.batch
	counts := b.counts
	b.batch = HistoryBatch{}
	b.counts = make(map[string]int)
	b.mu.Unlock()

	if len(batch.Entries) == 0 {
		return
	}
	_ = appendHistoryBatch(batch)
	if b.onFlush != nil {
		b.onFlush(len(batch.Entries), counts)
	}
}

// addWatchDirsRecursive: root ve altındaki tüm klasörleri fsnotify
// izleyicisine ekler (yalnızca "alt klasörleri de izle" açıkken kullanılır).
func addWatchDirsRecursive(fw *fsnotify.Watcher, root string) {
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d == nil || !d.IsDir() {
			return nil
		}
		_ = fw.Add(path)
		return nil
	})
}

// startWatcher: opts.Root klasörünü izlemeye başlar. Yeni bir dosya
// oluştuğunda veya yazılması tamamlandığında (indirme bittiğinde),
// opts.DelaySeconds kadar bekleyip hâlâ orada duruyorsa ve taşınabilir
// durumdaysa otomatik olarak kategorisine taşır. opts.OnLog, kullanıcıya
// gösterilecek durum mesajları için kullanılır.
func startWatcher(opts watcherOptions) (*Watcher, error) {
	root := opts.Root
	delay := opts.DelaySeconds
	if delay <= 0 {
		delay = 10
	}

	fw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	if opts.Recursive {
		addWatchDirsRecursive(fw, root)
	} else if err := fw.Add(root); err != nil {
		fw.Close()
		return nil, err
	}

	w := &Watcher{
		stop:    make(chan struct{}),
		batcher: newMoveBatcher(root, 3*time.Second, opts.OnBatchMoved),
	}
	stop := w.stop
	// pending'e iki goroutine de erişir: biri olayları okur, diğeri taşır.
	var pendingMu sync.Mutex
	pending := make(map[string]bool)
	pendingCh := make(chan string, 64)

	go func() {
		defer fw.Close()
		for {
			select {
			case <-stop:
				return
			case ev, ok := <-fw.Events:
				if !ok {
					return
				}
				if ev.Op&(fsnotify.Create|fsnotify.Write|fsnotify.Rename) == 0 {
					continue
				}
				// İndirme sürerken aynı dosya için yüzlerce yazma olayı gelir;
				// zaten bekleyen dosya için diske hiç sorulmaz.
				pendingMu.Lock()
				waiting := pending[ev.Name]
				pendingMu.Unlock()
				if waiting {
					continue
				}
				info, statErr := os.Stat(ev.Name)
				if statErr != nil {
					continue
				}
				if info.IsDir() {
					// Yeni oluşturulan bir alt klasörü de (içinde zaten
					// dosya varsa onları da kapsayacak şekilde) izlemeye ekle.
					if opts.Recursive && ev.Op&fsnotify.Create != 0 {
						addWatchDirsRecursive(fw, ev.Name)
					}
					continue
				}
				pendingMu.Lock()
				pending[ev.Name] = true
				pendingMu.Unlock()
				// İndirme tamamlanana kadar bekle.
				path := ev.Name
				time.AfterFunc(time.Duration(delay)*time.Second, func() {
					select {
					case pendingCh <- path:
					case <-stop:
					}
				})
			case err, ok := <-fw.Errors:
				if !ok {
					return
				}
				if opts.OnLog != nil {
					opts.OnLog("[İZLEME HATASI] " + err.Error())
				}
			}
		}
	}()

	go func() {
		for {
			select {
			case <-stop:
				return
			case path := <-pendingCh:
				pendingMu.Lock()
				delete(pending, path)
				pendingMu.Unlock()
				if w.Paused() {
					continue
				}
				name := filepath.Base(path)
				if shouldSkip(path, name, opts.Skip) {
					continue
				}
				info, statErr := os.Stat(path)
				if statErr != nil {
					continue
				}
				rel, relErr := filepath.Rel(root, path)
				if relErr != nil {
					continue
				}
				category := resolveCategory(path, name, info, opts.Cats, opts.Rules, time.Now())
				var destRel string
				if opts.PreserveStructure {
					destRel = filepath.Join(category, rel)
				} else {
					destRel = filepath.Join(category, name)
				}
				item := PlanItem{RelPath: rel, Category: category, DestPath: filepath.Join(root, destRel)}
				final, moveErr := moveFile(root, item)
				if moveErr != nil {
					if opts.OnLog != nil {
						opts.OnLog("[OTOMATİK-HATA] " + rel + ": " + moveErr.Error())
					}
					continue
				}
				w.batcher.add(HistoryEntry{Source: path, Dest: final}, category)
				if opts.OnLog != nil {
					opts.OnLog("[OTOMATİK] " + rel + " -> " + final)
				}
			}
		}
	}()

	return w, nil
}

// Stop: izlemeyi durdurur. Birden fazla çağrılması güvenlidir (ör. hem
// pencere kapatılırken hem de tepsi menüsünden "Çıkış" seçilirken).
// Durmadan hemen önce, henüz "sessiz dönem" bekleyen birikmiş bir otomatik
// taşıma grubu varsa onu da geçmişe yazar.
func (w *Watcher) Stop() {
	if w == nil {
		return
	}
	w.stopOnce.Do(func() {
		close(w.stop)
		if w.batcher != nil {
			w.batcher.flush()
		}
	})
}
