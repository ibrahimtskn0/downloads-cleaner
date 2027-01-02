package main

import (
	"context"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Bu dosya Sistem temasının Go tarafıdır: hazır paletler ve pencerenin
// sayfa dışında kalan yerleri (başlık çubuğu, sayfa yüklenene kadar görünen
// zemin). Sayfanın kendisini frontend/css/sistem.css boyar.

// ThemePalette: her palet üç renktir (zemin, vurgu, parlak); diğer bütün
// tonlar bunlardan karıştırılır.
type ThemePalette struct {
	Value  string    `json:"value"` // Settings.Theme değeri
	Name   string    `json:"name"`
	Colors [3]string `json:"colors"`
}

var themePalettes = []ThemePalette{
	{"sistem-mavi", "Sistem mavisi", [3]string{"#05080F", "#3DA5FF", "#EAF6FF"}},
	{"sistem-kirmizi", "Yayın kırmızısı", [3]string{"#0F0507", "#FF4D5E", "#FFECEE"}},
	{"sistem-mor", "Gölge moru", [3]string{"#0A0614", "#9B5CFF", "#F2EAFF"}},
	{"sistem-yesil", "Zehir yeşili", [3]string{"#040D0A", "#2EE6A0", "#E6FFF5"}},
	{"sistem-altin", "Hükümdar altını", [3]string{"#0D0A04", "#FFB547", "#FFF6E5"}},
}

const (
	sistemThemePrefix = "sistem-"
	customThemeValue  = "sistem-ozel" // renkler Settings.CustomPalette'te
)

// GetThemePalettes: Ayarlar sayfasındaki tema seçicinin hazır paletleri.
func (a *App) GetThemePalettes() []ThemePalette {
	return themePalettes
}

type rgb struct{ r, g, b uint8 }

func (c rgb) winColor() int32 { return windows.RGB(c.r, c.g, c.b) }

// parsePalette: "#rrggbb" biçiminde tam üç renk bekler.
func parsePalette(hex []string) (colors [3]rgb, ok bool) {
	if len(hex) != len(colors) {
		return colors, false
	}
	for i, h := range hex {
		digits, found := strings.CutPrefix(h, "#")
		n, err := strconv.ParseUint(digits, 16, 24)
		if !found || len(digits) != 6 || err != nil {
			return [3]rgb{}, false
		}
		colors[i] = rgb{uint8(n >> 16), uint8(n >> 8), uint8(n)}
	}
	return colors, true
}

// sistemColors: seçili Sistem paletinin renkleri; klasik temalarda ok false.
// Ayar dosyası bozuksa ya da palet tanınmıyorsa ilk palete düşülür.
func sistemColors(s Settings) (colors [3]rgb, ok bool) {
	if !strings.HasPrefix(s.Theme, sistemThemePrefix) {
		return colors, false
	}
	if s.Theme == customThemeValue {
		if colors, ok = parsePalette(s.CustomPalette); ok {
			return colors, true
		}
	}
	for _, p := range themePalettes {
		if p.Value == s.Theme {
			return parsePalette(p.Colors[:])
		}
	}
	return parsePalette(themePalettes[0].Colors[:])
}

// mixColors: CSS'teki color-mix(in srgb, a, b %percent) ile aynı karışım.
func mixColors(a, b rgb, percent int) rgb {
	mix := func(x, y uint8) uint8 {
		return uint8((int(x)*(100-percent) + int(y)*percent + 50) / 100)
	}
	return rgb{mix(a.r, b.r), mix(a.g, b.g), mix(a.b, b.b)}
}

// windowBackground: sayfa yüklenene kadar görünen pencere zemini.
func windowBackground(s Settings) rgb {
	if colors, ok := sistemColors(s); ok {
		return colors[0]
	}
	if s.Theme == "dark" {
		return rgb{18, 20, 26} // style.css'teki koyu --bg
	}
	return rgb{244, 245, 249} // style.css'teki açık --bg
}

// defaultTitleColor: DWMWA_COLOR_DEFAULT, yani Windows'un kendi rengi.
const defaultTitleColor int32 = -1

// titleBar: Wails bu nesneyi pencere her öne gelip arkada kaldığında yeniden
// okur; renkleri burada değiştirmek açık pencere için de yeterlidir.
var titleBar = &windows.ThemeSettings{}

// setTitleBar: başlık çubuğunun renklerini ayarlar, kullanılacak Windows
// temasını döndürür. Özel renkler Windows 11 ister, 10'da etkisizdir.
func setTitleBar(s Settings) windows.Theme {
	colors, ok := sistemColors(s)
	if !ok {
		const d = defaultTitleColor
		*titleBar = windows.ThemeSettings{
			DarkModeTitleBar: d, DarkModeTitleText: d, DarkModeBorder: d,
			DarkModeTitleBarInactive: d, DarkModeTitleTextInactive: d, DarkModeBorderInactive: d,
			LightModeTitleBar: d, LightModeTitleText: d, LightModeBorder: d,
			LightModeTitleBarInactive: d, LightModeTitleTextInactive: d, LightModeBorderInactive: d,
		}
		return windows.SystemDefault
	}
	base, accent, bright := colors[0], colors[1], colors[2]
	bar := mixColors(base, accent, 14).winColor()
	titleBar.DarkModeTitleBar, titleBar.DarkModeTitleBarInactive = bar, bar
	titleBar.DarkModeTitleText = bright.winColor()
	titleBar.DarkModeTitleTextInactive = mixColors(base, bright, 66).winColor()
	titleBar.DarkModeBorder = mixColors(base, accent, 50).winColor()
	titleBar.DarkModeBorderInactive = mixColors(base, accent, 27).winColor()
	return windows.Dark
}

// applySavedTheme: açılacak pencerenin seçeneklerine kayıtlı temayı ekler.
func applySavedTheme(opts *options.App) *options.App {
	s, _ := loadSettings() // okunamazsa varsayılan ayarlar döner
	bg := windowBackground(s)
	opts.BackgroundColour = options.NewRGB(bg.r, bg.g, bg.b)
	opts.Windows = &windows.Options{
		Theme:                setTitleBar(s),
		CustomTheme:          titleBar,
		IsZoomControlEnabled: true, // Windows seçenekleri verilince Wails bunu kapatıyor
	}
	return opts
}

// updateWindowTheme: tema değişince açık pencereyi yeniden boyar.
func updateWindowTheme(ctx context.Context, s Settings) {
	if ctx == nil {
		return
	}
	if setTitleBar(s) == windows.Dark {
		runtime.WindowSetDarkTheme(ctx)
	} else {
		runtime.WindowSetSystemDefaultTheme(ctx)
	}
	bg := windowBackground(s)
	runtime.WindowSetBackgroundColour(ctx, bg.r, bg.g, bg.b, 255)
}
