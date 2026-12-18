package main

import (
	"sync"
	"testing"
)

// Eski hata: onUI(), "ana goroutine'deyiz" tespitini Fyne sürücüsünün
// (var olmayan) bir IsEventThread() metoduna bakarak yapıyordu; bu metot
// hiçbir sürücüde bulunmadığından tespit her zaman başarısız oluyor ve
// onUI zaten ana goroutine'deyken bile Fyne'ın DoFromGoroutine'ini
// çağırıyordu. Bu da Fyne'ın "*** Error in Fyne call thread ***" uyarısını
// tetikliyordu. Bu test, kendi goroutineID() tabanlı tespitimizin doğru
// çalıştığını, Fyne'a veya bir uygulamaya ihtiyaç duymadan doğrular.
func TestIsMainGoroutine(t *testing.T) {
	prev := mainGoroutineID
	defer func() { mainGoroutineID = prev }()

	markMainGoroutine()

	if !isMainGoroutine() {
		t.Fatal("markMainGoroutine() çağrıldığı goroutine'de isMainGoroutine() true dönmeli")
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		if isMainGoroutine() {
			t.Error("başka bir goroutine'de isMainGoroutine() false dönmeli")
		}
	}()
	wg.Wait()
}

// onUI, ana goroutine'de çağrıldığında fonksiyonu eşzamanlı (doğrudan)
// çalıştırmalı; bu, fyne.CurrentApp() nil olsa bile (ör. testlerde) geçerli
// olmalı.
func TestOnUIRunsSynchronouslyOnMainGoroutine(t *testing.T) {
	prev := mainGoroutineID
	defer func() { mainGoroutineID = prev }()
	markMainGoroutine()

	called := false
	onUI(func() { called = true })

	if !called {
		t.Fatal("onUI, ana goroutine'de fonksiyonu hemen çalıştırmalı")
	}
}
