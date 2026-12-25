---
description: "Müşterinin her platformda her tünel türü için hangi uygulamaya ihtiyacı olduğu (WireGuard'dan IKEv2 ve proxy uygulamalarına) ve yapılandırmanın içine nasıl alınacağı."
---

# İstemci uygulamaları {#client-apps}

Bu sayfa müşterinin her platformda her tünel türü için hangi uygulamayı kurduğunu ve verdiğinizi nasıl yüklediğini söyler: QR kodu, dosya veya abonelik bağlantısı. **QR kodu**, uygulamanın telefon kamerasıyla okuduğu kare barkoddur; **abonelik bağlantısı** müşterinin tüm yapılandırmalarını taşıyıp güncel tutan tek adrestir. Müşterinin abonelik sayfasında ayrıca telefon, bilgisayar, yönlendirici ve modem için, iki listeden (cihaz, sonra yapabildiği bağlantı) seçilen adım adım kurulum rehberleri vardır. Bu sayfa genel bakıştır.

## W-UI uygulaması {#the-w-ui-app}

W-UI'nin **Android** ve **Windows** için kendi uygulaması vardır. Müşteri abonelik bağlantısını yapıştırarak veya QR kodunu okutarak bir kez ekler ve sahip olduğu her sunucu ve protokol gelir ve güncel kalır: kullanım, süre ve yeni sunucular kendiliğinden yenilenir.

| Platform | İndirme | Gereksinim |
|----------|----------|-------|
| Android | [`W-UI-x.y.z-arm64.apk`](https://github.com/AbolfazlTafakori/w-ui-app/releases/latest) (çoğu telefon), eski 32 bit telefonlar için `armv7`, emin değilseniz `universal` | Android 8.0 veya yenisi |
| Windows | [`W-UI-x.y.z-windows-setup.exe`](https://github.com/AbolfazlTafakori/w-ui-app/releases/latest) | 64 bit Windows 10 veya 11; VPN servisini kurmak için bir kez yönetici hakkı |

Neyle bağlanır:

| | Android | Windows |
|---|---|---|
| WireGuard, AmneziaWG | ✓ | ✓ |
| OpenVPN | ✓ | ✓ |
| Gizli taşıma yöntemleri (veil, drift, relay, anchor, bare, mold, mirror) | ✓ | ✓ |
| IKEv2, L2TP/IPsec | ✓ | ✓ kullanıcı adı ve parola veya L2TP'nin ön paylaşımlı anahtarı (Windows'un kendi VPN'i) |
| PPTP | — | ✓ (Windows'un kendi VPN'i) |
| OpenConnect | ✓ | — |

İkisi de abonelik olmadan tek bir WireGuard, AmneziaWG veya OpenVPN dosyası alır. İkisinde de: kill switch, bölünmüş tünelleme (Android'de uygulamaya göre; Windows'ta hedefe göre, İran adresleri tek dokunuşluk liste), her sunucunun gerçek gecikme testi, PIN'li uygulama kilidi (Android'de parmak izi de), İngilizce ve Farsça. Her uygulama kendini **Settings → App update**'ten günceller ve kurmadan önce indirmeyi sürümün `SHA256SUMS`'ına karşı denetler. Sürümlerin kaynağı: [w-ui-app](https://github.com/AbolfazlTafakori/w-ui-app).

Gizli taşıma yöntemleri müşteriye yalnızca W-UI uygulamasıyla ulaşır: aşağıdaki diğer uygulamalar düz tüneli taşır.

## WireGuard {#wireguard}

| Platform | Uygulama | İçe aktarma |
|----------|-----|--------|
| Android | [WireGuard](https://play.google.com/store/apps/details?id=com.wireguard.android) | **+** → *Scan from QR code* veya `.conf` ile *Import from file* |
| iOS | [WireGuard](https://apps.apple.com/app/wireguard/id1441195209) | **+** → *Create from QR code* veya *Create from file or archive* |
| Windows | [WireGuard for Windows](https://www.wireguard.com/install/) | *Import tunnel(s) from file* veya *Add empty tunnel* ve metni yapıştırın |
| macOS | App Store'dan WireGuard | *Import tunnel(s) from file* |
| Linux | `wireguard-tools` | `wg-quick up ./customer.conf` |

Dosya, kopyalanacak metin ve QR kodu aynı şeyi taşır: müşterinin özel anahtarı, adresi ve arayüzünüzün açık anahtarı ile uç noktası. **Cihaz başına bir tane** verin, çünkü her cihazın kendi anahtarı vardır.

## AmneziaWG {#amneziawg}

*amnezia* modundaki WireGuard arayüzü düz WireGuard değil AmneziaWG uygulamasını ister. Gizleme parametreleri dosyadadır ve düz uygulama onları anlamaz.

| Platform | Uygulama |
|----------|-----|
| Android | [AmneziaWG](https://play.google.com/store/apps/details?id=org.amnezia.awg) |
| iOS | [AmneziaWG](https://apps.apple.com/app/amneziawg/id6478942365) |
| Windows / macOS / Linux | `.conf`'u içe aktararak [AmneziaVPN](https://amnezia.org/) veya `amneziawg-tools` |

İçe aktarma WireGuard'daki gibidir: QR kodu, dosya veya yapıştırılan metin. Her AmneziaWG dosyası müşteri sayfasında ve panelde ayrıca **AmneziaVPN key** olarak, AmneziaVPN uygulamasının içe aktardığı biçimde bağlantı veya QR kodu halinde sunulur.

## OpenVPN {#openvpn}

| Platform | Uygulama |
|----------|-----|
| Android / iOS | OpenVPN Connect |
| Windows / macOS | OpenVPN Connect veya OpenVPN GUI / Tunnelblick |
| Linux | `openvpn --config customer.ovpn` |

Telefonda müşteri dosyayı abonelik sayfasında cihazın yanındaki ⤓ ile indirir. `.txt` olarak değil `device-1.ovpn` olarak gelir ve doğrudan OpenVPN Connect'te açılır.

Panelin yaptığı `.ovpn` eksiksizdir: CA, `tls-crypt` anahtarı ve sunucu adresi içindedir, tek dokunuşla içe aktarılır. Cihazın **kullanıcı adı ve parolası** da içindedir, sormadan bağlanır. Dosyanın o kısmını okuyamayan çok eski istemci (2.5 öncesi OpenVPN) onları sorar; aynı çift yazılır. Kurulacak müşteri başına sertifika yoktur.

## OpenConnect {#openconnect}

OpenConnect, Cisco Secure Client'ın (AnyConnect) ve `openconnect` istemcisinin aradığıdır: varsayılan 443 portunda TLS içinde bir VPN, geçtiğinde UDP üzerinde DTLS ile.

| Platform | Uygulama |
|----------|-----|
| Windows / macOS / iPhone / Android / ChromeOS | Cisco Secure Client |
| Linux | NetworkManager'ın OpenConnect eklentisi veya `openconnect` |
| Yönlendiriciler | OpenWrt'nin OpenConnect paketi |

Müşteri sunucunun adresini ve oturum bilgisini girer. Oturum bilgisi abonelik sayfasında maskelidir; her kopyala düğmesi değeri yalnızca basılınca çeker.

## IKEv2 {#ikev2}

IKEv2 Android 12 ve sonrası, iPhone, Mac ve Windows'a gömülü VPN'dir; orada uygulama gerekmez. Tünel Android'in dört oturum türünü de sunar: kullanıcı adı ve parola, ön paylaşımlı anahtar, sertifika ve EAP içinde sertifika.

Abonelik sayfası her cihaza adımlarını, sunucunun sertifikasını ve sertifika türleri için cihazın kendi `.p12` dosyasını verir. Standart UDP 500 ve 4500'ün engellendiği yerde, tünele kendi portunu verirseniz strongSwan uygulaması, Linux ve yönlendiriciler onu kullanabilir; yerleşik istemcilere başka port verilemez.

## L2TP/IPsec {#l2tp-ipsec}

L2TP/IPsec Windows, macOS, iPhone ve birçok yönlendiriciye gömülüdür. Müşteri sunucu adresini, kullanıcı adını, parolasını ve tünelin ön paylaşımlı anahtarını girer. Üçü de abonelik sayfasında maskelidir ve basılınca değeri çekip günlüğe yazan düğmeyle kopyalanır.

## PPTP {#pptp}

PPTP başka bir şeyi olmayan yönlendirici ve modemler içindir. 128 bit MPPE'li MS-CHAPv2 ister ve şifrelemesiz cihazı reddeder. Bugünün ölçülerine göre zayıftır ve panel sunulduğu her yerde bunu söyler; yalnızca daha iyisini kullanamayan cihaza verin.

## Proxy uygulamaları ve abonelikler {#proxy-apps-and-subscriptions}

v2rayNG, v2rayN, Hiddify, NekoBox, Streisand ve benzerleri **abonelik bağlantısının** kendisini alır. Uygulamada abonelik olarak ekleyin; panelin ona sunduğu bağlantı listesini okur: bu panelin ve 3x-ui ile Pasarguard düğümlerinin Xray girişleri, Hysteria2, TUIC ve AnyTLS girişleri ve her WireGuard dosyası `wireguard://` bağlantısı olarak. ShadowTLS ve MASQUE dosyalarının bağlantı biçimi yoktur: abonelik sayfasından alın. Bkz. [Bağlantılar ve uygulamalar](/tr/panel/proxies#links-and-apps). OpenVPN profili gibi bağlantı biçimi olmayan dosya abonelik sayfasında kalır.

## Abonelik bağlantıları {#subscription-links}

Tarayıcıda açılınca abonelik bağlantısı her cihaz ve ana makine için yapılandırma, indirme ve QR kodu olan bir sayfadır ([Abonelik sayfası](/tr/panel/subscription)). Abonelik bağlantısı kabul eden uygulamalar Ayarlar → Abonelik'te ayarlanan aralıkta yeniden çeker; sonradan yaptığınız değişiklik yeni dosya olmadan ulaşır.

## Müşteri "bağlanmıyor" derse {#when-a-customer-says-it-does-not-connect}

[Sorun giderme → Müşteri bağlanamıyor](/tr/help/troubleshooting#a-customer-cannot-connect)'a bakın.
