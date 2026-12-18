package main

import (
	"embed"
	"io/fs"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

// Bu dosya, arayüzü (eskiden Fyne ile) başlatan gui.go'nun yerini alır.
// Arayüz artık Wails v2 ile, frontend/ altındaki düz HTML/CSS/JS dosyaları
// bir webview içinde gösterilerek çiziliyor; Go tarafı sadece veri/aksiyon
// sağlıyor (bkz. app.go).

//go:embed all:frontend
var assets embed.FS

func startWails() {
	app := NewApp()

	// Embed, "frontend/index.html" gibi klasör önekiyle gömüyor; Wails'in
	// "/" isteğinde index.html'i kökte bulabilmesi için önek soyuluyor.
	webAssets, err := fs.Sub(assets, "frontend")
	if err != nil {
		println("Hata: frontend varlıkları gömülemedi:", err.Error())
		return
	}

	err = wails.Run(&options.App{
		Title:             "Downloads Cleaner",
		Width:             1040,
		Height:            680,
		MinWidth:          1040,
		MinHeight:         680,
		DisableResize:     false,
		HideWindowOnClose: true, // pencere kapatma (X) düğmesi, çıkış yerine tepsiye gizler
		AssetServer: &assetserver.Options{
			Assets: webAssets,
		},
		BackgroundColour: options.NewRGB(244, 245, 249),
		OnStartup:        app.OnStartup,
		OnShutdown:       app.OnShutdown,
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		println("Hata:", err.Error())
	}
}
