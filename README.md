# Downloads Cleaner

[![CI](https://github.com/ibrahimtskn0/downloads-cleaner/actions/workflows/ci.yml/badge.svg)](https://github.com/ibrahimtskn0/downloads-cleaner/actions/workflows/ci.yml)
[![Son sürüm](https://img.shields.io/github/v/release/ibrahimtskn0/downloads-cleaner)](https://github.com/ibrahimtskn0/downloads-cleaner/releases/latest)

İndirilenler klasörünü (ya da seçtiğin herhangi bir klasörü) dosya uzantısına göre otomatik düzenleyen Windows masaüstü uygulaması. Resimler `Images`'a, videolar `Videos`'a, kurulum dosyaları `Installers`'a... Taşımadan önce ne olacağını gösterir, yanlış giden bir şeyi tek tıkla geri alır.

Go + [Wails v2](https://wails.io) ile yazıldı: dosya işleri Go'da, arayüz exe'nin içine gömülü HTML/CSS/JS. Tek bir `.exe`, kurulum yok, internet gerekmez.

<!-- Ekran görüntüsü buraya: docs/ekran.png dosyasını ekleyip alttaki satırın başındaki ve sonundaki yorum işaretlerini kaldır.
![Downloads Cleaner ekran görüntüsü](docs/ekran.png)
-->

## Özellikler

- **Önizleme:** Taşımadan önce hangi dosyanın nereye gideceğini listeler; istemediklerinin işaretini kaldırabilirsin.
- **Geri alma:** Her taşıma Geçmiş'e yazılır, istediğin işlemi geri alabilirsin.
- **Güvenli tarama:** Yarım inen dosyalar (`.crdownload`, `.part`, `.tmp`) ve gizli/sistem dosyaları atlanır. Seçilen klasör yoksa sessizce başka yere geçmez, uyarır.
- **Aynı isim çakışması:** Hedefte aynı adlı dosya varsa üzerine yazılmaz, `dosya(2).ext` olarak taşınır.
- **Kategoriler:** Kategori ekle, adını ve rengini değiştir, uzantı ekle/çıkar. JSON olarak içe ve dışa aktarılabilir.
- **Kurallar:** Uzantıya ek olarak dosyanın adına, boyutuna ve yaşına göre kural yaz. Örnek: adında "fatura" geçenler `Faturalar`'a, 30 günden eski `.exe`'ler `Eski Kurulumlar`'a, 500 MB üstü her şey `Büyük Dosyalar`'a. Kurallar uzantıdan önce, yukarıdan aşağıya denenir.
- **Kopyalar:** İçeriği birebir aynı dosyaları (ör. `rapor.pdf` ve `rapor(1).pdf`) bulur, ne kadar yer kapladıklarını gösterir. Fazla kopyalar silinmez, `Duplicates` klasörüne taşınır ve Geçmiş'ten geri alınabilir.
- **Otomatik taşıma:** Klasörü izler; yeni bir dosya inmesi bitince kendi kategorisine taşır ve bildirim gösterir.
- **Arka planda çalışma:** Pencereyi kapatınca sistem tepsisine iner; arayüz süreçleri (WebView2) kapanır, izleme sürer. İstersen Windows açılışında pencere açmadan, yalnızca tepside başlar.
- **Alt klasörler:** İstersen alt klasörleri de tarar, istersen alt klasör yapısını koruyarak taşır.
- **Temalar:** Windows'a uyan, açık ve koyu görünümün yanında beş hazır Sistem paleti (mavi, kırmızı, mor, yeşil, altın) var; zemin, vurgu ve parlak renkleri kendin de seçebilirsin. Ayarlar'dan değişir; üst bar uygulamanın içinde olduğu için o da temaya uyar.
- **Pencere boyutuna uyan arayüz.**
- **Komut satırı modu** (aşağıda).

## Kurulum

### Hazır exe

[Releases](https://github.com/ibrahimtskn0/downloads-cleaner/releases) sayfasındaki son sürümden `downloads-cleaner.exe`'yi indirip çalıştır.

Windows 10/11 gerekir. Arayüz Windows'ta zaten bulunan **WebView2**'yi kullanır; çok eski bir sistemde yoksa Microsoft'un sitesinden kurulabilir.

### Kaynaktan derleme

Go 1.26+ gerekir. Node veya Wails CLI gerekmez.

```powershell
git clone https://github.com/ibrahimtskn0/downloads-cleaner.git
cd downloads-cleaner
go build -tags desktop,production -ldflags "-H windowsgui" -o downloads-cleaner.exe .
.\downloads-cleaner.exe
```

> Etiketler (`-tags desktop,production`) şart. Düz `go build .` ile derlenen exe açılmak yerine tarayıcıda Wails'in yardım sayfasını açar.

Testler:

```powershell
go test ./...
```

Her push'ta testler GitHub Actions'ta Windows ve Linux'ta çalışır. `v` ile başlayan bir etiket gönderince (ör. `git tag v2.1.0` ve `git push origin v2.1.0`) Windows exe'si otomatik derlenip [Releases](https://github.com/ibrahimtskn0/downloads-cleaner/releases)'a yüklenir; sürüm notu [SURUMLER.md](SURUMLER.md)'deki aynı adlı bölümden gelir.

## Kullanım

1. **Düzenle** sayfasında klasörü seç (varsayılan: İndirilenler) ve **Yeniden tara**'ya bas.
2. **Önizlemeye geç** ile listeye bak, istemediğin dosyaların işaretini kaldır.
3. **Taşı**'ya bas. Sonuç sayfası neyin nereye gittiğini gösterir.
4. Bir şey yanlış gittiyse **Geçmiş**'ten o işlemi geri al.

Otomatik taşıma ve Windows açılışında başlama **Ayarlar** sayfasında.

**Kurallar** sayfasında **Yeni kural**'a bas: hedef klasörü yaz, istediğin koşulları doldur (boş bırakılan koşula bakılmaz, doldurulanların hepsi sağlanmalı). Kuralları oklarla sıralayabilir, anahtarla geçici olarak kapatabilirsin.

**Kopyalar** sayfasında **Kopyaları ara**'ya bas. Her grupta bir dosya "Asıl" olarak yerinde kalır (kopya adı taşımayan ve en eski olan seçilir); taşımak istemediğin kopyaların işaretini kaldırıp **Kopyaları taşı**'ya bas.

## Kategoriler

Varsayılan kategoriler:

| Klasör | Uzantılar |
|---|---|
| Images | .jpg .jpeg .png .gif .bmp .webp |
| Videos | .mp4 .mkv .avi .mov |
| Audio | .mp3 .wav .flac |
| Documents | .pdf .txt .doc .docx .xlsx .pptx |
| Archives | .zip .rar .7z |
| Installers | .exe .msi |
| Others | eşleşmeyen her şey |

Kendi listeni **Kategoriler → İçe aktar** ile yükleyebilirsin. En basit biçim, uzantıdan klasöre bir eşleme:

```json
{
  ".jpg": "images",
  ".mp4": "videos",
  ".jar": "applications",
  ".ttf": "fonts"
}
```

Uygulamanın kendi **Dışa aktar** çıktısı da geri yüklenebilir.

## Kurallar dosyası (komut satırı için)

Arayüzde yazılan kurallar `settings.json` içinde durur. Komut satırında `-rules` ile ayrı bir dosya verilebilir:

```json
[
  { "name": "Faturalar", "namePattern": "fatura", "folder": "Faturalar" },
  { "name": "Eski kurulumlar", "exts": [".exe", ".msi"], "olderThanDays": 30, "folder": "Eski Kurulumlar" },
  { "name": "Büyük dosyalar", "minSizeMB": 500, "folder": "Büyük Dosyalar", "enabled": false }
]
```

| Alan | Anlamı |
|---|---|
| `namePattern` | Dosya adı. `*` ve `?` joker olarak kullanılabilir; joker yoksa "adında geçiyor mu" diye bakılır. Büyük/küçük harf fark etmez. |
| `exts` | Sadece bu uzantılar |
| `minSizeMB` | En az bu kadar MB |
| `olderThanDays` | Son değişme tarihi bu kadar günden eski |
| `folder` | Hedef klasör (zorunlu) |
| `enabled` | `false` ise kural uygulanmaz (yazılmazsa açık sayılır) |

## Komut satırı

Pencere açmadan da çalışır:

```powershell
.\downloads-cleaner.exe -cli -dir "C:\Users\kullanici\Downloads" -dryrun
```

| Parametre | Açıklama |
|---|---|
| `-cli` | Komut satırı modunda çalıştırır |
| `-dir` | Düzenlenecek klasör (zorunlu) |
| `-dryrun` | Taşımaz, sadece ne yapılacağını yazar |
| `-subdirs` | Alt klasörleri de tarar |
| `-preserve-structure` | Alt klasör yapısını kategori klasörü altında korur |
| `-config` | Özel kategori JSON dosyasının yolu |
| `-rules` | Ad/boyut/yaş kurallarının JSON dosyası (yukarıda örnek var) |
| `-duplicates` | Taşıma yapmaz, içeriği aynı olan dosyaları listeler |
| `-log` | Log dosyası (varsayılan `organizer.log`) |
| `-tray` | Arayüzü pencere açmadan, yalnızca sistem tepsisinde başlatır (Windows açılışında kullanılır) |

## Veriler nerede?

Ayarlar ve geçmiş `%APPDATA%\downloads-cleaner\` altında tutulur (`settings.json`, `history.json`, `downloads-cleaner.log`). Kategorilerde yaptığın değişiklikler, exe'nin yanında bir `categories.json` varsa ona, yoksa yine bu klasöre yazılır. Uygulamayı tamamen kaldırmak için exe'yi ve bu klasörü silmen yeterli; Windows açılışında başlama açıksa önce Ayarlar'dan kapat.

## Proje yapısı

```
main.go            giriş noktası, komut satırı modu
main_wails.go      Wails penceresi
window.go          pencerenin açılıp kapanması
instance_*.go      tek kopya çalışma
app.go             arayüzün çağırdığı Go fonksiyonları
categories.go      kategori okuma/yazma
rules.go           ad / boyut / yaş kuralları
duplicates.go      kopya dosya bulma
fileops.go         tarama, taşıma, isim çakışması
history.go         geçmiş ve geri alma
watcher.go         klasör izleme (otomatik taşıma)
settings.go        ayarlar
theme.go           hazır paletler, pencere zemini ve kenar rengi
tray.go            sistem tepsisi
autostart_*.go     Windows açılışında başlatma
notify_*.go        Windows bildirimleri
hidden_*.go        gizli/sistem dosyası tespiti
frontend/          HTML, CSS, JS ve fontlar
SURUMLER.md        sürüm notları
.github/workflows/ testler ve otomatik sürüm derleme
```

## Teşekkürler

- [Wails](https://wails.io), [fsnotify](https://github.com/fsnotify/fsnotify), [fyne.io/systray](https://github.com/fyne-io/systray), [go-toast](https://git.sr.ht/~jackmordaunt/go-toast)
- [JetBrains Mono](https://www.jetbrains.com/lp/mono/) ve [Chakra Petch](https://fonts.google.com/specimen/Chakra+Petch) yazı tipleri (OFL lisansı, `frontend/fonts` içinde)
