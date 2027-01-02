package main

import (
	"embed"
	"io/fs"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Bu dosya, arayüzü (eskiden Fyne ile) başlatan gui.go'nun yerini alır.
// Arayüz artık Wails v2 ile, frontend/ altındaki düz HTML/CSS/JS dosyaları
// bir webview içinde gösterilerek çiziliyor; Go tarafı sadece veri/aksiyon
// sağlıyor (bkz. app.go).

//go:embed all:frontend
var assets embed.FS

// startWails: uygulamayı başlatır. trayOnly ise pencere açılmaz, uygulama
// sistem tepsisinde bekler (Windows açılışında böyle başlar).
func startWails(trayOnly bool) {
	app := NewApp()

	// Embed, "frontend/index.html" gibi klasör önekiyle gömüyor; Wails'in
	// "/" isteğinde index.html'i kökte bulabilmesi için önek soyuluyor.
	webAssets, err := fs.Sub(assets, "frontend")
	if err != nil {
		println("Hata: frontend varlıkları gömülemedi:", err.Error())
		return
	}

	// Pencere her açılışta bununla sıfırdan kurulur (bkz. window.go).
	app.window = newWindowManager(func() error {
		return wails.Run(applySavedTheme(&options.App{
			Title:         "Downloads Cleaner",
			Width:         1040,
			Height:        680,
			MinWidth:      760,
			MinHeight:     520,
			DisableResize: false,
			Frameless:     true, // başlık çubuğunu sayfa çizer (frontend/js/window.js)
			AssetServer: &assetserver.Options{
				Assets: webAssets,
			},
			OnStartup:     app.OnStartup,
			OnBeforeClose: app.OnBeforeClose,
			Bind: []interface{}{
				app,
			},
		}))
	}, runtime.WindowShow, runtime.Quit)

	// Uygulama zaten çalışıyorsa ikinci kopya aynı dosyaları taşımaya
	// kalkmasın; açık olanın penceresini gösterip çıkar.
	if !claimSingleInstance("DownloadsCleaner", !trayOnly, app.window.requestShow) {
		return
	}

	app.start()
	defer app.shutdown()

	if err := app.window.loop(trayOnly); err != nil {
		println("Hata:", err.Error())
	}
}
