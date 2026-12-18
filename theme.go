package main

import (
	_ "embed"
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Bu dosya onaylanan tasarımın renk paletini, yazı tiplerini ve kategori
// renk/ikon eşlemesini içerir. Yol ve uzantı gibi sabit genişlikli metinler
// için JetBrains Mono gömülü olarak paketleniyor (lisansı
// assets/fonts/LICENSE_JetBrainsMono.txt); gövde yazısı için Fyne'ın kendi
// varsayılan yazı tipini (zaten Noto Sans) kullanıyoruz.

//go:embed assets/fonts/JetBrainsMono-Regular.ttf
var jetBrainsMonoRegularBytes []byte

//go:embed assets/fonts/JetBrainsMono-Bold.ttf
var jetBrainsMonoBoldBytes []byte

var jetBrainsMonoRegular = &fyne.StaticResource{StaticName: "JetBrainsMono-Regular.ttf", StaticContent: jetBrainsMonoRegularBytes}
var jetBrainsMonoBold = &fyne.StaticResource{StaticName: "JetBrainsMono-Bold.ttf", StaticContent: jetBrainsMonoBoldBytes}

// palette: tasarımdaki açık/koyu renk çiftlerini tutar.
type palette struct {
	bg, surface, surface2, border   color.Color
	text, muted                     color.Color
	primary, primaryTint, onPrimary color.Color
	success, successTint            color.Color
	warning, warningTint            color.Color
	danger                          color.Color
}

var lightPalette = palette{
	bg: hex("#F4F5F9"), surface: hex("#FFFFFF"), surface2: hex("#EEF0F5"), border: hex("#E1E4EB"),
	text: hex("#1A1E29"), muted: hex("#636A78"),
	primary: hex("#4F6BED"), primaryTint: hex("#E9EDFE"), onPrimary: hex("#FFFFFF"),
	success: hex("#15803D"), successTint: hex("#DDF7E6"),
	warning: hex("#A15C07"), warningTint: hex("#FEF1CF"),
	danger: hex("#C81E1E"),
}

var darkPalette = palette{
	bg: hex("#12141A"), surface: hex("#1B1E26"), surface2: hex("#252934"), border: hex("#2F3442"),
	text: hex("#E9EBF1"), muted: hex("#9AA1B2"),
	primary: hex("#7189F6"), primaryTint: hex("#262E52"), onPrimary: hex("#0E1220"),
	success: hex("#34C46A"), successTint: hex("#16361F"),
	warning: hex("#F1A21B"), warningTint: hex("#3A2C0E"),
	danger: hex("#F05A5A"),
}

// hex: "#RRGGBB" dizgisini color.Color'a çevirir.
func hex(s string) color.Color {
	var r, g, b uint8
	if len(s) == 7 && s[0] == '#' {
		r = hexByte(s[1:3])
		g = hexByte(s[3:5])
		b = hexByte(s[5:7])
	}
	return color.NRGBA{R: r, G: g, B: b, A: 0xFF}
}

// hexAlpha: "#RRGGBB" rengini verilen saydamlıkla (0-255) döner; kategori
// ikon karelerinin soluk zemini için kullanılır.
func hexAlpha(s string, alpha uint8) color.Color {
	c := hex(s).(color.NRGBA)
	c.A = alpha
	return c
}

func hexByte(s string) uint8 {
	hi := hexNibble(s[0])
	lo := hexNibble(s[1])
	return hi<<4 | lo
}

func hexNibble(c byte) uint8 {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10
	}
	return 0
}

// pick: isDark'a göre açık/koyu renk çiftinden birini seçer.
func pick(isDark bool, lightColor, darkColor color.Color) color.Color {
	if isDark {
		return darkColor
	}
	return lightColor
}

// Kategori rengi/ikonu eşlemesi için özel tema renk adları. theme.NewColoredResource
// bu adları appTheme.Color() üzerinden çözer, böylece simgeler açık/koyu temaya göre
// otomatik olarak doğru kategoriye özgü renge boyanır.
const (
	colorNameCatImages    fyne.ThemeColorName = "cat-images"
	colorNameCatVideos    fyne.ThemeColorName = "cat-videos"
	colorNameCatAudio     fyne.ThemeColorName = "cat-audio"
	colorNameCatDocuments fyne.ThemeColorName = "cat-documents"
	colorNameCatArchives  fyne.ThemeColorName = "cat-archives"
	colorNameCatApps      fyne.ThemeColorName = "cat-apps"
	colorNameCatOthers    fyne.ThemeColorName = "cat-others"
)

// categoryStyle: bir kategorinin simgesi, tema renk adı ve açık/koyu zemin
// rengini bir arada tutar.
type categoryStyle struct {
	icon      fyne.Resource
	colorName fyne.ThemeColorName
	lightHex  string
	darkHex   string
}

// categoryStyles ve skippedStyle, theme.FileImageIcon() gibi fonksiyonları
// çağırdığı için sync.Once ile GECİKMELİ (lazy) kuruluyor: paket yüklenir
// yüklenmez (henüz hiçbir Fyne app başlamamışken) çalışacak bir package-level
// var olsaydı, Fyne her çağrıda zararsız ama gürültülü bir "Attempt to
// access current Fyne app when none is started" hatası basardı (hem
// testlerde hem de gerçek uygulama açılışında). İlk gerçek kullanımda
// (uygulama zaten başlamışken) kurulduğu için bu sorun oluşmaz.
var (
	categoryStylesOnce sync.Once
	categoryStylesMap  map[string]categoryStyle
	skippedStyleVal    categoryStyle
)

func initCategoryStyles() {
	categoryStylesMap = map[string]categoryStyle{
		"Images":     {icon: theme.FileImageIcon(), colorName: colorNameCatImages, lightHex: "#9B5CF6", darkHex: "#B084FA"},
		"Videos":     {icon: theme.MediaVideoIcon(), colorName: colorNameCatVideos, lightHex: "#E5484D", darkHex: "#F06A6E"},
		"Audio":      {icon: theme.MediaMusicIcon(), colorName: colorNameCatAudio, lightHex: "#E5489B", darkHex: "#F06AB0"},
		"Documents":  {icon: theme.FileTextIcon(), colorName: colorNameCatDocuments, lightHex: "#3E7BF0", darkHex: "#6497F5"},
		"Archives":   {icon: theme.StorageIcon(), colorName: colorNameCatArchives, lightHex: "#EA7A1A", darkHex: "#F4974A"},
		"Installers": {icon: theme.FileApplicationIcon(), colorName: colorNameCatApps, lightHex: "#12A57A", darkHex: "#30C495"},
		OthersFolder: {icon: theme.FileIcon(), colorName: colorNameCatOthers, lightHex: "#8792A6", darkHex: "#9AA4B6"},
	}
	skippedStyleVal = categoryStyle{icon: theme.VisibilityOffIcon(), colorName: theme.ColorNameWarning, lightHex: "#A15C07", darkHex: "#F1A21B"}
}

func categoryStyles() map[string]categoryStyle {
	categoryStylesOnce.Do(initCategoryStyles)
	return categoryStylesMap
}

func skippedStyle() categoryStyle {
	categoryStylesOnce.Do(initCategoryStyles)
	return skippedStyleVal
}

// styleForCategory: bilinmeyen bir kategori adı için "Diğer" stilini döner.
func styleForCategory(name string) categoryStyle {
	styles := categoryStyles()
	if s, ok := styles[name]; ok {
		return s
	}
	return styles[OthersFolder]
}

// categoryIcon: kategoriye göre renklendirilmiş (açık/koyu temaya duyarlı) ikonu döner.
func categoryIcon(name string) fyne.Resource {
	s := styleForCategory(name)
	return theme.NewColoredResource(s.icon, s.colorName)
}

// colorPickerPresets: Kategoriler sayfasındaki 7 renk noktasının açık/koyu
// karşılıkları (mevcut 7 yerleşik kategorinin renkleriyle aynı palet).
var colorPickerPresets = []struct{ Light, Dark string }{
	{"#9B5CF6", "#B084FA"},
	{"#E5484D", "#F06A6E"},
	{"#E5489B", "#F06AB0"},
	{"#3E7BF0", "#6497F5"},
	{"#EA7A1A", "#F4974A"},
	{"#12A57A", "#30C495"},
	{"#8792A6", "#9AA4B6"},
}

// setCategoryColor: bir kategorinin rengini değiştirir. Var olan bir
// kategoriyse kendi tema-rengi "yuvasını" (colorName) korur; yeni/özel bir
// kategoriyse her zaman "Others" ile aynı yuvayı paylaşır — Fyne'ın
// theme.NewColoredResource mekanizması bir ThemeColorName'i tek bir renge
// eşleyebildiğinden, 7 sabit yuvanın ötesine taşmak (iki farklı kategori
// aynı yuvayı "sahiplenirse") ikonların birbirine karışmasına yol açar.
// NOT: bu değişiklik yalnızca bu oturum için bellekte tutulur, kalıcı
// değildir (bkz. oturum sonu raporu).
func setCategoryColor(folder, lightHex, darkHex string) {
	categoryStylesOnce.Do(initCategoryStyles)
	s, ok := categoryStylesMap[folder]
	if !ok {
		others := categoryStylesMap[OthersFolder]
		s = categoryStyle{icon: others.icon, colorName: colorNameCatOthers}
	}
	s.lightHex = lightHex
	s.darkHex = darkHex
	categoryStylesMap[folder] = s
}

// skippedIcon: "Atlanacak" kartının (yarım indirme/gizli dosya) renklendirilmiş ikonu.
func skippedIcon() fyne.Resource {
	return theme.NewColoredResource(skippedStyle().icon, skippedStyle().colorName)
}

// skippedIconTint: "Atlanacak" kartının ikon karesi zemin rengi.
func skippedIconTint(dark bool) color.Color {
	if dark {
		return hexAlpha(skippedStyle().darkHex, 0x33)
	}
	return hexAlpha(skippedStyle().lightHex, 0x24)
}

// categoryIconTint: ikon karesinin soluk zemin rengi (kategori rengi %14/%20 saydam).
func categoryIconTint(name string, dark bool) color.Color {
	s := styleForCategory(name)
	if dark {
		return hexAlpha(s.darkHex, 0x33) // ~%20
	}
	return hexAlpha(s.lightHex, 0x24) // ~%14
}

// categorySolid: kategori renginin tam opak hâli (renk noktaları, çipler için).
func categorySolid(name string, dark bool) color.Color {
	s := styleForCategory(name)
	if dark {
		return hex(s.darkHex)
	}
	return hex(s.lightHex)
}

// successTintColor / warningTintColor: Sonuç ve "Klasör bulunamadı" gibi
// sayfalardaki ikon karelerinin soluk (tint) zemin rengi.
func successTintColor(dark bool) color.Color {
	if dark {
		return darkPalette.successTint
	}
	return lightPalette.successTint
}

func warningTintColor(dark bool) color.Color {
	if dark {
		return darkPalette.warningTint
	}
	return lightPalette.warningTint
}

// appTheme: onaylanan tasarımın renk paletini uygulayan özel Fyne teması.
// followSystem true ise işletim sisteminin verdiği varyantı (açık/koyu)
// kullanır; değilse variant alanındaki sabit değeri zorlar.
type appTheme struct {
	variant      fyne.ThemeVariant
	followSystem bool
}

func (t *appTheme) effectiveVariant(v fyne.ThemeVariant) fyne.ThemeVariant {
	if t.followSystem {
		return v
	}
	return t.variant
}

func (t *appTheme) isDark(v fyne.ThemeVariant) bool {
	return t.effectiveVariant(v) == theme.VariantDark
}

func (t *appTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	d := t.isDark(variant)
	p := lightPalette
	if d {
		p = darkPalette
	}

	switch name {
	case theme.ColorNameBackground:
		return p.bg
	case theme.ColorNameForeground:
		return p.text
	case theme.ColorNameButton, theme.ColorNameInputBackground, theme.ColorNameMenuBackground,
		theme.ColorNameOverlayBackground, theme.ColorNameScrollBarBackground:
		return p.surface
	case theme.ColorNameDisabledButton, theme.ColorNameHeaderBackground:
		return p.surface2
	case theme.ColorNameInputBorder, theme.ColorNameSeparator, theme.ColorNameScrollBar:
		return p.border
	case theme.ColorNameDisabled, theme.ColorNamePlaceHolder:
		return p.muted
	case theme.ColorNamePrimary, theme.ColorNameFocus, theme.ColorNameHyperlink:
		return p.primary
	case theme.ColorNameHover, theme.ColorNamePressed, theme.ColorNameSelection:
		return p.primaryTint
	case theme.ColorNameForegroundOnPrimary, theme.ColorNameForegroundOnError, theme.ColorNameForegroundOnSuccess:
		return p.onPrimary
	case theme.ColorNameForegroundOnWarning:
		return p.text
	case theme.ColorNameSuccess:
		return p.success
	case theme.ColorNameWarning:
		return p.warning
	case theme.ColorNameError:
		return p.danger
	case colorNameCatImages, colorNameCatVideos, colorNameCatAudio, colorNameCatDocuments,
		colorNameCatArchives, colorNameCatApps, colorNameCatOthers:
		for catName, s := range categoryStyles() {
			if s.colorName == name {
				return categorySolid(catName, d)
			}
		}
	}

	return theme.DefaultTheme().Color(name, t.effectiveVariant(variant))
}

func (t *appTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (t *appTheme) Font(style fyne.TextStyle) fyne.Resource {
	if style.Monospace {
		if style.Bold {
			return jetBrainsMonoBold
		}
		return jetBrainsMonoRegular
	}
	return theme.DefaultTheme().Font(style)
}

func (t *appTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}

// applyThemeSetting: ayarlardaki tema tercihini ("system"/"light"/"dark")
// uygulamaya uygular.
func applyThemeSetting(a fyne.App, mode string) {
	switch mode {
	case "light":
		a.Settings().SetTheme(&appTheme{variant: theme.VariantLight})
	case "dark":
		a.Settings().SetTheme(&appTheme{variant: theme.VariantDark})
	default:
		a.Settings().SetTheme(&appTheme{followSystem: true})
	}
}
