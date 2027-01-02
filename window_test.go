package main

import (
	"context"
	"testing"
	"time"
)

// fakeWindow: gerçek bir Wails penceresi yerine geçer.
type fakeWindow struct {
	*windowManager
	openedCh chan struct{}
	closeCh  chan struct{}
	shown    chan struct{}
	done     chan error
}

func startFakeWindow(t *testing.T, hidden bool) *fakeWindow {
	t.Helper()
	f := &fakeWindow{
		openedCh: make(chan struct{}, 8),
		closeCh:  make(chan struct{}, 8),
		shown:    make(chan struct{}, 8),
		done:     make(chan error, 1),
	}
	f.windowManager = newWindowManager(
		func() error {
			f.opened(context.Background())
			f.openedCh <- struct{}{}
			<-f.closeCh
			f.closing()
			return nil
		},
		func(context.Context) { f.shown <- struct{}{} },
		func(context.Context) { f.closeCh <- struct{}{} },
	)
	go func() { f.done <- f.loop(hidden) }()
	return f
}

func waitFor(t *testing.T, ch <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatalf("zaman aşımı: %s", what)
	}
}

func (f *fakeWindow) waitClosed(t *testing.T) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if f.current() == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("pencere kapanmadı")
}

func TestWindowReopensAfterClose(t *testing.T) {
	f := startFakeWindow(t, false)
	for i := 0; i < 3; i++ {
		waitFor(t, f.openedCh, "pencere açılmadı")

		// Açıkken yeni pencere kurulmaz, var olan öne gelir.
		f.requestShow()
		waitFor(t, f.shown, "açık pencere öne gelmedi")

		f.closeCh <- struct{}{} // kullanıcı X'e bastı
		f.waitClosed(t)
		select {
		case <-f.openedCh:
			t.Fatal("pencere istenmeden yeniden açıldı")
		case <-time.After(50 * time.Millisecond):
		}
		f.requestShow()
	}
	waitFor(t, f.openedCh, "pencere son kez açılmadı")
	f.exit()
	if err := <-f.done; err != nil {
		t.Fatal(err)
	}
}

func TestWindowExitWhileClosed(t *testing.T) {
	f := startFakeWindow(t, false)
	waitFor(t, f.openedCh, "pencere açılmadı")
	f.closeCh <- struct{}{}
	f.waitClosed(t)

	f.exit()
	select {
	case <-f.done:
	case <-time.After(2 * time.Second):
		t.Fatal("pencere kapalıyken çıkış çalışmadı")
	}
}

// TestWindowStartsHidden: tepside başlayınca pencere istenene kadar açılmaz;
// art arda gelen istekler tek pencere açar, kapatınca geri gelmez.
func TestWindowStartsHidden(t *testing.T) {
	f := startFakeWindow(t, true)
	select {
	case <-f.openedCh:
		t.Fatal("pencere istenmeden açıldı")
	case <-time.After(100 * time.Millisecond):
	}
	f.requestShow()
	waitFor(t, f.openedCh, "pencere açılmadı")
	f.closeCh <- struct{}{}
	f.waitClosed(t)
	select {
	case <-f.openedCh:
		t.Fatal("pencere kapatılınca yeniden açıldı")
	case <-time.After(100 * time.Millisecond):
	}
	f.exit()
	if err := <-f.done; err != nil {
		t.Fatal(err)
	}
}

// TestWindowIgnoresRequestBeforeStart: pencere açılmadan hemen önce gelen
// istek, o pencere kapatılınca yenisini açmamalı.
func TestWindowIgnoresRequestBeforeStart(t *testing.T) {
	runs := 0
	var w *windowManager
	w = newWindowManager(func() error {
		runs++
		w.closing()
		time.AfterFunc(100*time.Millisecond, w.exit)
		return nil
	}, nil, nil)
	w.requestShow()
	if err := w.loop(false); err != nil {
		t.Fatal(err)
	}
	if runs != 1 {
		t.Fatalf("pencere %d kez açıldı", runs)
	}
}

// TestWindowExitWhileHidden: hiç pencere açılmadan tepsiden çıkılabilmeli.
func TestWindowExitWhileHidden(t *testing.T) {
	f := startFakeWindow(t, true)
	f.exit()
	select {
	case <-f.done:
	case <-time.After(2 * time.Second):
		t.Fatal("pencere hiç açılmadan çıkış çalışmadı")
	}
}
