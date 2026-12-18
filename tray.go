package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// setupTray: masaüstü desteği varsa (Windows/macOS/Linux) sistem tepsisine
// bir menü ekler ve pencere kapatma düğmesini "gizle" olarak değiştirir.
// Mobil/web gibi masaüstü olmayan platformlarda sessizce hiçbir şey yapmaz.
func setupTray(a fyne.App, w fyne.Window) {
	desk, ok := a.(desktop.App)
	if !ok {
		return
	}

	menu := fyne.NewMenu("Downloads Cleaner",
		fyne.NewMenuItem("Göster", func() {
			w.Show()
			w.RequestFocus()
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("Çıkış", func() {
			a.Quit()
		}),
	)
	desk.SetSystemTrayMenu(menu)

	// Pencere kapatma (X) düğmesine basılınca uygulamayı tamamen kapatmak
	// yerine tepsiye küçült: kullanıcı "Çıkış" ile bilinçli olarak kapatır.
	w.SetCloseIntercept(func() {
		w.Hide()
	})
}
