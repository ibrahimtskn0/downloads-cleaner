package main

import (
	"context"
	"runtime/debug"
	"sync"
)

// windowManager: arayüz penceresinin ömrünü yönetir. Pencere (X) ile
// kapatılınca Wails döngüsü gerçekten biter ve tüm WebView2 süreçleri
// kapanır; tepsi simgesi ve klasör izleme ise bu süreçte çalışmaya devam
// eder. Tepsiden "Pencereyi aç" denince pencere sıfırdan kurulur.
type windowManager struct {
	run  func() error          // pencereyi açar, kapanana kadar bekler
	show func(context.Context) // açık pencereyi öne getirir
	quit func(context.Context) // açık pencereyi kapatır

	mu      sync.Mutex
	ctx     context.Context // açık pencerenin Wails context'i; kapalıyken nil
	running bool            // pencere açılıyor veya açık
	exiting bool
	wake    chan struct{} // kapalıyken bekleyen loop'u uyandırır
}

func newWindowManager(run func() error, show, quit func(context.Context)) *windowManager {
	return &windowManager{run: run, show: show, quit: quit, wake: make(chan struct{}, 1)}
}

// loop: pencereyi açar; kapanınca requestShow veya exit çağrılana kadar
// bekler. hidden ise ilk pencere için de bekler, yani uygulama yalnızca
// tepside başlar. Wails ana iş parçacığını gerektirdiğinden main'den
// çağrılmalı.
func (w *windowManager) loop(hidden bool) error {
	if hidden {
		<-w.wake
	}
	for {
		w.mu.Lock()
		if w.exiting {
			w.mu.Unlock()
			return nil
		}
		w.running = true
		// Pencere zaten açılıyor; eskiden kalan istek, kapatılınca onu
		// yeniden açmasın.
		select {
		case <-w.wake:
		default:
		}
		w.mu.Unlock()

		err := w.run()
		w.closing()
		if err != nil {
			return err
		}
		debug.FreeOSMemory()
		<-w.wake
	}
}

// opened: pencere hazır olunca Wails'in OnStartup'ından çağrılır.
func (w *windowManager) opened(ctx context.Context) {
	w.mu.Lock()
	if w.running {
		w.ctx = ctx
	}
	exiting := w.exiting
	w.mu.Unlock()
	if exiting {
		w.quit(ctx)
	}
}

// closing: pencere kapanmaya başladığı anda çağrılır. Bundan sonra gelen
// "Pencereyi aç" isteği, kapanan pencereye gitmek yerine yenisini açar.
func (w *windowManager) closing() {
	w.mu.Lock()
	w.running = false
	w.ctx = nil
	w.mu.Unlock()
}

// current: açık pencerenin context'i; pencere kapalıysa nil.
func (w *windowManager) current() context.Context {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.ctx
}

func (w *windowManager) requestShow() {
	w.mu.Lock()
	ctx := w.ctx
	if !w.running {
		w.signal()
	}
	w.mu.Unlock()
	if ctx != nil {
		w.show(ctx)
	}
}

func (w *windowManager) exit() {
	w.mu.Lock()
	w.exiting = true
	ctx := w.ctx
	w.mu.Unlock()
	w.signal()
	if ctx != nil {
		w.quit(ctx)
	}
}

func (w *windowManager) signal() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}
