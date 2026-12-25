---
description: "Müşteri trafiğinin sunucudan çıktığı yer: bu sunucunun kendi adresi, çöp kutusu veya eklediğiniz bir atlama (WireGuard ya da OpenVPN sunucusu, VLESS, VMess, Trojan, Shadowsocks, Hysteria, SOCKS veya HTTP proxy, WARP, NordVPN ya da PIA)."
---

# Giden bağlantılar {#outbounds}

Giden bağlantı (outbound), sunucudan çıkış yoludur. Müşterinin gönderdiği her paket tam olarak birinden çıkar: bu sunucunun kendi adresi, çöp kutusu veya bir **atlama** (hop). Atlama, trafiğin iletildiği başka bir sunucudur; böylece müşteri dünyaya oradan görünür.

Bu sayfa yerleşik giden bağlantıları, varsayılanın nasıl seçildiğini ve kapalıyken ne olduğunu, tabloyu ve denetimlerini, her protokolün formunu, tek tıkla WARP, NordVPN ve PIA atlamalarını ve giden abonelikleri anlatır. Hangi trafiğin hangi giden bağlantıyı kullanacağına [Yönlendirme](/tr/panel/routing) sayfasında karar verilir.

### Adım adım her müşteriyi başka bir sunucudan geçirme {#send-every-customer-through-another-server-step-by-step}

1. **Giden bağlantılar** (+)'ya basın, `de-exit` gibi bir **Etiket** verin ve bir **Protokol** seçin. Zaten bir WireGuard sunucunuz varsa **.conf yükle** her şeyi doldurur; VLESS, VMess, Trojan veya Shadowsocks sunucusu için paylaşım bağlantısını **İçe aktar** alanına yapıştırın.
2. Kaydedin, ölçüm anahtarında **HTTP**'yi seçin ve yeni satırda **Denetle**'ye basın. **Çıkış** ve **Ülke** sütunları müşterilerin nereden görüneceğini gösterir.
3. Satır menüsünü açıp **En üste taşı**'yı seçin. Artık varsayılandır ve her müşterinin eşleşmeyen trafiği buradan çıkar.
4. Hemen uygulamak için **Kaydet**'e basın.

İki giden bağlantı yerleşiktir; silinemez veya kapatılamaz:

| Etiket | Ne olduğu |
|-----|------------|
| **direct** | Bu sunucunun kendi adresi. Başka hiçbir şey ayarlanmamışsa trafik buraya gider. |
| **blocked** | Çöp kutusu: buraya gönderilen trafik atılır. Bir şeyi engelleyen kurallar içindir. |

## Varsayılan giden bağlantı {#the-default-outbound}

**Listenin en üstündeki giden bağlantı varsayılandır.** Hiçbir [yönlendirme kuralının](/tr/panel/routing) başka yere göndermediği müşteri trafiğinin tamamı buradan çıkar. En üste çalışan bir atlama koyarsanız her müşteri o atlamanın adresinden görünür; filtreli ülkedeki bir operatör trafiği temiz bir sunucudan böyle geçirir. Satır menüsünde **En üste taşı**'yı kullanın ya da *Yönlendirme → Temel yönlendirme* altında varsayılanı seçin.

### Varsayılan kapalıyken {#when-the-default-is-down}

Varsayılan bir atlama ise ve o atlama kapalıysa müşterilerin eşleşmeyen trafiği **düşürülür**. Bunun yerine sessizce bu sunucunun kendi adresinden gönderilmez, çünkü atlama tam da o adresi gizlemek için vardır. Atlama dönene kadar bağlantıları başarısız olur. *Yönlendirme → Temel yönlendirme → Varsayılan giden bağlantı çalışmazken trafiği engelle* varsayılan olarak açıktır; kapatırsanız trafik **direct**'e geri düşer.

## Kaydet çubuğu {#the-save-bar}

Bu sayfadaki değişiklikler yaptığınız anda saklanır ve panelin bir sonraki turunda, saniyeler içinde uygulanır. **Kaydet** bunları hemen uygular; yalnızca bir şey değiştiğinde etkinleşir. Yeniden başlatma gerekmez.

## Araç çubuğu {#the-toolbar}

| Denetim | Ne yapar |
|---------|--------------|
| **Giden bağlantılar** (+) | [Giden bağlantı formunu](#the-outbound-form) açar. |
| **Abonelikler** | [Giden abonelikleri](#outbound-subscriptions) penceresini açar. |
| **Daha fazla** | Aşağıda anlatılan tek tıkla atlamalar **WARP**, **NordVPN** ve **PIA**; **Giden bağlantıları içe aktar** ve **Giden bağlantıları dışa aktar**. |
| **TCP / HTTP / Gerçek gecikme** | **Denetle** ve **Tümünü test et**'in ölçüm biçimi. **TCP** yalnızca atlamaya bağlanır, hızlıdır. **HTTP** onun üzerinden tam bir istek yapar, ayrıca dünyanın gördüğü adresi ve ülkesini bulur. **Gerçek gecikme**, bağlantı kurulumu dahil isteğin tamamını ölçer. |
| **Tümünü test et** | Seçilen ölçümle her giden bağlantıyı denetler. |
| ↺ | Onaydan sonra her giden bağlantının trafik sayacını sıfırlar. |

**Giden bağlantıları içe aktar**, **Giden bağlantıları dışa aktar**'ın yazdığı biçimde JSON alır (bir liste veya liste tutan bir nesne); atlamaları paneller arasında taşımak içindir.

## Tablo {#the-table}

| Sütun | Ne gösterir |
|--------|---------------|
| **#** | Konum (#1 varsayılandır), düzenlemek için ✎ ve satır menüsü için ⋮. |
| **Etiket** | [Yönlendirme kurallarının](/tr/panel/routing) işaret ettiği giden bağlantı adı ve türü. |
| **Adres** | Atlamanın bağlandığı sunucu. |
| **Çıkış** | Bir **HTTP** denetimi çalıştıktan sonra, üzerinden giden trafik için dünyanın gördüğü adres. Ekran görüntüsü ele vermesin diye 👁 ardında gizlidir. |
| **Ülke** | Aynı denetimden çıkış adresinin ülkesi. |
| **Trafik** | *Motor → Temel → Giden trafik istatistikleri* açıkken taşıdığı trafik, yukarı ↑ ve aşağı ↓. |
| **Gecikme** | Son denetimin süresi; başarısızsa kırmızı **yanıt yok**; nedenini görmek için üzerine gelin. |
| **Denetle** | Yalnızca bu giden bağlantıyı seçilen ölçümle denetler. |

Telefonda tablo aynı bilgileri içeren kartlara dönüşür.

### Satır menüsü {#the-row-menu}

| Öğe | Ne yapar |
|------|--------------|
| **En üste taşı** | Varsayılan yapar. |
| **Yukarı taşı** / **Aşağı taşı** | Yerini değiştirir. |
| **Trafiği sıfırla** | Trafik sayacını sıfıra döndürür. |
| **Devre dışı bırak** / **Etkinleştir** | Devre dışı atlama kullanılmaz. Onu işaret eden kural atlanır; o trafik bir sonraki kurala, o da yoksa varsayılana geçer. Bir atlama kapatıldı diye hiçbir şey düşürülmez. Yerleşikler için yoktur. |
| **Sil** | Onaydan sonra atlamayı kaldırır. Onu kullanan trafik varsayılana geri düşer. Onu işaret eden yönlendirme kuralı önce değiştirilmelidir. Yerleşikler için yoktur. |

## Giden bağlantı formu {#the-outbound-form}

**Etiket**, kuralların işaret ettiği addır. Benzersiz olmalıdır; başka bir giden bağlantı aynısını kullanıyorsa reddedilir. Gerisini **Protokol** belirler.

| Protokol | Ne ister |
|----------|---------------|
| **wireguard** | Bizim özel anahtarımız (↻ yenisini üretir, açık anahtarı gösterilir); karşı tarafın bize verdiği adres; MTU; ve açık anahtarı, ön paylaşımlı anahtarı, uç noktası, izin verilen IP'leri ve keep-alive'ı ile bir eş. **.conf yükle** her şeyi bir wg-quick dosyasından doldurur. Bu tünel başka bir tünelin içinde çalıştığı için MTU normal tünelinkinden düşüktür. |
| **openvpn** | İstemci profili (`.ovpn` için **Dosya yükle** ile) ve sunucu istiyorsa kullanıcı adı ile parola. |
| **vless**, **vmess**, **trojan**, **shadowsocks**, **hysteria** | Adres ve port; kimlik (UUID, parola veya yöntem, şifreleme, flow); iletim (**RAW**, **mKCP**, **WebSocket**, **gRPC**, **HTTPUpgrade** veya **XHTTP**) ile yolu, ana makine veya servis adı; ve güvenlik (**Yok**, **TLS** veya RAW, gRPC ya da XHTTP üzerinde VLESS için **Reality**) ile SNI ve parmak izi. **İçe aktar** her şeyi bir paylaşım bağlantısından (`vless://…`, `vmess://…`, `trojan://…`, `ss://…`) doldurur. Panelin okuyamadığı bağlantı *Hatalı bağlantı!* der. |
| **socks**, **http** | Adres ve port, proxy istiyorsa kullanıcı adı ve parola. |

Saklanmış bir sır *(değişmedi)* olarak gösterilir. Korumak için olduğu gibi bırakın.

**Arayüzler**, seçilen tünellerdeki herkesi bu giden bağlantıdan çıkarır. Bir yönlendirme kuralı olarak kaydedilir; bu yüzden [Yönlendirme](/tr/panel/routing) onu gösterir ve üstündeki daha dar bir kural yine önce gelir. Başka bir giden bağlantıya veya dengeleyiciye taşınan tünel bunu bırakır ve kendi kurallarınız asla değiştirilmez. Dengeleyici formunda da aynı alan vardır.

**Her türü ne çalıştırır.** WireGuard atlaması çekirdeğin çalıştırdığı bir ağ aygıtıdır. OpenVPN atlaması sunucuda `openvpn` ister; kurulum betiği onu OpenVPN ile birlikte ekler. VLESS, VMess, Trojan, Shadowsocks, Hysteria, SOCKS ve HTTP türlerini bir **`xray`** süreci çalıştırır ve **`sing-box`** yönlendirmeye bağlar. Kurulum ve güncelleme betiği ikisini de W-UI'nin test edildiği sürümlerle sunucuya koyar ve her birini yayımlanmış sağlama toplamıyla doğrular. Bunlar olmadan atlama kapalı kalır ve denetimi *xray is not installed on this server* der.

## WARP, NordVPN ve PIA {#warp-nordvpn-and-pia}

| Öğe | Ne yapar |
|------|--------------|
| **WARP** | **WARP hesabı oluştur** ücretsiz bir Cloudflare WARP cihazı kaydeder ve erişim tokenını, cihaz kimliğini, lisans anahtarını ve özel anahtarını gösterir. **WARP / WARP+ lisans anahtarı** 26 karakterlik bir WARP+ anahtarı uygular. **Hesap bilgileri** cihazı, hesap türünü ve WARP+ verisini gösterir. **IP'yi değiştir** Cloudflare'den yeni bir adres ister. **Giden bağlantı ekle** hesabı WireGuard atlamasına dönüştürür. **Hesabı sil** cihazı burada unutur; ondan yapılan atlama Cloudflare anahtarı düşürene kadar çalışmayı sürdürür. |
| **NordVPN** | NordVPN erişim tokenınızı alır, sunucuları ülke ve şehre göre yükleriyle listeler ve seçtiğinizi WireGuard (NordLynx) atlaması olarak ekler. Listede zaten olan sunucu ikinci kez eklenmez, yenilenir. |
| **PIA** | PIA kullanıcı adınızı ve parolanızı alır, sunucuları bölgeye göre listeler ve seçtiğinizi WireGuard atlaması olarak ekler. Listede zaten olan sunucunun anahtarı yenilenir. |

## Giden abonelikleri {#outbound-subscriptions}

Giden aboneliği, base64 ile kodlanmış bir paylaşım bağlantıları listesi döndüren bir URL'dir. Panel onu zamanlanmış olarak çeker ve ürettiği giden bağlantıları onunla uyumlu tutar.

| Alan | Ne olduğu | Varsayılan |
|-------|------------|---------|
| **Etiket** | İsteğe bağlı ad, örneğin *HK nodes*. | — |
| **Abonelik URL'si** * | Listenin çekildiği yer. | — |
| **Etiket ön eki** | Ürettiği her etiketin önüne konur, örneğin `hk-`. | — |
| **Güncelleme aralığı** | Ne sıklıkla yeniden çekileceği. | 10 dakika (en fazla bir hafta). |
| **Etkin** | Kapalıysa çekme durur ve giden bağlantıları olduğu gibi kalır. | Açık |
| **Özel adrese izin ver** | URL'nin localhost'u veya özel bir ağı göstermesine izin verir. Yalnızca güvendiğiniz bir kaynak için açın. | Kapalı |
| **Elle eklenen giden bağlantılardan önce** | Giden bağlantılarını sizinkilerin üstüne koyar; böylece biri varsayılan olabilir. | Kapalı |

**Önizleme**, URL'nin ne döndürdüğünü eklemeden önce gösterir. Etkin abonelikler listesi her birinin son çekilişini ve durumunu gösterir; biri için **Şimdi yenile**, hepsi için **Tümünü yenile** vardır. Bir abonelikten gelen giden bağlantılar panelin bir sonraki turunda uygulanır; **Kaydet** hemen uygular.

## Dengeleyiciler {#balancers}

Müşterileri birkaç atlamaya yaymak veya birinden diğerine yedeklemek için atlamaları *Yönlendirme → Dengeleyiciler* altında bir dengeleyicide toplayıp bir kuralı ona yönlendirin. Bkz. [Yönlendirme](/tr/panel/routing#balancers).

## Ne ters gidebilir {#what-can-go-wrong}

- **İçe aktarma *Hatalı bağlantı!* diyor.** Yapıştırılan bağlantı panelin okuduğu bir şema değil. `vmess://`, `vless://`, `trojan://`, `ss://`, `hysteria2://`, `wireguard://` ve `socks`/`http` bağlantılarını ya da bütün bir `.ovpn` / `.conf` dosyasını kabul eder.
- **Atlama denetimi *xray is not installed on this server* diyor.** `xray` ve `sing-box` ikili dosyaları eksik; test edilen sürümlerle indiren kurulum veya güncelleme betiğini yeniden çalıştırın.
- **Denetim *yanıt yok* diyor.** Nedeni için üzerine gelin; yaygın olanlar `no answer within five seconds`, `the name … does not resolve` veya `the test URL answered <status>` (URL bir HTTP hatası döndürdü).
- **Silme reddediliyor.** Bir kural veya dengeleyici hâlâ giden bağlantıyı kullanıyor: `… routing rule(s) still send traffic to …; change or remove them first` veya `balancer … still includes …; remove it from the balancer first`.
- **WARP+ anahtarı reddediliyor.** `a WARP+ key is 26 characters` mesajı anahtarın fazla kısa olduğu anlamına gelir.
- **Özel adrese giden abonelik URL'si başarısız.** Yalnızca kaynağa güveniyorsanız **Özel adrese izin ver**'i açın.
