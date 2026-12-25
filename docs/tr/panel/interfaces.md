---
description: "Bu sunucunun sunduğu tüneller. Bir arayüz, tek portta tek adres aralığıyla tek protokoldür; her müşteri sunucuya bunlardan biri veya birkaçı üzerinden ulaşır."
---

# Arayüzler {#interfaces}

Arayüz (interface), sunucunun dinlediği bir tüneldir: tek portta tek protokol, tek aralıktan adres dağıtır. Protokoller WireGuard (düz veya AmneziaWG), OpenVPN, OpenConnect, IKEv2, L2TP/IPsec ve PPTP'dir. Panel ayrıca [proxy girişleri](/tr/panel/proxies) de sunar: VLESS, VMess, Trojan, Shadowsocks, Hysteria2, TUIC, AnyTLS, ShadowTLS ve MASQUE. Diğer paneller bunların hepsine *inbound* der. Müşteri aynı anda birkaç arayüzde olabilir ve hepsinde tek bir kotası vardır.

En az bir arayüz olmadan hiçbir şey satılamaz, çünkü müşteri her zaman bir arayüz üzerinde yaşar.

Bu sayfa Arayüzler ekranını baştan sona anlatır: özet, tablo ve menüleri, her protokol için her alanı, varsayılanı ve sınırıyla form, gizli taşıma yöntemleri, AmneziaWG'nin gizlemesi, MTU'nun nasıl boyutlandırılacağı ve bir tünelin müşterileriyle birlikte nasıl kaldırılacağı.

Aşağıda geçen birkaç sözcük:

- **Tünel**, müşterinin cihazı ile bu sunucu arasındaki şifreli bağlantıdır; cihazın gönderdiği her şey onun içinde yol alır. Bu panelde *tünel* ile *arayüz* aynı şeydir.
- **Port**, sunucudaki numaralı bir kapıdır. Her tünel birinde dinler (örneğin UDP 51820) ve iki program aynı taşımada aynı portu tutamaz.
- **UDP** ve **TCP**, paketlerin yol aldığı iki biçimdir. UDP daha hızlıdır; TCP daha fazla ağdan geçer.
- **Alt ağ** (subnet), tünelin cihaz başına bir tane dağıttığı özel adres aralığıdır, örneğin `10.66.0.0/16`.
- **MTU** (en büyük iletim birimi), tünelin tek parçada gönderdiği en büyük pakettir (bayt). Bkz. [MTU'yu boyutlandırma](#sizing-the-mtu).
- **Çekirdek** (kernel), ağ işini gerçekten yapan Linux parçasıdır. Panel ona ne yapacağını söyler; sınırlar orada uygulanır.

## İlk arayüzünüzü oluşturma {#create-your-first-interface}

1. Kenar çubuğunda **Arayüzler**'i açıp **Arayüz ekle**'ye basın.
2. Müşterileriniz başka bir şey gerektirmiyorsa **Protokol**'ü **WireGuard**'da bırakın (bkz. [Hangi protokol](#which-protocol)).
3. **Uç nokta** alanına sunucunun genel IP adresini veya onu gösteren bir alan adını yazın. Müşterilerin uygulamaları bunu arar.
4. Önerilen ad, port ve alt ağı koruyun. Form buradaki başka hiçbir tünelin kullanmadıklarını seçer.
5. Müşterilerinizin bulunduğu yerde WireGuard filtreleniyorsa **Mod**'u **AmneziaWG** yapın ve **Profil nasıl ayarlanır**'ı **Otomatik** bırakın.
6. Kaydedin. Satır anahtarı açık olarak görünür ve [Müşteriler](/tr/panel/clients) sayfasında müşteri ekleyebilirsiniz.

Kayıt reddedilirse nedeni ilgili alanın altında kırmızıyla gösterilir, örneğin sunucuda başka bir şeyin zaten tuttuğu bir port.

## Hangi protokol {#which-protocol}

| Protokol | En uygun olduğu durum | Müşterinin uygulaması |
|---|---|---|
| **WireGuard** | Hız ve pil ömrü; engellenmediği her yerde ilk tercih. | Herhangi bir WireGuard uygulaması. |
| **WireGuard, AmneziaWG modu** | WireGuard'ı tanıyıp engelleyen ağlar. | Bir AmneziaWG veya AmneziaVPN uygulaması. |
| **WireGuard + gizli taşıma yöntemi** | VPN'e benzeyen her şeyi engelleyen ağlar. | W-UI'nin kendi uygulaması. |
| **OpenVPN** | Geniş cihaz desteği; 443'te TCP birçok filtreyi geçer. | Herhangi bir OpenVPN istemcisi. |
| **OpenConnect** | Cisco Secure Client ve `openconnect`; bir web sitesi gibi görünür. | Cisco Secure Client, `openconnect`. |
| **IKEv2** | iPhone, Mac, Windows ve Android 12+ içine gömülü VPN; hiçbir şey kurulmaz. | Yerleşik VPN ayarları. |
| **L2TP/IPsec** | Eski cihazların ve birçok yönlendirici ile modemin yerleşik VPN'i. | Yerleşik VPN ayarları. |
| **PPTP** | Başka hiçbir şeyi olmayan eski yönlendiriciler ve modemler. Güvenli değil. | Yerleşik VPN ayarları. |
| **Xray** (VLESS, VMess, Trojan, Shadowsocks) | Filtreli ağlar, proxy uygulaması kullanan müşteriler için; bkz. [Proxy protokolleri](/tr/panel/proxies). | v2rayNG, v2rayN, Hiddify ve benzerleri. |
| **Sing-box** (Hysteria2, TUIC, AnyTLS, ShadowTLS, MASQUE) | Kayıplı hatlar ve QUIC ya da TLS kılıkları; bkz. [Proxy protokolleri](/tr/panel/proxies#which-to-choose). | O protokolün bir uygulaması. |

Protokol listesi yalnızca seçilen sunucuda kurulu olanları sunar.

## Özet kartı {#the-summary-card}

Sayfanın üstünde:

| Sayı | Ne olduğu |
|--------|------------|
| **Toplam gönderilen/alınan** | Her arayüzün taşıdığı her şey, yukarı ↑ ve aşağı ↓. |
| **Toplam kullanım** | İkisinin toplamı. |
| **Toplam arayüz** | Açık veya kapalı kaç arayüz olduğu. |

Sayılar, tablo ve hızlar her 5 saniyede kendiliğinden yenilenir. Form, pencere veya onay açıkken yenileme durur; böylece imlecinizin altında bir şey kaymaz.

Kartın üstündeki sarı bir şerit, kota uygulamasının veya sunucu motorunun başka bir parçasının bu makinede çalışmadığını söyler, örneğin *"Kota uygulaması etkin değil. Sınırlar kaydediliyor ama uygulanmıyor."*. Neden giderilene kadar sınırlar saklanır ama uygulanmaz. Bkz. [Sorun giderme](/tr/help/troubleshooting).

## Araç çubuğu {#the-toolbar}

| Denetim | Ne yapar |
|---------|--------------|
| **Arayüz ekle** | Yeni arayüz için [formu](#the-form) açar. |
| **Genel işlemler** | Tüm arayüzlerde aynı anda işlem menüsü; sonraki tabloya bakın. |
| **Ara** | Yazdıkça tabloyu ada, porta veya protokole göre süzer. |
| *n* seçili + **Sil** | Satırlar işaretlenince gösterilir. × seçimi temizler, **Sil** seçili her arayüzü siler (bkz. [Arayüz silme](#deleting-an-interface)). |

**Genel işlemler:**

| Öğe | Ne yapar |
|------|--------------|
| **Arayüz içe aktar** | **Arayüzü dışa aktar** veya **Tüm arayüzleri dışa aktar**'ın ürettiği JSON'u yapıştırın ya da kaydedildiği dosya için **Dosya seç**'i kullanın; arayüz veya listedeki her biri yeniden oluşturulur: aynı ad, protokol, port, aralık, uç nokta, MTU, DNS, çıkış arayüzü, mod ve OpenVPN için taşıma. 2.6.6 veya öncesinden bir dışa aktarım da içe aktarılır. Yeni anahtarlar yapılır, bu yüzden eski arayüzün yapılandırmaları geçerli olmaz. Panelin reddettiği (örneğin burada o ad veya port alınmış) nedeniyle adlandırılır ve gerisi yine oluşturulur. |
| **Tüm URL'leri dışa aktar** | Her arayüzdeki her müşterinin abonelik bağlantısı, satır başına bir tane, kopyalayabileceğiniz veya **İndir** ile dosya olarak alabileceğiniz bir pencerede. İki arayüzde olan müşteri bir kez listelenir. Kaç tane olursa olsun her müşteri dahildir. |
| **Tüm arayüzleri dışa aktar** | Bu panelde veya başkasında **Arayüz içe aktar** için, her arayüzün ayarları JSON olarak, kopyalamak veya **İndir**mek üzere. Anahtarlar ve müşteriler dahil değildir. |
| **Tüm arayüzlerin trafiğini sıfırla** | Onaydan sonra her arayüzdeki her müşterinin kullanılan trafiğini sıfırlar. Kotalar, bitiş tarihleri ve durumlar değişmez. Trafiği bittiği için durdurulan müşteri hemen yeniden bağlanır. |

## Tablo {#the-table}

| Sütun | Ne gösterir |
|--------|---------------|
| ☐ | Seçmek için işaretleyin. Başlıktaki kutu her satırı seçer. |
| **ID** | Arayüzün numarası. Sıralanabilir. |
| **Menü** | ✎ düzenleme formunu, ⋮ [satır menüsünü](#the-row-menu) açar. |
| **Etkin** | Bir anahtar. Kapalı, bu arayüzün her müşterisini hiçbir şeyi silmeden çekirdekten çıkarır: yeniden açılana kadar cihazları onun üzerinden bağlanamaz. Sunucu onaylayana kadar anahtar dönen bir simge gösterir; sunucu reddederse geri döner ve nedenini söyler. |
| **Etiket** | Arayüzün adı. Sıralanabilir. |
| **Düğüm** | Yalnızca [düğümler](/tr/panel/nodes) varken gösterilir. Bu sunucu için *Yerel panel*, aksi halde düğümün adı; düğüm yanıt verirken mavi, vermezken kırmızı. Sıralanabilir. |
| **Port** | Dinlediği port. Sıralanabilir. |
| **Protokol** | Protokol, taşıması (`UDP`, `TCP` veya OpenConnect için ikisi) ve o mod açıksa **AmneziaWG**. Proxy girişi kendi protokolüyle (`vless`, `vmess`, `trojan`, `shadowsocks`, `hysteria2`, `tuic`, `anytls`, `shadowtls`, `masque`) `TCP` veya `UDP` ile adlandırılır; Xray olan taşımasını ve güvenliğini gösterir, örneğin `TCP · reality`. 3x-ui veya Pasarguard düğümündeki giriş kendi türünü gösterir, örneğin ağı ve güvenliğiyle `vless`. Sıralanabilir. |
| **Müşteriler** | Rozetler: 👥 üzerindeki her müşteri, yeşil etkin, gri kapatılmış, kırmızı trafiği veya süresi bitmiş, mavi şu anda çevrimiçi. Cihazlarından biri çevrimiçi penceresi içinde sunucuyla konuşmuşsa müşteri çevrimiçi sayılır (*Motor → Çevrimiçi penceresi*, değiştirilmedikçe 3 dakika). Toplama göre sıralanabilir. |
| **Trafik** | *Bu* arayüzden geçen, kendi sayaçlarından; yukarı ↑ ve aşağı ↓ için üzerine gelin. İki arayüzdeki müşteri tek kota harcar ama her arayüz yalnızca kendi baytlarıyla yüklenir, bu sunucuda ve düğümlerde de. Sınır sütunu, [kendi tavanı](/tr/panel/proxies#allowance-and-lifetime) olan proxy girişinde de her zaman ∞ yazar. Sıralanabilir. |
| **Hız** | Bu arayüzdeki müşterilerin şu anda aktardığı, saniyede ↑ yukarı / ↓ aşağı, son birkaç toplamanın ortalaması. Hiçbir şey akmazken "—". Düğümdeki arayüz için o düğümün raporlarından, yaklaşık 20 saniyede bir gelir. Sıralanabilir. |
| **Süre** | Tabloda her zaman ∞. VPN tünellerinin süresi dolmaz; proxy girişinin formunda gösterilen bir [bitişi](/tr/panel/proxies#allowance-and-lifetime) olabilir. |

Tablo *Ayarlar → Sayfalama boyutu*'na göre sayfalanır; 0 her şeyi tek sayfada gösterir.

### Telefonda {#on-a-phone}

Tablo bir kart listesine dönüşür. Her kart ID'yi, adı, anahtarı ve ⋮'yi gösterir. Protokolü, portu, müşteri rozetlerini, trafiği ve bir şey akarken hızı açmak için karta veya ⓘ'ye dokunun. Üstteki **Tümünü seç** her kartı seçer.

## Satır menüsü {#the-row-menu}

| Öğe | Ne zaman | Ne yapar |
|------|------|--------------|
| **Tüm URL'leri dışa aktar** | Her zaman | Bu arayüzdeki her müşterinin abonelik bağlantısı, satır başına bir tane, kopyalamak veya indirmek için. |
| **Arayüzü dışa aktar** | Her zaman | Bu arayüzün ayarları JSON olarak, **Arayüz içe aktar** için. |
| **Bu tünelin .ovpn dosyasını indir** | Yalnızca OpenVPN | Bu tüneldeki her müşterinin kullandığı tek `.ovpn` profili. Kişisel anahtar tutmaz: her müşteri kendi kullanıcı adı ve parolasıyla oturum açar; bu yüzden aynı dosya herkese verilebilir ve müşteriyi silmek onu dışarıda bırakmaya yeter. |
| **Trafiği sıfırla** | Her zaman | Bu arayüzde cihazı olan her müşterinin kullanılan trafiğini sıfırlar. Başka arayüzlerde de olan müşterinin tek toplamı vardır, o yüzden bu hepsini temizler. Trafiği bittiği için kesilen hemen yeniden bağlanır. Kotalar ve tarihler değişmez. |
| **Kopyala** | Her zaman | Kendi adı, portu, adres aralığı ve anahtarlarıyla, müşterisiz bir kopya. Protokol, MTU, DNS ve mod kopyalanır; AmneziaWG kopyası yeni bir gizleme profili alır, böylece tek bir engelleme kuralı ikisini birden düşüremez. Form sıradaki boş adı (`wg0` → `wg1`), portu ve aralığı (`10.66.0.0/24` → `10.67.0.0/24`) önerir; serbestçe değiştirin. Bir proxy girişinin kopyası tüm ayarlarını korur, kendi anahtarlarını ve parolalarını üretir. |
| **Yeniden başlat** | Her zaman | Tüneli indirip yeniden kaldırır. Panel başlarken (örneğin portu alınmış veya bir araç eksik olduğu için) kalkmayan tünel için kullanın. Yine kalkmazsa hata nedenini söyler. Üzerindeki müşteriler bir an kopar ve kendiliğinden yeniden bağlanır. |
| **Mevcut müşterileri bağla…** | Her zaman | Henüz bu arayüzde olmayan müşterileri adla arayıp seçin ve onlara ekleyin. Her biri bunun için yeni bir cihaz yapılandırması alır ve abonelik bağlantıları kendiliğinden alır. |
| **Müşterileri şuraya bağla…** | Arayüzde müşteri var | Pencerede seçilen başka bir arayüzü bu arayüzdeki her müşteriye ekler. |
| **Müşterileri şuradan ayır…** | Arayüzde müşteri var | Pencerede seçilen başka bir arayüzü bu arayüzdeki her müşteriden kaldırır. Hiç arayüzü kalmayacak müşteri reddedilip adlandırılır. |
| **Müşterileri gruba ekle…** | Arayüzde müşteri var | Bu arayüzdeki her müşteriyi bir [gruba](/tr/panel/groups) koyar; yeni ad yazın veya var olanı seçin. |
| **Tüm müşterileri çıkar** | Arayüzde müşteri var | Bu arayüzü üzerindeki her müşteriden kaldırır. Diğer arayüzleri kalır. Hiçbiri kalmayacak müşteri reddedilip adlandırılır. Arayüz silinmeden önce bunun yapılması gerekir. |
| **Sil** | Her zaman | Aşağıya bakın. |

## Arayüz silme {#deleting-an-interface}

Silmek arayüzün anahtarlarını yok eder ve geri alınamaz: aynı ayarlarla yeniden yapılan arayüzün yeni anahtarları vardır ve eskisinin hiçbir yapılandırması bağlanmaz.

Müşterili arayüz onlarla birlikte tek adımda kaldırılır. **Tüneli kaldır** penceresi önce ne olacağını söyler:

- Tünel boşken *Üzerinde kimse yok.*
- **Başka sunucusu olan müşteriler** onu korur, yalnızca bunu yitirir.
- **Yalnızca bu tünelde olan müşteriler** adlandırılır (ilk birkaçı, sonra *ve n kişi daha*) ve siz seçersiniz: onları bu panelin başka bir tüneline **Şuraya taşı** ya da silin. Kimse sunucusuz kalmaz.
- Sonra tünelin kendisi silinir ve pencere kapanınca portu boştur.

### Adım adım tünel kaldırma {#removing-a-tunnel-step-by-step}

1. ⋮ satır menüsünü açıp **Sil**'i seçin.
2. Kimlerin etkilendiğini okuyun.
3. Yalnızca bu tünelde müşteriler varsa **Şuraya taşı**'yı seçip tüneli belirleyin, ya da **Bu n müşteriyi sil**'i seçip pencerenin istediği yere tünelin adını yazın.
4. **Tüneli kaldır**'a basın. Panel kaç müşterinin taşındığını veya silindiğini, sonra tünelin kaldırıldığını bildirir.

Taşındıkları tünel bu panelin kendi tünellerinden biri olmalıdır: kaldırılan değil ve bir 3x-ui veya Pasarguard düğümünün girişi değil. Hiç yoksa pencere *Onları taşıyacak başka tünel yok.* der ve yalnızca silme sunulur. Panel çalışırken tekrar denetler, çünkü pencere açıldığından beri tünel değişmiş olabilir.

Birkaç satırı işaretleyip **Sil**'e basmak yalnızca boş tünelleri kaldırır; hâlâ müşterisi olan adlandırılır ve onu aynı adımda taşınacakları veya silinecekleri kendi satırından silmeniz söylenir. Tüneli silmeden boşaltmak için **Tüm müşterileri çıkar** hâlâ satır menüsündedir.

3x-ui veya Pasarguard düğümünün girişi bu yolla kaldırılamaz: o panelindir. O panelde kaldırın veya düğümü kaldırın.

## Form {#the-form}

**Arayüz ekle** ve ✎ aynı formu açar. **Xray** veya **Sing-box** seçmek onu [Proxy protokolleri](/tr/panel/proxies) altında anlatılan sekmeli forma çevirir; aşağıdaki tablo VPN tünelleri içindir. * işaretli alan zorunludur. Sunucunun reddettiği değer kendi alanının altında kırmızı gösterilir.

| Alan | Varsayılan | Ne olduğu | Sınırlar |
|-------|---------|------------|--------|
| **Etkin** | Açık | Kapalı, arayüzü kimseye hizmet vermeden oluşturur veya tutar. | |
| **Sunucu** | Bu sunucu | Yalnızca [düğümler](/tr/panel/nodes) varken gösterilir: hangi sunucu çalıştırır. 3x-ui veya Pasarguard düğümünde form o panelin kendi giriş formuna dönüşür; bkz. [Düğümler](/tr/panel/nodes). | Kapatılmış düğüm reddedilir. Üzerindeki her müşteri açıkta kalacağı için oluşturduktan sonra değişemez. |
| **Protokol** * | WireGuard | WireGuard, OpenVPN, OpenConnect, IKEv2, L2TP/IPsec, PPTP, Xray veya Sing-box; yalnızca sunucuda kurulu olanlar sunulur. Değiştirmek ad, port, aralık ve MTU'yu o protokolün varsayılanlarına döndürür. | Oluşturduktan sonra değişemez. |
| **Arayüz** (ad) * | [protokole göre](#defaults-by-protocol) | Adı; aynı zamanda sunucudaki ağ aygıtının adıdır. | En fazla 15 karakter, boşluk veya eğik çizgi yok; sunucusunda benzersiz. |
| **Uç nokta** * | | Müşterilerin bağlandığı, her yapılandırmaya yazılan ana makine adı veya IP adresi. | En fazla 253 karakter. Ana makine adı veya IP; IPv6 adresi köşeli parantezde, `[2001:db8::1]`. |
| **Port** * | [protokole göre](#defaults-by-protocol) | Dinlediği port. | 1 ile 65535. Bu sunucuda bir şey zaten dinliyorsa reddedilir, doğru taşımaya göre denetlenir. Düğümdeki tünel için denetlenmez. |
| **Taşıma** | UDP | **OpenVPN:** **UDP** daha hızlıdır; **TCP** UDP'yi engelleyen ağlardan geçer ve 443'te sıradan bir HTTPS bağlantısına benzer. **Standart WireGuard:** **UDP** olduğu gibi WireGuard'dır; veil, anchor, mirror, drift, relay, mold ve bare yanına [gizli taşıma yöntemi](#stealth-transports-wireguard) ekler. | AmneziaWG her zaman UDP'dir. |
| **Alt ağ** * | [protokole göre](#defaults-by-protocol) | Müşteri adreslerinin geldiği aralık. /16 yaklaşık 65.000 cihaz tutar, boşalan adresler yeniden kullanılır. | IPv4, /10 (yaklaşık 4 milyon) ile /30. Aynı sunucudaki başka arayüzle veya orada başka bir programın kullandığı ağla (Docker, başka VPN, sunucunun kendi ağı) çakışamaz. |
| **MTU** | [protokole göre](#defaults-by-protocol) | En büyük paket. Bkz. [MTU'yu boyutlandırma](#sizing-the-mtu). | WireGuard ve OpenVPN 576 ile 9000; L2TP, PPTP ve IKEv2 576 ile 1500; OpenConnect 1200 ile 1460. |
| **DNS** | `1.1.1.1` | Müşterilere verilen DNS sunucuları. | Virgülle ayrılmış bir veya daha fazla IP adresi. |
| **Çıkış arayüzü** | `eth0` | Müşteri trafiğinin internete çıktığı sunucu ağ kartı. | Aygıt adı, en fazla 15 karakter. |
| **Mod** | Standart | Yalnızca WireGuard. **AmneziaWG** el sıkışmayı doldurup gizler, böylece filtreye WireGuard gibi görünmez; gizleme değerleri sizin için üretilir (bkz. [aşağıda](#amneziawg-obfuscation)). Müşteriler AmneziaWG uygulaması ister (bkz. [İstemci uygulamaları](/tr/guide/client-apps)). | Sunucuda AmneziaWG kurulu olmalı. |
| **Ön paylaşımlı anahtar (IPsec)** | Üretilir | Yalnızca L2TP/IPsec. Her cihaz kendi kullanıcı adı ve parolasının yanına yazar. | 1 ile 64 yazdırılabilir karakter; boşluk, tırnak, `#` veya ters eğik çizgi yok; 8 karakterin altındaki anahtar **Zayıf** işaretlenir. Boş bırakılırsa güçlü anahtar üretilir. Bazı yönlendiriciler en fazla 32 karakter alır (örneğin TP-Link Archer AX23'ün VPN istemcisi). Sonradan değiştirmek her cihazın yeni anahtara ihtiyaç duyması ve tüneldeki her oturumun bitmesi demektir. |

### Protokole göre varsayılanlar {#defaults-by-protocol}

Protokol seçmek bunları doldurur. Bir değer başka tünelce alınmışsa form sıradaki boşunu önerir (`wg0` → `wg1`, `10.66.0.0/16` → `10.67.0.0/16`, sıradaki boş port).

| Protokol | Ad | Port | Alt ağ | MTU |
|---|---|---|---|---|
| WireGuard / AmneziaWG | `wg0` | UDP 51820 | `10.66.0.0/16` | 1420; AmneziaWG sunucuya göre ayarlanır |
| OpenVPN | `ovpn0` | 1194 | `10.8.0.0/16` | 1500 |
| OpenConnect | `oc0` | 443 | `10.81.0.0/16` | 1400 |
| IKEv2 | `ike0` | UDP 500 ve 4500 | `10.79.0.0/16` | 1400 |
| L2TP/IPsec | `l2tp0` | UDP 1701 | `10.77.0.0/16` | 1400 |
| PPTP | `pptp0` | TCP 1723 | `10.78.0.0/16` | 1400 |
| Xray | `xray0` | 443 | panel seçer | 1420 |
| Hysteria2 / TUIC | `hy0` / `tuic0` | UDP 443 | panel seçer | 1420 |
| AnyTLS / ShadowTLS | `anytls0` / `stls0` | TCP 443 | panel seçer | 1420 |
| MASQUE | `masque0` | UDP 443 | `10.95.0.0/16` | 1280 |

**DNS** varsayılan `1.1.1.1`, **Çıkış arayüzü** `eth0`'dır. Alt ağ en fazla /10 olur; OpenConnect, IKEv2, L2TP veya PPTP tünelinin alt ağı ayrıca IPv4 ve /30 veya daha büyük olmalıdır.

## MTU'yu boyutlandırma {#sizing-the-mtu}

Müşterinin gönderdiği her paket, internetten geçmeden önce tünelin kendi başlıklarıyla sarılır. Sarılmış paket yolun taşıyabildiğinden büyükse bölünür veya düşürülür ve belirtisi tuhaftır: başlayıp takılan sayfalar, bağlanıp hiç yüklenmeyen uygulamalar, duran büyük indirmeler, sohbet mesajı gibi küçük şeyler ise çalışmaya devam eder.

Kural: **tünel MTU'su = yolun taşıdığı − tünelin ek yükü.** Çoğu internet hattı 1500 bayt taşır. WireGuard IPv4 üzerinde 60, IPv6 üzerinde 80 bayt ekler; varsayılanının 1420 olmasının nedeni budur: 1500 baytlık hatta iki durumda da sığar. PPP tabanlı tüneller (L2TP/IPsec, PPTP) ve IKEv2 daha çok başlık, OpenConnect de DTLS ekler; bu yüzden 1400'den başlarlar.

MTU'yu şu durumlarda düşürün:

- **bazı siteler bazı müşterilerde takılıyorsa**, genellikle mobil veri, PPPoE ev interneti veya başka bir VPN arkasında. 1380, sonra 1280 deneyin. 1280 IPv6'nın izin verdiği en küçüktür ve neredeyse her yerde çalışır;
- **sunucunun kendi hattı 1500'den az taşıyorsa**, bazı bulut ağlarının yaptığı gibi (1450 veya 1400): ek yükü o sayıdan çıkarın. Bu sunucuda AmneziaWG için panel bunu sizin yerinize yapar;
- **tünel başka bir tünelin içinde çalışıyorsa**: iki ek yükü de çıkarın.

Bir yolu ölçmek için müşterinin ağındaki bir bilgisayardan Linux'ta `ping -M do -s 1472 SERVER-IP` veya Windows'ta `ping -f -l 1472 SERVER-IP` çalıştırın ve ping geçene kadar sayıyı düşürün. Geçen en büyük boyut artı 28, yolun taşıdığıdır.

Kusursuz olması gerekmez: tünelden geçen her TCP bağlantısının MSS'si tünelin MTU'suna kırpılır (bkz. [Motor](/tr/panel/engine#servers)); böylece web trafiğinin çoğu kendiliğinden uyum sağlar. WireGuard tüneli ayrıca [Gelişmiş (WireGuard)](#advanced-wireguard) altındaki **İstemci MTU** ile cihazlara farklı bir değer verebilir. MTU değiştirmek yerinde uygulanır ve kimseyi koparmaz.

Her protokolün kendi ayarları aşağıdadır.

### Gizli taşıma yöntemleri (WireGuard) {#stealth-transports-wireguard}

WireGuard'ın kendisinin engellendiği yerde standart bir WireGuard tüneli gizli taşıma yöntemi taşıyabilir. Düz WireGuard her stok uygulama için tünelin portunda kalır ve verilmiş her `.conf` çalışmaya devam eder. Yanında bir ağ geçidi **aynı tüneli** bir filtrenin VPN saymadığı biçimde taşır ve bir cihazın sırrını kanıtlayamayan kimseye yanıt vermez. Yalnızca W-UI'nin kendi uygulaması ([Android ve Windows](/tr/guide/client-apps#the-w-ui-app)) onları konuşur; aboneliğin profilinden `?format=wui` ile okur, müşteri hiçbir şey değiştirmez.

| Taşıma yöntemi | Ağın gördüğü | Önünde | Portu |
|---|---|---|---|
| **veil** | WireGuard'dan hiçbir şey göstermeyen UDP paketleri: sabit bayt, boyut veya ritim yok | hiçbir şey | kendi UDP portu, güvenlik duvarında açılır |
| **anchor** | kendi TLS'i olan bir web sunucusu, içinde WebSocket | hiçbir şey; alan adı gerekmez | kendi TCP portu (443 en çok web sunucusuna benzer), açılır |
| **mirror** | gerçek bir sitenin TLS'i: cihazın kanıtı TLS 1.3 hello içinde gizlenir, diğer herkes ödünç siteye aktarılıp onun gerçek sertifikasını alır | hiçbir şey | kendi TCP portu, açılır |
| **drift** | sitenize bir ziyaret: WebSocket | TLS'i sonlandıran web sunucunuz (nginx) veya CDN | ağ geçidinin portu, ön sunucu başka yerde değilse yalnızca 127.0.0.1'de |
| **relay** | sitenize bir ziyaret: WebSocket taşımayan CDN için, teker teker sıradan POST istekleri | web sunucunuz veya CDN | drift gibi |
| **mold** | seçtiğiniz biçimde HTTP: `get-poll`, `put-poll`, `get-stream` veya `post-stream` (SSE) | web sunucunuz veya CDN | drift gibi |
| **bare** | TLS'i kendisi kesen ağ için düz HTTP üzerinde WebSocket; oturum yine uçtan uca mühürlüdür | HTTP üzerinden web sunucunuz | drift gibi |

Formun her biri için istedikleri:

- **veil:** yalnızca veil portu. Panel her WireGuard cihazına anahtarlarıyla birlikte kendi taşıma sırrını verir, anahtarlar döndürülünce yenisini.
- **drift, relay, mold, bare:** ön sunucunun adı ve portu (cihazların bağlandığı), ön sunucunun ağ geçidine gönderdiği **yol** (boşsa üretilir; web sunucunuzun ayarı için kaydedildikten sonra gösterilir), hiçbir şey kanıtlamayanların olduğu gibi devredildiği **yem site** ve ziyaretçiyi kendi başlığıyla adlandırmaya güvenilen ön sunucular. mold ayrıca **istek biçimini** alır. bare'in tokenı panelin ürettiği adda bir çerezde yol alır ve yanıtları ağı açıkta geçtiği için size ait bir site ister.
- **anchor:** cihazların bağlandığı sunucu adı veya adresi, yabancıların bayt bayt devredildiği kendi siteniz (bir `http://` adresi) ve sertifika: tünelin kendisininki (bir kez üretilip korunan ECDSA anahtarı, böylece cihaz profillerindeki pin hiç değişmez, süresi dolmadan yenilenir) veya panelin kendi sunucusunda cihazların tarayıcı gibi denetlediği **Panelin sertifikasını kullan**. **Yem siteye PROXY protokolü**, bunu bekleyecek şekilde kurulmuş site için ziyaretçiyi adlandıran PROXY v2 başlığı ekler.
- **mirror:** **ödünç site**, `www.wikipedia.org:443` gibi gerçek bir sitenin `host:port` değeri. Ağdan ulaşılması olağan ve engellenmemiş yoğun bir site seçin.

Taşımanın kendi anahtarını panel üretir, öncekisi hâlâ kabul edilirken bir zamanlamayla döndürür, API asla göstermez ve uzak düğüme tünelle verir. Her taşıma yöntemi test vektörleriyle [Gizli taşıma yöntemleri](/tr/reference/stealth) sayfasında belirtilmiştir. Paylaşım raporu herhangi birinin arkasındaki her cihazı kendi adresinde görür.

### Gelişmiş (WireGuard) {#advanced-wireguard}

Bir WireGuard veya AmneziaWG tünelinin formundaki **Gelişmiş (WireGuard)** bölümü, üzerindeki her cihazın devraldığı varsayılanları belirler. Boş, cihazların hep sahip olduğunu korur.

| Alan | Ne olduğu |
|---|---|
| **Kalıcı keepalive** | Her cihaza yazılan keepalive paketleri arasındaki saniye. Boş 25'tir. |
| **İstemci AllowedIPs** | Her cihazın tünele neyi yönlendirdiği. Boş her şeyi gönderir: `0.0.0.0/0, ::/0`. |
| **İstemci MTU** | Arayüzünkinden ayrı olarak cihaz dosyalarına yazılan MTU. Boş arayüz MTU'sunu devralır. |
| **PostUp** | Tünel ilk kalktığında sunucunun çalıştırdığı kabuk komutları, satır başına bir tane; `%i` arayüzün adıdır. Panel dışında tuttuğunuz NAT, iletim veya yönlendirme için. |
| **PostDown** | Tünel kaldırılınca çalışan komutlar, genellikle PostUp'ı geri alanlar. |

### L2TP/IPsec ve PPTP {#l2tp-ipsec-and-pptp}

L2TP/IPsec tüneli Windows, macOS, iPhone ve birçok yönlendiriciye gömülü VPN'dir. Cihazlar kendi kullanıcı adı ve parolası artı tünelin ön paylaşımlı anahtarıyla oturum açar. PPTP tüneli başka bir şeyi olmayan yönlendiriciler ve modemler içindir. 128 bit MPPE'li MS-CHAPv2 ister ve şifrelemesiz cihazı reddeder.

**IPsec'siz yönlendiricileri de kabul et** (yalnızca L2TP, varsayılan kapalı), L2TP istemcisinde hiç IPsec olmayan yönlendirici ve modemleri içeri alır; örneğin Irancell TF-i60 ve GP-2101, Huawei 4G/5G, TP-Link, D-Link, Tenda, Xiaomi, ASUS ve OpenWrt. Telefonlar ve bilgisayarlar her iki durumda da IPsec kullanır ve tünel parolası isteyen modeme ön paylaşımlı anahtar verilir. Form bu oturumların şifresiz olduğu ve oturum açmalarının bir kayıttan kırılabileceği konusunda uyarır; anahtarı değiştirmek tüneli yeniden başlatır. Müşteri sayfaları cihazları **IPsec ile (şifreli)** ve **IPsec olmadan (şifresiz)** altında listeler.

Form PPTP konusunda uyarır ve uyarı geçerlidir: PPTP'nin şifrelemesi yıllardır kırıktır ve bir oturum kaydı okunabilir. Yalnızca daha iyisi olmayan cihaza sunun; cihazın varsa WireGuard, OpenVPN veya L2TP/IPsec'i tercih edin.

Yerleşik istemciler sabit portlar kullandığından sunucu bu türlerin her birinden tek tünel taşır. Panel ikisini de kendi ajanıyla çalıştırır: L2TP için strongSwan ve `xl2tpd`, PPTP için `pppd`'li panelin kendi PPTP sunucusu; tünel yapılınca başlar, gidince durur.

### OpenConnect (Cisco AnyConnect) {#openconnect-cisco-anyconnect}

OpenConnect tüneli, Cisco Secure Client'ın (eskiden AnyConnect) ve Linux ile OpenWrt'deki `openconnect` istemcisinin aradığı şeydir. TCP üzerinde TLS içinde bir VPN'dir; cihaz içeri girince aynı porttan UDP üzerinde daha hızlı olan DTLS de vardır. Varsayılan 443'tür, orada herhangi bir web sitesi gibi görünür; boş her port çalışır. Sunucu bu sunucuda veya 3.0 ve üstünü çalıştıran bir düğümde bir tane taşır.

- **Oturum açma:** OpenVPN ve L2TP'deki gibi cihaz başına kullanıcı adı ve parola. Sunucu her oturumu panelin ajanıyla denetler. Ajan her cihazın parolasını ve adresini bilir ve yenisini içeri almadan cihazın diğer oturumunu bitirir; böylece tek oturum bilgisiyle ikinci cihaz bağlantıyı devralır. Kesilmiş cihaz eski oturumuyla da dönemez.
- **DTLS:** varsayılan açık. Kapalıysa her şey TCP üzerinde TLS ile gider.
- **Kamuflaj:** varsayılan açık. Sırrı 8 ile 64 harf ve rakamdır; boşsa biri üretilir. Adres sırrını taşımadıkça sunucu sıradan bir web sitesi gibi yanıt verir; yoklayan bir tarayıcı veya filtre engellenecek bir şey görmez. Müşteriler adresi üzerinde `/?secret` ile arar ve sayfaları tümünü verir. ocserv 1.2 veya üstü gerekir (Ubuntu 24.04, Debian 13). Daha eskisinde tünel kamuflajsız çalışır ve panel bunu günlüğüne yazar.
- **Sertifika:** **Panelin sertifikasını kullan** ile, panelin adresi için sertifikası olan tünel onu kullanır ve cihazlar olduğu gibi güvenir. Aksi halde tünel kendisininkini yapar ve yeniler. O durumda Cisco Secure Client'a onu kabul etmesi söylenmelidir (*Block Untrusted Servers* kapalı) ve müşteri sayfası nasıl yapılacağını söyler.

Kurulum betiği ocserv'i kurar; eksikse ilk tünel yapılınca panel kurar. Panelin ajanı onu kendi dosyalarıyla çalıştırır ve panel güncellemelerinde çalışır bırakır.

### AmneziaWG gizlemesi {#amneziawg-obfuscation}

AmneziaWG seçmek, formda zaten doldurulmuş gizleme değerlerini açar. Panel onları tünelin bulunduğu sunucu için üretir: AmneziaWG'nin denetlediği gibi geçerli, tünelin MTU'suna uygun ve o sunucudaki diğer her AmneziaWG tünelinden farklı (ortak tanımlayıcı, ortak el sıkışma dolgusu yok ve tür kaldıkça el sıkışmadan önce farklı bir paket). Yoğun tünele az mal olacak kadar küçük tutulurlar: en fazla 250 baytlık birkaç çöp paket ve en fazla 20 veri dolgusu. Oluşturmadan önce veya sonra **Düzenle** ile herhangi birini değiştirin.

Sunucuya da uyarlanırlar. Bu sunucuda panel internete çıkış yolunun taşıdığını (varsayılan rotanın çıktığı aygıtın MTU'su) okur ve tünelin MTU'sunu WireGuard'ın 1420'sinin 1500 baytlık hatta sığması gibi ona sığacak şekilde ayarlar; form sayıyı MTU alanının altında söyler. 1450 veya 1400 taşıyan bir bulut ağında tünel daha küçük MTU alır, böylece dolgu dahil hiçbir paket yolda bölünmez. Kendi MTU'nuzu yazarsanız değerler ona göre ayarlanır. Düğümün hattı 1500 sayılır.

**Profil nasıl ayarlanır** iki moddadır:

- **Otomatik:** panel her değeri bu sunucuya uygun olarak doldurur, boş bırakılmaz (beş I yuvası ve bir başlık koruma anahtarı dahil). Bir güç seçin: daha hafif, her AmneziaWG uygulamasının okuduğu ve zayıf sunucuda kolay **AmneziaWG 2**; veya daha güçlü, tanımlayıcı aralıkları ve her el sıkışmadan önce kılıklı bir paketi olan, güncel AmneziaWG ve AmneziaVPN uygulamalarının okuduğu **AmneziaWG 3**. AmneziaWG 3 için fazla eski sunucu AmneziaWG 2 alır ve form bunu söyler. 3.0 öncesi W-UI çalıştıran düğüm her zaman AmneziaWG 2 alır.
- **Elle:** her alanı siz yazarsınız. Her biri yine AmneziaWG kurallarına karşı denetlenir; AmneziaWG 2 seçmek onda olmayan alanları atar, böylece kaydedilen gerçek bir AmneziaWG 2 profilidir.

Değerler:

- **Jc, Jmin, Jmax:** her el sıkışmadan önce gönderilen çöp paketler.
- **S1'den S4'e:** her mesaj türündeki dolgu. S2, S1 + 56 olmamalı ve S4 hatta sığmalı: 1500 baytlık hatta en fazla 1440 eksi MTU.
- **H1'den H4'e:** her mesaj türünün işaretlendiği değer, 4'ün üstünde. İkinci bir değer vererek aralık yapın (AmneziaWG 2.0); her paket ondan kendi değerini taşır. Dördü çakışmamalı.
- **HeaderProtectionKey:** AmneziaWG 3 başlık koruması, base64 anahtar. S1 ile S4 en az 12 olmalıdır.
- **I1'den I5'e:** her el sıkışmadan önce başka protokole benzemek için gönderilen paketler. Hazır birini (QUIC, DNS sorgusu, STUN) seçin veya hem çekirdek modülünün hem telefon uygulamalarının okuduğu `<b 0x…>`, `<r N>`, `<rc N>`, `<rd N>` ve `<t>` etiketlerinden kendinizinkini yazın.

Her değer AmneziaWG'nin denetlediği gibi denetlenir ve ret alanı adlandırır. **Yeni değerler oluştur** sayıları değiştirir, I1'den I5'e korunur. Her değişiklikten sonra tüneldeki her müşteri dosyasını yeniden almalıdır. Aralıklar ve I1–I5 cihazda AmneziaWG 1.5 veya üstü, düğümde W-UI 3.0 veya üstü gerektirir.

Müşteri sayfası her AmneziaWG dosyasını ayrıca **AmneziaVPN** anahtarı olarak, AmneziaVPN uygulamasına kopyalanacak veya taranacak biçimde sunar. Aynı dosyadır.

Kurulum betiği AmneziaWG çekirdek modülünü çekirdek yükseltmelerinde çalışır tutar. Her yeni çekirdek başlıklarını alır, böylece DKMS çekirdek kurulurken modülü yeniden derler ve bu olmazsa `wui-amnezia-kmod` açılışta derler. Ayrıca `amneziawg-go` da kurulur; modülün derlenemediği çekirdek yine tünelleri taşır.

### IKEv2 {#ikev2}

IKEv2 tüneli Android 12 ve yenisine, iPhone, Mac ve Windows'a gömülü VPN'dir. UDP 500 ve 4500'dedir, verilirse ayrıca kendi portundadır (aşağıya bakın). Sunucu bu sunucuda veya 3.0 ve üstünü çalıştıran düğümde bir tane taşır ve aynı sunucudaki L2TP tüneliyle strongSwan'ı paylaşır. Her oturum tünelin kendi aygıtından geçtiği için hız sınırları diğer tüm tüneller gibi ona da uygulanır.

Cihazın oturum açabileceği yolları seçin; dördü de varsayılan açıktır:

| Yol | Cihazlar | Cihazın gerekeni |
|---|---|---|
| Kullanıcı adı ve parola (MSCHAPv2) | Android, iPhone, Mac, Windows | Oturum bilgisi ve sunucu sertifikasının bir kez kurulması |
| Anahtar (PSK) | Android, iPhone, Mac | Kimlik olarak kullanıcı adı, anahtar olarak parolası |
| Sertifika (RSA) | Android, iPhone, Mac | Kendi `.p12` dosyası |
| EAP içinde sertifika (EAP-TLS) | Android | Kendi `.p12` dosyası |

Panel tünelin sertifika otoritesini ve sunucu sertifikasını yapar, her cihaza kendisininkini verir ve buradaki gibi düğümdeki tünel için de yeniler. Müşteri sayfası sunucunun sertifikasını ve yalnızca cihazın parolasıyla açılan `.p12`'sini sunar.

### Kendi portları: L2TP, PPTP ve IKEv2 {#ports-of-their-own-l2tp-pptp-and-ikev2}

Bu üçünün standart portları vardır: L2TP için IPsec içinde UDP 1701, PPTP için TCP 1723 ve IKEv2 için UDP 500 ve 4500. Windows, iPhone, macOS ve Android'e gömülü VPN'de başka port yazacak yer yoktur; bu yüzden standart port her zaman açık kalır.

Standart olanın engellendiği yerler için tünele yine de kendi portu verilebilir. Panel onu standarda yönlendirir, böylece ikisi de çalışır. Yalnızca port alabilen istemciler kullanır: IKEv2 için strongSwan uygulaması, Linux ve port ayarı olan yönlendiriciler. Port standart değilken form bunu söyler ve müşteri sayfası onu **Port (port ayarı olan uygulamalar)** olarak gösterir. Sunucudaki başka bir tünel o portu alamaz.

### L2TP/IPsec: tek adresin arkasında iki cihaz {#l2tp-ipsec-two-devices-behind-one-address}

L2TP/IPsec, sunucuya aynı anda aynı genel adresten ulaşan iki cihazı taşıyamaz; örneğin tek ev Wi-Fi'sinde veya tek mobil operatörün ortak adresinde iki telefon. İkisi de aynı portta taşıma modunda IPsec çalıştırır ve Linux çekirdeği onları ayıramaz, bu yüzden yalnızca biri çalışır. Bu yalnızca bu panel için değil her Linux L2TP sunucusu için geçerlidir. Önemli olduğu yerde o müşterilere böyle bir sınırı olmayan IKEv2, WireGuard veya OpenConnect verin.

### Sunucunun güvenlik duvarı {#the-server-s-firewall}

ufw veya firewalld açıkken, panelin kendi kuralları ne derse desin tünelin portu orada düşürülür. Bu yüzden panel her tünelin portlarını geçirir: tünellerdeki her değişiklik `wui-firewall.service` için yazılır; o da yeni olanı açar ve daha önce açtığı, artık hiçbir tünelin kullanmadığını kapatır. Daha önce orada olan sizin kuralınız asla kapatılmaz. İkisi de kapalıyken hiçbir şey değişmez. PPTP'nin GRE'si ve IPsec'in ESP'si de geçirilir. [Proxy girişlerinin](/tr/panel/proxies#what-every-proxy-inbound-shares) portlarına da aynı şekilde izin verilir. VPN tüneli müşterilerinin internete gönderdiklerine, ki ufw bunu varsayılan olarak düşürür, ve panel DNS'ine sorularına da izin verilir.

### Arayüzü sonradan değiştirme {#changing-an-interface-later}

Protokol ve sunucu dışındaki her şey oluşturduktan sonra değiştirilebilir.

- **Uç nokta, DNS, MTU ve çıkış arayüzü** yerinde uygulanır ve kimseyi koparmaz. Müşterilerin abonelik bağlantıları yeni değerleri taşır; bir uygulamaya aktarılmış yapılandırma yeniden çekilene kadar eskilerini korur.
- **Eklenen, değiştirilen veya kaldırılan gizli taşıma yöntemi** düz WireGuard'ı ve her müşterinin `.conf`'unu olduğu gibi bırakır; W-UI uygulaması değişikliği abonelikten alır.
- **Ad, port, alt ağ, mod ve OpenVPN'in taşıması** tüneli indirip yeniymiş gibi kaldırır. Üzerindeki her müşteri yapılandırmasını yeniden almalıdır. Abonelik bağlantısı yenisini zaten taşır; bağlantıyı kullanan müşteri yalnızca yenilemelidir.
- **Yeni alt ağ** her cihaza yeni adres de verir ve üzerindeki cihazlar için fazla küçükse reddedilir.

## Bilmekte fayda var {#good-to-know}

- **Birkaç arayüz, tek müşteri.** WireGuard ve OpenVPN'deki müşteri her biri için bir yapılandırma alır ve ikisinde tek kota ve tek kullanıcı sayısı harcar.
- **Yedek olarak ikinci arayüz.** AmneziaWG kopyası, TCP 443 üzerinde OpenVPN veya 443'te OpenConnect, düz WireGuard'ın filtrelendiği yerde müşterileri bağlı tutar.
- **İkinci tünel yerine gizli taşıma yöntemi.** W-UI uygulamasını kullanan müşterilerde, zaten sahip oldukları tüneldeki bir taşıma ikinci adres, dosya veya kota olmadan aynı işi yapar.
- **Düğümlerdeki arayüzler** düğümün kendi paneli tarafından çalıştırılır; bu panel ona arayüzü ve müşterileri gönderir. Bkz. [Düğümler](/tr/panel/nodes).
