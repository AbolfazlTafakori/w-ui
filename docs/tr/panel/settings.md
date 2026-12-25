---
description: "Panelin kendi ayarları: nerede ve nasıl dinlediği, hesap ve iki adımlı doğrulama, Telegram botu, e-posta, abonelik servisi ve genel bakıştan ulaşılan yedekler, motorun durumu, günlük ve sistem raporu."
---

# Ayarlar {#settings}

Kenar çubuğunda altı ayar sekmesi vardır, **Genel**, **Kimlik doğrulama**, **Telegram botu**, **Bale botu**, **E-posta** ve **Abonelik**, her biri iç sekmeli. Dört bölüme daha başka yerden ulaşılır:

- **Yedekler**, Genel bakış → Yedekleme ve geri yükleme → *Tüm yedekler →*;
- **Sistem**, Genel bakış → *Sistem*;
- **Motor** ve **Günlükler**, adresleriyle: `/settings/engine` ve `/settings/logs`.

Bu sayfa her ayar sekmesini ve iç sekmeyi anlatır: panelin nerede dinlediği, hesap ve iki adımlı giriş, API tokenları, Telegram ve Bale botları, e-posta, abonelik servisi ve başka yerden ulaşılan sayfalar (yedekler, sistem raporu, motorun durumu ve günlük).

**Port**, panelin adresinde iki noktadan sonraki sayıdır; **URI yolu** ondan sonraki gizli kısımdır, örneğin `/AbCd…/`; **reverse proxy**, panelin önünde durup istekleri aktaran nginx gibi bir web sunucusudur; **iki adımlı doğrulama** parolanın yanında telefonunuzdan bir kod ister.

### Paneli adım adım yeni bir porta taşıma {#move-the-panel-to-a-new-port-step-by-step}

1. **Ayarlar → Genel**'i açın, yeni **Dinleme portu**'nu yazın ve **Kaydet**'e basın.
2. Yeni adresi not edin: `https://` + alan adınız veya IP + `:` + port + URI yolu.
3. Sunucunuzda güvenlik duvarı varsa önce yeni portu açın; yoksa kendinizi dışarıda bırakırsınız.
4. **Paneli yeniden başlat**'a basıp onaylayın. Panel artık yalnızca yeni adreste yanıt verir. Sunucudaki `w-ui` menüsü her zaman adresi gösterebilir ve portu ayarlayabilir.

## Kaydetme ve yeniden başlatma {#saving-and-restarting}

Her sekmenin üstünde bir şey değişince etkinleşen **Kaydet** ve kaydedilmemiş bir şey yokken etkin **Paneli yeniden başlat** vardır; ikincisi önce sorar. Değişiklikler Kaydet'e bastığınızda tutulur ve çoğu hemen geçerli olur. Şunlar panelin **bir sonraki yeniden başlatmasında** etkili olur:

- panelin nerede dinlediği: Dinleme IP'si, Dinleme alan adı, Dinleme portu ve URI yolu;
- panelin sertifikası ve anahtarı;
- güvenilen proxy'ler;
- saat dilimi;
- abonelik servisinin nerede dinlediği ve sertifikası.

Portu veya yolu değiştirmeden önce yeni adresi not edin. Yeniden başlatmadan sonra panel yalnızca orada yanıt verir.

Sekmelerin üstündeki **Güvenlik uyarıları** paneli açıkta bırakan her şeyi adlandırır: düz HTTP, kısa veya varsayılan yol, kapalı iki adımlı doğrulama, hâlâ `admin` olan kullanıcı adı veya hiç değiştirilmeyen kurulum parolası. Hesap uyarıları sahibin hesabıyla ilgilidir, her biri bir kez söylenir; ikinci faktörü olmayan operatörler tek satırda birlikte adlandırılır. *Panele her adresten ulaşılabiliyor*, her arayüzde (`0.0.0.0`) dinlediği anlamına gelir; kurulum betiği böyle kurar. Bu yalnızca panel bir proxy veya tünel arkasındaysa ve `127.0.0.1`'e bağlanması gerekiyorsa önemlidir.

## Genel {#general}

### Genel {#general-1}

| Ayar | Ne yapar | Varsayılan ve sınırlar |
|---------|--------------|--------------------|
| **Dinleme IP'si** | Panelin dinlediği adres. Boş hepsinde dinler. | Boş. Yeniden başlatmada. |
| **Dinleme alan adı** | Panelin yanıt verdiği alan adı. Boş her alan adı ve IP'de yanıtlar. | Boş. Yeniden başlatmada. |
| **Dinleme portu** | Panelin portu. Boş (0) çalıştığını korur. | `0`–`65535`, `0` güncelini korur. Yeniden başlatmada. |
| **URI yolu** | Panel adresindeki gizli yol, örneğin `/AbCd…/`. | `/` ile başlar ve biter; tek parça. Yeniden başlatmada. |
| **Oturum süresi** | Bir oturumun dakika olarak ömrü. | `720` (12 saat). `1` ile `525600` (bir yıl) arası. |
| **Güvenilen proxy CIDR'leri** | `X-Forwarded-*` başlıklarıyla panele gerçek istemci adresini, ana makineyi ve şemayı söylemesine izin verilen adresler. Yalnızca panelin önündeki reverse proxy için. | Virgülle ayrılmış CIDR'ler veya adresler. Yeniden başlatmada. |
| **Panel giden bağlantısı** | Panelin kendi trafiğinin çıktığı [giden bağlantı](/tr/panel/outbounds): denetimleri, Telegram botu ve düğümlerle konuşma. | Boş (doğrudan). Var olmalı. |
| **Sayfalama boyutu** | Tablolarda sayfa başına satır. | `25`. `0` her şeyi gösterir; en fazla `1000`. |
| **Dil** | Panelin açıldığı dil: İngilizce, Farsça (فارسی), Çince (中文), Rusça (Русский) veya Türkçe (Türkçe). Aynı menü kenar çubuğunda ve mobil çekmecede. | **Kaydet** olmadan hemen uygulanır. Hesabınıza kaydedilir, böylece sizi başka tarayıcıda izler; giriş ekranında yapılan seçim de tutulur. |

### Bildirimler {#notifications}

| Ayar | Ne yapar |
|---------|--------------|
| **Bitiş tarihi bildirimi** | Bildirimler için, müşterinin bitiş tarihinden kaç gün önce yakında bitiyor sayılacağı. |
| **Trafik sınırı bildirimi** | Bildirimler için, müşterinin kotasının sonuna kaç GB kala tükeniyor sayılacağı. |

### Sertifikalar {#certificates}

**Genel anahtar yolu** ve **Özel anahtar yolu**, panelin HTTPS sunduğu sertifika ve anahtar dosyalarıdır, `/` ile başlayan tam yollar olarak. Kurulum betiği doldurur. İkisi birlikte ayarlanmalı; boşsa düz HTTP sunar. Yeniden başlatmada uygulanır.

### Harici trafik {#external-traffic}

**Harici trafik raporu** her toplamada her müşterinin yeni trafiğini JSON olarak `[{"email","up","down"}]` biçiminde **Rapor adresi**'ne (http veya https) gönderir; böylece faturalama sistemi panele sormadan öğrenir.

### Tarih ve saat {#date-and-time}

**Saat dilimi** zamanlanmış işlerin çalıştığı dilimdir: yedekler, raporlar ve güne göre sayılan yenilemeler. Yeniden başlatmada uygulanır. **Takvim türü** sayfalardaki tarihler için Miladi veya Celali'dir.

### Müşteri varsayılanları {#customer-defaults}

Yeni müşteri formunun başladığı değerler: **Varsayılan trafik kotası** (GB, sınırsız için `0`), **Varsayılan süre** (gün, bitiş tarihi yoksa `0`, en fazla 3650), **Varsayılan kullanıcı** (1 ile 64; bir müşterinin en fazla 50 kullanıcısı olabilir, bu yüzden 50'yi aşmayın), **Varsayılan hız sınırı** (Mbit/s, sınırsız için `0`) ve **Varsayılan trafik sıfırlama** (asla, günlük, haftalık veya aylık).

## Kimlik doğrulama {#authentication}

### Yönetici giriş bilgileri {#admin-credentials}

Kullanıcı adınızı veya parolanızı değiştirmek için **Mevcut kullanıcı adı**, **Mevcut parola**, **Yeni kullanıcı adı** ve **Yeni parola**'yı doldurup **Onayla**'ya basın. Çıkış yaparsınız ve yenileriyle tekrar girersiniz.

### İki adımlı doğrulama {#two-factor-authentication}

**2FA'yı etkinleştir** bir pencere açar. QR kodu herhangi bir doğrulayıcı uygulamayla tarayın veya yanındaki anahtarı kopyalayın, sonra uygulamanın gösterdiği kodu yazın. (Kod 30 saniyede bir değişen standart 6 haneli TOTP'dir.) Bundan sonra giriş kodu da ister. Kapatmak kod veya parolanızı ister.

**Bu paneli yönetmesine izin verilen panel**, [düğüm](/tr/panel/nodes) olan panel içindir. Yönetici panelin yetkisini buraya yapıştırın; o panel o zaman tokenının yanında istemci sertifikası da sunmalıdır; günlükten veya yedekten okunan token artık yetmez. Boş yalnızca tokenı kabul eder.

### API tokenı {#api-token}

Token, bot, betik veya yönetici panel gibi bir programın parola olmadan [API](/tr/reference/api)'yi kullanmasını sağlar. **Yeni token** bir **Ad** ister ve tokenı **bir kez** gösterir. O zaman kopyalayın: yalnızca özet olarak saklanır. Liste her tokenın adını, ne zaman yapıldığını ve en son ne zaman kullanıldığını gösterir. **Sil** hemen iptal eder.

## Telegram botu {#telegram-bot}

### Genel {#general-2}

| Ayar | Ne yapar |
|---------|--------------|
| **Telegram botunu etkinleştir** | Botu açar. |
| **Telegram tokenı** | @BotFather'dan botun tokenı. Kaydedilmiş token yapılandırılmış görünür; korumak için dokunmayın. |
| **Yönetici sohbet kimliği** | Yöneticilerin Telegram kullanıcı kimlikleri, virgülle ayrılmış. Kendinizinkini @userinfobot'tan alın veya bota `/id` gönderin. |
| **Telegram botu dili** | Botun konuştuğu dil (İngilizce veya Farsça). |
| **Telegram API sunucusu** | api.telegram.org'un engellendiği yerler için başka bir Telegram API sunucusu. Boş varsayılanı kullanır. |
| **Test mesajı gönder** | Ayarların çalıştığını kanıtlamak için her yönetici sohbetine bir mesaj gönderir. |

### Bildirimler {#notifications-1}

**Telegram olay bildirimleri** altında botun yöneticilere neyi söyleyeceğini işaretleyin:

| Olay | Ne zaman |
|-------|------|
| **Trafik bitti**, **Süresi dolmuş** | Müşteri kesildi. |
| **Yakında bitiyor** | Müşteri bitiş tarihine *Bitiş tarihi bildirimi* günü kadar yakın. |
| **Paylaşılan kimlik bilgisi** | Bir dosya [Paylaşım](/tr/panel/sharing) raporunda. |
| Giden bağlantı **Kapalı** / **Açık** | Yanında verilen sayıda başarısız denetimden sonra giden bağlantı yanıt vermeyi bırakır veya döner. |
| **Başladı veya bozuldu** | Panel başladı veya bir kısmı çalışmayı bıraktı. |
| **Yedek alındı** | Zamanlanmış yedek yapıldı. |
| Düğüm **Kapalı** / **Açık** | Bir [düğüm](/tr/panel/nodes) yanıt vermeyi bırakır veya başlar. |
| **CPU yüksek (%)**, **Bellek yüksek (%)** | Sunucu yanındaki yüzdeyi aşar (varsayılan 80). |
| **Giriş denemesi** | Biri giriş yaptı veya yapamadı. |

**Bildirim zamanı** periyodik raporun ne sıklıkla gönderildiğidir: saatlik, günlük, haftalık, aylık, her *N* dakika veya saat ya da bir crontab ifadesi.

### Yedek {#backup}

**Otomatik yedek** yedek arşivini **Ne zaman gönderilsin**'de, panelin saat diliminde, yönetici sohbetlerine kendiliğinden gönderir. Panel kapalıyken zamanı gelen yedek panel döner dönmez gönderilir. *Yedekleme ve geri yükleme*'nin yaptığı arşivin aynısıdır ve aynı şekilde geri yüklenir. Bkz. [Telegram botu](/tr/panel/telegram).

## Bale botu {#bale-bot}

[Bale botu](/tr/panel/telegram#the-bale-bot) için Telegram botunun aynı üç iç sekmesi, kendi ayarlarıyla: **Bale botunu etkinleştir**, **Bale tokenı**, **Yönetici sohbet kimliği**, **Bale botu dili**, **Test mesajı gönder**, raporun zamanı, **Bale olay bildirimleri** ve kendi otomatik yedeği ve zamanı. Ayarlanacak API sunucusu yoktur: Bale'ye doğrudan ulaşılır. Olay eşikleri (CPU, bellek, giden bağlantı) panelindir ve Telegram sekmesiyle ortaktır.

## E-posta {#email}

Telegram kullanmayan operatör için aynı bildirimler e-postayla.

| Ayar | Ne yapar |
|---------|--------------|
| **E-posta bildirimlerini etkinleştir** | E-postayı açar. |
| **SMTP sunucusu**, **SMTP portu** | Posta sunucusu, örneğin `smtp.gmail.com` ve `587` (varsayılan port). |
| **SMTP kullanıcı adı**, **SMTP parolası** | Posta hesabı. |
| **SMTP gönderen adresi**, **SMTP gönderen adı** | Postanın kimden olduğu. Boş adres kullanıcı adını kullanır. |
| **Alıcılar** | Gideceği yer, virgülle ayrılmış. |
| **Şifreleme** | Yok, STARTTLS veya TLS. Varsayılan STARTTLS. |
| **Test e-postası gönder** | Ayarların çalıştığını kanıtlamak için bir tane gönderir. |
| **E-posta olay bildirimleri** | Hangi olayların postalanacağı; Telegram'ınkiyle aynı liste. |

## Abonelik {#subscription}

### Genel {#general-3}

| Ayar | Ne yapar |
|---------|--------------|
| **Abonelik servisi** | Müşterilerin abonelik bağlantılarını açar veya kapatır. Kapalıyken hiçbir bağlantı çalışmaz ve panel hiç göstermez. |
| **Dinleme IP'si**, **Dinleme alan adı**, **Dinleme portu** | Abonelik servisinin nerede dinlediği. Boş Dinleme portu panelin kendi port ve adresinde tutar. Yeniden başlatmada. |
| **URI yolu** | Bağlantıların başladığı yol, örneğin `/subscribe/` (varsayılan). |
| **Ters proxy URI** | Müşteriler servise reverse proxy üzerinden ya da yukarıdakilerden farklı alan adı veya portta ulaşıyorsa bağlantının tam tabanı, örneğin `https://sub.example.com/path/`. Panelin gösterdiği bağlantı ve QR kodu için kullanılır. |

### Bilgi {#information}

**Kodla**, düz metin aboneliği Base64 olarak döndürür; bazı uygulamalar bunu bekler. **Güncelleme aralıkları** müşterilerin uygulamalarına aboneliği saat olarak ne sıklıkla yenileyeceğini söyler (varsayılan 1).

### Profil {#profile}

**Abonelik başlığı**, **Destek URL'si**, **Profil URL'si** ve **Duyuru** müşterinin uygulamasında gösterilir. Her biri müşterinin kendi ayrıntılarını taşıyabilir: `{{EMAIL}}` (adı), `{{ID}}`, `{{SHORT_ID}}`, `{{SUB_ID}}` ve `{{TELEGRAM_ID}}`.

### Sertifikalar {#certificates-1}

Abonelik servisi kendi portunda dinliyorsa **Sertifika dosyası** ve **Özel anahtar dosyası**. Boş panelin sertifikasını kullanır. Yeniden başlatmada.

### Şablon {#template}

Müşterinin bağlantısını tarayıcıda açınca gördüğü sayfanın görünümü. Her müşterinin sayfası seçilen şablonu izler. **Önizleme** tek kullanımlık bir önizleme bağlantısı açar. Bkz. [Abonelik sayfası](/tr/panel/subscription).

## Yedekler {#backups}

| Ayar | Ne yapar | Varsayılan ve sınırlar |
|---------|--------------|--------------------|
| **Şu sıklıkla yedek al** | Zamanlanmış yedekler arasındaki saat; `0` kapatır. Zamanlama diskteki en yeni arşivden okunur; yeniden başlatma ertelemez. | `24`. `0`–`720`. |
| **Sakla** | Kaç arşiv tutulacağı. Eskileri her yedekten sonra silinir. | `7`. `0`–`365`. |
| **Yedek parolası** | Bundan sonra alınan her arşiv, Telegram'a gönderilenler dahil, onunla şifrelenir. **Şifrelemeyi durdur** kaldırır. | En az 10 karakter. |

Ayarların altında sunucudaki her arşiv vardır, şifreli olanlar *şifreli* işaretli, **İndir**, **Geri yükle** ve **Sil** ile; **Şimdi yedekle**; ve bilgisayarınızdan birini geri yüklemek için **Arşiv yükle**. Arşiv veritabanını, her arayüz anahtarını ve her müşteri kimliğini tutar; parola dosyası gibi davranın. Bkz. [Yedekleme ve geri yükleme](/tr/operations/backup-restore).

::: warning Yedek parolasını başka bir yere yazın
Parola bu sunucuda tutulur ve asla bir yedeğin içinde değildir. Şifreli arşiv yalnızca aynı yedek parolası ayarlı panelde geri yüklenir; kaybolan parola geri yüklenemeyen arşiv demektir.
:::

## Sistem {#system}

Bu panelin ne olduğu: **Sürüm** (neyden derlendiği, platform ve çalışma süresiyle); **Depolama** (veritabanı sürücüsü ve kaç arayüz, müşteri ve cihaz tuttuğu); **Dinlenen adres** (panelin şu an yanıt verdiği yer); ve **Veritabanı** (nerede tutulduğu, varsayılan `<data dir>/wui.db`).

## Motor {#engine}

Uygulamanın burada çalışıp çalışmadığı. **Veri sınırları**, çekirdek müşteriyi tükendiği baytta durduruyorsa *etkin*dir. **Hız sınırları**, sınırlı her müşterinin kendi kuyruğu varsa *etkin*dir. **Eşitleyici**, çekirdeğin durumunu veritabanından yeniden kuran döngüdür; kaç kez çalıştığını, en son ne zaman çalıştığını ve ne kadar trafik saydığını gösterir. Motorun kendi ayarları [Motor](/tr/panel/engine) sayfasındadır.

## Günlükler {#logs}

Panelin bellekten son 200 satırı, düzeye göre süzülür. [Genel bakış](/tr/panel/overview#the-log)'taki **Günlükler** penceresiyle aynıdır; o ayrıca sistem günlüğünü okuyabilir.

## Ne ters gidebilir {#what-can-go-wrong}

- **Portu veya yolu değiştirdikten sonra kendinizi dışarıda bırakırsınız.** Yeniden başlatmadan önce yeni portu güvenlik duvarında açın. Dışarıda kaldıysanız sunucudaki `w-ui` menüsü güncel adresi gösterir ve portu sıfırlayabilir.
- **Panel hâlâ düz HTTP sunuyor.** **Genel anahtar yolu** ve **Özel anahtar yolu** ikisi de ayarlı ve okunabilir bir sertifika çiftini göstermelidir; aksi halde düz HTTP'ye döner. Yeniden başlatmada uygulanır.
- **Kaydet reddediliyor.** Yaygın sınırlar: Oturum süresi `1`–`525600` dakika, Sayfalama boyutu `0`–`1000`, URI yolu `/` ile başlayıp bitmeli, Rapor adresi ve Ters proxy URI `http://` veya `https://` ile başlamalı, sahip ve abonelik portları panel portundan farklı olmalı.
- **Test mesajı veya e-posta hiç gelmiyor.** **Test mesajı gönder** / **Test e-postası gönder** kullanın; token veya SMTP bilgilerini kontrol edin ve api.telegram.org engelliyse Telegram için farklı bir **Telegram API sunucusu** ayarlayın.
- **Şifreli yedek geri yüklenmiyor.** Yalnızca aynı **Yedek parolası** olan panelde yüklenir; parola asla arşivin içinde saklanmaz.
