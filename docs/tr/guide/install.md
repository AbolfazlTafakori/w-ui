---
description: "W-UI'yi tek komutla kurun: desteklenen sistemler, kurulum betiğinin her sorusu ve her yanıtın anlamı, her bayrak ve ortam değişkeni, neyin kurulduğu ve ters gidebilecek şeylerin nasıl düzeltileceği."
---

# Kurulum {#install}

Bu sayfa sizi boş bir sunucudan çalışan bir panele götürür. Sunucunun neye ihtiyacı olduğunu, W-UI'yi kuran tek komutu, kurulum betiğinin sorduğu her soruyu ve her yanıtın anlamını, gözetimsiz kurulum bayraklarını ve ortam değişkenlerini, betiğin sunucuya koyduğu her şeyi ve karşılaşabileceğiniz sorunların çözümünü anlatır. Hiç sunucu işletmediyseniz baştan sona okuyun; işlettiyseniz tablolar başvurudur.

## Başlamadan önce {#before-you-start}

Bu sayfanın kullandığı birkaç sözcük:

- **Sunucu** (veya VPS): bir veri merkezinde kiraladığınız ve ağ üzerinden denetlediğiniz bilgisayar. Üzerinde komutları güvenli uzak terminal olan **SSH** ile yazarsınız.
- **root**: Linux sunucusundaki yönetici hesabı. Kurulum betiği root olarak çalışmalıdır.
- **Port**: sunucudaki numaralı kapı. Bağlantı dinleyen her program kendi portunu kullanır, örneğin HTTPS için 443.
- **Tünel**: müşterinin cihazı ile sunucunuz arasındaki şifreli bağlantı. WireGuard, OpenVPN ve diğerleri tünel türleridir.
- **Sertifika** (TLS/SSL): tarayıcının paneli kilit simgesiyle `https://` üzerinden açmasını sağlayan, böylece parolanızı yolda şifreleyen şey.

## Sunucunun ihtiyaçları {#what-the-server-needs}

| | |
|---|---|
| İşletim sistemi | Ubuntu 22.04, 24.04 veya 26.04; Debian 12 veya 13; AlmaLinux 9; Rocky Linux 9; Fedora 41. Her biri her sürüm için CI'da temiz kurulur. |
| Diğer sistemler | Betik `/etc/os-release` okur. Ubuntu, Debian ve onlara benzediğini söyleyen her şey Debian ailesi (apt); Fedora, RHEL, CentOS, AlmaLinux, Rocky, Oracle Linux ve benzerleri RHEL ailesi (dnf) sayılır. Başka her şey `unsupported distribution` ile durur. |
| Mimari | x86-64 (`amd64`) veya arm64 (`aarch64`). Başka her şey `unsupported architecture` ile durur. |
| Çekirdek | Kesin veri sınırları için `nft_quota`, hız sınırları için HTB zamanlayıcısı olan bir çekirdek. Stok Ubuntu, Debian ve çoğu VPS çekirdeğinde ikisi de vardır; betik sınar ve size söyler. |
| Init sistemi | systemd. Onsuz (bazı konteynerler) betik yine biter ama servis dosyasını başlatmadan yazar ve panelin elle nasıl başlatılacağını söyler. |
| Erişim | root ve GitHub ile dağıtımınızın paket aynalarına giden internet erişimi |
| Portlar | Panel portu (TCP), abonelik portu (TCP), sonradan yaptığınız tünel başına bir port ve ücretsiz Let's Encrypt sertifikası istiyorsanız internetten erişilebilen TCP 80 |

::: tip
Boş bir sunucu kullanın. W-UI makineyi nazikçe paylaşır (başka bir şeyin kullandığı portu asla almaz, başka projelerin servislerine ve PostgreSQL rollerine dokunmaz) ama temiz sunucuda çakışacak bir şey yoktur.
:::

## Kurulum betiğini çalıştırma {#run-the-installer}

1. Sunucuya root (veya `sudo` kullanabilen bir kullanıcı) olarak SSH ile bağlanın.
2. Çalıştırın:

   ```bash
   bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh)
   ```

   root değil misiniz? Önce `sudo -i` çalıştırın ya da `curl -fsSL https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh | sudo bash`. Her iki durumda da sorular terminalinizde görünür.
3. Soruları yanıtlayın (aşağıda). Hiçbir şey indirilmeden **önce** hepsi sorulur; son yanıttan sonra çalışmaya bırakabilirsiniz. Tam kurulum birkaç dakika sürer; AmneziaWG derlemek birkaç dakika daha ekleyebilir.
4. Bittiğinde son özeti güvenli bir yere kopyalayın. Bkz. [Kurulumdan sonra](/tr/guide/after-install).

Kurmadan bayrakları görmek için betiği `--help` ile çalıştırın.

## İlk soru: elle mi otomatik mi {#first-question-manual-or-automatic}

```
How do you want to install?
  1) Manual     — you choose the port, the URL path, the administrator, the database,
                  the certificate and what is installed
  2) Automatic  — three questions (database, domain, certificate); everything else is
                  chosen and set up for you, and shown at the end (default)
▸ Choose [2]:
```

Otomatik kurulum için **Enter**'a basın. `--auto` veya `--manual` (ya da `WUI_INSTALL_MODE=auto|manual`) bu soruyu önceden yanıtlar.

### Otomatik kurulum {#automatic-install}

Üç soru sorar ve diğer her şeye sizin yerinize karar verir.

1. **Veritabanı.** SQLite veya PostgreSQL (aşağıdaki [veritabanı sorusu](#the-database)). Varsayılan: SQLite.
2. **Alan adı.** DNS `A` kaydı bu sunucuyu gösteren bir alan adınız varsa yazın; panel onun için Let's Encrypt sertifikası alır (90 gün geçerli, otomatik yenilenir). Betik kaydı hemen denetler. Henüz burayı göstermiyorsa bunu söyler (`<domain> does not point at this server (<address>) yet`) ve **Use it anyway?** diye sorar (varsayılan hayır). Alan adınız yoksa boş bırakın.
3. **Alan adı olmadan:** *Get a free SSL certificate for this server's IP address? (recommended; 6 days, renews itself)* Varsayılan evet. Sunucunun genel adresi bulunamazsa veya hayır derseniz menüden sertifika alana kadar panel düz HTTP sunar (`w-ui` → 20).

Gerisi elle kurulum sorularında Enter'a basıp geçmenin seçeceği gibi seçilir: rastgele boş panel portu, rastgele boş abonelik portu, rastgele 18 karakterlik URL yolu, üretilen 10 karakterlik yönetici adı ile 16 karakterlik parola ve her protokol. Betik sonra ne yapacağını (portlar, veritabanı, yönetici, adres, protokoller) gösterir ve daha fazla soru sormadan çalışır.

Sertifika verilemezse otomatik kurulum sormak yerine atlar. Örneğin sunucudaki başka bir program 80 portunu zaten kullanıyorsa o programa dokunulmaz ve panel düz HTTP ile açılır.

### Elle kurulum {#manual-install}

Her seçimi bu sırayla sorar, sonra yanıtlarınızı geri okur ve **Start the install with these?** diye sorar (varsayılan evet). `n` yanıtlarsanız betik `cancelled — nothing was changed` ile durur.

| # | Soru | Varsayılan (Enter) | Anlamı |
|---|----------|-----------------|---------------|
| 1 | *Choose the panel port yourself?* | hayır: 1024–62000 arasından rastgele boş port | Paneli açtığınız port. Evet derseniz 1 ile 65535 arası bir sayı yazın; başka programın dinlediği port `port N is already served by <program> — pick another` ile reddedilir. Sayı isteminde Enter yine rastgele port verir. |
| 2 | *Choose the subscription port yourself?* | hayır: rastgele boş port | Müşterilerinizin abonelik bağlantılarındaki port. Panel portu olamaz. |
| 3 | *Choose the panel's URL path yourself?* | hayır: rastgele 18 karakterlik yol | Panelin yanıt verdiği gizli yol, `/aBcDeFgHiJkLmNoPqR/` gibi. Dışındaki her şey, giriş sayfası dahil, 404 yanıtlar. Harf, rakam ve `- _ . ~` içeren tek parça; etrafındaki eğik çizgiler atılır, `api` reddedilir, boş ise yol yoktur (betik o zaman herkesin paneli bulabileceği konusunda uyarır). |
| 4 | *Choose the administrator name and password yourself?* | hayır: ikisi de üretilir | Evet ise: *Administrator username* (varsayılan `admin`) ve görünmeden yazılan, en az 8 karakterlik, iki kez yazılan parola. Boş parola üretilir. |
| 5 | Veritabanı | SQLite | [Aşağıya](#the-database) bakın. |
| 6 | Sertifika | 2 (IP adresi) | [Aşağıya](#the-certificate) bakın. |
| 7 | *Install every protocol?* | evet | [Aşağıya](#the-protocols) bakın. |

Her soruda Enter'a basarsanız sonuçla ilgili hiçbir şey tahmin edilemez: rastgele port, rastgele yol, rastgele yönetici, üretilen parola ve sunucunun kendi adresi için sertifika.

::: tip Neden rastgele?
Bilinen portta `admin` gibi bilinen adlı bir panel tarayıcıların ilk denediği şeydir. Rastgele değerler size bir şeye mal olmaz: betik hepsini sonunda yazdırır ve `w-ui settings` yeniden gösterir.
:::

### Veritabanı {#the-database}

```
Database
  1) SQLite      — one file, nothing to install; fine up to a few thousand customers (default)
  2) PostgreSQL  — for a large number of customers; installed and configured here
```

- **SQLite** her şeyi tek dosyada tutar, `/var/lib/wui/wui.db`. Başka bir şey kurulmaz. Binlerce müşteri beklemiyorsanız bunu seçin.
- **PostgreSQL** bir veritabanı sunucusudur. Betik onu dağıtımınızdan kurar (Debian/Ubuntu'da `postgresql`, RHEL ailesinde `postgresql-server`), üretilen 32 karakterlik parolayla bir `wui` rolü ve `wui` veritabanı oluşturur ve bağlantı dizesini `/etc/wui/db.env` içinde (mod 600) saklar. `wui` rolünü yalnızca kendi veritabanına 127.0.0.1 üzerinden alan `pg_hba.conf` satırları ekler; sunucudaki başka hiçbir satır, rol veya veritabanı değişmez.

Kilitlenmezsiniz: her birinin yedeği diğerine geri yüklenir ve menü (`w-ui` → 25) aralarında taşır. Bkz. [Yedekleme ve geri yükleme](/tr/operations/backup-restore).

### Sertifika {#the-certificate}

```
SSL Certificate Setup (RECOMMENDED)
  1) Let's Encrypt for Domain (90-day validity, auto-renews)
  2) Let's Encrypt for IP Address (6-day validity, auto-renews)
  3) Custom SSL Certificate (path to existing files)
  4) Skip SSL (advanced — behind reverse proxy / SSH tunnel only)
Note: options 1 & 2 need port 80 reachable from the internet.
Note: option 4 serves the panel over plain HTTP.
▸ Choose [2]:
```

| Seçim | Takip soruları | Sonuç |
|--------|---------------------|--------|
| **1** Alan adı | *Domain pointing at this server* (boş: sertifika yok, düz HTTP), sonra *Email for expiry notices (optional)* | Alan adı için 90 günlük Let's Encrypt sertifikası. Alan adı bu sunucuya çözümlenmiyorsa **Try anyway?** sorulur (varsayılan hayır). |
| **2** IP adresi | *Is `<address>` the correct incoming public IPv4 address for this server?* (varsayılan evet; değilse yazın), sonra *IPv6 address to include (blank to skip)* | Adres için 6 günlük, otomatik yenilenen Let's Encrypt sertifikası. Alan adı gerekmez. |
| **3** Özel | *Domain the certificate was issued for* (boş: adresi kullan), *Path to the certificate* (tam zincir `.crt` veya `.pem`), *Path to the private key* | Kendi dosyalarınız olduğu yerde kullanılır. Panelin `wui` hesabı onları okuyamıyorsa (`/etc/letsencrypt/live` altındaki anahtar yalnızca root'a açıktır) `/etc/wui/certs/panel.crt` ve `panel.key` içine kopyalanır ve her yenilemeden sonra yeniden kopyalamanız gerekir. |
| **4** Atla | *Bind the panel to 127.0.0.1 only?* (varsayılan hayır) | Düz HTTP. Önde reverse proxy veya SSH tüneli yoksa parolanız şifresiz gider. Birini kullanıyorsanız evet yanıtlayın. |

Hangisini seçerseniz seçin panel tek portta, adresle de alan adıyla da yanıt verir. Ayrıntılar, yenileme ve sonraki değişiklikler: [Sertifikalar](/tr/guide/certificates).

Sertifika istenirken 80 portu kullanımdaysa elle kurulum *Another port for the ACME listener (forward external 80 to it; blank to give up)* diye sorar. Let's Encrypt her zaman 80'e bağlanır, o yüzden dış 80 portunu yazdığınız porta yönlendirmeniz gerekir. Boş yanıt sertifikayı atlar.

### Protokoller {#the-protocols}

```
Protocols
  WireGuard always; besides it OpenVPN, AmneziaWG, L2TP/IPsec, IKEv2, PPTP,
  OpenConnect, and xray with sing-box for the proxy protocols. Each stays off
  until a tunnel uses it.
▸ Install every protocol? [Y/n]:
```

`n` yanıtlarsanız her biri ayrı sorulur (hepsi varsayılan evet): **OpenVPN?**, **AmneziaWG (obfuscated WireGuard; builds a kernel module)?**, **L2TP/IPsec?**, **IKEv2?**, **PPTP?**, **OpenConnect (Cisco AnyConnect compatible)?**, **xray and sing-box (proxy outbounds: VLESS, VMess, Trojan, Shadowsocks...)?** Hayır demek Xray ve Sing-box'un [proxy girişlerini](/tr/panel/proxies) de programsız bırakır.

Atladığınız protokol kaybolmaz: o türün ilk tünelini oluşturduğunuzda panel kurar. Her şeyi kurmak yalnızca disk alanına mal olur, çünkü bir tünel kullanana kadar hiçbir şey çalışmaz.

## Gözetimsiz kurulum: bayraklar ve ortam {#unattended-installs-flags-and-environment}

Terminal yokken (cloud-init, CI, betik) veya `-y` verdiğinizde hiçbir şey sorulmaz: her yanıt bir bayraktan, ortam değişkeninden veya varsayılandan gelir.

| Bayrak | Etkisi |
|------|--------|
| `--auto` / `--manual` | Sorulmadan kurulum modunu seçer |
| `-y`, `--yes` | Hiçbir şey sormaz; bayrakları, ortamı ve varsayılanları kullanır |
| `--port N` | Panel portu (varsayılan rastgele). Gözetimsiz kurulumda kullanımdaki port kurulumu `pass --port with a free one` ile durdurur. |
| `--sub-port N` | Abonelik portu (varsayılan rastgele) |
| `--owner-port N` | Yalnızca sahip için ikinci port. Operatörler panel portundan girer ve sahibin sayfalarını (ayarlar, tüneller, düğümler, yedekler) hiç görmez. Varsayılan yok: herkes için tek port. Panel portundan farklı olmalı. |
| `--db sqlite\|postgres` | Veritabanı (varsayılan `sqlite`) |
| `--path SEG` / `--no-path` | URL yolu veya hiç |
| `--username NAME` / `--password PASS` | Yönetici (varsayılan: ikisi de üretilir) |
| `--domain NAME` | Bu alan adı için Let's Encrypt sertifikası |
| `--ip-cert [ADDR]` | Sunucunun adresi için 6 günlük Let's Encrypt sertifikası; vermezseniz algılanır |
| `--email ADDR` | Let's Encrypt'in süre dolumu bildirimlerini gönderdiği yer |
| `--tls-cert PATH` / `--tls-key PATH` | Zaten sahip olduğunuz sertifika ve anahtarı |
| `--no-tls` | Düz HTTP; yalnızca proxy veya SSH tüneli arkasında |
| `--local-only` | Yalnızca 127.0.0.1'de dinle |
| `--no-amnezia`, `--no-openvpn`, `--no-l2tp`, `--no-ikev2`, `--no-pptp`, `--no-openconnect`, `--no-proxy-cores` | O protokolün paketlerini atla |
| `--local PATH` | Kendi derlediğiniz ikiliyi kur (bu sunucunun mimarisi için Linux programı olmalı) |
| `--from-source` | Gerekirse Go kurup paneli kaynaktan derle |
| `--uninstall` | Servisi, ikiliyi ve birimi kaldır; veritabanını koru |
| `--purge` | Veritabanı dahil her şeyi kaldır (önce son bir kopya `/root` içine kaydedilir) |
| `-h`, `--help` | Bayrakları yazdır |

Ortam değişkenleri aynısını yapar:

| Değişken | Karşılığı |
|----------|---------|
| `WUI_INSTALL_MODE=auto\|manual` | `--auto` / `--manual` |
| `WUI_SUB_PORT`, `WUI_OWNER_PORT` | `--sub-port`, `--owner-port` |
| `WUI_DB_DRIVER=sqlite\|postgres` | `--db` |
| `WUI_ADMIN_USER`, `WUI_ADMIN_PASSWORD` | `--username`, `--password` |
| `WUI_BASE_PATH` | `--path` |
| `WUI_LISTEN_ADDR` | dinleme adresi (`127.0.0.1` `--local-only` demektir) |
| `WUI_DOMAIN`, `WUI_ACME_EMAIL` | `--domain`, `--email` |
| `WUI_SSL_MODE=ip`, `WUI_SERVER_IP`, `WUI_SSL_IPV6` | `--ip-cert`, isteğe bağlı adres ve dahil edilecek IPv6 adresiyle |
| `WUI_TLS_CERT`, `WUI_TLS_KEY` | `--tls-cert`, `--tls-key` |
| `WUI_ENABLE_FAIL2BAN=false` | fail2ban kurulumunu atla |
| `WUI_REPO`, `WUI_BRANCH` | bir fork veya aynadan kur (varsayılan `AbolfazlTafakori/w-ui`, `main`) |

Hiç sertifika seçeneği yoksa gözetimsiz kurulum düz HTTP sunar. Örnek:

```bash
# cloud-init: a certificate for the address, panel on 2053, nothing asked
WUI_SSL_MODE=ip bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh) --port 2053 -y
```

## Betiğin yaptıkları {#what-the-installer-does}

Sorulardan sonra şu adımları çalıştırır, her biri `==> step` olarak yazdırılır:

1. **Temel paketler:** `curl`, `ca-certificates`, `gnupg`, `tar`, `iproute2`, `nftables`, `iptables`, `procps` ve `qrencode` (RHEL ailesinde EPEL'den; eksikse panel yine QR kodlarını kendisi çizer). Önce yarım yapılandırılmış `dpkg`'yi veya önceki bir çalıştırmadan kalan bozuk AmneziaWG PPA'sını onarır.
2. **WireGuard:** `wireguard-tools` (Debian/Ubuntu'da `wireguard` da) ve çekirdek modülünü yükler.
3. **AmneziaWG**, gizlemeli WireGuard: DKMS ile çekirdek modülü (Ubuntu'nun `ppa:amnezia/ppa`'sı veya RHEL ailesinde `amneziavpn/amneziawg` COPR'u), eşleşen çekirdek başlıklarıyla. Modül derlenemediği veya yüklenemediği yerde aynı protokolü kullanıcı alanında çalıştıran `amneziawg-go`'yu derler: biraz yavaş ama çalışır. Ayrıca çekirdek yükseltmesinden sonra açılışta modülü yeniden derleyen `wui-amnezia-kmod.service`'i kurar.
4. `easy-rsa` ile **OpenVPN** ve `/dev/net/tun`'ın var olduğundan emin olur.
5. **L2TP/IPsec** (strongSwan, `xl2tpd`, `ppp`), **IKEv2** (strongSwan ve EAP eklentileri), **PPTP** (`ppp`), **OpenConnect** (`ocserv`): kurulur, sonra durdurulup devre dışı bırakılır; bir tünel kullanana kadar port tutmazlar. Aynı türden zaten çalışan servis sizindir, olduğu gibi bırakılır. UDP 500, 4500 veya 1701'i başka bir şey tutuyorsa size söylenir.
6. **xray** (v26.3.27, XTLS'in GitHub sürümünden) ve **sing-box** (1.14.7, o kaynağın kullanıcı başına istatistikli W-UI derlemesi, W-UI sürümlerinden), her biri SHA-256'sıyla denetlenir. Yalnızca amd64 ve arm64.
7. **Yönlendirme (forwarding):** IPv4 ve IPv6 iletimi açılır, yeniden başlatmadan sağ çıkması için `/etc/sysctl.d/99-wui.conf` içine yazılır.
8. **Uygulama denetimi:** `nft`'nin çalıştığını, çekirdeğin kota nesnelerini (kesin veri sınırları) ve HTB'yi (hız sınırları) desteklediğini doğrular.
9. **Panel:** son sürümün ikilisi `/usr/local/bin/wui`'ye, sürümün `SHA256SUMS`'una karşı denetlenir (uyuşmazlık kurulumu durdurur). `w-ui` menüsü `/usr/local/bin/w-ui`'ye.
10. **Servis hesabı** `wui` (giriş kabuğu yok) ve `/var/lib/wui` (veri), `/etc/wui` (yapılandırma) ve `/var/backups/wui` (yedekler) dizinleri.
11. Seçtiğiniz **veritabanı** ve **sertifika**.
12. **systemd birimleri:** `wui.service`, sertleştirilmiş, yalnızca `CAP_NET_ADMIN` ve `CAP_NET_BIND_SERVICE` ile `wui` olarak çalışır; `wui-update.path` (panelin kendi güncellemelerini kurmasını sağlar); `wui-l2tp.path` (L2TP, PPTP, IKEv2 ve OpenConnect tünelleri varken çalıştırır); `wui-firewall.path` (VPN tünellerinizin portlarını ufw veya firewalld'da açar); `wui-xray-agent.path`, `wui-singbox-agent.path` ve `wui-masque.path` ([proxy girişleri](/tr/panel/proxies#on-the-server) varken çalıştırır); ve Let's Encrypt sertifikası verildiğinde `wui-cert-renew.timer`.
13. **Yönetici** hesabı ve panelin sertifikasıyla kendi portunda açılan **abonelik servisi**; müşterinin bağlantısı ilk dakikadan çalışır.
14. **Güvenlik duvarı:** ufw veya firewalld etkinse panel portu, abonelik portu, sahip portu ve (Let's Encrypt için) TCP 80'e izin verilir. İkisi de etkin değilse portları sağlayıcınızın güvenlik duvarında açmanız hatırlatılır.
15. **Başlatma**, `installer` adlı bir **API tokenı** ve giriş formu için **fail2ban** (`WUI_ENABLE_FAIL2BAN=false` ile atlayın).
16. **Özet.** Satır satır gösterdikleri: [Kurulumdan sonra](/tr/guide/after-install).

## nginx veya başka bir proxy arkasında {#behind-nginx-or-another-proxy}

1. Elle kurulumda sertifika sorusunda **4**'ü seçin ve *Bind the panel to 127.0.0.1 only?* için **evet** yanıtlayın (gözetimsiz: `--no-tls --local-only`).
2. Proxy'yi `http://127.0.0.1:PORT/` adresine yönlendirip TLS'i orada sonlandırın.
3. Panelde proxy'nin adresini **Ayarlar → Genel → Güvenilen proxy CIDR'leri** altına ekleyin ki panel müşterilerin gerçek adreslerini `X-Forwarded-For`'dan okusun.

## Betiği yeniden çalıştırma {#running-the-installer-again}

Zaten panel olan sunucuda betik bir **güncellemedir**. Şunu söyler:

```
A panel is already installed and running on this machine.
This will upgrade it, keeping its port, its path and its data.
```

Hiçbir şey sormaz; portu, yolu, sertifikayı, veritabanını, yöneticiyi ve kurulu protokolleri korur, ikiliyi değiştirip servisi yeniden başlatır. İkinci panel ekleyemez: bir makinedeki iki panel birbirinin güvenlik duvarı kurallarının üzerine yazar; bu yüzden ikincisi başlamayı reddeder. Düğüm başka makinede başka bir paneldir. Bkz. [Güncelleme](/tr/guide/update).

## Sorun giderme {#troubleshooting}

### Secure Boot AmneziaWG modülünü reddediyor {#secure-boot-refuses-the-amneziawg-module}

**Secure Boot** açık makinede (VMware ESXi, Proxmox ve bazı bulutlarda yaygın) çekirdek yalnızca donanım yazılımına kayıtlı bir anahtarla imzalanmış modülleri yükler. DKMS, AmneziaWG modülünü bu makinede yaptığı anahtarla imzalar; modül derlenir ama yüklenemez. Betik şunu yazdırır:

```
! Secure Boot is on, and it refuses the AmneziaWG kernel module:
!   the key DKMS signed it with is not enrolled in this machine's firmware
```

Hiçbir şey kapalı değil: gizlemeli tüneller bu sırada yalnızca daha yavaş olarak `amneziawg-go` üzerinde çalışır. Çekirdek modülünü kullanıp Secure Boot'u açık tutmak için:

1. `mokutil --import /var/lib/shim-signed/mok/MOK.der` çalıştırın (DKMS 3'te anahtar `/var/lib/dkms/mok.pub` olabilir; betik doğru yolu yazdırır) ve tek kullanımlık bir parola seçin.
2. Yeniden başlatın; makinenin konsolunda (ESXi veya Proxmox'ta VM konsolu; SSH yetmez) mavi MOK ekranı çıkar: **Enroll MOK → Continue → Yes →** parola **→ Reboot**.
3. Modül açılışta kendiliğinden yüklenir. Yeniden bir şey çalıştırmak gerekmez.

Ya da donanım yazılımı veya VM ayarlarında Secure Boot'u kapatın. Her açılıştan sonra `wui-amnezia-kmod` olanları `/var/log/wui-amnezia-kmod.log` içine yazar.

### Diğer sorunlar {#other-problems}

| Gördüğünüz | Nedeni | Yapılacak |
|---|---|---|
| `error: run as root` | root değil | `sudo -i`, sonra komutu yeniden çalıştırın |
| `unsupported distribution` / `unsupported architecture` | Sistem desteklenen listede değil | x86-64 veya arm64'te desteklenen bir işletim sistemi kullanın |
| `no headers for kernel …` / `amneziawg failed to build against kernel …` | Çalışan çekirdeğin başlıkları yok ya da çekirdek modül için fazla yeni | Bir şey yapmayın; AmneziaWG `amneziawg-go`'ya düşer. Çekirdek yükseltmesi ve yeniden başlatmadan sonra modül yeniden denenir. |
| `AmneziaWG has no packages for <release> yet` | PPA Ubuntu'nuz için henüz yayımlamıyor | Bir şey yapmayın; kullanıcı alanı AmneziaWG kullanılır. Betik apt'ı bozacak bir PPA asla eklemez. |
| `some package sources could not be refreshed` | Üçüncü taraf apt deposu bozuk | Kurulum dağıtım arşivinden devam eder; listelenen kaynağı sonra düzeltin veya kaldırın |
| `this kernel has no nft_quota support` | Özel, küçültülmüş veya konteyner çekirdeği | Veri sınırları yoklamayla uygulanır; hızlı müşteri aşabilir. Sağlayıcının stok çekirdeğini kullanın. |
| `this kernel has no HTB scheduler` | Aynı | Hız sınırları kaydedilir ama uygulanmaz |
| `/dev/net/tun is missing` | TUN'suz konteyner | Sağlayıcınızda TUN'u açın; `modprobe tun` |
| `port 80 is already served by …` | 80'de başka web sunucusu | Elle kurulum: başka port verip 80'i ona yönlendirin. Ya da o sunucuyu durdurup `w-ui` → 20. |
| `the certificate was not issued` ve ardından Let's Encrypt'in kendi sözleri | Sağlayıcıda 80 kapalı veya DNS burayı göstermiyor | TCP 80'i açın, DNS kaydını düzeltin, sonra `w-ui` → 20 (alan adı: 1, adres: 6). Panel bu sırada düz HTTP'de çalışır. |
| `checksum mismatch` | Bozuk veya oynanmış indirme | Yeniden çalıştırın; sürerse ağınızı veya aynayı kontrol edin |
| `no answer — the terminal closed before the questions were finished` | Sorular sırasında SSH koptu | Yeniden çalıştırın; henüz bir şey kurulmadı |
| `service failed to start — see: journalctl -u wui -n 50 --no-pager` | Panel başlamadı | O komutu çalıştırıp son satırları okuyun |
| `Fail2ban setup did not finish` | fail2ban kurulmadı | Panel çalışır; sonra `w-ui` → 22 ile kurun |

Daha fazlası: [Sorun giderme](/tr/help/troubleshooting).

## Sıradaki {#next}

[Kurulumdan sonra](/tr/guide/after-install) son özeti anlatır; sonra [İlk giriş](/tr/guide/first-login).
