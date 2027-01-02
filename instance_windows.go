//go:build windows

package main

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32                       = windows.NewLazySystemDLL("user32.dll")
	procAllowSetForegroundWindow = user32.NewProc("AllowSetForegroundWindow")
	procFindWindow               = user32.NewProc("FindWindowW")
)

// claimSingleInstance: uygulamanın bu oturumda tek kopya çalışmasını sağlar.
// İlk kopyada true döner ve sonraki kopyalar her açıldığında onShow'u çağırır.
// Zaten çalışan bir kopya varsa false döner; show ise ona penceresini
// göstermesini söyler.
func claimSingleInstance(name string, show bool, onShow func()) bool {
	namePtr, err := windows.UTF16PtrFromString(`Local\` + name)
	if err != nil {
		return true
	}
	event, err := windows.CreateEvent(nil, 0, 0, namePtr)
	if event == 0 {
		return true // kilit kurulamadı; uygulama yine de çalışsın
	}
	if err == windows.ERROR_ALREADY_EXISTS {
		if show {
			// Windows, öne geçme hakkını kullanıcının az önce başlattığı
			// bu sürece verir; çalışan kopyaya devrediyoruz.
			const anyProcess = ^uintptr(0)
			procAllowSetForegroundWindow.Call(anyProcess)
			_ = windows.SetEvent(event)
		}
		_ = windows.CloseHandle(event)
		return false
	}
	go func() {
		for {
			if r, werr := windows.WaitForSingleObject(event, windows.INFINITE); werr != nil || r != windows.WAIT_OBJECT_0 {
				return
			}
			onShow()
		}
	}()
	return true
}

// waitForTaskbar: görev çubuğu hazır olana kadar (en çok bir dakika) bekler.
// Windows açılışında ondan önce eklenen tepsi simgesi kaybolur ve systray
// bir daha denemez.
func waitForTaskbar() {
	class, err := windows.UTF16PtrFromString("Shell_TrayWnd")
	if err != nil {
		return
	}
	for i := 0; i < 240; i++ {
		if hwnd, _, _ := procFindWindow.Call(uintptr(unsafe.Pointer(class)), 0); hwnd != 0 {
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
}
