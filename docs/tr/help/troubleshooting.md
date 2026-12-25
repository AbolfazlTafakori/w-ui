---
description: "Bir şey ters gittiğinde buradan başlayın: panel açılmıyor, müşteri bağlanamıyor veya interneti yok, kullanım sayılmıyor, güncelleme veya geri yükleme reddediliyor, AmneziaWG Secure Boot tarafından reddediliyor, port kullanımda. Her girdi nasıl kontrol edileceğini, tam mesajı ve çözümü söyler."
---

# Sorun giderme {#troubleshooting}

Bu sayfa W-UI'nin içeride nasıl çalıştığından değil gördüğünüzden başlar. Belirtiyi başlıklarda bulun, sonra girdiyi sırayla izleyin: nasıl kontrol edilir, görebileceğiniz tam mesaj ve çözüm. Her komut sunucuda, root olarak, SSH üzerinden (uzak terminal: bilgisayarınızdan `ssh root@YOUR-SERVER-IP`) çalıştırılır. Mesajınız burada yoksa [Hatalar](/tr/reference/errors) panelin, kurulum betiğinin, `update.sh`'nin ve `w-ui` menüsünün gösterebileceği her mesajı listeler.

## Önce üç komut {#first-three-commands}

Neredeyse her sorun bunlardan birinde görünür. Başka bir şeyden önce bunları çalıştırın.

```bash
systemctl status wui                     # is the panel running?
journalctl -u wui -n 200 --no-pager      # its last 200 log lines
w-ui settings                            # the address, port and path it listens on
```

- `systemctl status wui` `active (running)` demeli. Başka her şey panelin durduğu veya çöktüğü anlamına gelir; günlük nedenini söyler.
- Günlükte `level=ERROR` satırları hata, `level=WARN` bilmeye değer şeylerdir. İkisi de altta yatan nedeni `error=` ile taşır.
- `w-ui settings` **Access URL**'i yazdırır: tarayıcıda açılacak tam adres.

`w-ui` menüsü (`w-ui` yazıp Enter'a basın) çoğu düzeltmeyi de numarayla yapar: 14 paneli yeniden başlatır, 16 durumunu, 17 günlüklerini, 23 güvenlik duvarını gösterir.

## Panel tarayıcıda açılmıyor {#the-panel-will-not-open-in-the-browser}

### Nasıl kontrol edilir {#how-to-check}

1. `systemctl status wui` çalıştırın. `active (running)` değilse [Panel başlamıyor](#the-panel-does-not-start)'a gidin.
2. `w-ui settings` çalıştırıp **Access URL**'i aynen kopyalayın. Port ve gizli yol onun parçasıdır; `https://IP` tek başına paneli açmaz. Ayarlar sayfasında kaydedilen değerler ortama göre önceliklidir; adres hatırladığınızdan farklı olabilir.
3. Bilgisayarınızdan portun erişilebilir olduğunu kontrol edin. Sayfa zaman aşımına uğruyorsa arada bir güvenlik duvarı vardır.

### Çözümler {#fixes}

- **Port kapalı.** Barındırma sağlayıcınızın güvenlik duvarında (kontrol paneli), sonra sunucuda `w-ui` → 23 (**Firewall**) ile açın. Bkz. [Portlar ve güvenlik duvarı](/tr/operations/ports-firewall).
- **Yolu veya portu unuttunuz.** `w-ui` → 8 (**Reset the URL path**) ve `w-ui` → 10 (**Change the port**) yenisini ayarlar. `w-ui` → 11 güncelleri gösterir.
- **Kullanıcı adını veya parolayı unuttunuz.** `w-ui` → 7 (**Reset username and password**). Doğrulayıcınızı kaybettiyseniz iki adımlı girişi kapatmayı da önerir.
- **IP adresinde sertifika uyarısı.** Betik IP'nin kendisi için kısa ömürlü Let's Encrypt sertifikası verir ve otomatik yeniler. Uyarı yenileme başarısız olduğu için dolduğu anlamına gelir. `systemctl status wui-cert-renew.timer` kontrol edin, sonra `w-ui` → 20 (**SSL certificate**) ile elle yenileyip yazdırdığı hatayı okuyun.
- **Reverse proxy arkasında 400 veya 502.** Panel HTTPS'i kendisi sunar. `proxy_ssl_server_name on` ile `https://127.0.0.1:PORT`'a proxy'leyin ya da `--no-tls` ile kurup TLS'i proxy'ye bırakın. Bkz. [Reverse proxy](/tr/operations/reverse-proxy).

## Panel başlamıyor {#the-panel-does-not-start}

`systemctl status wui` `failed` diyor veya sürekli yeniden başlıyor. Nedeni okuyun:

```bash
journalctl -u wui -n 30 --no-pager
```

| Günlükteki mesaj | Anlamı | Çözüm |
|---|---|---|
| `another W-UI panel is already running here: …` | İkinci kopya başlatıldı, çoğunlukla servis çalışırken `wui`'yi elle çalıştırarak. Bir makinedeki iki panel birbirinin güvenlik duvarı kurallarının üzerine yazar; ikincisi başlamayı reddeder. | Elle başlattığınız kopyayı durdurun. Yalnızca servisi kullanın. |
| `http server: …` | Panel portuna bağlanılamadı: başka program tutuyor. | `ss -ltnp` neyin dinlediğini gösterir. Portu boşaltın veya `w-ui` → 10 ile panele başka port verin. |
| `database: open …: …` | Veritabanı açılamadı. | SQLite: `/var/lib/wui` izinlerini kontrol edin. PostgreSQL: çalışıyor mu? `w-ui` → 25 → 3 denetler. |
| `config: …` | `/etc/systemd/system/wui.service` veya `/etc/wui/*.env` içinde bir değişken yanlış. Mesaj adlandırır. | O değişkeni düzeltip `systemctl restart wui`. |
| `database: migrate: …` | Şema güncellenemedi. | Satırla birlikte bildirin. Son yedeği geri yüklemek geri dönüş yoludur. |

## Müşteri bağlanamıyor {#a-customer-cannot-connect}

Bunları sırayla kontrol edin. Her biri bir dakika sürer.

1. **Müşteri etkin mi?** **Müşteriler** sayfasında durum **Etkin** olmalı. **Süresi dolmuş**, **Veri bitti** veya **Devre dışı** müşterinin cihazları her tünelden çıkarılır. Trafik veya süre ekleyin ya da yeniden açın.
2. **Tünel ayakta mı?** **Arayüzler** sayfasında tünelin anahtarı açık olmalı. Sunucuda `wg show` (WireGuard) veya `awg show` (AmneziaWG) çalışan tünelleri ve eşlerini listeler.
3. **Port açık mı?** Sağlayıcının güvenlik duvarında ve `w-ui` → 23 ile. IKEv2 ve L2TP/IPsec UDP 500 ve 4500 (L2TP ayrıca 1701), PPTP TCP 1723 ve GRE protokolü ister. Bkz. [Portlar ve güvenlik duvarı](/tr/operations/ports-firewall).
4. **Dosya doğru adresi mi gösteriyor?** Arayüzün **Uç nokta**'sı her müşterinin dosyasına gider. [Ana makine](/tr/panel/hosts) WireGuard ve OpenVPN için onu geçersiz kılar. Sunucunun adresini veya alan adını değiştirdiyseniz müşteriler dosyalarını yeniden almalıdır.
5. **Tünelin moduna doğru uygulama.** AmneziaWG tüneli AmneziaWG (veya AmneziaVPN) uygulaması; düz WireGuard tüneli WireGuard uygulaması ister. AmneziaWG tünelinin gizleme değerlerini değiştirdikten sonra üzerindeki her müşteri dosyasını yeniden almalıdır; eski dosya artık bağlanmaz.
6. **Aynı anda fazla cihaz.** Müşterinin **Kullanıcılar** değerinden fazla cihazda aynı anda kullanılan dosya iki dakika bekletilir. Günlük `connection limit reached; device held off` yazar. **Kullanıcılar**'ı yükseltin veya müşteriden bir cihazı ayırmasını isteyin.
7. **Tek adresin arkasında iki L2TP cihazı.** L2TP/IPsec sunucuya aynı anda aynı genel adresten ulaşan iki cihazı taşıyamaz; yalnızca biri çalışır. O müşterilere IKEv2, WireGuard veya OpenConnect verin.

### Proxy girişi çalışmıyor {#a-proxy-inbound-does-not-work}

Portun sağlayıcınızın güvenlik duvarında doğru protokolde (TCP veya UDP) açık olduğunu denetleyin; `ufw` ve firewalld'da panel açar. Sonra ajanın günlüğünü okuyup [Proxy protokolleri](/tr/panel/proxies#troubleshooting)'ne bakın.

## Müşteri bağlanıyor ama interneti yok {#the-customer-connects-but-has-no-internet}

- **Yönlendirme (forwarding) kapalı.** `sysctl net.ipv4.ip_forward` `1` yazdırmalı. Betik ayarlar; bir şey sıfırladıysa `sysctl -w net.ipv4.ip_forward=1` çalıştırın.
- **Güvenlik duvarı geçen trafiği düşürüyor.** `ufw` açıkken 3.4.4'e kadar panel yalnızca tünelin portunu açıyordu ve müşteriler internetsiz bağlanıyordu. Paneli güncelleyin ya da tünelin alt ağıyla `ufw route allow from SUBNET` çalıştırın.
- **Yanlış çıkış kartı.** Arayüzün **Çıkış arayüzü** sunucunun genel ağ kartı olmalı. `ip route get 1.1.1.1` hangisi olduğunu gösterir (`dev`'den sonraki ad).
- **Varsayılan giden bağlantı kapalı.** *Varsayılan giden bağlantı çalışmazken trafiği engelle* açıkken **Giden bağlantılar**'ın en üstündeki atlama erişilemezse trafik düşürülür. Atlamayı düzeltin veya `direct`'i üste alın. Bkz. [Giden bağlantılar](/tr/panel/outbounds).
- **DNS.** Müşteriler adları tünelden çözümler. **Ayarlar → Motor → DNS** yukarı yöndeki sunucuları gösterir.
- **PPTP bağlanıyor ve hiçbir şey taşımıyor.** Yolda GRE engelli, genellikle sağlayıcının güvenlik duvarı. Başka protokol kullanın.
- **Bir şey güvenlik duvarını temizledi.** Günlük `something cleared our ruleset; rewriting it` yazar. Başka program (`ufw`, başka bir VPN paneli) nftables'ı temizledi. Panel kurallarını yeniden kurar; temizleyen programı bulup durdurun.

## Kullanım sayılmıyor veya sınırlar uygulanmıyor {#usage-is-not-counted-or-limits-are-not-enforced}

### Nasıl kontrol edilir {#how-to-check-1}

Her sayfanın üstündeki sarı bildirim **Kota uygulaması etkin değil. Sınırlar kaydediliyor ama uygulanmıyor.** der. Günlük `this kernel has no nft_quota support` veya `quota enforcement inactive: limits are recorded but not applied` yazar. **Ayarlar → Motor** modu gösterir.

### Çözümler {#fixes-1}

- **Çekirdekte `nft_quota` yok.** Stok dağıtım çekirdeğinde `modprobe nft_quota`, sonra `systemctl restart wui` çalıştırın. Özel veya konteyner çekirdeğinde (OpenVZ, LXC) modülü ana makine sağlamalıdır. O zamana kadar panel sınırları bir toplama turu geç kendisi uygular.
- **`nft` bulunamadı veya izinli değil.** `…: nft not found on PATH; install nftables` veya `…: cannot read the ruleset (needs CAP_NET_ADMIN): …`. Nftables'ı kurup yetkiyi veren betiği yeniden çalıştırın.
- **Hız sınırları uygulanmıyor.** `rate limiting inactive: speed limits are recorded but not applied` çekirdekte HTB zamanlayıcısı (`sch_htb`) olmadığı demektir. Veri sınırları çalışmaya devam eder.
- **Düğümde kullanım.** Düğümün müşterileri panel düğümü okuyunca sayılır. Düğüm **Düğümler** sayfasında **Çevrimdışı** ise kullanımı yanıt verince gelir.

## Panelin Güncelle düğmesi güncellemeyi reddediyor {#the-panel-s-update-button-refuses-to-update}

### Mesaj {#the-message}

> Bu derleme sürüm imzalama anahtarı taşımıyor, bu yüzden güncelleme kurmaz. Bu kasıtlıdır: doğrulanmamış bir ikili dosya kuran panel, güncellenmeyen panelden daha kötü olurdu.

### Neden {#why}

Panel yalnızca projenin imzaladığı sürümü kurar ve ikiliye gömülü açık anahtara karşı denetler. O anahtar olmadan yapılan derleme (kaynaktan derlenen veya eski) denetleyemez, bu yüzden doğrulanmamış bir şey kurmak yerine reddeder.

### Çözüm {#fix}

Bunun yerine sunucudan güncelleyin:

```bash
w-ui update
```

Bu `update.sh`'yi root olarak çalıştırır. İndirmenin SHA-256 sağlama toplamını ve kurulu panel denetleyebiliyorsa imzayı denetler. Anahtarsız panelde `the installed panel cannot check signatures; the checksum is what was verified` yazıp devam eder. Yeni ikili anahtarı taşır, böylece panelden sonraki güncelleme çalışır.

### `w-ui update` indiremediğini söylüyor {#w-ui-update-says-it-could-not-download}

`Could not download … from GitHub. Nothing was changed; check the server's connection and try again.` hiçbir şeyin çalışmadığı anlamına gelir. Sunucunun GitHub'a ulaştığını kontrol edip yeniden çalıştırın.

### Diğer güncelleme mesajları {#other-update-messages}

| Mesaj | Çözüm |
|---|---|
| `this panel runs without permission to replace its own binary, and the update helper is not installed on this server. …` | Bir kez root olarak: `bash <(curl -fsSL https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/update.sh)`. 2.3.2 öncesinde kurulan panellerin buna ihtiyacı vardır. |
| `the update helper did not answer. Check it on the server: …` | `systemctl status wui-update.path wui-update.service` ve `journalctl -u wui-update -n 30`. |
| `the download stopped at … of … bytes` | GitHub bağlantısı koptu. Hiçbir şey kurulmadı. Belki daha sakin bir saatte **Yeniden dene**'ye basın. |
| `signature check failed: the download is not a build this project signed` (`w-ui update`'ten) | Kurmayın. İndirme projenin değil. |
| `… is not newer than the installed …; nothing was installed` | Yapılacak bir şey yok; o sürüm veya yenisi zaten var. |

## Geri yükleme reddediliyor {#a-restore-is-refused}

Geri yükleme Genel bakış → **Yedekleme ve geri yükleme** → **Dosya seç** veya `w-ui backup` → 2 ile yapılır. Panelde şu an olan önce kaydedilir; geri yükleme yedek listesinden geri alınabilir.

| Mesaj | Anlamı | Çözüm |
|---|---|---|
| `this backup was written by a newer panel (format …); update first` | Arşiv bundan daha yeni bir W-UI'den. | `w-ui update`, sonra yeniden geri yükleyin. |
| `"…" is not a gzip archive` / `"…" is damaged: …` | Yarım indirme veya yanlış dosya. | Arşivi yeniden indirin. |
| `"…" holds no database, so it is not a W-UI backup` | Dosya W-UI yedeği değil. | Doğru dosyayı seçin. |
| `could not save the current state before restoring: …` | Güvenlik kopyası başarısız oldu, hiçbir şey geri yüklenmedi. | Disk alanı açın (`df -h`) veya yedek dizininin izinlerini düzeltin. |
| `that file is larger than … MB, the largest backup this panel accepts` | W-UI arşivi olamayacak kadar büyük. | Doğru dosya olduğunu kontrol edin. |

Geri yüklemeden sonra sahip olduğunuz değil **arşivdeki** yöneticiyle giriş yaparsınız. Panelin portu, yolu ve sertifikası bu sunucununki kalır. Bkz. [Yedekleme ve geri yükleme](/tr/operations/backup-restore).

## AmneziaWG: Secure Boot çekirdek modülünü reddediyor {#amneziawg-secure-boot-refuses-the-kernel-module}

### Nasıl kontrol edilir {#how-to-check-2}

Betik şunu yazdırır:

```
Secure Boot is on, and it refuses the AmneziaWG kernel module:
  the key DKMS signed it with is not enrolled in this machine's firmware
```

ve panel günlüğü AmneziaWG'nin neden kullanıcı alanında çalıştığını açıklar: `Secure Boot refuses the amneziawg module: …`. Neden ayrıca `/var/log/wui-amnezia-kmod.log` içinde tutulur. Secure Boot açık VMware ESXi ve Proxmox VM'lerinde yaygındır.

### Ne anlama gelir {#what-it-means}

Hiçbir şey kapalı değil. AmneziaWG tünelleri çekirdek modülünden yavaş bir kullanıcı alanı programı olan `amneziawg-go` üzerinde çalışır.

### Çözüm {#fix-1}

Secure Boot'u açık tutup modülü yüklemek için:

1. `mokutil --import /var/lib/shim-signed/mok/MOK.der` (veya betiğin yazdırdığı `/var/lib/dkms/mok.pub`) çalıştırıp tek kullanımlık parola seçin.
2. Yeniden başlatın. Makinenin konsolunda (SSH değil, ESXi veya Proxmox'ta VM konsolu) mavi MOK ekranı çıkar: **Enroll MOK** → **Continue** → **Yes** → parolayı yazın → **Reboot**.
3. Modül her açılışta kendiliğinden yüklenir. Yeniden bir şey çalıştırmak gerekmez.

Ya da makinenin donanım yazılımı veya VM ayarlarında Secure Boot'u kapatın.

## Port zaten kullanımda {#a-port-is-already-in-use}

| Nerede | Mesaj | Çözüm |
|---|---|---|
| Tünel oluştururken veya düzenlerken | `port … is already in use on this server (…). Something else is listening there — another VPN, or another program. Choose a different port` | Başka port seçin veya onu tutanı durdurun. `ss -lunp` UDP, `ss -ltnp` TCP dinleyicileri listeler. |
| 1024'ün altındaki port | `the panel is not allowed to bind port … (…).` | Kurulumun birimi `CAP_NET_BIND_SERVICE` verir; elle yazılan birim de vermeli. |
| Kurulumda | `port … is already served by …; pass --port with a free one` | Betiği `--port N` ile yeniden çalıştırın. |
| Sertifika | `port 80 is already served by …` / `Port … is busy; cannot proceed with issuance.` | `w-ui` → 20 Let's Encrypt denetimi için başka port sorar; dış 80 portunu ona yönlendirin. Ya da orada zaten olan web sunucusu üzerinden `acme.sh --webroot` ile alın. |

## Tünel aralığı sunucunun ağıyla çakışıyor {#a-tunnel-range-clashes-with-the-server-s-network}

> `… overlaps … on …, a network already on this server — another program's, such as Docker or another VPN, or the server's own; pick a range nothing here uses`

Tünelin alt ağı zaten Docker, başka bir VPN veya sunucunun kendi ağı tarafından kullanılıyor. `ip -brief address` kullanımda olanları listeler. Hiçbir şeyin kullanmadığı bir aralık seçin, `10.67.0.0/16` gibi.

## Düğüm Çevrimdışı gösteriyor {#a-node-shows-offline}

- **Düğümler** sayfasında **Şimdi denetle**'ye basın.
- Düğümün kendi panelinin tarayıcınızda açıldığını ve bu paneldeki adresinin portu (3x-ui için gizli yolu da) içerdiğini kontrol edin.
- v2.6.0 ve öncesi (v2.0.0'dan itibaren) çalıştıran düğümde `this part of the panel is the owner's`: düğüm sunucusunda bir kez `w-ui update` çalıştırın.
- `that client certificate was not signed by the authority this node trusts`: **Bu panelin yetkisi**'ni düğümün ayarlarına yeniden kopyalayın. Bkz. [Düğümler](/tr/panel/nodes).

## Yanlışlıkla kaldırdım {#i-uninstalled-by-mistake}

Kaldırma veritabanını ve anahtarları tutan `/root/wui-last-copy-<date>.tar.gz` bırakır.

1. Kurulum komutuyla yeniden kurun.
2. O dosyayı herhangi bir yedek gibi geri yükleyin: Genel bakış → **Yedekleme ve geri yükleme** → **Dosya seç** veya `w-ui backup` → 2.

Yalnızca panel kaldırma sırasında kendi arşivini yapamadıysa o dosya `/var/lib/wui` ile `/etc/wui`'nin düz kopyasıdır. O zaman paneli durdurun, `/` üzerine açın (`tar -xzf FILE -C /`), `chown -R wui:wui /var/lib/wui` çalıştırıp paneli başlatın.

## Yardım alma {#getting-help}

Şunlarla bir [GitHub issue](https://github.com/AbolfazlTafakori/w-ui/issues) açın:

- `wui version`
- dağıtım ve `uname -r` (çekirdek)
- ilgili protokol
- parolalar ve anahtarlar çıkarılmış `journalctl -u wui` satırları.
