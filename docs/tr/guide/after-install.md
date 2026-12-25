---
description: "Kurulum betiğinin son özetinin satır satır ne söylediği, install-result dosyası, başka neyin kurulduğu ve parolayı kaybederseniz ne yapacağınız."
---

# Kurulumdan sonra {#after-the-install}

Kurulum betiği ihtiyacınız olan her şeyi tek ekranda vererek biter. Bu sayfa o özetin her satırını, aynı değerleri betikler için tutan dosyayı, betiğin başka neleri kurduğunu ve kaybolan parolanın nasıl kurtarılacağını açıklar. Terminali kapatmadan özeti güvenli bir yere kopyalayın: üretilen parola yalnızca burada gösterilir.

## Özet {#the-summary}

Üç parçada gelir. Önce genel bakış:

```
────────────────────────────────────────────────────────────
  W-UI is installed

  Panel      https://203.0.113.9:41234/aBcDeFgHiJkLmNoPqR/
  Subs       https://203.0.113.9:52811/subscribe/<token>
  Username   kQz8mR2pLw
  Password   Hn4vT9xB2cWq7sYe

  This password was generated and is shown once. Write it down.

  Installed
    WireGuard    v1.0.20210914
    AmneziaWG    v1.0.20241018
    OpenVPN      2.6.12
    L2TP/IPsec   installed, off until used
    IKEv2        installed, off until used
    PPTP         installed, off until used
    OpenConnect  installed, off until used
    xray         26.3.27
    nftables     v1.0.9
    forwarding   on
    listening    0.0.0.0:41234
    URL path     /aBcDeFgHiJkLmNoPqR/ — nothing else on this address answers
    certificate  Let's Encrypt for 203.0.113.9, 6 days, renews itself every 6 hours

  Commands
    w-ui                        the management menu
    systemctl status wui        service state
    journalctl -u wui -f        live log
    systemctl restart wui       restart
    bash <installer> --uninstall   remove (keeps the database)

  Next open the panel, add an interface, then add clients.
────────────────────────────────────────────────────────────
```

(Sürümler örnektir.) **Installed** listesinde sürüm veya "installed" yeşil, **not installed** sarıdır (atladınız veya kurulamadı; panel o türün ilk tüneliyle kurar), **missing** veya **off** kırmızıdır ve ilgi ister.

Sonra giriş bilgileri kutusu:

```
  ═══════════════════════════════════════════
       Panel Installation Complete!
  ═══════════════════════════════════════════
  Username:    kQz8mR2pLw
  Password:    Hn4vT9xB2cWq7sYe
  Port:        41234
  Sub Port:    52811
  WebBasePath: aBcDeFgHiJkLmNoPqR
  Database:    SQLite (/var/lib/wui/wui.db)
  Access URL:  https://203.0.113.9:41234/aBcDeFgHiJkLmNoPqR/
  API Token:   wui_Qm3…
  ═══════════════════════════════════════════
  ⚠ IMPORTANT: Save these credentials securely!
  ⚠ SSL Certificate: Enabled and configured
  Install result written to /etc/wui/install-result.env (mode 600).
```

Sertifika yoksa son uyarı `SSL Certificate: Skipped — panel is HTTP-only. Use a reverse proxy or SSH tunnel.` der.

Son olarak `w-ui` alt komutları kutusu (aşağıda).

## Her satır nedir {#what-each-line-is}

| Satır | Ne olduğu | Sonradan nereden değiştirilir |
|------|-----------|--------------------------|
| Username / Password | Yönetici hesabı | `w-ui` → 7 veya **Ayarlar → Kimlik doğrulama** |
| Port | Panelin adresle ve alan adıyla yanıt verdiği tek port | `w-ui` → 10 |
| Owner Port | Yalnızca `--owner-port` ile gösterilir: sahibin kendi portu | **Ayarlar → Genel** |
| Sub Port | Müşteri bağlantılarında taşınan abonelik servisi portu | **Ayarlar → Abonelik** |
| WebBasePath | Gizli yol; dışındaki hiçbir şey yanıt vermez | `w-ui` → 8 |
| Database | SQLite ve dosyası, ya da PostgreSQL (127.0.0.1'de `wui`, bilgiler `/etc/wui/db.env`'de) | `w-ui` → 25 |
| Access URL | Tarayıcıda açılacak adres | |
| API Token | Otomasyon için `installer` adlı bearer token | **Ayarlar → Kimlik doğrulama → API tokenı** veya `wui token issue` |

Hesap baştan oluşturulamadıysa panel ilk başlatmada bir tane oluşturup parolasını günlüğe yazar; özet o zaman onu gösterir ya da `journalctl -u wui | grep -A6 "First run"` çalıştırmanızı söyler.

## `/etc/wui/install-result.env` {#etc-wui-install-result-env}

Aynı değerler betiğin okuyabileceği biçimde, yalnızca root okuyabilir (mod 600). Bir cloud-init betiği veya giriş afişi buradan alabilir:

```bash
WUI_USERNAME=kQz8mR2pLw
WUI_PASSWORD=Hn4vT9xB2cWq7sYe
WUI_PANEL_PORT=41234
WUI_WEB_BASE_PATH=aBcDeFgHiJkLmNoPqR
WUI_ACCESS_URL=https://203.0.113.9:41234/aBcDeFgHiJkLmNoPqR/
WUI_API_TOKEN=wui_Qm3…
WUI_SUB_PORT=52811
WUI_SUB_URL=https://203.0.113.9:52811/subscribe/
WUI_DB_TYPE=sqlite
```

Bu dosyayı yalnızca kurulum yazar. Hangi yoldan çalıştırırsanız çalıştırın güncelleme onu olduğu gibi bırakır ve yeni token vermez. Betik sonraki çalıştırmada ondan `WUI_SUB_PORT` okur; parolayı ondan silerseniz dosyayı ya da bir kopyasını tutun.

::: warning
Dosya parolayı düz metin olarak tutar. Değerler daha güvenli bir yere geçince `WUI_PASSWORD` satırını veya dosyayı silin.
:::

## Betiğin başka neleri kurduğu {#what-else-the-installer-set-up}

- Panelin giriş günlüğünü izleyen bir jail ile **fail2ban**. `w-ui` → 22 üzerinden yönetin; atlamak için kurulumda `WUI_ENABLE_FAIL2BAN=false`.
- **Sertifikanın yenilenmesi**, acme.sh'ın cron girdisi ve altı saatte bir `wui-cert-renew.timer`. Panel yenilenen sertifikayı kendisi alır, hiçbir şey yeniden başlamaz. Bkz. [Sertifikalar](/tr/guide/certificates).
- Sub Port'ta panelin sertifikasıyla açık **abonelik servisi**.
- Etkinse ufw veya firewalld'da panel portu, abonelik portu ve TCP 80 için **güvenlik duvarı kuralları**. Sağlayıcınızın kendi güvenlik duvarı ("security group") varsa aynı portları orada da açın.
- Bir [proxy girişi](/tr/panel/proxies) olana kadar hiçbir şey başlatmayan **proxy ajanları** `wui-xray-agent.path`, `wui-singbox-agent.path` ve `wui-masque.path`.
- **`w-ui` komutu.** Betik ana alt komutlarını yazdırarak biter:

```
  ╭───────────────────────────────────────────────────────╮
  │  The w-ui command                                     │
  │                                                       │
  │  w-ui             - Admin Management Script           │
  │  w-ui start       - Start                             │
  │  w-ui stop        - Stop                              │
  │  w-ui restart     - Restart                           │
  │  w-ui status      - Current Status                    │
  │  w-ui settings    - Current Settings                  │
  │  w-ui enable      - Enable Autostart on OS Startup    │
  │  w-ui disable     - Disable Autostart on OS Startup   │
  │  w-ui log         - Check logs                        │
  │  w-ui banlog      - Check Fail2ban ban logs           │
  │  w-ui update      - Update                            │
  │  w-ui legacy      - Legacy version                    │
  │  w-ui install     - Install                           │
  │  w-ui uninstall   - Uninstall                         │
  ╰───────────────────────────────────────────────────────╯
```

`restart-tunnels`, `update-dev`, `backup`, `postgres` ve diğerleri dahil tam liste [w-ui komut başvurusu](/tr/reference/w-ui)'ndadır.

## Çalıştığını kontrol edin {#check-that-it-is-running}

```bash
systemctl status wui      # should say active (running)
journalctl -u wui -f      # the live log; Ctrl+C to leave
```

Tarayıcı panele ulaşamıyorsa olağan neden sağlayıcı güvenlik duvarının panel portuna izin vermemesidir. Orada açın.

## Parolayı mı kaybettiniz? {#lost-the-password}

Menüyü açıp **7. Reset username and password**'ü seçin:

```bash
w-ui
```

Ya da doğrudan sıfırlayın; komut üretilen yeni parolayı bir kez yazdırır:

```bash
wui admin reset --username admin
```

## Sıradaki {#next}

[İlk giriş](/tr/guide/first-login), sonra [İlk tünel, ilk müşteri](/tr/guide/first-steps).
