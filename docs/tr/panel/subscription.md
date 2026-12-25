---
description: "Müşterinin abonelik bağlantısını tarayıcıda açınca gördüğü sayfa. Sunucuda işlenir; JavaScript olmadan çalışır ve kötü bağlantıda hızlı yüklenir."
---

# Abonelik sayfası {#subscription-page}

Bu sayfa **abonelik bağlantısını** ve ardındaki sayfayı anlatır: müşterinin ne gördüğü, oturum bilgilerinin nasıl korunduğu, yirmi bir şablon, bağlantıyı biçimlendiren ayarlar, her kullanıcının kendi bağlantısı ve uygulamaların aldığı biçimler.

**Abonelik bağlantısı**, müşteri başına tek web adresidir, örneğin `https://vpn.example.com/subscribe/abc123…`. Tarayıcıda açılınca müşterinin kullanımını ve gereken her dosyayı gösterir. Abonelik okuyan bir VPN uygulamasına eklenince uygulama dosyaları kendisi çeker ve bir şey değişince yeniden çeker; dosyayı hiç yeniden göndermeniz gerekmez.

Sayfa sunucuda işlenir; JavaScript olmadan çalışır ve kötü bağlantıda hızlı yüklenir.

## Müşteriye bağlantısını adım adım verme {#give-a-customer-their-link-step-by-step}

1. **Müşteriler**'de müşterinin satırındaki **QR kodu**'na basın. Abonelik bağlantısı pencerede ilk sıradadır.
1. Bağlantıyı kopyalayıp gönderin veya müşterinin QR kodunu okutmasını sağlayın.
1. Müşteri onu tarayıcıda açar, kurulum kartında cihazını seçer ve oradaki adımları izler; ya da bağlantıyı v2rayNG veya Hiddify gibi bir uygulamaya yapıştırır.

::: tip Bağlantı açılmazsa
*Ayarlar → Abonelik* altında **Abonelik servisi**'nin açık olduğunu ve bağlantıdaki portun sunucunun güvenlik duvarında açık olduğunu kontrol edin.
:::

## Üzerinde ne var {#what-is-on-it}

- Planın ne kadarının kullanıldığı, ne kadarının kaldığı, ne zaman bittiği ve müşterinin en son ne zaman çevrimiçi olduğu.
- **Kullanıcı ve tünele göre kullanım**, açılır bir tablo: kullanıcı başına bir satır, tünel başına bir sütun, her kullanıcının her tünelde harcadığı ve her satırın sonunda ve her sütunun altında toplam. Her sayı o cihazın kendi tünel adresinde çekirdek tarafından sayılır; satırlar yukarıdaki kullanıma bayta kadar eşit toplanır. Birkaç kişinin paylaştığı ve birlikte ödediği plan bundan hesaplaşabilir. Güncel dönemi 2.6.6 öncesinde başlayan planda tablo güncellemeden sayar ve bunu söyler (**Split by user since …**); öncesi tahmindi ve tutulmadı.
- WireGuard ve OpenVPN için **ana makine başına** cihaz başına bir blok: yapılandırma metni, kopyala düğmesi, indirme ve sayfanın ortasında açılan QR kodu.
- L2TP/IPsec, PPTP, IKEv2 veya OpenConnect kullanıcısı için satır oturum bilgisi ve kurulumudur. Müşteri, üstündeki araması İngilizce veya Farsça, ad, marka veya modelle çalışan cihaz listesini açar; telefonunu, bilgisayarını veya yönlendiricisini seçer; sayfa kullanıcının oturum bilgisiyle doldurulmuş o cihazın kendi alanlarını gösterir. IKEv2 satırı ayrıca indirilecek sertifikalarını ve sunucu adresinden farklıysa Remote ID'yi sunar. OpenConnect satırı kamuflaj sırrı parçası olduğu için sunucu adresini tam verir. İkinci bir bağlantı seçeneği, IPsec'siz L2TP, yalnızca tünelde varsa görünür. WireGuard ve OpenVPN dosyalarının da altlarında aynı kurulum kartı vardır.
- [Proxy girişi](/tr/panel/proxies#links-and-apps) için bağlantısı ya da ShadowTLS ve MASQUE için dosya.
- Abonelik okuyan uygulamalar için abonelik bağlantısının kendisi QR kodu olarak.
- Panelin sahip olduğu her dille (İngilizce, Farsça, Rusça, Türkçe ve Çince) dil anahtarı ve tema anahtarı. Sayfa, varsa müşterinin tarayıcısının istediği dilde, yoksa İngilizce açılır; menüden seçilen dil o tarayıcıda hatırlanır.
- Birkaç kullanıcılık planda **Total Quota** ve **Kalan** **shared** işaretlidir; işaretin üzerine gelmek veya dokunmak hacmin ve kalanın tüm kullanıcılarına birlikte ait olduğunu, birinin harcadığının herkesin kalanından düştüğünü söyler. Kullanıcının kendi sayfasında **Downloaded**, **Uploaded** ve **Kullanım** o kullanıcınındır; planın sayfasında herkesinki birlikte. Çubuk ve **Kalan** her zaman planındır.
- Destek bağlantısı, duyuru ve Ayarlar → Abonelik'ten profil başlığı.

## Oturum bilgileri maskelidir {#sign-ins-are-masked}

L2TP, PPTP, IKEv2 veya OpenConnect oturum bilgisi cihaza yazıldığından sayfada olmalı; bir yabancının da planı kullanması için gereken tek şey odur. Bu yüzden sayfa gönderdiğinde **kullanıcı adını, parolayı veya ön paylaşımlı anahtarı** asla taşımaz. Her biri `••••••••` olarak gösterilir ve kopyala düğmesi basıldığında değeri çeker ve sayfaya yazmadan doğrudan panoya koyar. İçinde oturum bilgisi olan bir yönlendirici komutu (MikroTik'inki gibi) için de aynısı: maskeli gösterilir, tam kopyalanır.

Bunun engellediği:

- **Sayfayı okuyan her şey** yalnızca maskeyi bulur: bağlantıyı çeken betik veya bot, tarayıcı, bağlantı önizlemesi, kaydedilmiş kopya, sayfa kopyalayan veya özetleyen uzantı. Sayfa ayrıca `no-store`, `no-referrer` ve `noindex` ile gönderilir.
- **Başka bir site** değer isteyemez. İstek sayfanın kendi kaynağından POST olmalı (tarayıcının `Sec-Fetch-Site` ve `Origin` başlıkları doğrular); hiçbir başka sitenin ön uçuşsuz gönderemediği, panelin asla yanıtlamadığı bir başlık taşımalı; ve sayfaya verilen, 30 dakikada süresi dolan bir işaret taşımalıdır. Sonrasında sayfayı yenileyin.
- Değerleri arka arkaya isteklerle **dışarı çekmek**. Sınır bağlantı başına dakikada 30, adres başına 60'tır ve verilen her değer müşteri, cihaz, hangi değer ve adresle günlüğe yazılır.
- **Bağlantının kendisinden okumak.** Bir uygulama, betik veya indirmenin bağlantıdan aldığı (`?view=raw`, `?format=zip`, tek dosya indirme) oturum bilgisi maskeli aynı metni taşır ve bağlantıyı tarayıcıda açmasını söyler.

Hiçbir sayfanın engelleyemeyeceğini açıkça söyleyelim: müşterinin siteyi *okuma ve değiştirme* izni verdiği tarayıcı uzantısı sayfanın içinde çalışır ve sayfanın gördüğünü gördüğü anda görür; panodaki her şey de cihazdaki her program tarafından okunabilir. Koruma, müşteri kopyalaya basana kadar orada hiçbir şey olmamasıdır. Müşterinin başka bir şeye teslim ettiği cihaz için söz değildir.

WireGuard veya OpenVPN dosyası anahtarı veya içindeki oturum yoluyla kendi oturum bilgisidir; eskisi gibi gösterilir ve uygulaması için QR kodu sunulur.

## Şablonlar {#templates}

Ayarlar → Abonelik → **Şablon** yirmi bir görünümden birini seçer. **Önizleme** seçilen şablonda tek kullanımlık bağlantıyla örnek sayfa açar; müşterilerden önce görürsünüz.

| Şablon | Görünüm |
| --- | --- |
| `classic` | klasik panel düzeni |
| `aurora` | koyu lacivert üzerinde süzülen kırmızı, mavi ve turkuaz ışık |
| `waves` | cam kartın altında yavaş gradyan dalgalar |
| `network` | bağlı noktalardan hareketli bir tuval |
| `minimal` | beyaz, düz, süssüz |
| `midnight` | kırmızı parıltılı saf siyah |
| `ember` | alttan sıcak ateş parlayan kömür |
| `ocean` | derin su, yavaş camgöbeği yüzey, cam kart |
| `forest` | yaprak arasından zümrüt ışıklı koyu yosun |
| `sunset` | gökyüzünde mordan kehribara, ufukta güneş |
| `neon` | parlayan macenta ve camgöbeği kenarlı siyah |
| `glass` | renkli bulanıklık üzerinde buzlu beyaz (açık) |
| `paper` | sıcak krem, serif başlıklar, çizgili (açık) |
| `terminal` | siyah üzerinde yeşil fosfor, tarama çizgileri, komut istemi |
| `carbon` | fırçalanmış çelik altında örgü karbon |
| `royal` | lacivert ve altın, yaldızlı kart kenarı |
| `sakura` | beyaz ve çiçek pembesi, süzülen yapraklar (açık) |
| `frost` | buz mavisi ve beyaz (açık) |
| `graphite` | düz gri yüzeyler, tek mavi, büyük köşeler |
| `mesh` | koyu cam arkasında yavaş çok renkli ağ |
| `retro` | synthwave: çizgili güneş ve ufka uzanan ızgara |

Açıkken sayfa birkaç saniyede bir kendini yeniler: kullanım, kalan veri, çubuk ve halkalar, indirilen ve yüklenen, son çevrimiçi ve başlıktaki nokta. Cihazın taze el sıkışması varsa nokta **Çevrimiçi**, plan etkin ama bağlı bir şey yoksa **Idle**, plan etkin değilse **Kapalı** yazar.

Her görünüm aynı içerik ve denetimleri korur: tema anahtarı, dil ve indirme ile kopyala düğmeleri. Yalnızca kılık değişir.

## Ayarlar {#the-settings}

*Ayarlar → Abonelik* altında:

| Ayar | Ne yapar |
|---|---|
| **Abonelik servisi** | Tüm servisi açıp kapatır. Kapalıyken hiçbir bağlantı yanıtlamaz. |
| **Dinleme IP'si** | Servisin dinlediği adres. Boş hepsinde dinler. |
| **Dinleme portu** | Servis için kendi portu; kullanılmıyor olmalı. |
| **Sertifika dosyası** / **Özel anahtar dosyası** | O portta sunulan sertifika, `/` ile başlayan yollar olarak. Boş panelin kendi sertifikasını kullanır. |
| **URI yolu** | Bağlantıdaki yol; `/` ile başlar ve biter. Kendinizinkini seçin: herkesin tahmin edebileceği yol birinin tahmin edeceği yoldur. |
| **Dinleme alan adı** | Servisin yanıt verdiği tek ana makine adı; [aşağıya](#the-link) bakın. |
| **Ters proxy URI** | Tam temel adres, `scheme://domain[:port]/path/`; servise proxy ya da başka alan adı veya port üzerinden ulaşılıyorsa bağlantı ve QR kodu için. |
| **Hâlâ yanıt verilen eski adresler** | Port, sertifika veya yol değişince eski adres buraya eklenir ve yanıt vermeyi sürdürür; verilmiş bağlantılar çalışmaya devam eder. Müşteri kullanmayınca kaldırın. |
| **Kodla** | Metin abonelikler Base64 döner. Dosyalar etkilenmez. |
| **Güncelleme aralıkları** | Müşterinin uygulamasına saat olarak ne sıklıkla yeniden çekeceği söylenir. |
| **Abonelik başlığı**, **Destek URL'si**, **Profil URL'si**, **Duyuru** | VPN uygulamasının gösterdikleri: başlık, destek bağlantısı, sitenize bağlantı ve duyuru. Her biri müşteri başına doldurulan `{{EMAIL}}`, `{{ID}}`, `{{SHORT_ID}}`, `{{SUB_ID}}` ve `{{TELEGRAM_ID}}` belirteçlerini taşıyabilir. |
| **Şablon** ve **Önizleme** | Sayfanın görünümü; bkz. [Şablonlar](#templates). |

Ayar sayfasının tamamı [Ayarlar](/tr/panel/settings)'da anlatılır.

## Bağlantı {#the-link}

Bağlantı `https://host:port/subscribe/TOKEN`'dir; yol *Ayarlar → Abonelik → URI yolu*'dur. Token müşterinin **Abonelik kimliği**'dir. Müşteri formunda değiştirin veya satırdaki **Yeni anahtarlar ve bağlantı** ile değiştirin; eski bağlantı hemen çalışmaz olur.

Abonelik servisi kendi portundaysa bağlantı o portu ve şemayı taşır ve **yalnızca o port yanıtlar**. Panelin portu, klasik panelinki gibi, abonelik sunmayı bırakır; müşterinin uygulaması panelin dinleyicisine hiç dokunmaz.

**Dinleme alan adı** ayarlıysa servisin yanıt verdiği tek ana makinedir, başka ad 404 alır; bağlantı da onunla kurulur. Her ad ve IP'de yanıtlamak için boş bırakın. Servise proxy üzerinden ulaşılıyorsa **Ters proxy URI** bağlantı için ikisini de geçersiz kılar.

## Her kullanıcının kendi bağlantısı {#each-user-s-own-link}

Birkaç kullanıcılık planda müşterininkinin yanında kullanıcı başına bir bağlantı daha vardır. Kullanıcının bağlantısı yalnızca o kullanıcının dosyalarını taşır: tarayıcıda açılınca yalnızca dosyaları ve kullanım tablosunun yalnızca onun satırı olan kendi sayfasıdır; bir uygulama (W-UI'nin kendisininki dahil) çekince yalnızca yapılandırmalarıdır. Planın kotası ve süresi ortaktır, bu yüzden uygulaması plandan kalanı gösterir.

Müşterinin kendi bağlantısı değişmez ve yine her kullanıcının dosyalarını taşır. Sayfası altında, planı elinde tutanın dağıtması için kopyala düğmesi ve QR kodlu kullanıcı bağlantılarını listeler. Kullanıcının sayfası başka bağlantı listelemez.

Panelde **Müşteri bilgileri** aynı listeyi gösterir: her kullanıcı, bulunduğu tüneller, kullandığı, en son ne zaman çevrimiçi olduğu ve kopyalamak, QR kodu olarak göstermek veya değiştirmek için bağlantısı. **Yeni bağlantı** o tek kullanıcıya yeni bağlantı verip eskisini hemen durdurur; müşterinin bağlantısı ve diğer kullanıcılarınki çalışmaya devam eder. API `GET /api/clients/{id}/subscription/users` ve `POST /api/clients/{id}/subscription/users/{user}/rotate`'tir ve bayi yalnızca kendi müşterilerinin kullanıcılarına ulaşır.

Kullanıcının bağlantısı listedeki bir yere değil o kullanıcının dosyalarına aittir. Plandan çıkarılan kullanıcı (kullanıcıları azaltılarak veya dosyaları silinerek) bağlantısını da götürür; sonra eklenen kullanıcı eskisini asla değil yenisini alır. Müşteriyi silmek her kullanıcının bağlantısını kaldırır.

### Paylaşılan planın kullanıcılarına kendi bağlantılarını adım adım verme {#hand-a-shared-plan-s-users-their-own-links-step-by-step}

1. **Müşteriler**'de müşteriyi açıp **Müşteri bilgileri**'ne gidin.
1. Her kullanıcı tünelleri, kullanımı, son çevrimiçi zamanı ve kendi bağlantısıyla bir satırdır.
1. Bir kullanıcının bağlantısını kopyalayın veya QR kodunu gösterip o tek kişiye gönderin. Uygulamasına müşteri gibi ekler.
1. Kullanıcının bağlantısı sızarsa o satırda **Yeni bağlantı**'ya basın. Yalnızca o kullanıcının bağlantısı değişir; müşterinin ve diğer kullanıcıların bağlantıları çalışmaya devam eder.

İlk kullanıcı, dosyasının adı ne olursa olsun her zaman **user 1**'dir; böylece tek kişilik plandaki dosya plan büyüyünce de user 1 kalır. Bağlantılar **Müşteri bilgileri**'ni ilk açtığınızda verilir; istemeniz gerekmez.

## Her zaman güncel {#always-current}

Bağlantı için hiçbir şey saklanmaz. Her çekişte yapılandırmalar o anki kayıtlardan üretilir. Panelde ne değiştiyse (uç nokta veya port, DNS, eklenen ana makine, yeniden adlandırılan cihaz, OpenVPN kullanıcı adı veya parolası ya da başka sunucuya taşınan müşteri) sonraki çekişte vardır. Yanıt `Cache-Control: no-store` ile gönderilir; arada kimse eski kopya tutmaz.

Müşteri sayfası açıkken kendini güncel tutar. Panele açık bir akış tutar. Panelde API üzerinden veya eşitleyici bir planı bitirip başlattığı için bir şey değiştiği anda panel o akışa yazar ve sayfa sayılarını ve yapıldığı dosyaların parmak izini ister. Parmak izi değişince sayfa kendini yeniden yükler. Akışı açık tutamayan ağlar için ayrıca üç saniyede bir kendisi de sorar. Yeniden adlandırılan cihaz, taşınan adres, eklenen sunucu veya değişen kullanıcı adı dokunmadan saniyeler içinde müşterinin önündedir.

Kullanım ve çevrimiçi noktası yeniden yüklemeden güncellenir. Uygulama aboneliği kendisine söylenen aralıkta yeniden çeker (`Profile-Update-Interval`, varsayılan **1 saat**, Ayarlar → Abonelik altında); böylece kimseye yeni dosya gönderilmeden bir değişiklik bir saat içinde her uygulamaya ulaşır.

## Biçimler {#formats}

Aynı token uygulamalara da hizmet eder. Bağlantının yanıtı soran kim olduğuna bağlıdır:

| Soran | Aldığı |
|---|---|
| Tarayıcı | Müşteri sayfası. |
| Proxy uygulaması (v2rayNG, Hiddify, Streisand, NekoBox ve benzerleri) | base64 olarak bağlantıları: WireGuard için `wireguard://`, ve bu panelin ve 3x-ui ya da Pasarguard düğümünün Xray bağlantıları. Hysteria2, TUIC ve AnyTLS bağlantıları da listelenir; dosya olan ShadowTLS ve MASQUE listelenmez. |
| Başka herkes veya `?format=conf` | Müşterinin bir dosyası varsa o. Birkaçında **zip**: cihaz başına dosya, çünkü yapılandırma dosyası tek tünel tutar ve tek metinde birkaçı hiçbir uygulamanın içe aktarmadığı dosyadır. |
| `?format=zip` | Her zaman her dosya zip içinde: WireGuard ve OpenVPN dosyaları, L2TP, PPTP, IKEv2 ve OpenConnect talimatları ve IKEv2 için tünelin otoritesi ile cihazın sertifikası. |
| `?format=base64` | Dosya base64 olarak; birkaçında bağlantılar. |
| `?format=links` | Proxy uygulamasının aldığı gibi bağlantılar. |
| `?format=wui` | JSON olarak W-UI'nin kendi profili: her WireGuard dosyası ve yanında, varsa, tünelinin [gizli taşıma yöntemi](/tr/reference/stealth) (veil, anchor, drift, relay veya bare). W-UI'nin kendi uygulaması için; stok uygulamalar `.conf`'larını korur. |

Başka her biçim yukarıdaki listeyle reddedilir. Sayfa her cihazın ve her ana makinenin dosyasına bağlantı verir.

## Bağlantı çalışmadığında {#when-a-link-will-not-work}

| Gördüğünüz | Nedeni ve çözümü |
|---|---|
| Bağlantı hiç açılmıyor | **Abonelik servisi** kapalı veya portu güvenlik duvarında kapalı. *Ayarlar → Abonelik* altında servisi açın ve bağlantının taşıdığı portu açın. Panelde servis kapalıyken bağlantı kartı *Abonelik servisi kapalı, bu yüzden bu bağlantı yanıt vermez.* gösterir. |
| Uygulama aboneliğin boş olduğunu veya güncellemenin başarısız olduğunu söylüyor | Bir proxy uygulaması (v2rayNG ve benzerleri) hiçbir dosyasının bağlantı biçimi olmayan bir müşteri için istedi: tüm tünelleri OpenVPN, L2TP, PPTP, IKEv2, OpenConnect, AmneziaWG, ShadowTLS veya MASQUE. Panel boş liste yerine hata döner; uygulama sunucuları düşürmek yerine sahip olduklarını korur. O müşteriye WireGuard veya Xray tüneli verin ya da dosyaları tarayıcı sayfasından gönderin. |
| Eski bağlantı çalışmayı bıraktı | Biri müşteri satırında **Yeni anahtarlar ve bağlantı**'ya bastı veya **Abonelik kimliği**'ni değiştirdi: eski token hemen ölüdür. Müşteriye güncel bağlantısını gönderin. |
| Cihazın kopyala düğmesi yalnızca nokta gösteriyor | O maskelenmiş **kullanıcı adı**, **parola** veya **ön paylaşımlı anahtar**dır. Kopyalaya basın; gerçek değer doğrudan panoya gider ve sayfaya asla yazılmaz. Kopyalama reddedilirse sayfanın 30 dakikalık tokenı dolmuştur; sayfayı yenileyip tekrar deneyin. |
| Taşıma öncesi verilen bağlantılar çalışmayı bıraktı | Port, sertifika veya yol değiştikten sonra eski adresi **Hâlâ yanıt verilen eski adresler** altına ekleyin; herkes taşınana kadar eski bağlantılar yanıtlar. |

Her WireGuard ve AmneziaWG dosyası uygulamaların tünel adı aldığı biçimde adlandırılır: Latin harfler, rakamlar ve `_ = + . -`, en fazla on beş. Farsça adlandırılan müşteri tünele göre adlandırılan dosyalar alır; birkaç tünel veya cihazı olan müşteri her dosyayı ayrı adla alır, böylece ikinci içe aktarma zaten var olan tünel diye reddedilmez.
