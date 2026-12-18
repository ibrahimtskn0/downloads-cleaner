package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Bu dosya, onaylanan tasarımda Fyne'ın hazır bileşenlerinde bulunmayan
// küçük yapı taşlarını içerir: kart, renkli ikon karesi, açma/kapama
// anahtarı ve hap (segment) seçici. Köşe yarıçapı ve ince kenarlık
// canvas.Rectangle ile; gölge ve "gerçek" CSS anahtarı Fyne'da
// bulunmadığından düz renk/kenarlıkla yaklaşık olarak veriliyor.

// themeColor: geçerli temadan (appTheme dahil) bir rengi okur. Ham
// canvas.Rectangle renkleri theme değişince kendiliğinden güncellenmediği
// için, tema değiştiğinde ilgili sayfa yeniden kurulmalıdır (bkz. gs.rebuildCurrentPage).
func themeColor(name fyne.ThemeColorName) color.Color {
	a := fyne.CurrentApp()
	if a == nil {
		return theme.DefaultTheme().Color(name, theme.VariantLight)
	}
	return a.Settings().Theme().Color(name, a.Settings().ThemeVariant())
}

// pad: içeriği verilen piksel kadar dolgu ile sarar (tasarımdaki 16/24/28 gibi sabit değerler için).
func pad(top, bottom, left, right float32, content fyne.CanvasObject) fyne.CanvasObject {
	return container.New(layout.NewCustomPaddedLayout(top, bottom, left, right), content)
}

// padAll: dört yöne de aynı dolguyu uygular.
func padAll(amount float32, content fyne.CanvasObject) fyne.CanvasObject {
	return pad(amount, amount, amount, amount, content)
}

// card: tasarımdaki kart stilini (yüzey rengi, 1px kenar, köşe 12, iç
// boşluk 16) uygular.
func card(content fyne.CanvasObject) fyne.CanvasObject {
	bg := canvas.NewRectangle(themeColor(theme.ColorNameButton))
	bg.StrokeColor = themeColor(theme.ColorNameInputBorder)
	bg.StrokeWidth = 1
	bg.CornerRadius = 12
	return container.NewStack(bg, padAll(16, content))
}

// cardWithPadding: card ile aynı ama iç boşluğu özelleştirmeye izin verir.
func cardWithPadding(padding float32, content fyne.CanvasObject) fyne.CanvasObject {
	bg := canvas.NewRectangle(themeColor(theme.ColorNameButton))
	bg.StrokeColor = themeColor(theme.ColorNameInputBorder)
	bg.StrokeWidth = 1
	bg.CornerRadius = 12
	return container.NewStack(bg, padAll(padding, content))
}

// iconSquare: verilen boyutta, köşeleri yuvarlatılmış, arka planı bg olan
// bir kare içine ortalanmış bir ikon yerleştirir (kategori kartlarındaki
// renkli ikon kareleri için).
func iconSquare(icon fyne.Resource, bg color.Color, size, corner, iconSize float32) fyne.CanvasObject {
	rect := canvas.NewRectangle(bg)
	rect.CornerRadius = corner
	rect.SetMinSize(fyne.NewSize(size, size))

	img := canvas.NewImageFromResource(icon)
	img.FillMode = canvas.ImageFillContain
	img.SetMinSize(fyne.NewSize(iconSize, iconSize))

	return container.NewStack(rect, container.NewCenter(img))
}

// divider: tasarımdaki ince yatay ayraç çizgisi.
func divider() fyne.CanvasObject {
	line := canvas.NewRectangle(themeColor(theme.ColorNameSeparator))
	line.SetMinSize(fyne.NewSize(1, 1))
	return line
}

// coloredDot: sabit çaplı, düz renkli bir daire (kategori renk seçici için).
// canvas.Circle'ın sabit bir MinSize'ı olmadığından, tam yuvarlak köşeli
// bir kare (canvas.Rectangle) ile aynı görsel sonuç elde ediliyor.
func coloredDot(c color.Color, diameter float32) fyne.CanvasObject {
	dot := canvas.NewRectangle(c)
	dot.CornerRadius = diameter / 2
	dot.SetMinSize(fyne.NewSize(diameter, diameter))
	return dot
}

// ---------------------------------------------------------------------
// toggleSwitch: Fyne'da hazır bulunmayan açma/kapama anahtarı.
// ---------------------------------------------------------------------

type toggleSwitch struct {
	widget.BaseWidget
	Checked   bool
	OnChanged func(bool)
	disabled  bool
}

func newToggleSwitch(checked bool, onChanged func(bool)) *toggleSwitch {
	t := &toggleSwitch{Checked: checked, OnChanged: onChanged}
	t.ExtendBaseWidget(t)
	return t
}

func (t *toggleSwitch) SetChecked(v bool) {
	if t.Checked == v {
		return
	}
	t.Checked = v
	t.Refresh()
}

func (t *toggleSwitch) SetDisabled(v bool) {
	t.disabled = v
	t.Refresh()
}

func (t *toggleSwitch) Tapped(_ *fyne.PointEvent) {
	if t.disabled {
		return
	}
	t.Checked = !t.Checked
	t.Refresh()
	if t.OnChanged != nil {
		t.OnChanged(t.Checked)
	}
}

func (t *toggleSwitch) CreateRenderer() fyne.WidgetRenderer {
	track := canvas.NewRectangle(themeColor(theme.ColorNameInputBorder))
	track.CornerRadius = 11
	thumb := canvas.NewRectangle(themeColor(theme.ColorNameButton))
	thumb.CornerRadius = 9
	r := &toggleSwitchRenderer{t: t, track: track, thumb: thumb, objects: []fyne.CanvasObject{track, thumb}}
	r.Refresh()
	return r
}

type toggleSwitchRenderer struct {
	t            *toggleSwitch
	track, thumb *canvas.Rectangle
	objects      []fyne.CanvasObject
}

func (r *toggleSwitchRenderer) Layout(size fyne.Size) {
	r.track.Resize(size)
	r.track.Move(fyne.NewPos(0, 0))

	thumbSize := fyne.NewSize(size.Height-4, size.Height-4)
	y := (size.Height - thumbSize.Height) / 2
	x := float32(2)
	if r.t.Checked {
		x = size.Width - thumbSize.Width - 2
	}
	r.thumb.Resize(thumbSize)
	r.thumb.Move(fyne.NewPos(x, y))
}

func (r *toggleSwitchRenderer) MinSize() fyne.Size { return fyne.NewSize(40, 22) }

func (r *toggleSwitchRenderer) Refresh() {
	if r.t.Checked {
		r.track.FillColor = themeColor(theme.ColorNamePrimary)
	} else {
		r.track.FillColor = themeColor(theme.ColorNameInputBorder)
	}
	r.thumb.FillColor = themeColor(theme.ColorNameForegroundOnPrimary)
	r.Layout(r.t.Size())
	canvas.Refresh(r.t)
}

func (r *toggleSwitchRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *toggleSwitchRenderer) Destroy()                     {}

// ---------------------------------------------------------------------
// pillButton / pillSelector: segment (hap) seçici.
// ---------------------------------------------------------------------

type pillOption struct {
	Value string
	Label string
}

type pillButton struct {
	widget.BaseWidget
	Label    string
	Selected bool
	OnTap    func()
}

func newPillButton(label string, selected bool, onTap func()) *pillButton {
	b := &pillButton{Label: label, Selected: selected, OnTap: onTap}
	b.ExtendBaseWidget(b)
	return b
}

func (b *pillButton) Tapped(_ *fyne.PointEvent) {
	if b.OnTap != nil {
		b.OnTap()
	}
}

func (b *pillButton) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = 13
	text := canvas.NewText(b.Label, themeColor(theme.ColorNameForeground))
	text.Alignment = fyne.TextAlignCenter
	text.TextSize = 13
	r := &pillButtonRenderer{b: b, bg: bg, text: text, objects: []fyne.CanvasObject{bg, text}}
	r.Refresh()
	return r
}

type pillButtonRenderer struct {
	b       *pillButton
	bg      *canvas.Rectangle
	text    *canvas.Text
	objects []fyne.CanvasObject
}

func (r *pillButtonRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	r.text.Resize(size)
	r.text.Move(fyne.NewPos(0, (size.Height-r.text.MinSize().Height)/2))
}

func (r *pillButtonRenderer) MinSize() fyne.Size {
	ts := r.text.MinSize()
	return fyne.NewSize(ts.Width+28, 26)
}

func (r *pillButtonRenderer) Refresh() {
	r.text.Text = r.b.Label
	r.text.TextStyle = fyne.TextStyle{Bold: r.b.Selected}
	if r.b.Selected {
		r.bg.FillColor = themeColor(theme.ColorNameHover)
		r.text.Color = themeColor(theme.ColorNamePrimary)
	} else {
		r.bg.FillColor = color.Transparent
		r.text.Color = themeColor(theme.ColorNameForeground)
	}
	r.Layout(r.b.Size())
	canvas.Refresh(r.b)
}

func (r *pillButtonRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *pillButtonRenderer) Destroy()                     {}

// newPillSelector: tasarımdaki hap şeklindeki segment seçiciyi oluşturur
// (ör. Açık/Koyu/Sistem tema seçimi).
func newPillSelector(options []pillOption, selected string, onSelect func(string)) fyne.CanvasObject {
	row := container.NewHBox()
	for _, opt := range options {
		opt := opt
		row.Add(newPillButton(opt.Label, opt.Value == selected, func() { onSelect(opt.Value) }))
	}

	bg := canvas.NewRectangle(themeColor(theme.ColorNameInputBackground))
	bg.StrokeColor = themeColor(theme.ColorNameInputBorder)
	bg.StrokeWidth = 1
	bg.CornerRadius = 15
	return container.NewStack(bg, padAll(3, row))
}

// ---------------------------------------------------------------------
// chip: silinebilir uzantı/etiket çipi (kategori düzenleyici, ayarlar).
// ---------------------------------------------------------------------

// newChip: bg zemininde, fg metin renginde, sağında × kaldırma düğmesi
// olan bir "hap" çip döner.
func newChip(label string, bg, fg color.Color, onRemove func()) fyne.CanvasObject {
	rect := canvas.NewRectangle(bg)
	rect.CornerRadius = 14

	text := canvas.NewText(label, fg)
	text.TextStyle = fyne.TextStyle{Monospace: true}
	text.TextSize = 13

	row := container.NewHBox(text)
	if onRemove != nil {
		remove := widget.NewButton("×", onRemove)
		remove.Importance = widget.LowImportance
		row.Add(remove)
	}
	return container.NewStack(rect, pad(5, 5, 10, 6, row))
}

// ---------------------------------------------------------------------
// tappableArea: herhangi bir CanvasObject'i (düz container/canvas
// bileşimiyle çizilmiş bir satırı) tıklanabilir yapan ince sarmalayıcı.
// Görseli sıradan container'larla oluşturup sadece tıklama davranışını
// burada eklemek, her satır için özel bir WidgetRenderer yazmaktan çok
// daha az hataya açık.
// ---------------------------------------------------------------------

type tappableArea struct {
	widget.BaseWidget
	content fyne.CanvasObject
	onTap   func()
}

func newTappableArea(content fyne.CanvasObject, onTap func()) *tappableArea {
	t := &tappableArea{content: content, onTap: onTap}
	t.ExtendBaseWidget(t)
	return t
}

func (t *tappableArea) Tapped(_ *fyne.PointEvent) {
	if t.onTap != nil {
		t.onTap()
	}
}

func (t *tappableArea) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(t.content)
}

// navRow: sol menüdeki veya bir liste kartındaki (ör. Kategoriler sayfasının
// sol listesi) tek bir satırın görselini oluşturur: solda isteğe bağlı ikon
// ve etiket, sağda isteğe bağlı soluk bir "trailing" metin (ör. "11 uzantı").
// Seçiliyken arka plan primaryTint, yazı kalın ve birincil renk olur.
func navRow(icon fyne.Resource, label, trailing string, selected bool, height float32) fyne.CanvasObject {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = 8
	bg.SetMinSize(fyne.NewSize(1, height))
	if selected {
		bg.FillColor = themeColor(theme.ColorNameHover)
	}

	left := container.NewHBox()
	if icon != nil {
		img := canvas.NewImageFromResource(icon)
		img.FillMode = canvas.ImageFillContain
		img.SetMinSize(fyne.NewSize(18, 18))
		left.Add(img)
	}
	txt := canvas.NewText(label, themeColor(theme.ColorNameForeground))
	txt.TextStyle = fyne.TextStyle{Bold: selected}
	txt.TextSize = 14
	if selected {
		txt.Color = themeColor(theme.ColorNamePrimary)
	}
	left.Add(txt)

	var row fyne.CanvasObject = left
	if trailing != "" {
		tr := canvas.NewText(trailing, themeColor(theme.ColorNamePlaceHolder))
		tr.TextSize = 12
		row = container.NewBorder(nil, nil, left, tr)
	}

	return container.NewStack(bg, pad(0, 0, 12, 12, container.New(&vCenterLayout{}, row)))
}

// vCenterLayout: tek bir alt objeyi, kapsayıcının yüksekliği içinde dikey
// olarak ortalayan, genişliği olduğu gibi bırakan basit bir yerleşim.
// navRow'daki satırların, bg dikdörtgeninin zorladığı sabit yüksekliğin
// tam ortasında görünmesi için kullanılır.
type vCenterLayout struct{}

func (l *vCenterLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var size fyne.Size
	for _, o := range objects {
		size = size.Max(o.MinSize())
	}
	return size
}

func (l *vCenterLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objects {
		h := o.MinSize().Height
		o.Resize(fyne.NewSize(size.Width, h))
		o.Move(fyne.NewPos(0, (size.Height-h)/2))
	}
}

// newCheck: başlangıç durumu verilmiş bir widget.Check oluşturur.
// widget.Check.SetChecked, kontrolün geçerli (varsayılan false) değeri ile
// verilen değer farklıysa — biz çağırmasak bile — OnChanged'i hemen
// çalıştırır. Bu yüzden "NewCheck + SetChecked(true)" deseni, OnChanged
// ayarları kaydedip gs.refreshShell() çağırıyorsa, pencere hiç açılmadan
// sonsuz bir yeniden-kurma döngüsüne girer (SetChecked -> OnChanged ->
// refreshShell -> yeni Check -> SetChecked -> ...). Bunu önlemek için
// başlangıç değerini SetChecked yerine doğrudan alana atıyoruz; OnChanged
// yalnızca kullanıcı gerçekten tıkladığında tetiklenir.
func newCheck(label string, checked bool, onChanged func(bool)) *widget.Check {
	c := widget.NewCheck(label, nil)
	c.Checked = checked
	c.OnChanged = onChanged
	return c
}

// newSelect: aynı sorun widget.Select.SetSelected için de geçerli —
// hatta Check'ten de kötü: eşit olsa bile OnChanged'i her zaman çağırıyor.
// Burada da başlangıç değerini alana doğrudan atayıp OnChanged'i sonradan
// bağlıyoruz.
func newSelect(options []string, selected string, onChanged func(string)) *widget.Select {
	s := widget.NewSelect(options, nil)
	s.Selected = selected
	s.OnChanged = onChanged
	return s
}

// sectionTitle: sayfa başlığı (24px kalın) ve altında soluk açıklama.
func sectionTitle(title, subtitle string) fyne.CanvasObject {
	t := canvas.NewText(title, themeColor(theme.ColorNameForeground))
	t.TextStyle = fyne.TextStyle{Bold: true}
	t.TextSize = 24

	if subtitle == "" {
		return t
	}
	s := canvas.NewText(subtitle, themeColor(theme.ColorNamePlaceHolder))
	s.TextSize = 14
	return container.NewVBox(t, s)
}
