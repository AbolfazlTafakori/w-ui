---
description: "Hangi trafik nereye gider: varsayılan giden bağlantı, neyin engelleneceği veya doğrudan gönderileceği, müşteri, grup, arayüz, adres, alan adı ve porta göre sıralı kurallar, birkaç atlama üzerinde dengeleyiciler ve bir bağlantının nereye gideceğini söyleyen test aracı."
---

# Yönlendirme {#routing}

Yönlendirme, her müşteri bağlantısının hangi [giden bağlantıdan](/tr/panel/outbounds) çıkacağına karar verir. İş çekirdekte, adrese göre yapılır. Panel bu sayfadaki her şeyi (alan adları, ülkeler ve müşteriler dahil) adreslere ve işaretlere çevirir; böylece yönlendirmenin bağlantı başına maliyeti yoktur ve arada proxy gerekmez.

Bu sayfa her sekmeyi anlatır: varsayılan giden bağlantı ve basit engelle/doğrudan listeleri, sıralı kurallar, dengeleyiciler ve test aracı. **Giden bağlantı**, sunucudan çıkış yoludur; bu sunucunun kendi adresi veya başka bir sunucuya atlama gibi ([Giden bağlantılar](/tr/panel/outbounds)). **Kural**, "böyle görünen trafik şu giden bağlantıdan çıkar" der.

### Örnek: bir ülkenin sitelerini doğrudan, gerisini atlama üzerinden gönderme {#example-send-one-country-s-sites-direct-everything-else-through-a-hop}

1. [Giden bağlantılar](/tr/panel/outbounds) sayfasında atlamayı en üste koyun ki varsayılan olsun.
2. **Temel yönlendirme**'de **Doğrudan IP'ler**'e `geoip:ir` ekleyip **Kaydet**'e basın.
3. **Rota test aracı**'nda o ülkedeki bir adresi deneyin: yanıt **direct**'tir. Başka bir adres deneyin: yanıt atlamadır.

### Örnek: bir portu herkese kapatma {#example-block-a-port-for-everyone}

**Temel yönlendirme**'de **Portları engelle**'ye `25` ekleyip **Kaydet**'e basın. Müşteriler artık sunucunuzun adresinden posta gönderemez.

Sayfada dört sekme vardır: **Temel yönlendirme**, **Yönlendirme kuralları**, **Dengeleyiciler** ve **Rota test aracı**.

**Kaydetme.** Temel yönlendirme, üstteki **Kaydet**'e bastığınızda saklanır ve uygulanır; düğme bir şey değiştiğinde etkinleşir. Kurallar ve dengeleyiciler kendi formları kaydedildiğinde saklanır ve saniyeler içinde uygulanır. Yeniden başlatma gerekmez.

Yönlendirme bu sunucuda uygulanamıyorsa (örneğin nftables eksik olduğu için) üstteki bir bildirim *Yönlendirme saklanıyor ama uygulanmıyor* der ve nedenini açıklar.

## Temel yönlendirme {#basic-routing}

| Ayar | Ne yapar |
|---------|--------------|
| **Varsayılan giden bağlantı** | Hiçbir kurala uymayan trafiğin gittiği yer. Burada birini seçmek onu giden bağlantı listesinin en üstüne taşır. Dengeleyici varsayılan olamaz; bunun yerine bir kuralı ona yönlendirin. |
| **Varsayılan giden bağlantı çalışmazken trafiği engelle** | Varsayılan olarak açık. Varsayılan kapalı bir atlamayken eşleşmeyen trafik bu sunucunun adresinden gönderilmez, düşürülür. Kapalıysa trafik **direct**'e geri düşer. |
| **BitTorrent protokolünü engelle** | BitTorrent istemcilerinin varsayılan kullandığı portları engeller: 6881 ile 6889 arası, 6969, 51413 ve 1337. Bu portlardan başka porta alınmış istemci yakalanmaz, çünkü panel trafiğin içine bakmaz. |
| **IP'leri engelle** | Müşterilerin ulaşamayacağı adresler, aralıklar, ülkeler (`geoip:ir`) veya adlandırılmış gruplar. |
| **Alan adlarını engelle** | Müşterilerin ulaşamayacağı alan adları. |
| **Portları engelle** | Müşterilerin ulaşamayacağı portlar veya aralıklar, örneğin `25` veya `6881-6889`. 25 numaralı port yaygın bir seçimdir: müşterilerin gönderdiği spam'in adresiniz adına şikâyet edilmesini önler. |
| **Doğrudan IP'ler** | Varsayılan ne olursa olsun her zaman bu sunucunun kendi adresinden gönderilen adresler, aralıklar, ülkeler veya adlandırılmış gruplar. |
| **Doğrudan alan adları** | Her zaman doğrudan gönderilen alan adları. |
| **IPv4 yönlendirme** | IPv6 üzerinde sorun çıkaran servisler için yalnızca IPv4 ile çözümlenip doğrudan gönderilen alan adları. |

**Liste girdisi ne olabilir:**

- bir adres (`203.0.113.7`) veya aralık (`10.0.0.0/8`, `fc00::/7`);
- bir ülke: `geoip:` ve iki harfli kodu, örneğin `geoip:ir` veya `geoip:cn`. Ülkenin aralıkları bölgesel kayıt kurumlarının yayımlanan listelerinden çekilir, diskte tutulur ve haftalık yenilenir (günlük denetlenir);
- adlandırılmış bir grup: `private`, `loopback`, `link-local`, `cgnat`, `multicast` veya `bogon`.

**Alan adları** panel tarafından sorgulanır ve çözümlendikleri adreslere göre eşleştirilir; her 15 dakikada bir yenilenir. Listelerin altında panel kaç adın kaç adrese çözümlendiğini söyler. Alt alan adı adıyla değil kendi adresleriyle eşleşir: `example.com`'u engellerseniz `www.example.com` yalnızca aynı adreslere çözümleniyorsa yakalanır. Kastettiğiniz her adı yazın.

## Yönlendirme kuralları {#routing-rules}

Kurallar yukarıdan aşağı değerlendirilir ve **ilk eşleşme karar verir**. Hiçbir kurala uymayan trafik varsayılan giden bağlantıya gider.

| Sütun | Ne gösterir |
|--------|---------------|
| **#** | Konum. Yeniden sıralamak için ☰ tutamacını sürükleyin. |
| **İşlemler** | ✎ düzenler; ⋮ menüyü açar: düzenle, yukarı taşı, aşağı taşı, sil. |
| **Etkin** | Bir anahtar. Kapatılan kural saklanır ama atlanır. |
| **Kaynak** | Eşleştiği müşteriler, gruplar, kaynak adresler ve portlar. |
| **Yorum** | Kuralın notu. |
| **Ağ** | TCP, UDP, ICMP veya herhangi. |
| **Hedef** | Eşleştiği adresler, ülkeler, alan adları ve portlar. |
| **Arayüzler** | Uygulandığı arayüzler. |
| **Giden bağlantılar** / **Dengeleyiciler** | Eşleşen trafiğin gittiği yer. |

**Daha fazla**'da, kuralları paneller arasında taşımak için JSON olarak **Kuralları içe aktar** ve **Kuralları dışa aktar** bulunur. Telefonda her kural, arayüzlerini ve giden bağlantısını gösteren, ölçütleri etiket olarak dizilen bir karttır.

Bir kuralı kaldırmak, eşleştirdiği trafiği alttaki kurallara bırakır.

### Kural formu {#the-rule-form}

Her alan kuralı daraltır; boş bırakılan alan her şeyle eşleşir. Listeler virgülle ayrılır.

| Alan | Eşleştiği |
|-------|---------|
| **Kaynak IP'ler** | Müşterinin tünel içindeki adresi, aralıklar veya adlandırılmış gruplar. |
| **Kaynak port** | Kaynak portlar, örneğin `53,443,1000-2000`. |
| **Ağ** | TCP, UDP, ICMP veya herhangi. |
| **IP** | Hedef adresler, aralıklar, `geoip:` ülkeleri ve adlandırılmış gruplar, örneğin `0.0.0.0/8, fc00::/7, geoip:ir`. |
| **Alan adı** | Hedef alan adları, çözümlendikleri adreslere göre eşleşir. |
| **Kullanıcı** | Nereye giderlerse gitsinler bu müşteriler. |
| **Grup** | Bu gruplardaki herkes. |
| **Port** | Hedef portlar ve aralıklar. |
| **Arayüzler** | Bu arayüzlerden gelen trafik. |
| **Giden bağlantı etiketi** / **Dengeleyici** | Eşleşen trafiğin gittiği yer: bir giden bağlantı veya dengeleyici. Kapatılmış giden bağlantı veya dengeleyici seçilemez. |
| **Not** | Kuralın ne için olduğu, sonradan okuyan için. |
| **Etkin** | Kapalıysa kural saklanır ve atlanır. |

Kapatılmış veya artık olmayan bir giden bağlantı ya da dengeleyiciyi işaret eden kural atlanır; trafiği bir sonraki kurala geçer, düşürülmez.

## Dengeleyiciler {#balancers}

Dengeleyici, birkaç giden bağlantı üzerindeki tek bir etikettir. Trafiği onlara yaymak için bir kuralı ona yönlendirin.

| Sütun / alan | Ne olduğu |
|----------------|------------|
| **Etiket** | Kuralların işaret ettiği ad. |
| **Strateji** | **random**: her bağlantı, bağlantının bir özetiyle seçilen tek üyeye gider; böylece yük eşit yayılır ve bağlantı başladığı çıkışta kalır. Kapalı üyeler dışarıda bırakılır. **leastPing**: her bağlantı, son denetimi en hızlı yanıtlayan üyeye gider. Bir leastPing dengeleyici varken üyeleri Motor altında ayarlanan Yoklama aralığında, varsayılan olarak dakikada bir denetlenir. |
| **Giden bağlantılar** | Üyeler; en az bir tane ve her biri atlama olmalı. |
| **Not**, **Etkin** | Kurallardaki gibi. |

Dengeleyicinin ayrıca her üye kapalıyken kullanılan bir **Yedek** giden bağlantısı olabilir ve **Geçersiz kıl** ile tek bir üyeye sabitlenebilir. İkisi de [Motor → Dengeleyiciler](/tr/panel/engine#balancers) altındadır. Yedek bir dengeleyici veya `direct` değil, bir atlama olmalıdır. Kuralların işaret ettiği dengeleyici, o kurallar değiştirilmeden kaldırılamaz.

## Rota test aracı {#route-tester}

Hiçbir şey göndermeden, bir bağlantıyı hangi giden bağlantının taşıyacağını yönlendirmeye sorar. Bir **Alan adı veya IP** ve isteğe bağlı bir **Port**, **Ağ** ve bağlantının geldiği **Arayüz** verip **Rotayı test et**'e basın. Yanıt giden bağlantıyı, bir dengeleyiciden geçtiyse onu da söyler; **O kuralı göster** karar veren kurala atlar. Hiçbir kural eşleşmediyse bunu belirtir ve varsayılan giden bağlantıyı adlandırır.

## Ne ters gidebilir {#what-can-go-wrong}

- **Sayfanın üstünde *Yönlendirme saklanıyor ama uygulanmıyor* yazıyor.** Çekirdek burada yönlendirmeyi programlayamıyor, genellikle `nftables` eksik olduğu için. Bildirim nedeni adlandırır; nftables'ı kurup yeniden Kaydet'e basın.
- **Kuralın etkisi yok.** Daha önceki bir kural trafiği zaten eşleştirdi (ilk eşleşme kazanır) veya kural kapatılmış bir giden bağlantı ya da dengeleyiciyi işaret ediyor ve atlanıyor. Sırasını değiştirin veya hedefi yeniden açın.
- **Dengeleyici veya giden bağlantı kaydedilmiyor ya da silinmiyor.** Üye veya yedek gerçek bir atlama olmalıdır: `… is not a strategy; use random or leastPing`, `… has no device; the fallback has to be a hop`. Varsayılan dengeleyici olamaz: `… is a balancer; the default has to be an outbound. Point a rule at the balancer instead`.
- **Engellenen alan adının alt alan adı hâlâ açılıyor.** Alan adları ada göre değil çözümlenen adrese göre eşleşir; kastettiğiniz her alt alan adını ekleyin.
