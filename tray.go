package main

import (
	"fmt"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// setupTray: masaüstü desteği varsa (Windows/macOS/Linux) sistem tepsisine
// bir menü ekler ve pencere kapatma düğmesini "gizle" olarak değiştirir.
// Mobil/web gibi masaüstü olmayan platformlarda sessizce hiçbir şey yapmaz
// ve false döner (bu durumda çağıran taraf pencere kapatmayı normal şekilde
// ele almalıdır).
func setupTray(gs *guiState) bool {
	a := gs.app
	w := gs.win

	desk, ok := a.(desktop.App)
	if !ok {
		return false
	}

	gs.trayStatusItem = fyne.NewMenuItem("", nil)
	gs.trayStatusItem.Disabled = true

	showItem := fyne.NewMenuItem("Pencereyi aç", func() {
		w.Show()
		w.RequestFocus()
	})

	gs.trayPauseItem = fyne.NewMenuItem("Otomatik taşımayı duraklat", func() {
		gs.toggleWatchPause()
	})

	gs.trayUndoItem = fyne.NewMenuItem("Son taşımayı geri al", func() {
		gs.onUndo()
	})

	scanItem := fyne.NewMenuItem("Şimdi tara", func() {
		gs.scanNow()
	})

	// IsQuit=true: Fyne, menünün son öğesi zaten bir "çıkış" öğesi olarak
	// işaretlenmemişse kendi "Quit" öğesini otomatik ekliyor. Bunu burada
	// açıkça belirterek ikinci bir (İngilizce) çıkış öğesinin belirmesini
	// önlüyoruz.
	quitItem := fyne.NewMenuItem("Çıkış", func() {
		gs.shutdown()
		a.Quit()
	})
	quitItem.IsQuit = true

	menu := fyne.NewMenu("Downloads Cleaner",
		gs.trayStatusItem,
		fyne.NewMenuItemSeparator(),
		showItem,
		gs.trayPauseItem,
		gs.trayUndoItem,
		scanItem,
		fyne.NewMenuItemSeparator(),
		quitItem,
	)
	gs.trayMenu = menu
	desk.SetSystemTrayMenu(menu)

	gs.refreshTrayStatus()

	// Pencere kapatma (X) düğmesine basılınca uygulamayı tamamen kapatmak
	// yerine tepsiye küçült: kullanıcı yalnızca "Çıkış" ile bilinçli olarak
	// kapatır.
	w.SetCloseIntercept(func() {
		w.Hide()
	})

	return true
}

// refreshTrayStatus: tepsi menüsündeki devre dışı durum satırını ve
// duraklat/devam et, geri al öğelerinin metin/etkin durumunu, mevcut
// izleme ve geçmiş durumuna göre günceller.
func (gs *guiState) refreshTrayStatus() {
	if gs.trayMenu == nil {
		return
	}

	switch {
	case gs.watcher == nil:
		gs.trayStatusItem.Label = "Otomatik taşıma kapalı"
		gs.trayPauseItem.Label = "Otomatik taşımayı duraklat"
		gs.trayPauseItem.Disabled = true
	case gs.watcher.Paused():
		gs.trayStatusItem.Label = fmt.Sprintf("Otomatik taşıma duraklatıldı · %s", filepath.Base(gs.watchRoot))
		gs.trayPauseItem.Label = "Devam et"
		gs.trayPauseItem.Disabled = false
	default:
		gs.trayStatusItem.Label = fmt.Sprintf("Otomatik taşıma açık · %s izleniyor", filepath.Base(gs.watchRoot))
		gs.trayPauseItem.Label = "Otomatik taşımayı duraklat"
		gs.trayPauseItem.Disabled = false
	}

	gs.refreshTrayUndoLabel()

	gs.trayMenu.Refresh()
}

// refreshTrayUndoLabel: "Son taşımayı geri al" öğesinin metnine, en son
// kaydedilen taşıma grubundaki dosya sayısını ekler; hiç geçmiş yoksa
// öğeyi devre dışı bırakır.
func (gs *guiState) refreshTrayUndoLabel() {
	if gs.trayUndoItem == nil {
		return
	}

	batches, err := loadHistory()
	idx := -1
	if err == nil {
		idx = latestUndoableIndex(batches)
	}
	if idx == -1 {
		gs.trayUndoItem.Label = "Son taşımayı geri al"
		gs.trayUndoItem.Disabled = true
		return
	}

	last := batches[idx]
	gs.trayUndoItem.Label = fmt.Sprintf("Son taşımayı geri al (%d dosya)", len(last.Entries))
	gs.trayUndoItem.Disabled = false
}

// toggleWatchPause: tepsi menüsünden otomatik taşımayı duraklatır/devam
// ettirir. İzleme açık değilse hiçbir şey yapmaz.
func (gs *guiState) toggleWatchPause() {
	if gs.watcher == nil {
		return
	}
	paused := !gs.watcher.Paused()
	gs.watcher.SetPaused(paused)
	if paused {
		gs.appendLog("[İZLEME] Otomatik taşıma duraklatıldı.")
	} else {
		gs.appendLog("[İZLEME] Otomatik taşıma devam ediyor.")
	}
	gs.refreshTrayStatus()
}
