---
description: "w-ui yönetim menüsü: her öğe ve alt öğe, her birinin ne yaptığı ve ne sorduğu ve menüsüz çalıştırabileceğiniz her alt komut."
---

# `w-ui` menüsü {#the-w-ui-menu}

Bu sayfa panelle kurulan yönetim menüsü `w-ui`'yi belgeler: her numaralı öğe ve alt menülerinin her öğesi, her birinin ne yaptığı ve ne sorduğu ve menüsüz tek iş yapan alt komutlar.

## Nedir {#what-it-is}

`w-ui`, tarayıcıda değil sunucunun kendisinde yaptığınız işler için bir kabuk betiğidir, `/usr/local/bin/w-ui`: güncelleme, unutulan parolayı sıfırlama, sertifika alma, güvenlik duvarını açma, günlükleri okuma. SSH üzerinden root olarak çalıştırın:

```bash
w-ui
```

Numaralı menü gösterir; bir numara yazıp Enter'a basın. Bunun yerine tek bir şey yapıp dönmek için `w-ui <subcommand>` çalıştırın; betikler bunu kullanır. Menü numarası numarasına klasik olandır; orada çekirdek olan burada tünellerdir.

```text
  W-UI  ·  WireGuard · OpenVPN · OpenConnect · IKEv2 · L2TP · PPTP   v3.4.4

  ╭──────────────────────────────────────────────────────╮
  │   0  Exit                                            │
  ├──────────────────────────────────────────────────────┤
  │ Install and update                                   │
  │   1  Install                                         │
  │   2  Update                                          │
  │   3  Update to the dev channel (latest commit)       │
  │   4  Update this menu                                │
  │   5  Install an older version                        │
  │   6  Uninstall                                       │
  ├──────────────────────────────────────────────────────┤
  │ Access                                               │
  │   7  Reset username and password                     │
  │   8  Reset the URL path                              │
  │   9  Reset settings                                  │
  │  10  Change the port                                 │
  │  11  Show current settings                           │
  ├──────────────────────────────────────────────────────┤
  │ Service                                              │
  │  12  Start                                           │
  │  13  Stop                                            │
  │  14  Restart                                         │
  │  15  Restart tunnels                                 │
  │  16  Status                                          │
  │  17  Logs                                            │
  │  18  Enable start on boot                            │
  │  19  Disable start on boot                           │
  ├──────────────────────────────────────────────────────┤
  │ Server                                               │
  │  20  SSL certificate                                 │
  │  21  Cloudflare SSL certificate                      │
  │  22  Connection limit                                │
  │  23  Firewall                                        │
  │  24  SSH port forwarding                             │
  │  25  PostgreSQL                                      │
  │  26  Enable BBR                                      │
  │  27  Update geo files                                │
  │  28  Speedtest by Ookla                              │
  ├──────────────────────────────────────────────────────┤
  │ Panel                  ● Running                     │
  │ Start on boot          Yes                           │
  │ WireGuard wg0          udp/443  ● Running            │
  │ OpenVPN OpenVpn        tcp/2053  ● Running           │
  ╰──────────────────────────────────────────────────────╯
```

Kutunun altında: panelin çalışıp çalışmadığı, açılışta başlayıp başlamadığı ve tünel başına protokolü, portu ve durumuyla bir satır.

## Her biri ne yapar {#what-each-one-does}

| # | Yaptığı | Sorduğu |
|---|------|------|
| 1 | kurulum betiğini çalıştırır | — |
| 2 | son sürümü çeker, doğrular, ikiliyi ve bu betiği değiştirip yeniden başlatır. Hiçbir şey sorulmaz; port, yol, sertifika, veritabanı ve yönetici kalır. Sertifikasız panele biri önerilir | onay |
| 3 | aynısı, son commit'in sürekli `dev-latest` derlemesinden | onay |
| 4 | bu betiği kurulu sürüm için yayımlananla değiştirir | onay |
| 5 | adı verilen eski sürümü kurar | sürüm |
| 6 | paneli, verisini ve birimini kaldırır, **veriyi `/root/wui-last-copy-…` içine kopyaladıktan sonra** | onay, varsayılan hayır |
| 7 | yeni kullanıcı adı ve parola (yazılmazsa üretilir) ve iki adımlı doğrulamayı düşürüp düşürmeyeceği | ikisi, 2FA, sonra yeniden başlatılsın mı |
| 8 | yeni rastgele URL yolu | onay |
| 9 | her panel ayarını ortamınkine döndürür; yönetici ve müşteriler kalır | onay, varsayılan hayır |
| 10 | port, sonraki yeniden başlatmada uygulanır | port |
| 11 | dinleme, port, yol, sertifika, veritabanı ve **Access URL**, ve sertifika yoksa IP sertifikası önerisi | — |
| 12–14 | servisi başlat / durdur / yeniden başlat | — |
| 15 | her tünel yapılandırmasından yeniden; panel ayakta kalır | — |
| 16 | `systemctl status wui` | — |
| 17 | hata ayıklama günlüğünü izle veya tüm journal günlüklerini temizle | hangisi |
| 18–19 | açılışta etkinleştir / devre dışı bırak | — |
| 20 | alan adı veya IP için sertifika al, iptal et, zorla yenile, listele, özel yol ayarla | bkz. [Sertifikalar](/tr/guide/certificates) |
| 21 | Cloudflare DNS API'siyle joker sertifika | alan adı, token |
| 22 | giriş formunda fail2ban: kur, engel süresi, tümünün engelini kaldır, engel günlüğü, birini engelle / kaldır, canlı günlük, durum, yeniden başlat, kaldır | hangisi |
| 23 | ufw: kur, listele, aç, sil, etkinleştir, devre dışı bırak, durum | hangisi |
| 24 | paneli 127.0.0.1'e bağla ve ulaşmak için `ssh -L` komutunu yazdır | hangisi |
| 25 | PostgreSQL: sunucuyu ve panel veritabanını kur, veriyi SQLite → PostgreSQL veya geri taşı, durum, başlat, durdur, yeniden başlat, otomatik başlatma, günlük ve Yedekleme ve geri yükleme | hangisi |
| 26 | BBR'ı etkinleştir / devre dışı bırak | hangisi |
| 27 | yönlendirme kurallarının kullandığı ülke listelerini yenile veya birini çek | hangisi |
| 28 | Ookla speedtest'i kur ve çalıştır | — |

## Alt menüler {#the-sub-menus}

Her alt menü **0 Back to Main Menu** ile biter.

### 17 Logs {#_17-logs}

| # | Öğe | Yaptığı |
|---|---|---|
| 1 | Debug Log | Panel günlüğünü hata ayıklama düzeyinde (`journalctl -u wui -f -p debug`) Ctrl+C'ye kadar izler. |
| 2 | Clear All logs | systemd journal'ı döndürüp yalnızca panelin değil her servisin eski girdisini siler. |

### 20 SSL certificate {#_20-ssl-certificate}

| # | Öğe | Yaptığı |
|---|---|---|
| 1 | Get SSL (Domain) | acme.sh ile bir alan adı için, başka port seçmezseniz 80'de, Let's Encrypt sertifikası çıkarır ve panele ayarlamayı önerir. |
| 2 | Revoke & Remove | Listeden seçtiğiniz sertifikayı iptal edip siler. |
| 3 | Force Renew | Seçtiğiniz sertifikayı şimdi yeniler. |
| 4 | Show Existing Domains | Sertifikaları, her birinin kapsadığı adları ve yenileme zamanlayıcısı `wui-cert-renew.timer`'ı listeler. |
| 5 | Set Cert paths for the panel | Paneli bir sertifikaya yönlendirir: acme.sh'ın panel için yaptığı veya yazdığınız dosya yolları (certbot, `/etc/letsencrypt/...`). |
| 6 | Get SSL for IP Address (6-day cert, auto-renews) | Sunucunun IP adresi için kısa ömürlü sertifika; verirseniz IPv6 adresi de. |

Bkz. [Sertifikalar](/tr/guide/certificates).

### 21 Cloudflare SSL certificate {#_21-cloudflare-ssl-certificate}

Cloudflare DNS'i üzerinden joker dahil sertifika çıkarır. Alan adını, sonra ya Cloudflare API tokenını (önerilen, Zone:DNS:Edit kapsamlı) ya da hesap e-postasıyla Global API Key'i sorar. acme.sh'ın `--reloadcmd`'ini değiştirmeyi ve sertifikayı panele ayarlamayı önerir. Yenileme otomatiktir.

### 22 Connection limit (fail2ban) {#_22-connection-limit-fail2ban}

| # | Öğe | Yaptığı |
|---|---|---|
| 1 | Install Fail2ban and configure IP Limit | fail2ban'ı ve giriş formunda tahmin yapan adresleri engelleyen jail'i kurar. |
| 2 | Change Ban Duration | Dakikayı sorar (varsayılan 30). |
| 3 | Unban Everyone | Her engeli kaldırır. |
| 4 | Ban Logs | `/var/log/wui/` içindeki engel günlüğü. |
| 5 | Ban an IP Address | Adresi sorar. |
| 6 | Unban an IP Address | Adresi sorar. |
| 7 | Real-Time Logs | fail2ban günlüğünü izler. |
| 8 | Service Status | fail2ban servis durumu. |
| 9 | Service Restart | fail2ban'ı yeniden başlatır. |
| 10 | Uninstall Fail2ban and IP Limit | **Only remove IP Limit configurations** veya **Uninstall Fail2ban and IP Limit** sunar. |

### 23 Firewall (ufw) {#_23-firewall-ufw}

| # | Öğe | Yaptığı |
|---|---|---|
| 1 | Install Firewall | ufw'yi kurup açmadan önce SSH, HTTP, HTTPS, panel portu ve tünel portlarına izin verir. |
| 2 | Port List [numbered] | Numaralı kurallar. |
| 3 | Open Ports | `80,443,2053` veya `400-500` aralığı gibi portlar sorar. |
| 4 | Delete Ports from List | **Rule numbers** veya **Ports** ile. |
| 5 | Enable Firewall | ufw'yi açar. |
| 6 | Disable Firewall | Kapatır. |
| 7 | Firewall Status | Açık olup olmadığı ve kuralları. |

### 24 SSH port forwarding {#_24-ssh-port-forwarding}

Paneli yalnızca SSH tüneliyle erişilsin diye tek adrese bağlar ve tünel açma komutunu yazdırır, örneğin `ssh -L 2222:127.0.0.1:PORT root@SERVER`; sonra kendi bilgisayarınızda `http://localhost:2222/…` açarsınız. Sertifika yoksa panelin güvenli olmadığı konusunda uyarır.

| # | Öğe | Yaptığı |
|---|---|---|
| 1 | Set listen IP | **Use default IP (127.0.0.1)** veya **Set a custom IP**. |
| 2 | Clear listen IP | Yeniden her adreste dinler. |

### 25 PostgreSQL {#_25-postgresql}

Panelin güncel motoru öğelerin altında **Panel database now** olarak gösterilir.

| # | Öğe | Yaptığı |
|---|---|---|
| 1 | Install PostgreSQL (server + wui database) | Sunucuyu kurup `wui` rolü ve veritabanını oluşturur. |
| 2 | Migrate SQLite -> PostgreSQL | Panel verisini PostgreSQL'e taşır ve paneli ona geçirir. |
| 3 | Status (server & port 5432) | Sunucu çalışıp dinliyor mu. |
| 4 | Start PostgreSQL | |
| 5 | Stop PostgreSQL | |
| 6 | Restart PostgreSQL | |
| 7 | Enable Autostart on boot | |
| 8 | View PostgreSQL Log | |
| 9 | Backup & Restore (either engine) | Aşağıdaki yedek menüsü. |
| 10 | Migrate PostgreSQL -> SQLite | Veriyi tek SQLite dosyasına geri taşır. |

### Backup & Restore (`w-ui backup`) {#backup-restore-w-ui-backup}

| # | Öğe | Yaptığı |
|---|---|---|
| 1 | Create a backup | Yedek alıp arşivin yolunu yazdırır. |
| 2 | Restore from a backup | Arşivin yolunu sorar, hazırlar ve yeniden başlatmada uygular. |
| 3 | List backups | Yedek dizinindeki arşivler. |

Arşiv veritabanını, her tünel anahtarını ve her müşteri kimliğini tutar: parola dosyası gibi davranın. Herhangi bir W-UI sürümünden, SQLite veya PostgreSQL üzerindeki yedek burada geri yüklenir. Bkz. [Yedekleme ve geri yükleme](/tr/operations/backup-restore).

### 26 Enable BBR {#_26-enable-bbr}

| # | Öğe | Yaptığı |
|---|---|---|
| 1 | Enable BBR | TCP tıkanıklık denetimini BBR'a çevirir. |
| 2 | Disable BBR | Önceki ayarı geri koyar. |

### 27 Update geo files {#_27-update-geo-files}

| # | Öğe | Yaptığı |
|---|---|---|
| 1 | ipverse country lists (every country in use) | Yönlendirme kurallarının kullandığı ülke adres listelerini yeniler. |
| 2 | Fetch one country now (e.g. ir, ru, cn) | İki harfli ülke kodu sorar. |

## Alt komutlar {#subcommands}

```
w-ui start | stop | restart | restart-tunnels | status
w-ui settings                 what the panel is actually running with
w-ui enable | disable         start on boot, or not
w-ui log | banlog             the panel's log; fail2ban's ban log
w-ui update | update-dev      update to the latest release, or to the dev build
w-ui legacy                   install an older version
w-ui install | uninstall
w-ui update-all-geofiles      refresh the country lists; restarts the panel if any changed
w-ui backup                   the Backup & Restore menu
w-ui postgres                 the PostgreSQL menu (also: postgresql)
w-ui setup-fail2ban           install and configure fail2ban's sign-in jail
```

Başka her sözcük bu listeyi yazdırır.

::: tip Yanıtlayacak kimse yoksa
Betiğin yanıtlayacak kimse yokken sorduğu soru (borulanmış girdi veya cron işi gibi) **hayır** yanıtlanır. Etkileşimsiz çalıştırma asla yanlışlıkla bir şey kuramaz, güncelleyemez veya kaldıramaz.
:::

## Adım adım: panel parolasını unuttunuz {#walkthrough-you-forgot-the-panel-password}

1. Sunucuya SSH ile root olarak bağlanın.
1. `w-ui` çalıştırıp **7**'yi seçin (**Reset username and password**).
1. Yeni kullanıcı adı ve parola yazın ya da üretilmeleri için Enter'a basın.
1. İki adımlı doğrulama kapatılsın mı sorusunu yanıtlayın (doğrulayıcıyı da kaybettiyseniz evet).
1. Paneli yeniden başlatmasına izin verin, sonra yazdırdığıyla giriş yapın. Panel adresini yeniden görmek için **11**'i seçin.
