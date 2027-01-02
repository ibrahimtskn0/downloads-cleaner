package main

import (
	"reflect"
	"testing"

	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

func TestSistemColors(t *testing.T) {
	blue := [3]rgb{{5, 8, 15}, {61, 165, 255}, {234, 246, 255}}
	custom := []string{"#100a10", "#FF7AC8", "#ffffff"}
	tests := []struct {
		name    string
		theme   string
		palette []string
		want    [3]rgb
		ok      bool
	}{
		{"klasik koyu", "dark", nil, [3]rgb{}, false},
		{"windows'a uy", "system", nil, [3]rgb{}, false},
		{"klasik temada özel renkler yok sayılır", "light", custom, [3]rgb{}, false},
		{"hazır palet", "sistem-mavi", nil, blue, true},
		{"hazır palette özel renkler yok sayılır", "sistem-mavi", custom, blue, true},
		{"kendi renklerin", "sistem-ozel", custom, [3]rgb{{16, 10, 16}, {255, 122, 200}, {255, 255, 255}}, true},
		{"renkler eksik", "sistem-ozel", nil, blue, true},
		{"renk sayısı az", "sistem-ozel", custom[:2], blue, true},
		{"bozuk renk", "sistem-ozel", []string{"#100a10", "kırmızı", "#ffffff"}, blue, true},
		{"tanınmayan palet", "sistem-pembe", nil, blue, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := sistemColors(Settings{Theme: tt.theme, CustomPalette: tt.palette})
			if got != tt.want || ok != tt.ok {
				t.Fatalf("beklenen %v %v, alınan %v %v", tt.want, tt.ok, got, ok)
			}
		})
	}
}

func TestThemePalettesAreValid(t *testing.T) {
	palettes := (&App{}).GetThemePalettes()
	if len(palettes) != 5 {
		t.Fatalf("5 hazır palet beklenirdi, alınan: %d", len(palettes))
	}
	for _, p := range palettes {
		if _, ok := parsePalette(p.Colors[:]); !ok {
			t.Errorf("%s paletinin renkleri okunamıyor: %v", p.Value, p.Colors)
		}
	}
}

// CSS'teki color-mix(in srgb, zemin, vurgu %14) ile aynı sonucu vermeli;
// başlık çubuğu ile pencerenin içi ancak böyle aynı tonda olur.
func TestMixColors(t *testing.T) {
	a, b := rgb{5, 8, 15}, rgb{61, 165, 255}
	for percent, want := range map[int]rgb{0: a, 14: {13, 30, 49}, 100: b} {
		if got := mixColors(a, b, percent); got != want {
			t.Errorf("%%%d: beklenen %v, alınan %v", percent, want, got)
		}
	}
}

func TestApplySavedTheme(t *testing.T) {
	withTempConfigDir(t)

	opts := applySavedTheme(&options.App{})
	if want := options.NewRGB(244, 245, 249); !reflect.DeepEqual(opts.BackgroundColour, want) {
		t.Errorf("kayıt yokken zemin %v olmalı, alınan %v", want, opts.BackgroundColour)
	}
	if opts.Windows.Theme != windows.SystemDefault || opts.Windows.CustomTheme.DarkModeTitleBar != defaultTitleColor {
		t.Error("klasik temada başlık çubuğu Windows'un kendi renginde kalmalı")
	}
	if !opts.Windows.IsZoomControlEnabled {
		t.Error("Ctrl+tekerlek ile yakınlaştırma açık kalmalı")
	}

	s := defaultSettings()
	s.Theme = "sistem-mavi"
	if err := saveSettings(s); err != nil {
		t.Fatal(err)
	}
	opts = applySavedTheme(&options.App{})
	if want := options.NewRGB(5, 8, 15); !reflect.DeepEqual(opts.BackgroundColour, want) {
		t.Errorf("zemin paletten gelmeli: beklenen %v, alınan %v", want, opts.BackgroundColour)
	}
	if got, want := opts.Windows.CustomTheme.DarkModeTitleBar, windows.RGB(13, 30, 49); got != want {
		t.Errorf("başlık çubuğu %#x olmalı, alınan %#x", want, got)
	}
	if opts.Windows.Theme != windows.Dark {
		t.Error("Sistem temasında başlık çubuğu koyu olmalı")
	}

	// Klasik temaya dönünce başlık çubuğu da eski hâline dönmeli.
	setTitleBar(Settings{Theme: "dark"})
	if titleBar.DarkModeTitleBar != defaultTitleColor || titleBar.DarkModeBorder != defaultTitleColor {
		t.Error("klasik temaya dönünce başlık çubuğu rengi sıfırlanmalı")
	}
}

func TestCustomPaletteSaved(t *testing.T) {
	withTempConfigDir(t)
	s := defaultSettings()
	s.Theme = customThemeValue
	s.CustomPalette = []string{"#100a10", "#ff7ac8", "#ffffff"}
	if err := saveSettings(s); err != nil {
		t.Fatal(err)
	}
	got, err := loadSettings()
	if err != nil {
		t.Fatal(err)
	}
	if got.Theme != s.Theme || !reflect.DeepEqual(got.CustomPalette, s.CustomPalette) {
		t.Fatalf("özel renkler geri okunmalı, alınan: %q %v", got.Theme, got.CustomPalette)
	}
}
