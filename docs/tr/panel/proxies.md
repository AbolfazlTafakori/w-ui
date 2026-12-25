---
description: "Proxy protokolleri: xray üzerinde VLESS, VMess, Trojan ve Shadowsocks; sing-box üzerinde Hysteria2, TUIC, AnyTLS ve ShadowTLS; ve MASQUE. Her alan, bağlantılar, servisler ve sınırlar."
---

# Proxy protokolleri {#proxy-protocols}

[Arayüzler](/tr/panel/interfaces) sayfasındaki VPN tünellerinin yanında panel proxy girişleri (inbound) de sunar. Proxy girişi aynı **Arayüzler** ekranında **Arayüz ekle** ile oluşturulur, müşteriler aynı şekilde üzerine konur ve aynı kotadan düşülür.

| **Protokol** menüsündeki girdi | Türler | Sunucudaki program |
| --- | --- | --- |
| **Xray** | VLESS, VMess, Trojan, Shadowsocks | xray |
| **Sing-box** | Hysteria2, TUIC, AnyTLS, ShadowTLS | sing-box |
| **Sing-box** | MASQUE (ailenin içinde listelenir, ama W-UI'nin kendi motoru sunar) | yok |

3x-ui veya Pasarguard düğümünün girişi farklı bir şeydir: bkz. [Düğümler](/tr/panel/nodes).

## Hangisini seçmeli {#which-to-choose}

| Seçin | Port | Ne zaman | Müşterinin gerekeni |
| --- | --- | --- | --- |
| Reality ile VLESS | TCP | Filtreli ağda ilk tercih. Alan adı ve sertifika gerekmez. | v2rayNG, v2rayN, Hiddify, NekoBox, Streisand ve diğer xray uygulamaları |
| WebSocket, gRPC, HTTPUpgrade veya XHTTP üzerinde VLESS, VMess ya da Trojan | TCP | Trafik bir CDN veya reverse proxy'den geçmek zorunda. Alan adı ve sertifika gerekir. | aynı uygulamalar |
| Shadowsocks | TCP (ve UDP) | Shadowsocks 2022 konuşan ve başka bir şey bilmeyen basit bir uygulama veya yönlendirici. | Shadowsocks 2022 destekli bir uygulama |
| Hysteria2 | UDP | Kayıplı veya yavaş uzun hatlar. UDP geçiyorsa hızlıdır. | bir Hysteria2 uygulaması |
| TUIC | UDP | Hysteria2 gibi, daha hafif bir QUIC proxy'si. | bir TUIC v5 uygulaması |
| AnyTLS | TCP | TLS'li TCP, paket boyutlarını biçimlendiren dolguyla. | bir AnyTLS uygulaması |
| ShadowTLS | TCP | Teldeki el sıkışma gerçek, bilinen bir sitenin olmalı. | sing-box tabanlı bir uygulama |
| MASQUE | UDP | HTTP/3 gibi görünen tam bir IP tüneli. | bir MASQUE (CONNECT-IP) istemcisi; [Bağlantılar ve uygulamalar](#links-and-apps) bölümüne bakın |

UDP protokolleri bazı ağlarda engellenir veya yavaşlatılır. Bir TCP ve bir UDP protokolü sunun ve müşteri hangisi bağlanıyorsa onu kullansın.

## VLESS Reality girişi oluşturma {#create-a-vless-reality-inbound}

1. **Arayüzler**'i açıp **Arayüz ekle**'ye basın.
2. **Protokol**'de **Xray** seçin. **Türü** VLESS, **Taşıma** TCP kalsın.
3. **Etiket** (girişin adı, varsayılan `xray0`) ve **Uç nokta**'yı (müşterilerin aradığı alan adı veya IP) doldurun.
4. **Port**'u 443'te tutun veya boş başka bir port seçin. **Güvenlik**'te **Reality** kalsın.
5. **Reality sitesi** alanında `www.speedtest.net` kalsın ya da TLS 1.3 sunan ve müşterilerinizin ulaşabildiği bir site girin.
6. Kaydedin. Panel anahtar çiftini ve kısa kimliği üretir.
7. `ufw` veya firewalld açıksa panel portu orada kendisi açar. Sağlayıcınızın güvenlik duvarında kendiniz açın: TCP 443.
8. Bu girişe bir müşteri ekleyin (bkz. [Müşteriler](/tr/panel/clients)) ve bağlantısını veya abonelik sayfasını verin.

## Hysteria2 girişi oluşturma {#create-a-hysteria2-inbound}

1. **Arayüzler**'i açıp **Arayüz ekle**'ye basın.
2. **Protokol**'de **Sing-box**, sonra **Türü** olarak Hysteria2 seçin.
3. **Arayüz** (ad) ve **Uç nokta**'yı doldurun. Port 443 (UDP) kalsın.
4. **Güvenlik**'te **Sertifika**'yı **Kendinden imzalı (oluşturulur)** bırakın. Bağlantılar o zaman uygulamaya doğrulamamasını söyler. Doğrulanmasını istiyorsanız kendi sertifikanızı kullanın.
5. İsteğe bağlı: düz QUIC filtreleniyorsa **Gizleme**'yi **Salamander** yapın. Parolayı boş bırakın; panel üretir.
6. Kaydedin. `ufw` veya firewalld açıksa panel portu orada açar; sağlayıcınızın güvenlik duvarında UDP 443'ü kendiniz açın.
7. Bu girişe bir müşteri ekleyip abonelik sayfasını verin.

## Her proxy girişinin ortak yanı {#what-every-proxy-inbound-shares}

- **Sunucu**: bu sunucu veya bir W-UI düğümü. Sonradan değiştirilemez.
- Ad ve **Uç nokta** zorunludur. Türü oluşturulduktan sonra değiştirilemez.
- **Port** 1-65535, varsayılan 443. Başka bir tünel kullanıyorsa form bir sonraki numarayı önerir. Panel portu girişin gerçekten kullandığı ağda denetler: Xray, AnyTLS ve ShadowTLS için TCP; Hysteria2, TUIC, MASQUE, mKCP ve tek ALPN'i `h3` olan XHTTP için UDP; Shadowsocks için ikisi de. Bu yüzden bir TCP ve bir UDP girişi aynı numarayı paylaşabilir, örneğin 443'te VLESS ve Hysteria2.
- **`ufw` veya firewalld açıksa panel girişin portunu orada açar** ve giriş silinince kapatır, her tünelde olduğu gibi. **Adres**'i `127.0.0.1` gibi yerel olan bir Xray girişi kapalı kalır: bu makinedeki bir web sunucusunun arkasındadır. Sağlayıcınızın güvenlik duvarını her zaman siz açarsınız.
- Anahtarlar, parolalar ve kendinden imzalı sertifikalar panel tarafından üretilir ve girişi düzenlediğinizde korunur.

### Kota ve ömür {#allowance-and-lifetime}

| Alan | Varsayılan | Anlamı |
| --- | --- | --- |
| **Toplam trafik** (GB) | boş (sınırsız) | Bu girişin aktardığı her şeye tavan. Tavanda sayaç sıfırlanana veya siz tavanı yükseltene kadar giriş kapatılır. |
| **Trafik sıfırlama** | Asla | Asla, Saatlik, Günlük, Haftalık veya Aylık; oluşturmadan veya son sıfırlamadan sayılır. |
| **Bitiş** | boş (hiç) | Girişin durduğu günden sonraki an. |
| **Sıfırlamada cihaz kullanımını koru** | kapalı | Sıfırlamada her cihazın rakamları sıfırlanmaz. |

## Xray girişleri {#xray-inbounds}

Formda **Temel bilgiler**, **Taşıma**, **Güvenlik**, **Koklama (sniffing)**, **Yönlendirme** ve **Gelişmiş** sekmeleri vardır. Shadowsocks'ta Güvenlik sekmesi yoktur.

### Temel bilgiler {#basics}

| Alan | Varsayılan | Anlamı ve sınırları |
| --- | --- | --- |
| **Adres** | boş | xray'in dinlediği tek IP. Boşsa hepsinde dinler. IP adresi olmalıdır. |
| **Türü** | VLESS | VLESS (modern varsayılan), VMess (eski istemciler), Trojan (HTTPS gibi görünür; seçmek Güvenlik'i TLS yapar, Reality'yi yeniden seçebilirsiniz) veya Shadowsocks. |
| **Taşıma** | TCP | Bkz. [Taşıma](#transport). Shadowsocks için sunulmaz. |
| Shadowsocks şifresi | `2022-blake3-aes-128-gcm` | Veya `2022-blake3-aes-256-gcm`. Cihazlar oluştuktan sonra değiştirmeyin: anahtarları eski uzunluktadır. |
| Shadowsocks **Ağ** | TCP + UDP | TCP + UDP, TCP veya UDP. |
| **Yinelenen nonce'u reddet** | kapalı | Shadowsocks: IV'si daha önce görülen bağlantıyı düşür. |
| **VLESS Şifreleme (post-kuantum)** | kapalı | Yalnızca VLESS. TLS veya Reality yerine VLESS içinde kuantuma dayanıklı bir katman. Panel anahtarları üretir; uygulama desteklemeli. |
| **XTLS akışını kapat** | kapalı | TLS veya Reality ile TCP üzerinde VLESS `xtls-rprx-vision` akışını kullanır. Kullanamayan uygulama için kapatın. |

**Geri dönüşler** (TCP üzerinde VLESS veya Trojan): müşteri olmayan bir ziyaretçi veya yoklama bir web sunucusuna verilir; böylece port gerçek bir siteyle paylaşılabilir. Satırlar yukarıdan eşleştirilir. Her satırda **SNI**, **ALPN** (`h2`, `http/1.1` veya `h3`), **Yol**, **Hedef** (port, ana makine ve port ya da soket yolu) ve **xver** (0, 1 veya 2) vardır. Hedefsiz satır atılır.

**Abonelik** (bağlantının nasıl yapıldığı):

| Alan | Varsayılan | Anlamı |
| --- | --- | --- |
| **Paylaşım adresi stratejisi** | Düğüm adresi | Bağlantıların hangi adresi taşıdığı: uç nokta ana makinesi, **Giriş dinleme adresi** (yukarıdaki Adres) veya **Özel**. Boş dinleme veya özel adres uç nokta ana makinesine döner. |
| **Özel paylaşım adresi** | boş | Yalnızca ana makine: şema, port veya yol yok. Özel ile zorunlu. |
| **Abonelik sıralama düzeni** | 0 | Küçük olan abonelikte önce gelir. Negatif olamaz. |
| **Aboneliklerden hariç tut** | kapalı | Bu girişi aboneliklerin dışında bırakır. Verilmiş bağlantılar çalışmayı sürdürür. |

[Kota ve ömür](#allowance-and-lifetime) alanları da bu sekmededir.

### Taşıma {#transport}

| Taşıma | Ne olduğu | Alanlar |
| --- | --- | --- |
| TCP | Düz; Reality veya geri dönüşle eşleşir. | **HTTP kılığı**, **Kılık ana makineleri** ve **Kılık yolları** (virgülle ayrılır; boş yol `/`'dir). |
| WebSocket | CDN veya reverse proxy'den geçer. | **Yol**, **Ana makine**, **Ek istek başlıkları** (satır başına bir `Header: value`), **Heartbeat (saniye)** (0 hiç göndermez). |
| gRPC | Çoklanmış HTTP/2. | **Hizmet adı**, **Çoklu mod**, **Authority**. |
| HTTPUpgrade | WebSocket benzeri daha hafif taşıyıcı. | **Yol**, **Ana makine**, **Ek istek başlıkları**. |
| XHTTP | HTTP tabanlı. | **Yol**, **Ana makine**, **XHTTP modu** (`auto`, `packet-up`, `stream-up`, `stream-one`), **XHTTP extra** (Gelişmiş sekmesinde). |
| mKCP | UDP; daha düşük gecikme için bant genişliği harcar. | **Kamuflaj (mKCP)** (`none`, `srtp`, `utp`, `wechat-video`, `dtls`, `wireguard`), **Tohum**, **MTU**, **TTI (ms)**, **Yükleme (MB/s)**, **İndirme (MB/s)**, **Tıkanıklık denetimi**. Boş sayılar xray varsayılanlarını bırakır. |

**PROXY protocol kabul et** (TCP, WebSocket, HTTPUpgrade): istemcinin gerçek adresini bir CDN veya yük dengeleyicinin eklediği başlıktan okur. Yalnızca onu gönderen birinin arkasında açın.

**Soket seçenekleri**, **Dinleyici soketini ayarla** açılana kadar kapalıdır. Boş her değer xray'in varsayılanıdır. Yalnızca belirli bir nedenle değiştirin.

| Seçenek | Değerler |
| --- | --- |
| **PROXY protocol kabul et**, **TCP Fast Open**, **Çok yollu TCP**, **Yalnızca IPv6** | açık veya kapalı |
| **Şeffaf proxy** | `off`, `redirect`, `tproxy` |
| **Alan adı stratejisi** | `AsIs`, `UseIP`, `UseIPv4`, `UseIPv6`, `UseIPv6v4`, `UseIPv4v6`, `ForceIP`, `ForceIPv4`, `ForceIPv6`, `ForceIPv6v4`, `ForceIPv4v6` |
| **Tıkanıklık algoritması** | `bbr`, `cubic`, `reno` |
| **SO_MARK**, **Arabirime bağla**, **Çıkış proxy'si** | bir işaret numarası, bir ağ aygıtı, bir giden bağlantı etiketi |
| **Keep-alive boşta (sn)**, **Keep-alive aralığı (sn)**, **Kullanıcı zaman aşımı (ms)**, **Azami TCP segmenti** | sayılar |

Shadowsocks'ta yalnızca soket seçenekleri geçerlidir.

### Güvenlik {#security}

**Güvenlik** **Reality**, **TLS** veya **Yok**'tur. Reality VLESS ve Trojan için sunulur ve TCP, gRPC ve XHTTP üzerinde çalışır; başka taşımayla form TLS'e geçer. **Parmak izi** (TLS ve Reality) uygulamanın taklit ettiği tarayıcıdır: `chrome` (varsayılan), `firefox`, `safari`, `ios`, `android`, `edge`, `360`, `qq`, `random`, `randomized`.

#### Reality {#reality}

| Alan | Varsayılan | Anlamı |
| --- | --- | --- |
| **Reality sitesi** | `www.speedtest.net` | El sıkışması ödünç alınan site. Virgülle birkaç ad listelenebilir; ilki hedeftir (443 portu) ve bağlantılardakidir. En az bir tane zorunlu. |
| **SpiderX yolu** | boş | Uygulamanın sitede gezindiği yol. |
| **PROXY sürümü** | 0 | PROXY başlığını hedefe gönderir: 0 (kapalı), 1 veya 2. |
| **En düşük istemci sürümü** / **En yüksek istemci sürümü** | boş | Bu aralığın dışındaki xray istemcilerini reddeder. |
| **Azami zaman farkı (ms)** | 0 | İzin verilen saat farkı; 0 xray'in varsayılanıdır. |
| **El sıkışma günlüğü** | kapalı | Hata ayıklarken el sıkışmayı günlüğe yazar. |
| **Post-kuantum (ML-DSA-65)** | kapalı | Sunucu el sıkışmayı gelecekteki kuantum bilgisayarlara karşı bir ML-DSA-65 anahtarıyla da imzalar. Panel çifti üretir, bağlantılar açık yarıyı `pqv` olarak taşır ve uygulama yeterince yeni olmalıdır. Kapatmak çifti atar. Sitenin sertifika zinciri yaklaşık 3500 bayttan uzun olmalıdır, `dl.google.com`'unki gibi; form onu varsayılan sitenin yerine koyar. |

#### TLS {#tls}

::: tip Panelin sertifikası
**Panelin sertifikasını kullan** (varsayılan açık) girişi panelin kendi sertifikasıyla sunar ve yenilenmesini izler. Geçerli ve **Sunucu adı (SNI)** için verilmiş olmalıdır; yoksa giriş kaydedilmez ve mesaj hangi ad için olduğunu söyler.

Bir [düğümdeki](/tr/panel/nodes) giriş onu alamaz, çünkü anahtarın bu sunucudan çıkması gerekirdi: ona kendi sertifikasını verin.
:::

| Alan | Varsayılan | Anlamı ve sınırları |
| --- | --- | --- |
| **Sunucu adı (SNI)** | boş | Sertifikanın verildiği ve bağlantıların istediği ad. Boşsa taşımanın **Host** değeri, o da yoksa uç nokta adresi kullanılır. |
| **Sertifika kaynağı** | PEM yapıştır | **PEM yapıştır** (**Sertifika (PEM)**, **Özel anahtar (PEM)**) veya **Sunucudaki dosya yolları** (**Sertifika dosyası**, **Özel anahtar dosyası**). |
| **OCSP stapling (saniye)** | 0 (kapalı) | Zımbalanan OCSP'nin yenileme aralığı. |
| **Sertifika zincirini oluştur** | kapalı | xray tam zinciri birleştirir. |
| **ALPN** | boş | `h2`, `http/1.1`, `h3`. |
| **En düşük TLS sürümü** / **En yüksek TLS sürümü** | boş | `1.0`, `1.1`, `1.2`, `1.3`. |
| **Bilinmeyen SNI'yı reddet** | kapalı | Başka bir ad için el sıkışmayı reddeder. |
| **Şifre takımları** | boş | İki nokta ile ayrılır, yalnızca TLS 1.2. |
| **ECH (Şifreli Client Hello)** | kapalı | Gerçek sunucu adını gizler. **Açık (örtü) ad** o zaman zorunludur. Yalnızca TLS; anahtarları panel üretir. |

### Koklama (sniffing) {#sniffing}

**Koklama (sniffing)** (varsayılan kapalı) gerçek hedefi okur. Yönlendirme'deki alan adı kuralları ve BitTorrent engeli ona ihtiyaç duyar. **İncele** `http`, `tls`, `quic` ve `fakedns`'i seçer (ilk üçü hazır seçilidir). **Yalnızca meta veri** yükü okumaz, **Yalnızca yönlendirme** koklanan ada göre yönlendirir ama özgün adresi korur, **Hariç tutulan alan adları** ve **Hariç tutulan IP'ler** (virgülle ayrılır) dokunulmadan bırakılır.

### Yönlendirme {#routing}

| Seçim | Etkisi |
| --- | --- |
| **Kapalı — her şeyi doğrudan gönder** | Kural yok. |
| **Panel geneli (önerilen)** | Formdaki varsayılan. [Giden bağlantılar](/tr/panel/outbounds) ve [Yönlendirme](/tr/panel/routing) sayfalarını izler. |
| **Bu girişe özel** | Aşağıdaki düzenleyicide ayarlanan kurallar, giden bağlantılar ve DNS. |

xray'de panel geneli yönlendirmenin sınırları vardır: OpenVPN ve Hysteria giden bağlantıları kurallarıyla birlikte dışarıda bırakılır; TCP ve UDP dışındaki bir ağ için kural dışarıda bırakılır; bölünmüş tünelleme ve panelin kendi DNS çözümleyicisi uygulanmaz. Dışarıda bırakılan öğe panel günlüğüne yazılır.

Özel düzenleyicide:

- **Alan adı stratejisi**: `AsIs` (varsayılan), `IPIfNonMatch` veya `IPOnDemand`.
- **Kurallar**, yukarıdan uygulanır: **Şuraya gönder** (giden bağlantı, **Doğrudan** veya **Engelle**), **Ağ** (herhangi, `tcp`, `udp`, `tcp,udp`), **Alan adları**, **IP'ler**, **Kaynak IP'ler**, **Port**, **Kaynak port**, **Protokol** (`http`, `tls`, `quic`, `bittorrent`; Koklama gerektirir).
- **Giden bağlantılar**: benzersiz bir **Etiket** (`api`, `direct` veya `block` olamaz), bir protokol (`freedom`, `blackhole`, `dns`, `vless`, `vmess`, `trojan`, `shadowsocks`, `socks`, `http`, `wireguard`, `loopback`) ve xray'in kendi JSON'u için iki kutu: **Ayarlar (JSON)** ve **Akış ayarları (JSON)**.
- **DNS**: **Sunucular**, **Sorgu stratejisi** (varsayılan, `UseIP`, `UseIPv4`, `UseIPv6`) ve **Statik ana makineler**, satır başına bir `name address`.

**Coğrafi veri** (yönlendirme kapalı değilse gösterilir), `geoip:` ve `geosite:` kuralları için `/usr/local/share/wui-xray` içinde `geoip.dat` ve `geosite.dat` sağlar.

- **Elle — dosyaları ben koyarım** (varsayılan): iki dosyayı oraya kendiniz kopyalayın. Bir kural eksik dosya gerektirirse değişiklik uygulanmaz, xray önceki yapılandırmasını korur ve hata hangi dosyanın eksik olduğunu söyler. Panelin varsayılan engeli olan `geoip:private` dosya gerektirmez.
- **Otomatik — benim için indir**: eksik veya 7 günden eski dosya, xray başlatılınca veya yeniden başlatılınca indirilir. **İndirme kaynağı (isteğe bağlı)** bir `http` veya `https` temel URL'sidir; boşsa GitHub'daki `Loyalsoldier/v2ray-rules-dat`'ın son sürümü kullanılır. İndirme 2 dakika ve 100 MiB ile sınırlıdır.

### Gelişmiş {#advanced}

- **Ham geçersiz kılmalar**: **Protokol settings geçersiz kılma**, **Stream settings geçersiz kılma** ve **Sniffing geçersiz kılma**. Her biri üretilen girişin üzerine birleştirilen bir JSON nesnesidir; anahtar çakışırsa sizinki kazanır. Panel içindekini denetlemez; yanlış bir değer xray'i tüm Xray girişleri için durdurabilir.
- **XHTTP extra**: XHTTP ayarlarına birleştirilen bir JSON nesnesi.
- **Port ayırma**: **Tek port (varsayılan)**, `always` (aynısı, açıkça belirtilmiş) veya değişen bir port aralığında dinleyen `random`. **Yenileme (dakika)** varsayılan 5, **Port sayısı** 3'tür; ikisi de negatif olamaz. Güvenlik duvarınız kullanılan portlara izin vermelidir.
- **Harici proxy'ler**: bu girişe ileten bir CDN kenarı, reverse proxy veya tünel için ek bağlantılar. Her önde **Adres** (zorunlu), **Port** (boşsa girişinki), **Güvenlik** (**güvenlik: aynı**, `none` veya `tls`), **Etiket**, **SNI**, **Parmak izi** ve **ALPN** vardır. Girişin kendi bağlantısı kalır.

## Sing-box girişleri {#sing-box-inbounds}

Formda **Temel bilgiler**, **Güvenlik** ve **Gelişmiş** sekmeleri vardır. ShadowTLS'te Gelişmiş sekmesi yoktur.

### Hysteria2, TUIC ve AnyTLS'in TLS'i {#tls-of-hysteria2-tuic-and-anytls}

| Alan | Varsayılan | Anlamı |
| --- | --- | --- |
| **Sunucu adı (SNI)** | boş | Sertifikadaki ve bağlantıdaki ad. Boşsa uç nokta ana makinesi kullanılır. Sonradan değiştirmek kendinden imzalı sertifikayı yeniden üretmez. |
| **Sertifika** | Kendinden imzalı (oluşturulur) | Veya **Sunucudaki dosyalar** (**Sertifika yolu**, **Anahtar yolu**) ya da **PEM yapıştır** (**Sertifika (PEM)**, **Özel anahtar (PEM)**). Bağlantılar uygulamadan sertifikayı yalnızca dosyalarla doğrulamasını ister. |
| **ALPN** (Gelişmiş TLS) | Hysteria2 ve TUIC için `h3`, AnyTLS için yok | Virgül veya boşlukla ayrılır. |
| **En düşük TLS sürümü** / **En yüksek TLS sürümü** | Varsayılan | `1.0` ile `1.3`. |
| **Şifre takımları** | boş | Yalnızca TLS 1.2. |

### Hysteria2 {#hysteria2}

| Alan | Varsayılan | Anlamı |
| --- | --- | --- |
| **Gizleme** | Yok | **Salamander** QUIC paketlerini ortak bir parolayla karıştırır. **Gecko** paket boyutlarını da biçimlendirir. Bağlantı hangisi açıksa onu taşır; Gecko'yu uygulamanın desteklemesi gerekir. |
| **Gizleme parolası** | üretilir | Girişteki her cihaz paylaşır. |
| **En küçük paket boyutu** / **En büyük paket boyutu** | 512 / 1200 | Yalnızca Gecko. En küçük, en büyüğü aşamaz. |
| **Maskeleme** | Yok (düz bir 404) | Tarayıcının gördüğü: **Bir siteyi ters proxy'le** (**Site URL'si**, zorunlu), **Bir dizini sun** (**Dizin**, zorunlu) veya **Sabit yanıt** (100-599 **Durum kodu**, **Yanıt gövdesi**, `Name: value` satırları olarak **Yanıt başlıkları**). |
| **İstemci bant genişliğini yoksay** | kapalı | Sunucu kendi tıkanıklık denetimini (BBR) kullanır. Aşağıdaki iki sınır o zaman gönderilmez. |
| **Yükleme (Mbps)** / **İndirme (Mbps)** | 0 | Sunucunun her istemcinin bant genişliğine bakışı; 0 uygulamaya bırakır. |
| **BBR profili** | Varsayılan | `conservative`, `standard` veya `aggressive`. |

### TUIC {#tuic}

| Alan | Varsayılan | Anlamı |
| --- | --- | --- |
| **Tıkanıklık denetimi** | Varsayılan (cubic) | `cubic`, `new_reno` veya `bbr`; bağlantıda belirtilir. |
| **UDP aktarma modu** | Varsayılan | `native` veya `quic`; yalnızca bağlantıda taşınır. |
| **Kalp atışı (sn)** | 0 (varsayılan) | NAT içinden keepalive. |
| **Kimlik doğrulama zaman aşımı (sn)** | 0 (3 sn) | Yeni bağlantının oturum açması için süre. Çok yavaş hatlarda yükseltin. |
| **0-RTT el sıkışma** | kapalı | Bir gidiş-dönüş daha hızlı; ilk veri bir saldırganca yeniden oynatılabilir. |

Her cihaz bir UUID ve ondan türetilen bir paroladır.

### AnyTLS {#anytls}

**Dolgu şeması**: paket boyutlarını biçimlendiren, satır başına bir kural. Boşsa sing-box'ın yerleşik şeması korunur. Kuralları panel değil sing-box denetler.

### ShadowTLS {#shadowtls}

ShadowTLS sürüm 3 gerçek bir sitenin el sıkışmasını gösterir ve içinde bir Shadowsocks 2022 proxy'si taşır. Kendi sertifikası yoktur. Panel örtü parolasını ve iç anahtarı üretir.

| Alan | Varsayılan | Anlamı |
| --- | --- | --- |
| **El sıkışma sitesi** / **Port** | `www.microsoft.com` / 443 | Gerçek TLS sitesi. Her zaman ayakta ve bu sunucudan erişilebilen birini seçin. |
| **Joker SNI** | Kapalı | `authed` oturum açmış istemcinin kendi sunucu adını o siteye aktarır; `all` bunu her bağlantı için yapar. |
| **Şifre yöntemi** | `2022-blake3-aes-128-gcm` | Veya `2022-blake3-aes-256-gcm`, `2022-blake3-chacha20-poly1305`. Cihazlar oluştuktan sonra değiştirmeyin: anahtarları artık uymaz. |
| **Katı modu gevşet** | kapalı | Katı sürüm 3 el sıkışması olmayan istemcileri kabul eder. Daha az güvenli. |
| **Ada göre el sıkışmalar** | yok | **İstenen ad**, **El sıkışma sunucusu** ve port (443) satırları: o ad kendi sitesine aktarılır. Adsız satır atılır. |

## MASQUE {#masque}

MASQUE, HTTP/3 içinde (CONNECT-IP) bir IP tünelidir. **Sing-box**, sonra MASQUE seçin. Gelişmiş sekmesi yoktur.

| Alan | Varsayılan | Anlamı |
| --- | --- | --- |
| **Alt ağ** | `10.95.0.0/16` | Cihaz başına bir adres; ilki sunucunundur. |
| **Çıkış arayüzü** | `eth0` | Trafiğin çıktığı sunucu ağ kartı. |
| **Sunucu adı (SNI)** | uç nokta ana makinesi | Yukarıdaki gibi. |
| **Sertifika** | Kendinden imzalı (oluşturulur) | Kendinden imzalı, dosyalar veya PEM, yukarıdaki gibi. Gelişmiş TLS yok. |

API ile ayarlanmadıkça MTU 1280 ve DNS `1.1.1.1`'dir. İstek yolu `/connect-ip`'dir ve cihaz HTTP Basic ile oturum açar: kullanıcı adı `acct-…` ve parolası.

## Bağlantılar ve uygulamalar {#links-and-apps}

| Protokol | Müşteri ne alır |
| --- | --- |
| VLESS | bir `vless://` bağlantısı |
| VMess | bir `vmess://` bağlantısı |
| Trojan | bir `trojan://` bağlantısı |
| Shadowsocks | bir `ss://` bağlantısı |
| Hysteria2 | bir `hysteria2://` bağlantısı |
| TUIC | bir `tuic://` bağlantısı |
| AnyTLS | bir `anytls://` bağlantısı |
| ShadowTLS | bir `.json` dosyası: iki sing-box giden bağlantısı, sing-box tabanlı uygulamalar için |
| MASQUE | sunucu, port, yol, kullanıcı adı, parola, sunucu adı, adres, DNS ve MTU içeren bir `.json` dosyası. Gizli tutun |

Bağlantılar müşterinin [abonelik sayfasında](/tr/panel/subscription), sığdıklarında QR kodlarıyla bulunur. [Ana makineler](/tr/panel/hosts) onlara da uygulanır.

::: info 3.4.4 ve önceki sürümlerde
- Panel bu portları `ufw` veya firewalld'da açmıyordu ve kendi sertifikası Xray girişine ulaşmıyordu.
- QR ve bilgi pencereleri sing-box veya MASQUE cihazı olan müşterilerde hata veriyordu ve proxy uygulamaları sing-box bağlantılarını almıyordu.
- MASQUE dosyasında parola yoktu ve W-UI düğümündeki proxy girişi ayarları olmadan ulaşıyordu. Hem paneli hem düğümlerini güncelleyin.
- Proxy müşterilerinin aktardığının yarısından fazlası sayılmıyordu, mKCP girişi xray'i herkes için durduruyordu ve düzenlenen giriş panel yeniden başlayana dek eski ayarlarıyla çalışıyordu.
:::

## Ölçüm ve sınırlar {#metering-and-limits}

- Her motor baytları cihaz başına sayar. Kota, bitiş ve duraklatma her tünelde olduğu gibi çalışır: cihaz girişten kaldırılır.
- **Xray**: cihazlar yeniden başlatma olmadan eklenir ve kaldırılır. Bir girişi değiştirmek, eklemek veya kaldırmak xray'i yeniden başlatır ve tüm Xray girişlerinin oturumlarını düşürür. Bir cihazı kesmek açık bağlantılarını da saniyeler içinde sonlandırır; aynı adresin arkasındaki başka bir müşteri kendiliğinden yeniden bağlanır. Çekirdeğin sonlandıramadığı yerde (mKCP, öndeki bir CDN veya aktarıcı) xray yeniden başlatılır, en fazla on dakikada bir.
- **Bozuk bir giriş yalnızca kendini etkiler.** Motorun kabul etmediği veya portunu başka bir programın tuttuğu giriş dışarıda bırakılır ve nedeniyle birlikte çalışmıyor gösterilir; diğerleri sürer ve o her dakika yeniden denenir. Paneli güncellemek xray ve sing-box oturumlarını bitirmez.
- **Müşteriler sunucunun kendisine ulaşamaz.** Proxy üzerinden kimse `127.0.0.1`'e, link-local adreslere veya sunucunun yerel servislerine erişemez. Sing-box girişleri [Yönlendirme](/tr/panel/routing) sayfasının IP, port ve BitTorrent engellerine de uyar; Xray girişi **panel geneli** yönlendirmeyle uyar.
- **Sing-box**: tek bir cihaz eklemek veya kaldırmak dahil her değişiklik sing-box'ı yeniden başlatır ve tüm sing-box girişlerinin oturumlarını bir an düşürür. Uygulamalar yeniden bağlanır.
- **MASQUE**: cihazlar başkasının oturumu bitmeden eklenir ve kaldırılır. Girişin kendi ayarlarındaki değişiklik yalnızca o girişi yeniden başlatır.
- **Hız sınırları** bir tünel aygıtı gerektirir; bu yüzden Xray veya Sing-box girişlerini yavaşlatmaz. MASQUE'de vardır.
- **Çevrimiçi durumu ve [paylaşım tespiti](/tr/panel/sharing)**: Xray ve MASQUE kimin hangi adreslerden çevrimiçi olduğunu bildirir. Hysteria2, TUIC, AnyTLS ve ShadowTLS yalnızca bayt bildirir; cihazları çevrimiçi görünmez ve adrese dayalı sınırlar onları göremez.

## Sunucuda {#on-the-server}

`install.sh` xray `v26.3.27`'yi (XTLS'in GitHub sürümünden) ve sing-box `1.14.7`'yi (aynı kaynağın `with_v2ray_api` ile W-UI'nin kendi derlemesi; kullanıcı başına sayar, stok derleme sayamaz) kurar. İkisi de SHA-256 ile doğrulanır. Yalnızca amd64 ve arm64 desteklenir. `--no-proxy-cores` onları atlar; MASQUE ek program gerektirmez.

| Motor | Ajan birimi (başlatan) | Motor birimi | Dosyalar |
| --- | --- | --- | --- |
| xray | `wui-xray-agent.service` (`wui-xray-agent.path`) | `wui-xray.service` | `/var/lib/wui/xray/`, `/usr/local/etc/wui-xray/config.json` |
| sing-box | `wui-singbox-agent.service` (`wui-singbox-agent.path`) | `wui-singbox.service` | `/var/lib/wui/singbox/`, `/usr/local/etc/wui-singbox/config.json` |
| MASQUE | `wui-masque.service` (`wui-masque.path`) | yok: sunucu ajanın kendisidir | `/var/lib/wui/masque/` |

Panel yukarıdaki klasöre `state.json` yazar; ajan (root olarak çalışan `wui xray-agent`, `wui singbox-agent`, `wui masque-agent`) onu uygular ve `report.json` yazar. Giriş yokken hiçbir şey çalışmaz. Bir xray veya sing-box ajanını yeniden başlatmak motoru ve oturumlarını çalışır bırakır; MASQUE ajanını yeniden başlatmak oturumlarını düşürür. Motorların denetim portları yalnızca sunucunun kendisinde dinler: `127.0.0.1:10085` (xray) ve `127.0.0.1:18639` (sing-box).

```bash
journalctl -u wui-xray-agent -u wui-xray -n 100
journalctl -u wui-singbox-agent -u wui-singbox -n 100
journalctl -u wui-masque -n 100
```

## Sorun giderme {#troubleshooting}

| Gördüğünüz | Neyi kontrol edin |
| --- | --- |
| Uygulama zaman aşımına uğruyor | Portun doğru protokolde (TCP veya UDP) `ufw`, firewalld ve sağlayıcının güvenlik duvarında açık olduğunu. Sonra ağın UDP'yi engelleyip engellemediğini. |
| Motor servisi yanıt vermiyor | Yukarıdaki ajan günlüğünü. 20 saniyeden eski rapor bayat sayılır. |
| `xray is not installed; put the xray binary on this server` veya `sing-box is not installed; put the sing-box binary on this server` | Kurulum betiğini `--no-proxy-cores` olmadan yeniden çalıştırın. |
| Uygulamada sertifika hatası | Kendinden imzalı sertifika uygulama tarafından kabul edilmelidir. Gerçek bir sertifika için dosyaları kullanın ve verildiği sunucu adını ayarlayın. |
| Reality hiçbir yere bağlanmıyor | Reality sitesi sunucudan erişilebilir olmalı ve TLS 1.3 sunmalı. Sunucunun ve uygulamanın saatini kontrol edin. |
| TLS'li Xray girişi el sıkışmada başarısız | Sertifika geçerli ve **Sunucu adı (SNI)** için verilmiş olmalıdır, bkz. [TLS](#tls). |
| Müşteri sayfasında yapılandırma yok | Giriş kapalı, tavanı aşmış veya süresi dolmuş ya da motor hiç başlamamış. |

Her mesaj [Hatalar](/tr/reference/errors#proxy-protocols) altında açıklanır.
