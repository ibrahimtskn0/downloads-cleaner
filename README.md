# Downloads Cleaner

İndirilenler klasörünü (ya da seçtiğin herhangi bir klasörü) dosya uzantısına göre otomatik düzenleyen Windows masaüstü uygulaması. Resimler `Images`'a, videolar `Videos`'a, kurulum dosyaları `Installers`'a... Taşımadan önce ne olacağını gösterir, yanlış giden bir şeyi tek tıkla geri alır.

Go + [Wails v2](https://wails.io) ile yazıldı: dosya işleri Go'da, arayüz exe'nin içine gömülü HTML/CSS/JS. Tek bir `.exe`, kurulum yok, internet gerekmez.

## Özellikler

- **Önizleme:** Taşımadan önce hangi dosyanın nereye gideceğini listeler; istemediklerinin işaretini kaldırabilirsin.
- **Geri alma:** Her taşıma Geçmiş'e yazılır, istediğin işlemi geri alabilirsin.
- **Güvenli tarama:** Yarım inen dosyalar (`.crdownload`, `.part`, `.tmp`) ve gizli/sistem dosyaları atlanır. Seçilen klasör yoksa sessizce başka yere geçmez, uyarır.
- **Aynı isim çakışması:** Hedefte aynı adlı dosya varsa üzerine yazılmaz, `dosya(2).ext` olarak taşınır.
- **Kategoriler:** Kategori ekle, adını ve rengini değiştir, uzantı ekle/çıkar. JSON olarak içe ve dışa aktarılabilir.
- **Otomatik taşıma:** Klasörü izler; yeni bir dosya inmesi bitince kendi kategorisine taşır ve bildirim gösterir.
- **Arka planda çalışma:** Pencereyi kapatınca sistem tepsisine iner. İstersen Windows açılışında başlar.
- **Alt klasörler:** İstersen alt klasörleri de tarar, istersen alt klasör yapısını koruyarak taşır.
- **Açık / koyu tema**, pencere boyutuna uyan arayüz.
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

## Kullanım

1. **Düzenle** sayfasında klasörü seç (varsayılan: İndirilenler) ve **Yeniden tara**'ya bas.
2. **Önizlemeye geç** ile listeye bak, istemediğin dosyaların işaretini kaldır.
3. **Taşı**'ya bas. Sonuç sayfası neyin nereye gittiğini gösterir.
4. Bir şey yanlış gittiyse **Geçmiş**'ten o işlemi geri al.

Otomatik taşıma ve Windows açılışında başlama **Ayarlar** sayfasında.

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
| `-log` | Log dosyası (varsayılan `organizer.log`) |

## Veriler nerede?

Ayarlar ve geçmiş `%APPDATA%\downloads-cleaner\` altında tutulur (`settings.json`, `history.json`). Uygulamayı tamamen kaldırmak için exe'yi ve bu klasörü silmen yeterli; Windows açılışında başlama açıksa önce Ayarlar'dan kapat.

## Proje yapısı

```
main.go            giriş noktası, komut satırı modu
main_wails.go      Wails penceresi
app.go             arayüzün çağırdığı Go fonksiyonları
categories.go      kategori okuma/yazma
fileops.go         tarama, taşıma, isim çakışması
history.go         geçmiş ve geri alma
watcher.go         klasör izleme (otomatik taşıma)
settings.go        ayarlar
tray.go            sistem tepsisi
autostart_*.go     Windows açılışında başlatma
notify_*.go        Windows bildirimleri
hidden_*.go        gizli/sistem dosyası tespiti
frontend/          HTML, CSS, JS ve fontlar
```

## Teşekkürler

- [Wails](https://wails.io), [fsnotify](https://github.com/fsnotify/fsnotify), [fyne.io/systray](https://github.com/fyne-io/systray), [go-toast](https://git.sr.ht/~jackmordaunt/go-toast)
- [JetBrains Mono](https://www.jetbrains.com/lp/mono/) yazı tipi (OFL lisansı, `frontend/fonts` içinde)
