package main

import (
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
)

// TestBuildShellDoesNotHang: 2026-12-18'de yakalanan gerçek bir hatanın
// regresyon testi. widget.Check.SetChecked ve widget.Select.SetSelected,
// Fyne'da, verilen değer widget'ın mevcut (varsayılan) değerinden farklıysa
// OnChanged'i HEMEN çağırıyor — biz onu tetiklemek istemesek bile. Ayarlar/
// Düzenle sayfalarındaki onay kutuları "NewCheck + SetChecked(true)"
// deseniyle kurulduğunda ve OnChanged içinde gs.refreshShell() çağrıldığında,
// bu durum sonsuz bir "sayfa yeniden kur -> yeni Check -> SetChecked ->
// OnChanged -> sayfa yeniden kur -> ..." döngüsüne yol açıyordu. Döngü ana
// goroutine'de, pencere hiç gösterilmeden (w.ShowAndRun() çağrılmadan) önce
// başladığından kullanıcıya hiçbir arayüz görünmüyor, program yalnızca CPU
// tüketerek asılı kalıyordu. Bu test, her sayfanın makul bir sürede
// kurulduğunu doğrulayarak aynı hatanın tekrar girmesini engeller.
func TestBuildShellDoesNotHang(t *testing.T) {
	withTempConfigDir(t)

	a := test.NewApp()
	defer test.NewApp() // bir sonraki testin de temiz bir app alması için

	settings := defaultSettings()
	applyThemeSetting(a, settings.Theme) // cat-images vb. özel renk adlarını tanıyan gerçek tema

	gs := &guiState{
		app:      a,
		win:      test.NewWindow(nil),
		settings: settings,
		cats:     cloneCategories(defaultCategories),
		page:     "edit",
		editView: "scan",
	}

	pages := []string{"edit", "categories", "history", "settings"}
	for _, p := range pages {
		p := p
		done := make(chan struct{})
		go func() {
			gs.page = p
			_ = gs.buildShell()
			close(done)
		}()

		select {
		case <-done:
			// Beklenen: hemen dönmeli.
		case <-time.After(2 * time.Second):
			t.Fatalf("buildShell(%q) 2 saniye içinde dönmedi — muhtemelen sonsuz yeniden-kurma döngüsü", p)
		}
	}
}
