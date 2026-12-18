package main

import (
	"os"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Watcher: bir klasörü izleyip yeni/değişen dosyaları belirli bir
// bekleme süresinden sonra otomatik olarak organize eden yapı.
type Watcher struct {
	stop chan struct{}
}

// startWatcher: root klasörünü izlemeye başlar. Yeni bir dosya oluştuğunda
// veya yazılması tamamlandığında (indirme bittiğinde), debounce süresi
// kadar bekleyip hâlâ orada duruyorsa ve taşınabilir durumdaysa onMoved
// geri çağrısı üzerinden taşır. onLog, kullanıcıya gösterilecek durum
// mesajları için kullanılır.
func startWatcher(root string, cats Categories, extraSkip map[string]bool, preserveStructure bool, onLog func(string)) (*Watcher, error) {
	fw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	if err := fw.Add(root); err != nil {
		fw.Close()
		return nil, err
	}

	stop := make(chan struct{})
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
				info, statErr := os.Stat(ev.Name)
				if statErr != nil || info.IsDir() {
					continue
				}
				if pending[ev.Name] {
					continue
				}
				pending[ev.Name] = true
				go func(path string) {
					// İndirme tamamlanana kadar bekle.
					time.Sleep(2 * time.Second)
					pendingCh <- path
				}(ev.Name)
			case err, ok := <-fw.Errors:
				if !ok {
					return
				}
				if onLog != nil {
					onLog("[İZLEME HATASI] " + err.Error())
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
				delete(pending, path)
				name := filepath.Base(path)
				if shouldSkip(path, name, extraSkip) {
					continue
				}
				if _, statErr := os.Stat(path); statErr != nil {
					continue
				}
				rel, relErr := filepath.Rel(root, path)
				if relErr != nil {
					continue
				}
				category := getTargetFolder(name, cats)
				var destRel string
				if preserveStructure {
					destRel = filepath.Join(category, rel)
				} else {
					destRel = filepath.Join(category, name)
				}
				item := PlanItem{RelPath: rel, Category: category, DestPath: filepath.Join(root, destRel)}
				final, moveErr := moveFile(root, item)
				if moveErr != nil {
					if onLog != nil {
						onLog("[OTOMATİK-HATA] " + rel + ": " + moveErr.Error())
					}
					continue
				}
				_ = appendHistoryBatch(HistoryBatch{
					Time: time.Now(), Root: root,
					Entries: []HistoryEntry{{Source: path, Dest: final}},
				})
				if onLog != nil {
					onLog("[OTOMATİK] " + rel + " -> " + final)
				}
			}
		}
	}()

	return &Watcher{stop: stop}, nil
}

// Stop: izlemeyi durdurur.
func (w *Watcher) Stop() {
	if w == nil {
		return
	}
	close(w.stop)
}
