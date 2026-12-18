package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// variantTheme: Fyne'ın varsayılan temasını sarmalayıp rengini her zaman
// sabit bir açık/koyu varyanta zorlar. Böylece kullanıcı işletim sistemi
// ayarından bağımsız olarak "Açık" veya "Koyu" temayı seçebilir.
type variantTheme struct {
	variant fyne.ThemeVariant
}

func (t *variantTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	return theme.DefaultTheme().Color(name, t.variant)
}

func (t *variantTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (t *variantTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (t *variantTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}

// applyThemeSetting: ayarlardaki tema tercihini ("system"/"light"/"dark")
// uygulamaya uygular.
func applyThemeSetting(a fyne.App, mode string) {
	switch mode {
	case "light":
		a.Settings().SetTheme(&variantTheme{variant: theme.VariantLight})
	case "dark":
		a.Settings().SetTheme(&variantTheme{variant: theme.VariantDark})
	default:
		a.Settings().SetTheme(theme.DefaultTheme())
	}
}
