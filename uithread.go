package main

import "runtime"

// mainGoroutineID: uygulamanın ana (Fyne olay/UI) goroutine'inin kimliği.
// startGUI() başında markMainGoroutine() ile bir kez kaydedilir.
var mainGoroutineID uint64

// goroutineID: şu an çalışan goroutine'in kimliğini runtime.Stack çıktısından
// ayrıştırarak okur. Go'nun resmi bir "goroutine ID" API'si olmadığı için
// (ve Fyne v2.7 de bunu dışarıya açmadığı için) aynı yöntemi kendi
// paketimizde tekrar uyguluyoruz.
func goroutineID() uint64 {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	data := buf[:n]

	// Çıktı "goroutine 123 [running]:" biçiminde başlar; "goroutine " kısmını
	// atlayıp ilk boşluğa kadar olan sayıyı okuyoruz.
	const prefix = "goroutine "
	if len(data) <= len(prefix) {
		return 0
	}
	data = data[len(prefix):]

	var id uint64
	for _, b := range data {
		if b < '0' || b > '9' {
			break
		}
		id = id*10 + uint64(b-'0')
	}
	return id
}

// markMainGoroutine: çağrıldığı goroutine'i "ana goroutine" olarak kaydeder.
// startGUI()'nin en başında, başka hiçbir goroutine başlatılmadan önce
// çağrılmalıdır.
func markMainGoroutine() {
	mainGoroutineID = goroutineID()
}

// isMainGoroutine: şu an ana (UI) goroutine'inde olup olmadığımızı söyler.
func isMainGoroutine() bool {
	return goroutineID() == mainGoroutineID
}
