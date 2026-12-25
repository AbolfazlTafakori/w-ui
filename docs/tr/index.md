---
layout: home

hero:
  name: W-UI
  text: Güvenli, kararlı erişim için bir VPN paneli — kişisel veya kurumsal
  tagline: Linux sunucuya kurun, web sayfasında tüneller ve müşteriler oluşturun ve her müşteriye bir bağlantı verin. Çekirdek her veri sınırını pakete kadar uygular.
  image:
    src: /logo.png
    alt: W-UI
  actions:
    - theme: brand
      text: Kurulum
      link: /tr/guide/install
    - theme: alt
      text: Panel
      link: /tr/panel/overview
    - theme: alt
      text: GitHub
      link: https://github.com/AbolfazlTafakori/w-ui

features:
  - title: Çekirdeğin uyguladığı sınırlar
    details: Müşterinin trafik kotası, kendi adresi üzerinde bir nftables kota nesnesidir. Onu aşan paket çekirdekte düşürülür ve panel asla veri yolunda değildir.
    link: /tr/reference/how-it-works
    linkText: Nasıl çalışır
  - title: VPN ve proxy protokolleri tek panelde
    details: WireGuard, düz WireGuard'ın engellendiği yerde AmneziaWG; OpenVPN; telefon, bilgisayar ve yönlendiricilerin yerleşik VPN'i için IKEv2, L2TP/IPsec ve PPTP; Cisco uygulaması için OpenConnect; ayrıca VLESS, VMess, Trojan, Shadowsocks, Hysteria2, TUIC, AnyTLS, ShadowTLS ve MASQUE.
    link: /tr/panel/interfaces
    linkText: Arayüzler
  - title: WireGuard'ın engellendiği yerde WireGuard
    details: Yedi gizli taşıma yöntemi (veil, anchor, mirror, drift, relay, mold, bare), W-UI uygulaması için WireGuard tünelini başka bir şeye benzeyen trafiğin içinde taşır.
    link: /tr/reference/stealth
    linkText: Gizli taşıma yöntemleri
  - title: Müşteri başına tek bağlantı
    details: Abonelik bağlantısı kullanım, süre ve her yapılandırmanın olduğu bir sayfa açar; istemci uygulamaları onu okuyup kendiliğinden güncel kalır.
    link: /tr/panel/subscription
    linkText: Abonelik sayfası
  - title: Bu panelden başka sunucular
    details: Diğer W-UI sunucuları ile 3x-ui ve Pasarguard panelleri bunun düğümü olur. Müşteriyi bir kez oluşturup seçtiğiniz sunuculara koyarsınız.
    link: /tr/panel/nodes
    linkText: Düğümler
  - title: Bayiler
    details: Bir sahip, yöneticiler ve sizin belirlediğiniz müşteri, trafik ve süre tavanı içinde satan bayiler.
    link: /tr/panel/operators
    linkText: Bayiler
  - title: İlk dakikadan HTTPS
    details: Kurulum betiği alan adınız veya sunucunun kendi IP adresi için Let's Encrypt sertifikası alır ve kendiliğinden yeniler.
    link: /tr/guide/certificates
    linkText: Sertifikalar
  - title: Telegram ve Bale botları
    details: Müşterinin verisi bitmek üzereyken sizi uyarır, yedek teslim eder ve müşterilerin kendi hesaplarını sormasını sağlar.
    link: /tr/panel/telegram
    linkText: Botlar
  - title: Beş dil
    details: Panel ve her müşterinin abonelik sayfası için İngilizce, Farsça, Çince, Rusça ve Türkçe; botlar İngilizce ve Farsça konuşur.
---

## W-UI nedir {#what-w-ui-is}

W-UI, kendi Linux sunucunuzda VPN servisi işletmek için ücretsiz, açık kaynaklı bir denetim panelidir. Tek komutla kurar, tarayıcıda açar ve oradan tüneller oluşturur, müşteriler yaratır, her müşterinin ne kadar veri ve kaç gün alacağını belirler ve her birine bir bağlantı verirsiniz. Müşteriler telefon veya bilgisayarlarındaki bir uygulamayla ya da zaten içinde olan VPN ile bağlanır. Müşterinin verisi veya süresi bitince sunucu trafiğini kendiliğinden taşımayı bırakır.

Her sayfada karşılaşacağınız birkaç sözcük:

| Terim | Anlamı |
|---|---|
| **Sunucu** | Bir barındırma şirketinden kiraladığınız, genel IP adresli Linux makine (VPS). W-UI üzerinde çalışır. |
| **Tünel** (panelde **arayüz**) | Müşterinin cihazı ile sunucunuz arasında, WireGuard veya OpenVPN gibi bir protokolde, tek portta şifreli bağlantı. |
| **Port** | Sunucudaki numaralı kapı. Her tünel kendi portunda dinler ve sunucunun güvenlik duvarı ondan trafiğe izin vermelidir. |
| **Müşteri** (müşteri) | Erişim sattığınız kişi. Her birinin trafik kotası, süresi, cihaz sayısı ve cihaz başına bir dosyası vardır. |
| **Abonelik bağlantısı** | Müşteri başına özel tek adres. Tarayıcıda açılınca kullanımını gösterir; uygulamaya eklenince her yapılandırmayı getirir. |
| **Bayi** | Sizin belirlediğiniz sınırlar içinde panelinizden satış yapmasına izin verdiğiniz kişi. |
| **Düğüm** | Bu panelin yönettiği başka bir sunucu. |

## Neden başka bir panel? {#why-another-panel}

::: tip W-UI'nin farkı
Çoğu panel bir bayt sayacını bir iki saniyede bir okur ve sayı kotayı geçince müşteriyi keser. İki okuma arasında müşteri tam hızda indirmeye devam eder: 100 Mbit hatta kotanın yaklaşık **25 MB** ötesi, gigabit hatta yaklaşık **250 MB**.

W-UI sınırı `nftables` içinde bir kota nesnesi olarak Linux çekirdeğine verir. Hat hızı ne olursa olsun aşım **tek pakettir**. Bkz. [Sınırlar nasıl uygulanır](/tr/reference/how-it-works).
:::

3x-ui, Pasarguard veya Marzban kullandıysanız düzen tanıdık gelir: arayüzler, müşteriler, ana makineler, giden bağlantılar, yönlendirme, ayar sekmeleri ve sunucuda 0'dan 28'e numaralı `w-ui` menüsü. Fark altta çalışandır: çekirdekte VPN tünelleri, yanlarında kendi motorlarında [proxy protokolleri](/tr/panel/proxies). W-UI yine 3x-ui veya Pasarguard panelini düğüm olarak yönetebilir; bir müşteriye ikisi de satılabilir. Bkz. [Başka bir panelden geliyorsanız](/tr/help/migration).

## Gerekenler {#what-you-need}

- x86-64 (amd64) veya arm64'te Ubuntu 22.04, 24.04 veya 26.04, Debian 12 veya 13, AlmaLinux 9, Rocky Linux 9 veya Fedora 41 çalıştıran bir sunucu.
- SSH üzerinden root erişimi.
- İsteğe bağlı bir alan adı. Yoksa betik sunucunun IP adresi için sertifika alır.

## Tek komutla kurulum {#install-with-one-command}

Sunucuya SSH ile root olarak bağlanıp çalıştırın:

```bash
bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh)
```

Betik elle mi otomatik mi kurulacağını sorar. Otomatik kurulum üç soru (veritabanı, alan adı, sertifika) sorup gerisini yapar: her protokolün paketleri, çekirdek iletimi, çekirdeğin kotaları desteklediğinin denetimi, root'suz bir servis hesabı, bir systemd birimi, sertifika ve `w-ui` komutu. Sonunda panelin adresini, kullanıcı adını ve parolasını yazdırır.

::: info Sonraki adımlar
1. [Kurulum](/tr/guide/install) her soru ve seçeneği anlatır.
2. [Kurulumdan sonra](/tr/guide/after-install) ve [İlk giriş](/tr/guide/first-login) sizi panele sokar.
3. [İlk tünel, ilk müşteri](/tr/guide/first-steps) çalışan bir bağlantıya götürür.
4. Bir şey ters giderse [Sorun giderme](/tr/help/troubleshooting) gördüğünüzden başlar.
:::
