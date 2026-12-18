package main

import (
	"fmt"
	"path/filepath"
	"runtime"

	"fyne.io/systray"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Bu dosya, eskiden Fyne'ın desktop.App.SetSystemTrayMenu'süyle kurulan
// sistem tepsisi menüsünün Wails karşılığıdır. Wails v2'nin kendi tepsi
// desteği olmadığından fyne.io/systray (zaten dolaylı bağımlılık olarak
// mevcuttu) bağımsız olarak kullanılıyor; pencereyi göstermek/gizlemek ve
// uygulamadan çıkmak için Wails'in runtime paketi çağrılıyor.

type trayController struct {
	app *App

	statusItem *systray.MenuItem
	pauseItem  *systray.MenuItem
	undoItem   *systray.MenuItem

	started bool
}

func newTrayController(app *App) *trayController {
	return &trayController{app: app}
}

// start: tepsi simgesini ayrı bir iş parçacığında (kendi mesaj döngüsüyle)
// başlatır; Wails'in kendi pencere döngüsünü engellemez.
func (t *trayController) start() {
	go func() {
		runtime.LockOSThread()
		systray.Run(t.onReady, func() {})
	}()
}

func (t *trayController) stop() {
	if t.started {
		systray.Quit()
	}
}

func (t *trayController) onReady() {
	t.started = true
	systray.SetTitle("Downloads Cleaner")
	systray.SetTooltip("Downloads Cleaner")

	t.statusItem = systray.AddMenuItem("", "")
	t.statusItem.Disable()
	systray.AddSeparator()

	showItem := systray.AddMenuItem("Pencereyi aç", "Pencereyi göster")
	t.pauseItem = systray.AddMenuItem("Otomatik taşımayı duraklat", "")
	t.undoItem = systray.AddMenuItem("Son taşımayı geri al", "")
	scanItem := systray.AddMenuItem("Şimdi tara", "Beklemeden tara ve taşı")
	systray.AddSeparator()
	quitItem := systray.AddMenuItem("Çıkış", "Uygulamadan çık")

	t.refreshStatus()

	for {
		select {
		case <-showItem.ClickedCh:
			wailsruntime.WindowShow(t.app.ctx)
		case <-t.pauseItem.ClickedCh:
			t.app.toggleWatchPause()
		case <-t.undoItem.ClickedCh:
			_, _ = t.app.UndoLast()
		case <-scanItem.ClickedCh:
			t.app.ScanNow()
		case <-quitItem.ClickedCh:
			wailsruntime.Quit(t.app.ctx)
			return
		}
	}
}

// refreshStatus: tepsi menüsündeki devre dışı durum satırını ve
// duraklat/devam et, geri al öğelerinin metin/etkin durumunu, mevcut
// izleme ve geçmiş durumuna göre günceller.
func (t *trayController) refreshStatus() {
	if t == nil || !t.started {
		return
	}
	a := t.app

	switch {
	case a.watcher == nil:
		t.statusItem.SetTitle("Otomatik taşıma kapalı")
		t.pauseItem.SetTitle("Otomatik taşımayı duraklat")
		t.pauseItem.Disable()
	case a.watcher.Paused():
		t.statusItem.SetTitle(fmt.Sprintf("Otomatik taşıma duraklatıldı · %s", filepath.Base(a.watchRoot)))
		t.pauseItem.SetTitle("Devam et")
		t.pauseItem.Enable()
	default:
		t.statusItem.SetTitle(fmt.Sprintf("Otomatik taşıma açık · %s izleniyor", filepath.Base(a.watchRoot)))
		t.pauseItem.SetTitle("Otomatik taşımayı duraklat")
		t.pauseItem.Enable()
	}

	t.refreshUndoLabel()
}

// refreshUndoLabel: "Son taşımayı geri al" öğesinin metnine, en son
// kaydedilen taşıma grubundaki dosya sayısını ekler; hiç geçmiş yoksa
// öğeyi devre dışı bırakır.
func (t *trayController) refreshUndoLabel() {
	batches, err := loadHistory()
	idx := -1
	if err == nil {
		idx = latestUndoableIndex(batches)
	}
	if idx == -1 {
		t.undoItem.SetTitle("Son taşımayı geri al")
		t.undoItem.Disable()
		return
	}
	last := batches[idx]
	t.undoItem.SetTitle(fmt.Sprintf("Son taşımayı geri al (%d dosya)", len(last.Entries)))
	t.undoItem.Enable()
}

// toggleWatchPause: tepsi menüsünden otomatik taşımayı duraklatır/devam
// ettirir. İzleme açık değilse hiçbir şey yapmaz.
func (a *App) toggleWatchPause() {
	if a.watcher == nil {
		return
	}
	paused := !a.watcher.Paused()
	a.watcher.SetPaused(paused)
	if paused {
		a.appendLog("[İZLEME] Otomatik taşıma duraklatıldı.")
	} else {
		a.appendLog("[İZLEME] Otomatik taşıma devam ediyor.")
	}
	a.tray.refreshStatus()
}
