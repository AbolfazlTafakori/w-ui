---
description: "Girişten sonraki ilk sayfa: müşteriler ne durumda, sunucu ne kadar yüklü ve bütün sunucuya etki eden düğmeler: yeniden başlat, durdur, güncelle, geçmiş, günlükler ve yedek."
---

# Genel bakış {#overview}

Bu sayfa, giriş yaptıktan sonra gördüğünüz ilk sayfa olan **Genel bakış**'ı anlatır. Bugün bir müşterinin ilgi isteyip istemediğini ve sunucunun ne kadar sağlıklı olduğunu bir bakışta söyler ve bütün sunucuya etki eden düğmeleri tutar: her tüneli yeniden başlatma veya durdurma, paneli güncelleme, sunucunun geçmişine bakma, günlüğü okuma ve yedek alma veya geri yükleme.

Sayfa her 3 saniyede bir tek istekle yenilenir; böylece üzerindeki her sayı aynı ana aittir.

::: tip Önce birkaç sözcük
- **Tünel**, müşterinin cihazı ile bu sunucu arasındaki şifreli bağlantıdır. Her tünel türü (WireGuard, OpenVPN, L2TP/IPsec, IKEv2, OpenConnect, PPTP veya [proxy girişi](/tr/panel/proxies)) bir **arayüz** üzerinde çalışır: müşterinin uygulamasının kapısını çaldığı, sunucudaki numaralı **port**ta tek bir dinleyici.
- **Müşteri** (client da denir), sattığınız bir kişi veya hesaptır; bkz. [Müşteriler](/tr/panel/clients).
- **Kota**, bir planın kullanabileceği trafik miktarıdır; **bitiş tarihi** durduğu zamandır.
:::

## Adım adım günlük kontrol {#a-daily-check-step-by-step}

1. Üç işlem karosuna bakın: **Tükeniyor**, **Veri bitti** ve **Süresi dolmuş**. Biri sıfırın üstündeyse tıklayın: Müşteriler sayfası tam o müşterilere süzülmüş açılır, yenilemeye veya trafik eklemeye hazır.
1. **● Tüneller**'e göz atın. Kırmızı nokta bir arayüzün trafik taşımadığını gösterir; hangisi olduğunu görmek için [Arayüzler](/tr/panel/interfaces)'i açın.
1. Dört göstergeye bakın. CPU veya RAM uzun süre tavanda duruyorsa sunucu yükü için küçüktür.
1. Sürüm düğmesi veya **Güncelle** görünüyorsa kurmadan önce [güncelleme](#updating) bölümünü okuyun.

## İşlem çubuğu {#the-action-bar}

Çubuğun başında sunucunun ne çalıştırdığı, sonunda düğmeler vardır.

| Öğe | Ne yapar |
|------|--------------|
| **● Tüneller · 3 / 3** | Bu sunucuda kaç arayüzün trafik taşıdığı, toplam kaç tane olduğu. Hepsi ayaktaysa nokta yeşil, biri değilse kırmızı. |
| **v3.4.4** (sürüm) | Bu panelin sürümü. [Güncelleme penceresini](#updating) açmak için tıklayın. |
| **Güncelle** | Yalnızca daha yeni sürüm yayımlanmışken gösterilir; güncelleme penceresini açar. Kurulum sırasında **Güncelleniyor…** yazar. |
| **Yeniden başlat** | Bu sunucudaki her tüneli kayıtlı ayarlarından yeniden açar. Hiçbir kayıt değişmez, müşteriler saniyeler içinde yeniden bağlanır. |
| **Durdur** | Onaydan sonra her tüneli kapatır. Bu sunucudaki her müşteri kopar ve tüneller açılana kadar yeniden bağlanamaz; tüneller panelin veya sunucunun yeniden başlatılmasında da kapalı kalır. Hiçbir şey silinmez, hiçbir kota değişmez. Durdurulunca düğme **Başlat** olur ve tünelleri yeniden açar. |
| **Geçmiş** | [Geçmiş](#history) penceresini açar. |
| **Günlükler** | [Günlük](#the-log) penceresini açar. |
| **Yedekleme ve geri yükleme** | [Yedek penceresini](#backup-and-restore) açar. |
| **Sistem** | *Ayarlar → Sistem* altındaki sistem raporu: bu programın ne olduğu, çekirdeğin neyi desteklediği ve sınırların tam uygulanıp uygulanmadığı. |
| **Ayarlar** | [Ayarları](/tr/panel/settings) açar. |

Dar ekranda düğmeler yalnızca simgelerini gösterir.

::: warning Durdur, tek bir müşteri için duraklatma değildir
**Durdur** bu sunucudaki herkesi koparır ve siz **Başlat**'a basana kadar, yeniden başlatmadan sonra bile, tüneller kapalı kalır. Tek bir müşteriyi durdurmak için onu [Müşteriler](/tr/panel/clients) sayfasından kapatın.
:::

## Müşteri karoları {#customer-tiles}

Altı karo; her biri zaten ona süzülmüş Müşteriler sayfasına bağlantıdır:

| Karo | Sayar | Açar |
|------|--------|-------|
| **Şu an çevrimiçi** | Trafiği akan müşteriler | Çevrimiçi'ye süzülmüş Müşteriler |
| **Tükeniyor** | Kotasının %80'ine veya fazlasına ulaşmış etkin müşteriler | Tükeniyor'a süzülmüş Müşteriler |
| **Veri bitti** | Kotasının tamamını kullanmış müşteriler | Veri bitti'ye süzülmüş Müşteriler |
| **Süresi dolmuş** | Bitiş tarihi geçmiş müşteriler | Süresi dolmuş'a süzülmüş Müşteriler |
| **Etkin** | Planı işleyen müşteriler | Etkin'e süzülmüş Müşteriler |
| **Müşteriler** | Her müşteri | Bütün liste |

Bildirecek bir şeyi olmayan karo soluktur. İşlem isteyen üçü (Tükeniyor, Veri bitti, Süresi dolmuş) sıfırın üstündeyken öne çıkar.

## Sunucu göstergeleri {#server-vitals}

Dört karo; her biri kendi yakın geçmişinin yanında bir düzey, küçük bir grafik ve üzerindeki en düşük ve en yüksek değeri gösterir:

| Karo | Gösterir |
|------|-------|
| **CPU** | İşlemci kullanımı ve çekirdek sayısı |
| **RAM** | Bellek kullanımı, kullanılan / toplam |
| **Takas alanı** | Takas kullanımı, kullanılan / toplam, veya *Yapılandırılmamış* |
| **Depolama** | Panel verisini tutan diskin kullanımı, kullanılan / toplam |

Altlarında:

- **Aktarım hızı:** bu makinenin her ağ arayüzündeki trafik, yükleme ve indirme canlı grafik olarak, ne kadar gönderilip alındığı ve tepe.
- **Bağlantılar:** protokole göre açık bağlantılar.
- **Çalışma süresi:** panelin ve sunucunun; panelin kendi belleği ve **Görevler**, yani kaç tane çalıştırdığı.
- **Sunucu adresleri:** sunucunun genel IPv4 ve IPv6'sı. Siz gösterene kadar göz simgesinin arkasında gizlidir; ekran görüntüsü ele vermesin diye.

## Arayüzler {#interfaces}

Bu sunucudaki arayüzlerin kısa tablosu: ad, protokol, uç nokta ve port, mod (Standart veya AmneziaWG), alt ağ ve **Adres havuzu** (kaç adresin kaçından dağıtıldığı, çubukla). Üstünde toplamlar ve tüm müşterilerin içinden etkin olanlar. Henüz arayüz yoksa tablo bir tane oluşturma bağlantısı sunar.

## Güncelleme {#updating}

### Güncelleme kurma {#install-an-update}

1. Sürüme veya göründüğünde **Güncelle**'ye tıklayın.
1. Çalışan sürümü ve yayımlanan en yenisini okuyun.
1. **Kur ve yeniden başlat**'a basıp bekleyin. Sayfa yeni sürümde kendiliğinden yenilenir.

Güncelleme penceresi çalışan sürümü ve yayımlanmış en yenisini gösterir.

- **Kur ve yeniden başlat** sürümü indirir, imzasını bu panele gömülü anahtara karşı denetler, yerine koyar ve yeniden başlatır. Bir çubuk indirmeyi gösterir ve panel yeni sürümde döner dönmez sayfa kendiliğinden yenilenir. Tüneller çekirdekte yaşayıp panelden uzun ömürlü olduğu için müşteriler bağlı kalır. Pencereyi kapatmak veya sayfayı yenilemek kurulumu durdurmaz.
- İmzalama anahtarı olmadan derlenmiş sürüm güncellemeyi hepten reddeder ve bunu söyler. Doğrulanmamış bir program kuran panel, güncellenmeyen panelden daha kötü olurdu.
- Panel root olarak çalışmaz ve kendi programını değiştiremez. Kurulum betiği küçük bir root yardımcısı, `wui-update.path`, kurar; o sürümü kurulu panelin anahtarıyla yeniden denetler, daha yeni imzalı olmayan her şeyi reddeder, yerine koyar ve paneli yeniden başlatır. 2.3.2 öncesinde kurulan sunucuda yardımcı yoktur. Pencere bunu söyler ve root olarak çalıştırılacak tek komutu verir; sonrasında güncellemeler buradan kurulur.
- Sürüm listesi en fazla yarım saatte bir denetlenir; pencereyi açmak yeniden denetler.

[Düğümler](/tr/panel/nodes), Düğümler sayfasından veya her düğümde `w-ui update` ile güncellenir.

## Geçmiş {#history}

Bu sunucunun yaptıkları: **İşlemci**, **Bellek**, **Ağ**, **Bağlantılar**, **Kullanılan depolama** ve **Yük ortalaması**; 5 dakika, 1 saat, 6 saat, 24 saat, 48 saat veya 7 gün üzerinden. Her grafik tepesini gösterir. Son bir saat kesindir; daha uzun aralıklar ortalamadır.

## Günlük {#the-log}

**Günlükler** panelin günlüğünü sayfadan ayrılmadan açar.

| Denetim | Ne yapar |
|---------|--------------|
| Ara | Yazdıkça mesajla veya herhangi bir alanla eşleşir. |
| Düzey | Her şey, Bilgi ve üstü, Uyarılar ve hatalar veya Yalnızca hatalar. |
| Satırlar | Kaç satır gösterileceği. |
| Kaynak | **Panel arabelleği**: bu sürecin yazdığı satırlar, son birkaç bin tanesi, bellekte tutulur ve yeniden başlatmada boşalır. Veya **Sistem günlüğü**: aynı panelin diskteki, yeniden başlatmadan sağ çıkan satırları. |
| Takip et | Yeni satırları geldikçe göstermeye devam eder. |
| ↻ · Kopyala · İndir | Yenile, gösterileni kopyala veya dosya olarak kaydet. |

Günlüğün tuttukları, satır başına bir tane:

| Satır | Alanlar | Ne zaman |
|------|--------|------|
| `action` / `action refused` / `action failed` | `action` (yöntem ve yol), `by` (yönetici veya `token`), `ip`, `status`, `took` ve ret için `reason` | Panel veya API üzerinden yapılan her değişiklik |
| `client created` / `client updated` / `client deleted` | `name`, `id`; düzenlemede `changed` neyin değiştiğini adlandırır | Onu isteyen işlemin yanında değişikliğin kendisi |
| `device connected` / `device disconnected` | `device` `customer / device` olarak, `from` (genel adres), `after` (ne kadar açık kaldığı) | Bir dosyanın trafiği başlayınca ve 75 saniye durunca |
| `connection limit reached; device held off` / `device held off by the panel` | `client`, `device`, `on` (burası veya düğüm), `limit`, `until` | Kullanıcı sayısını aşan plan |
| `clients cut off for reaching their allowance` / `clients expired` | `count`, `clients` (adlar) | Panelin 2 saniyede bir denetimi |
| `plans renewed: traffic back to zero` | `count`, `clients` | Bir planın yenileme döneminin gelmesi |
| `admin signed in` / `failed sign-in` / `failed second factor` | `username`, `ip`, `lockout` | Giriş sayfası |
| `interface created` / `deleted` / `restarted`, `driver state changed` | `name`, `port` | Arayüzler ve sürücüleri |
| `node …` | `node`, `error` | Yalnızca bir düğümün durumu değişince |

Okuma günlüğe yazılmaz, çünkü listeyi açmak bir olay değildir. Panel ile düğümleri arasındaki trafik de öyle.

## Yedekleme ve geri yükleme {#backup-and-restore}

**Yedek**, panelin tüm veritabanını tutan tek bir arşiv dosyasıdır: anahtarlarıyla her arayüz, her müşteri, her operatör ve ayarlar. Onunla paneli yeni bir sunucuda yeniden kurabilirsiniz.

### Yedek alma {#take-a-backup}

1. İşlem çubuğunda **Yedekleme ve geri yükleme**'ye basın.
1. **Yedeği indir**'e basın. Taze bir arşiv yapılır ve cihazınıza kaydedilir.
1. Sunucu dışında bir yerde tutun. Her anahtarı içerir, o yüzden parola gibi davranın.

### Yedek geri yükleme {#restore-a-backup}

1. **Yedekleme ve geri yükleme**'ye, sonra **Dosya seç**'e basıp arşivi seçin.
1. Pencerenin ne olacağını söylediğini okuyun ve **Bu sunucunun adreslerini koru**'ya karar verin (aşağıda).
1. Onaylayın. Yükleme ilerlemeyi gösterir, panel yeniden başlar ve sayfa kendiliğinden yenilenir.
1. **Arşivdeki** yönetici hesabıyla yeniden giriş yapın.


| Satır | Ne yapar |
|------|--------------|
| **Yedeği indir** | Bu sunucudaki her şeyin, her arayüzün anahtarları ve her müşteriyle veritabanının taze bir arşivini alıp cihazınıza kaydeder. |
| **Dosya seç** | Bu veya başka bir sunucudan geri yüklenecek arşivi seçer. Henüz hiçbir şey değişmez: pencere dosyanın adını, boyutunu ve ne olacağını gösterir. |
| **Tüm yedekler →** | *Ayarlar → Yedekler*'i açar: sunucuda tutulan arşivler ve ne sıklıkla alınıp kaç tane tutulduğu. |

Geri yükleme bu paneldeki her şeyi arşivin içeriğiyle değiştirir ve yeniden başlatır. Müşteriler, anahtarlar ve yöneticiler arşivden gelir; sonrasında arşivin yöneticisiyle giriş yaparsınız. Panele erişim biçimi, yani portu, URL yolu ve sertifikası, bu sunucununki kalır. Şu anda burada olan önce kaydedilir; böylece geri yükleme yedek listesinden geri alınabilir.

**Bu sunucunun adreslerini koru:** arşiv alındığı sunucuyu adlandırır. Yeni sunucuya taşırken açık bırakın, müşteri yapılandırmaları burayı göstersin. Bir sunucuyu diğerinin birebir kopyası yapmak için kapatın.

::: danger Geri yükleme her şeyi değiştirir
Bu paneldeki her müşteri, anahtar ve operatör arşivinkiyle değiştirilir. Burada olan önce kaydedildiği için *Ayarlar → Yedekler*'den geri getirilebilir, ama arşiv alındıktan sonra oluşturulan müşteriler içinde yoktur.
:::

Yükleme ilerlemeyi gösterir ve panel geri yüklenen veriyle döndüğünde sayfa kendiliğinden yenilenir. Bkz. [Yedekleme ve geri yükleme](/tr/operations/backup-restore).
