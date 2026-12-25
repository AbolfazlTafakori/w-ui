---
description: "Çekirdeğin kendi ayarları: trafiğin ne sıklıkla okunduğu, neyin çevrimiçi sayıldığı, atlamaların nasıl sınandığı, günlük, dengeleyicilerin canlı durumu, panelin DNS çözümleyicisi ve tüm yapılandırmanın tek belge hali."
---

# Motor {#engine}

Motor, panelin trafiği okuyan, sınırları uygulayan ve yönlendiren kısmıdır. Bu işi proxy süreci değil Linux çekirdeği yapar. Kenar çubuğundaki **Motor**, **Temel**, **Dengeleyiciler**, **DNS** ve **Gelişmiş** bölümlerini, ayrıca salt okunur iki sayfayı, **Üretilen** ve **Günlükler**'i açar.

Bu sayfa her motor ayarını anlatır: trafiğin ne sıklıkla sayıldığı, bir cihazın ne zaman çevrimiçi sayıldığı, dengeleyici üyelerinin nasıl denetlendiği, günlük, dengeleyicilerin canlı durumu, müşterilerin kullandığı DNS çözümleyici, tüm yapılandırmanın tek bir JSON belgesi ve çekirdeğin gerçekte ne çalıştırdığının salt okunur görünümleri. **Varsayılanlar neredeyse her sunucuya uyar; yalnızca bir nedeniniz varsa değiştirin.**

Aşağıda geçen birkaç sözcük. **Giden bağlantı**, trafiğin sunucudan çıkış yoludur ([Giden bağlantılar](/tr/panel/outbounds)). **Dengeleyici**, trafiğin yayıldığı bir giden bağlantı grubudur. **DNS çözümleyici**, `example.com` gibi adları adreslere çevirir. **nftables**, panelin programladığı, Linux çekirdeğinin güvenlik duvarı ve paket sayma sistemidir. **Atlama** (hop), trafiği ilettiğiniz başka bir sunucudur; böylece müşteriler oradan geliyormuş gibi görünür.

Üstteki **Kaydet** değişiklikleri tutar. Toplama aralığı ve günlük biçimi bir sonraki yeniden başlatmada, diğer her şey hemen uygulanır.

## Temel {#basics}

### Genel {#general}

| Ayar | Ne yapar | Varsayılan ve sınırlar |
|---------|--------------|--------------------|
| **Genel yönlendirme stratejisi** | Yönlendirme listelerindeki adların hangi adres ailelerine çözümlendiği: **AsIs** (ikisi), **UseIPv4** veya **UseIPv6**. | **AsIs**. |
| **Giden bağlantı test URL'si** | [Giden bağlantılar](/tr/panel/outbounds) sayfasındaki **HTTP** denetimlerinin atlama üzerinden çektiği adres. Yalnızca varsayılan olan Cloudflare trace çıkış adresini ve ülkesini bildirir; başka bir URL yalnızca gecikmeyi ölçer. | `https://www.cloudflare.com/cdn-cgi/trace`. `http://` veya `https://` ile başlamalı. Her yoklama 10 saniyede zaman aşımına uğrar. |

### İstatistikler {#statistics}

| Ayar | Ne yapar | Varsayılan ve sınırlar |
|---------|--------------|--------------------|
| **Giden trafik istatistikleri** | Giden bağlantılar sayfasındaki Trafik sütunu için çekirdekte giden bağlantı başına bayt sayacı tutar. | Açık. |
| **Toplama aralığı** | Trafik sayaçlarının okunup sınırların uygulandığı sıklık, saniye olarak. Kısa aralık müşterileri bayta daha yakın keser ve hızları daha canlı gösterir, sunucuya biraz daha iş çıkarır. `0` servis ortamındaki değeri korur (`WUI_COLLECT_INTERVAL` değişkeni, kutudan çıktığı gibi `2s`). Yeniden başlatmada uygulanır. | `0`. Aralık `0` ile `3600`. |
| **Çevrimiçi penceresi** | Bir cihazın son el sıkışmasından sonra Arayüzler sayfasında ve bildirimlerde kaç saniye çevrimiçi sayıldığı. Müşteri listesinin *Çevrimiçi* değeri bunun yerine canlı trafiği kullanır; bkz. [Müşteriler](/tr/panel/clients#online). | `180`. Aralık `10` ile `86400`. |

### Sağlık denetimleri {#health-checks}

[Dengeleyicilerin](/tr/panel/routing#balancers) arkasındaki giden bağlantıların nasıl ölçüldüğü. Denetimlerin kendisi sorun çıkarmıyorsa varsayılanları bırakın.

| Ayar | Ne yapar | Varsayılan ve sınırlar |
|---------|--------------|--------------------|
| **Yoklama aralığı** | Her dengeleyici üyesinin kaç saniyede bir ölçüldüğü. 10 saniyenin altındaki değer dakikada bire döner. | `60`. Aralık `10` ile `86400`. |
| **Eşzamanlı yoklama** | Her üyeyi tek tek değil aynı anda ölçer. Daha hızlıdır ve ağda daha görünürdür. | Açık. |

### Günlük {#log}

| Ayar | Ne yapar | Varsayılan |
|---------|--------------|---------|
| **Günlük düzeyi** | Yazılan en düşük düzey: `debug`, `info`, `warn` veya `error`. Boş, varsayılanı korur. Hemen uygulanır. | Boş (servisin varsayılanı `info`). |
| **Günlük biçimi** | Düz `text` veya günlük toplayıcı için satır başına bir `json` nesnesi. Yeniden başlatmada uygulanır. | Boş (servisin varsayılanı `text`). |
| **Erişim günlüğü** | Panelin API'sine gelen her isteği kaydeder. Kapalıyken yalnızca hatalar kaydedilir. | Açık. |
| **Adresi maskele** | Sunucudan dışarı çıkan günlükler için adresleri maskelenmiş biçimde yazar. | Kapalı. |

### Varsayılana sıfırla {#reset-to-default}

Onaydan sonra motor sayfalarındaki her ayarı, DNS sunucuları ve host kayıtları dahil, yeni kurulumdaki haline döndürür. Giden bağlantılara, dengeleyicilere ve kurallara dokunulmaz.

## Dengeleyiciler {#balancers}

### Dengeleyici ayarları {#balancer-settings}

Her dengeleyiciyi iki şeyle listeler. **Canlı hedef** şu anda trafiği taşıyan üyedir; ↻ yeniden okur. **Geçersiz kıl** dengeleyiciyi elle tek bir üyeye sabitler ya da stratejisi seçsin diye *Otomatik (strateji)*'de bırakır. Devre dışı dengeleyici bunu belirtir.

**Ekle** ve **Düzenle** dengeleyici formunu açar:

- **Etiket**: kuralların işaret ettiği dengeleyici adı.
- **Strateji**: `random` veya `leastPing`; bkz. [Yönlendirme](/tr/panel/routing#balancers).
- **Seçici**: üye giden bağlantılar.
- **Yedek**: hiçbir üye ayakta değilken trafiği taşıyan atlama. Kendisi atlama olan bir giden bağlantı olmalıdır; dengeleyici başka bir dengeleyiciye veya `direct`'e yedeklenemez.

Kuralların işaret ettiği dengeleyici, o kurallar değiştirilmeden silinemez.

### Gözlemevi {#observatory}

Bunlar bir `leastPing` dengeleyiciye hangi üyenin en hızlı olduğunu söyleyen denetimlerdir. Bir dengeleyici olunca kendiliğinden çalışır ve yalnızca dengeleyici üyelerini izler. **Yoklama URL'si** çektikleri adrestir, Giden bağlantı test URL'si ile aynıdır. **Yoklama aralığı** ve **Eşzamanlı yoklama** Sağlık denetimleri altındakilerdir.

## DNS {#dns}

Panel her arayüzün ağ geçidi adresinde, 53 numaralı portta kendi çözümleyicisini çalıştırır ve müşterilere DNS olarak onu verir. Sorguları tünelde yanıtlanır ve doğru giden bağlantıdan çıkar.

### Genel {#general-1}

| Ayar | Ne yapar | Varsayılan |
|---------|--------------|---------|
| **DNS'i etkinleştir** | Kapalıyken müşteri dosyaları bunun yerine her arayüzün kendi DNS ayarını yazar. | Açık. |
| **Yanıt verdiği adresler** | Çözümleyicinin şu anda bağlı olduğu tünel adresleri. Ayarlar en az bir sunucuyla kaydedilene kadar *dinlemiyor* yazar. Çözümleyici açıkken verilen dosya DNS olarak tünelinin ağ geçidini yazar; çözümleyici orada 53 portunu açamadıysa (başka bir şey tutuyorsa veya servisin bağlama hakkı yoksa) o tünelin dosyaları arayüzün kendi DNS'ini yazar, böylece müşterilere yanıt vermeyen bir çözümleyici asla verilmez. | — |
| **Sorgu stratejisi** | **UseIP** (iki aile), **UseIPv4** veya **UseIPv6**. Gelen varsayılan yalnızca IPv4'tür, çünkü tüneller IPv4 taşır. IPv6 adresiyle de dönen bir ad, telefonun önce onu denemesine, başarısız olmasını beklemesine ve sayfayı ancak sonra yüklemesine, geri dönmeyen bir uygulamada ise hiç yüklememesine yol açıyordu. | **UseIPv4**. |
| **Önbelleği kapat** | Önbelleklemeyi kapatır. | Kapalı. |
| **Süresi dolmuş TTL sun** | Yenisi çekilirken eskimiş önbellek yanıtının kaç saniye sunulabileceği. `0` eskimiş yanıtı asla sunmaz. | `0`. `0` veya daha büyük olmalı. |

::: tip Gizliliğin önemli olduğu yerde
DNS, cihazın eski çözümleyicisi, düz UDP veya TCP ya da yedek sorgular üzerinden sızabilir. DNS-over-HTTPS sunucuları, sabit host kayıtları ve **Yedeği atla**'yı birlikte kullanın.
:::

### Host kayıtları {#hosts}

Barındırdığınız veya yanıtını geçersiz kılmak istediğiniz bir servis için bir alan adını verdiğiniz adreslere sabitler. Alan adı `example.com` ya da altındaki her ad için `*.example.com` olur.

### Sunucular {#servers}

Sorguların gittiği yer. **Sunucu ekle** şunları sorar:

- bir **Adres**: `8.8.8.8` veya `https://cloudflare-dns.com/dns-query` gibi bir DNS-over-HTTPS URL'si;
- bir **Port**;
- yanıtladığı **Alan adları**. Boş, her ad demektir; böylece bazı adları bir çözümleyiciye, gerisini başkasına gönderebilirsiniz;
- **Yedeği atla**: kendi alan adları başarısız olduğunda sunucu denenmez.

**Hazır ayarı kullan** bilinen bir set ekler. Hazır ayarlar Google DNS, Cloudflare DNS, AdGuard DNS, AdGuard Family DNS, Cloudflare Family DNS, Cloudflare DoH, Google DoH, Quad9 Secure DoH, AdGuard DoH, Control D Ads DoH ve Control D Family DoH'tur. **Tümünü sil** listeyi boşaltır. Yeni kurulum `1.1.1.1` ve `8.8.8.8` ile başlar.

::: warning En az bir sunucu bırakın
**DNS'i etkinleştir** açık ve liste boşken kayıt reddedilir. Bir sunucu ekleyin veya çözümleyiciyi kapatın.
:::

İki şey ayar istemez. Yukarı yöndeki sorgular varsayılan giden bağlantının işaretini taşır, böylece DNS trafikle aynı yoldan çıkar. Ayrıca tünelden geçen her TCP bağlantısının MSS değeri tünelin MTU'suna kırpılır; böylece "fragmentation needed" mesajlarını düşüren bir yük dengeleyicinin arkasındaki site büyük yanıtlarda takılmaz.

## Gelişmiş {#advanced}

**Gelişmiş yapılandırma şablonu**, tüm panel yapılandırmasını tek bir JSON belgesi olarak gösterir: **Tümü** veya bir parça, **Arayüzler**, **Giden bağlantılar** ya da **Yönlendirme kuralları**. Kopyalayın, sürüm denetiminde tutun ya da düzenleyip uygulayın. Uygulama atomiktir: her parça kabul edilir ya da hiçbir şey değişmez. Satırlar ada veya etikete göre eşleştirilir ve belgede bırakılmayan hiçbir şey silinmez.

**Çekirdek programları**, panelin çekirdekten çalıştırmasını istediği programları salt okunur metin olarak gösterir. Her turda veritabanından yeniden yazılırlar; gerçekte neyin yürürlükte olduğunu burada kontrol edersiniz.

## Üretilen {#generated}

Panelin makineden ne yapmasını istediği, metin olarak; böylece sunucu, panelin kendi anlatımından değil gerçekte çalıştırdığından hata ayıklanır. **Hangi program** üçünden birini seçer; her biri *etkin* veya *uygulanmadı* olarak işaretlidir:

| Program | Ne olduğu |
|---------|------------|
| **Kotalar** | Kullanımı sayan ve sınırları çekirdekte uygulayan nftables programı. |
| **Yönlendirme** | Trafiği giden bağlantısına yönelten politika yönlendirme kuralları ve tabloları (nftables değil). |
| **Hız sınırları** | Müşteri başına `tc` kuyrukları. |

Panel bunları her turda veritabanından yeniden yazar ve burada hiçbir şey düzenlenemez. **Kopyala** metni alır; tarayıcı düz HTTP sayfasında panoya erişimi reddeder, orada elle kopyalayın.

## Günlükler {#logs}

Panelin son 200 satırı, **Düzey** (Tümü, INFO, WARN, ERROR) ile süzülür ve **Yenile** ile yenilenir. [Genel bakış](/tr/panel/overview#the-log) sayfasındaki **Günlükler** penceresinde daha fazlası vardır: arama, sistem günlüğü ve günlüğü canlı izleme.

## Ne ters gidebilir {#what-can-go-wrong}

- **Yanıt verdiği adresler *dinlemiyor* diyor.** Henüz en az bir DNS sunucusuyla kaydetmediniz veya çözümleyici 53 portuna bağlanamadı. Bağlanma hatasında servis adres başına bir kez `dns: cannot answer on the tunnel address` yazar; çözüm servisin `CAP_NET_BIND_SERVICE` hakkına sahip olması ve orada 53 portunu başka bir şeyin tutmamasıdır. O tüneldeki müşteriler düzelene kadar arayüzün kendi DNS'ini alır. Debian ve Ubuntu'da `dnsmasq`, OpenConnect paketiyle birlikte geliyor ve bir sonraki açılışta portu alıyordu; panel güncellemesi, paketin bıraktığı gibiyse onu kapatır. Kendiniz kullanıyorsanız `bind-interfaces` ve kendi `listen-address` değerini ayarlayın.
- **Dengeleyici üyesi veya Giden bağlantı test URL'si hata gösteriyor.** Sunucuya ulaşan ama HTTP hatası alan yoklama `the test URL answered <status>` bildirir. Cloudflare trace gibi 200 döndüren bir URL seçin.
- **DNS'te kayıt reddediliyor.** **DNS'i etkinleştir** açıkken sunucu listesi boş olamaz.
- **Bir ayar kaydederken reddediliyor.** Toplama aralığı `0`–`3600`, Çevrimiçi penceresi `10`–`86400`, Yoklama aralığı `10`–`86400` olmalı ve test URL'si `http://` veya `https://` ile başlamalıdır.
