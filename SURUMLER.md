# Sürümler

Yeni sürüm çıkarırken en üste `## vX.Y.Z` başlığıyla bir bölüm ekle ve `frontend/index.html`'deki sürüm yazısını güncelle; aynı adla etiket gönderilince bu bölüm Release notu olur. Daha eski sürümler: [Releases](https://github.com/ibrahimtskn0/downloads-cleaner/releases).

## v2.1.0

Temalar, kurallar ve kopya bulucu geldi; pencere kapalıyken uygulama çok daha az bellek kullanıyor.

### Yenilikler
- **Temalar:** Windows'a uy, Açık ve Koyu'nun yanında beş hazır Sistem paleti: Sistem mavisi, Yayın kırmızısı, Gölge moru, Zehir yeşili, Hükümdar altını. Zemin, vurgu ve parlak rengi kendin de seçebilirsin.
- **Gömülü üst bar:** Windows'un başlık çubuğu kalktı. Küçült, büyüt ve kapat düğmeleri artık uygulamanın içinde ve temayla aynı renkte; pencere üst kısmından sürüklenir, çift tıklayınca ekranı kaplar.
- **Kurallar:** Dosyaları uzantının yanı sıra adına, boyutuna ve yaşına göre de klasörlere ayırabilirsin.
- **Kopyalar:** İçeriği birebir aynı dosyaları bulur. Fazla kopyalar silinmez, `Duplicates` klasörüne taşınır ve geri alınabilir.
- **Tepside sessiz başlangıç:** Windows açılışında pencere açılmaz, uygulama yalnızca tepside bekler. Uygulama açıkken exe'ye yeniden tıklarsan ikinci kopya başlamaz, açık olanın penceresi gelir.

### İyileştirmeler
- Pencere kapatılınca arayüz süreçleri de kapanıyor: bellek kullanımı yaklaşık 400 MB'tan 80 MB'a iniyor, klasör izleme sürüyor.
- Tarama hızlandı: klasör tek geçişte okunuyor.

### Düzeltmeler
- Tepsi simgesi görünmüyordu.
- Otomatik taşıma sırasında yeni dosya gelince uygulama çökebiliyordu.
- `categories.json` Windows açılışında bulunamıyordu.
- Kayıt dosyası pencereli sürümde boş kalıyordu.
- Sonuç sayfası küçük pencerede kaymıyordu, alttaki düğmeler görünmüyordu.
- Taşıma sürerken başlıkta "Taşıma tamamlandı" yazıyordu.

### Kurulum
Aşağıdaki `downloads-cleaner.exe`'yi indirip çalıştır. Windows 10/11 gerekir. Önceki sürüm açıksa önce tepsiden **Çıkış** de; ayarların ve geçmişin korunur.
