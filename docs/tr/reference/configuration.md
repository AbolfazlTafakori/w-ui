---
description: "W-UI'nin okuduğu her ortam değişkeni, veritabanında sakladığı her ayar anahtarı, varsayılanları ve sınırları, hangisinin üstün geldiği ve her dosyanın nerede durduğu."
---

# Yapılandırma {#configuration}

Bu sayfa W-UI'yi yapılandıran her şeyi listeler: başlarken okuduğu ortam değişkenleri, veritabanında tuttuğu ayarlar (**Ayarlar** sayfalarının değiştirdiği), varsayılanları ve izin verilen değerleri, birbirlerine hangi sırayla üstün geldikleri ve panelin kullandığı dosya ve klasörler.

## Yapılandırmanın durduğu iki yer {#two-places-configuration-lives}

W-UI'nin düzenleyip eşit tutacağınız bir yapılandırma dosyası yoktur. Yapılandırması iki yerde durur:

1. **Ortam değişkenleri.** Ortam değişkeni, `WUI_LISTEN=0.0.0.0:2053` gibi, program başlarken ona verilen adlı bir değerdir. W-UI yalnızca adı `WUI_` ile başlayanları okur. Betik onları `/etc/systemd/system/wui.service` systemd biriminde `Environment=` satırları olarak yazar; `/etc/wui/wui.env` birimden sonra okunur ve onu geçersiz kılar; `/etc/wui/db.env` iki veritabanı değişkenini tutar, yalnızca root okuyabilir. Panelin veritabanını açmadan önce ihtiyaç duyduklarına karar verirler: veri nerede, hangi veritabanı, nasıl günlük tutulur.
1. **Veritabanındaki ayarlar.** **Ayarlar** sayfalarında değiştirdiğiniz her şey `settings` tablosunda bir satır olarak saklanır (bkz. [Veritabanı](/tr/reference/database)). Çoğu canlı okunur; panelin nerede dinlediği başlangıçta bir kez okunur.

## Ortam değişkenleri {#environment-variables}

| Değişken | Varsayılan | İzin verilen | Anlamı |
|---|---|---|---|
| `WUI_LISTEN` | `127.0.0.1:2096` | `host:port`, boş değil | Panelin sunduğu adres. Betik rastgele boş port ayarlar. |
| `WUI_OWNER_LISTEN` | (boş) | `host:port`, `WUI_LISTEN` ile aynı değil | Yalnızca sahip için ikinci adres (kurulum `--owner-port`; ayarlarda **Owner port** da). `WUI_LISTEN` o zaman yöneticilere ve bayilere hizmet eder: sahibin sayfaları orada `404` yanıtlar ve sahip yalnızca buradan girer. Her portun kendi oturum çerezi ve giriş sınırlaması vardır. Boş: herkes için tek port. |
| `WUI_BASE_PATH` | `/` | Harf, rakam ve `- _ . ~` içeren tek yol parçası; `api` değil | Panelin tamamının yanıt verdiği gizli URL ön eki. `xyz`, `/xyz` ve `/xyz/` hepsi `/xyz/` demektir. Dışındaki her yol, giriş sayfası dahil, `404` yanıtlar. |
| `WUI_TLS_CERT` / `WUI_TLS_KEY` | (boş) | İkisi birden veya hiçbiri; çift oluşturan var olan dosyalar | Bu sertifika ve anahtarla HTTPS sunar. Başlangıçta denetlenir: uyuşmayan çift her bağlantıyı başarısız kılmak yerine paneli bir mesajla durdurur. |
| `WUI_TRUSTED_PROXIES` | `127.0.0.0/8`, `::1/128` | Virgülle ayrılmış adresler veya CIDR'ler | `X-Forwarded-For` ve diğer iletme başlıklarını ayarlayabilen makineler. Ayrışmayan girdi günlüğe yazılıp atlanır. |
| `WUI_DATA_DIR` | `./data` (betik: `/var/lib/wui`) | Bir dizin | SQLite veritabanı ve panelin durumu. |
| `WUI_DB_DRIVER` | `sqlite` | `sqlite`, `postgres` | Veritabanı motoru. |
| `WUI_DB_SOURCE` | SQLite için `<data dir>/wui.db` | Dosya yolu veya PostgreSQL DSN | Veritabanının yeri. `postgres` için zorunlu. Her yerde parola `redacted` ile değiştirilmiş gösterilir. |
| `WUI_BACKUP_DIR` | `<data dir>/backups` (betik: `/var/backups/wui`) | Bir dizin | Zamanlanmış yedeklerin gittiği yer. Veri dizininin dışında, veriyi kaldırmak kopyaları silmez. |
| `WUI_COLLECT_INTERVAL` | `2s` | En az `1s` olan bir Go süresi | Kullanımın okunup sınırların değerlendirildiği sıklık. Kota doğruluğu buna bağlı değil: çekirdek turlar arasında sınırı uygular. |
| `WUI_DEFAULT_LOCALE` | `en` | `en`, `fa`, `zh`, `ru`, `tr` | Yeni yöneticiler için arayüz dili. |
| `WUI_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` | Panelin ne kadar günlük tuttuğu. |
| `WUI_LOG_FORMAT` | `text` | `text`, `json` | Günlük satırı biçimi. |
| `WUI_PPROF` | (boş, kapalı) | `host:port` | Sızıntı veya takılmayı bulmak için profil sunucusu (Go'nun pprof'u). Giriş istemez: yalnızca `127.0.0.1:6060` gibi geri döngü adresi verin ve sonra kaldırın. |
| `WUI_DEBUG` | (boş) | Alan listesi, `all` veya `true`/`false` | Aşağıya bakın. |
| `WUI_SIGNING_KEY` | (boş) | `wui keygen`'in yazdırdığı değer | Yalnızca `wui sign` sürüm derlemesini imzalamak için okur. Panel asla okumaz. |

### `WUI_DEBUG` {#wui-debug}

`WUI_DEBUG` değerine göre iki anlama gelir:

- **Virgülle ayrılmış alan listesi** veya `all`, `WUI_LOG_LEVEL` ne olursa olsun panelin o parçaları için hata ayıklama satırlarını açar. Alanlar: `capacity` (alınan, verilen ve reddedilen birimler), `traffic` (yazılan kullanım), `cutoff` (biten müşteriler ve nedeni), `limit` (sayılan ve bekletilen bağlantılar), `nodes` (düğümlere gönderilen ve düğümlerin söylediği) ve `bot` (Telegram ve Bale botları). Örnek: `WUI_DEBUG=capacity,cutoff`. Kapalıyken ölçülebilir maliyeti yoktur ve hiçbir satır parola, token, anahtar veya bağlantı taşımaz.
- **`true`**: veritabanı katmanı her SQL ifadesini değerleriyle, anahtarlar ve tokenlar dahil, günlüğe yazar. Yalnızca geliştirme için, gerçek müşterili sunucuda asla.

### Başlangıç hataları {#errors-at-start}

Panelin kullanamayacağı bir değer onu başlangıçta `journalctl -u wui` içinde bir satırla durdurur, örneğin `config: WUI_COLLECT_INTERVAL is 500ms, minimum is 1s`. Böyle her mesaj [Hatalar → Panelin başlatılması](/tr/reference/errors#starting-the-panel)'ndadır.

## Hangi değer üstün gelir {#which-value-wins}

Panelin nerede yanıt verdiği (dinleme adresi, port, sahip portu, temel yol, sertifika, güvenilen proxy'ler) için sıra:

1. Ayarlar sayfasının kaydettiği, **Ayarlar → Genel**, `PUT /api/settings` veya `wui setting set` ile.
1. `/etc/wui/wui.env`.
1. Birimin `Environment=` satırları.
1. Yukarıdaki varsayılanlar.

Boş kaydedilen değer ortamın değerine dokunmaz. Yani panelde değiştirilen port yeniden kurulumlarda kalır ve ortam yalnızca yeni kurulumun çalıştığıdır. Kaydedilen bu değerler bir sonraki başlatmada uygulanır: panelde **Yeniden başlat**'a basın (`POST /api/panel/restart`) veya `systemctl restart wui` çalıştırın. `wui setting show` sonucu yazdırır.

## Panel ayarları (`settings` tablosu) {#panel-settings-settings-table}

Her satır bir `key` ve metin `value`'dur. **JSON** sütunu `GET` / `PUT /api/settings` içindeki alan adıdır. Ayrışmayan saklı değer yok sayılır; tek hatalı satır paneli asla durdurmaz.

### Erişim ve görünüm {#access-and-display}

| Anahtar | JSON | Varsayılan | Sınırlar | Anlamı |
|---|---|---|---|---|
| `panel.listen` | `webListen` | (ortam) | Bir IP adresi | Dinleme IP'si. Sonraki başlatmada uygulanır. |
| `panel.domain` | `webDomain` | (boş) | | Panelin alan adı. |
| `panel.port` | `webPort` | (ortam) | 0 ile 65535 | Panelin portu. Sonraki başlatmada uygulanır. |
| `panel.ownerPort` | `ownerPort` | 0 (yok) | 0 ile 65535, panel portu değil | Yalnızca sahip için port. Sonraki başlatmada uygulanır. |
| `panel.basePath` | `webBasePath` | (ortam) | `/panel/` gibi tek parça | Gizli yol. Sonraki başlatmada uygulanır. |
| `panel.certFile` / `panel.keyFile` | `webCertFile` / `webKeyFile` | (ortam) | | TLS çifti. Sonraki başlatmada uygulanır. |
| `panel.trustedProxies` | `trustedProxyCIDRs` | (ortam) | Virgülle ayrılmış adresler veya CIDR'ler | İletme başlıklarını kim ayarlayabilir. |
| `panel.sessionMinutes` | `sessionMaxAge` | 720 | 1 ile 525600 | Oturumun dakika olarak ömrü. `panel.sessionHours` eski birimdir, taşımak için bir kez okunur. |
| `panel.defaultLocale` | `defaultLocale` | `WUI_DEFAULT_LOCALE` | `en`, `fa` | Varsayılan arayüz dili. |
| `panel.outbound` | `panelOutbound` | (boş: doğrudan) | Giden bağlantı etiketi | Panelin kendi trafiğinin çıktığı giden bağlantı. |
| `panel.pageSize` | `pageSize` | 25 | 0 ile 1000; 0 her şeyi gösterir | Tablo sayfası başına satır. |
| `panel.timeLocation` | `timeLocation` | (boş: sunucunun dilimi) | `Asia/Tehran` gibi bir IANA dilimi | Zamanlanmış işlerin çalıştığı saat dilimi. |
| `panel.datepicker` | `datepicker` | `gregorian` | `gregorian`, `jalalian` | Tarihlerin gösterildiği takvim. |
| `panel.expireDiffDays` | `expireDiff` | 3 | 0 veya daha büyük | Müşterinin tükeniyor sayıldığı kalan gün. |
| `panel.trafficDiffGB` | `trafficDiff` | 1 | 0 veya daha büyük | Müşterinin tükeniyor sayıldığı kalan GB. |
| `panel.informEnable` / `panel.informURI` | `externalTrafficInformEnable` / `externalTrafficInformURI` | kapalı | URI `http://` veya `https://` ile başlar | Her kullanım toplamasını bu adrese POST eder. |

### Yeni müşteri varsayılanları {#defaults-for-new-customers}

| Anahtar | JSON | Varsayılan | Sınırlar |
|---|---|---|---|
| `client.defaultQuotaBytes` | `defaultQuotaBytes` | 0 (sınırsız) | bayt |
| `client.defaultExpiryDays` | `defaultExpiryDays` | 0 (hiç) | 0 ile 3650 |
| `client.defaultDeviceLimit` | `defaultDeviceLimit` | 1 | 1 ile 64 |
| `client.defaultRateBitsPerSec` | `defaultRateBitsPerSec` | 0 (hız sınırı yok) | saniyede bit |
| `client.defaultResetCycle` | `defaultResetCycle` | `none` | `none`, `daily`, `weekly`, `monthly` |
| `client.defaultInterfaceId` | `defaultInterfaceId` | 0 (yok) | tünel kimliği |

### Telegram botu (`notify.*`) {#telegram-bot-notify}

| Anahtar | JSON | Varsayılan | Anlamı ve sınırları |
|---|---|---|---|
| `notify.enabled` | `notifyEnabled` | kapalı | Açıkken sohbet kimliği gerekir. |
| `notify.botToken` | `notifyBotToken` | | Yalnızca yazılır: `********` olarak geri okunur; `********` göndermek saklıyı korur. |
| `notify.chatId` | `notifyChatId` | | Mesajların gideceği yer. |
| `notify.kinds` | `notifyKinds` | yok | Gönderilecek olay türleri, virgülle ayrılmış. |
| `notify.lang` | `notifyLang` | `en` | `en` veya `fa`. |
| `notify.apiServer` | `notifyAPIServer` | (Telegram'ınki) | `api.telegram.org`'un yerini alır; `http://` veya `https://` ile başlar. |
| `notify.runTime` | `notifyRunTime` | `@daily` | Periyodik raporun zamanı: crontab satırı veya `@hourly`, `@daily`, `@weekly`, `@monthly`, `@every 30m`. |
| `notify.backup` / `notify.backupTime` | `notifyBackup` / `notifyBackupTime` | kapalı | Veritabanını bu zamanlamayla sohbete gönderir (aynı biçimler; 10 dakikadan sık değil; açıkken zorunlu). |
| `notify.cpuThreshold` / `notify.memoryThreshold` / `notify.outboundDownThreshold` | `notifyCPUThreshold` / `notifyMemoryThreshold` / `notifyOutboundDownThreshold` | 80 / 80 / 50 | Yüzde, 0 ile 100. Bale botuyla ortak. |
| `notify.backupLastAt` / `notify.backupLastSchedule` | | | Botun tuttuğu: son otomatik yedeğin ne zaman ve hangi zamanlamayla gittiği. |

### Bale botu (`bale.*`) {#bale-bot-bale}

Bale, bot API'si Telegram'ınkiyle eşleşen bir İran mesajlaşma uygulamasıdır. Anahtarları Telegram'ınkileri kendi botu ve sohbetiyle yansıtır: `bale.enabled` (`baleEnabled`, sohbet kimliği gerekir), `bale.botToken` (`baleBotToken`, yalnızca yazılır), `bale.chatId` (`baleChatId`), `bale.kinds` (`baleKinds`), `bale.lang` (`baleLang`, varsayılan `fa`), `bale.runTime` (`baleRunTime`, varsayılan `@daily`), `bale.backup` / `bale.backupTime` (`baleBackup` / `baleBackupTime`, varsayılan `@daily`) ve botun tuttuğu `bale.backupLastAt` / `bale.backupLastSchedule`.

### E-posta (`mail.*`) {#email-mail}

| Anahtar | JSON | Varsayılan | Sınırlar |
|---|---|---|---|
| `mail.enabled` | `mailEnabled` | kapalı | Açıkken: sunucu, gönderen adresi (veya kullanıcı adı) ve alıcı zorunlu. |
| `mail.host` / `mail.port` | `mailHost` / `mailPort` | / 587 | port 0 ile 65535 |
| `mail.username` / `mail.password` | `mailUsername` / `mailPassword` | | parola, bot tokenı gibi yalnızca yazılır |
| `mail.from` / `mail.fromName` / `mail.to` | `mailFrom` / `mailFromName` / `mailTo` | | |
| `mail.encryption` | `mailEncryption` | `starttls` | `starttls`, `tls`, `none` |
| `mail.kinds` | `mailKinds` | yok | e-postalanacak olaylar |

### Yedekler {#backups}

| Anahtar | JSON | Varsayılan | Sınırlar |
|---|---|---|---|
| `backup.everyHours` | `backupEveryHours` | 24 | 0 ile 720; 0 kapalı |
| `backup.keep` | `backupKeep` | 7 | 0 ile 365 |

Yedek parolası bir ayar değildir: `/var/lib/wui/keys/` içindeki `backup.password` dosyasıdır, asla veritabanında veya yedekte değil. `PUT /api/backups/password` ile ayarlayın (en az 10 karakter).

### Abonelik servisi (`sub.*`) {#subscription-service-sub}

**Abonelikler** ayar sayfasında veya `PUT /api/subscription` ile ayarlanır.

| Anahtar | JSON | Anlamı |
|---|---|---|
| `sub.enabled` | `enabled` | Müşteri bağlantılarını sunar. |
| `sub.path` | `path` | Servisin yanıt verdiği yer, varsayılan `/subscribe/`. Sonraki istekte geçerli. |
| `sub.host` | `host` | Her bağlantıya konan ana makine; boş panele ulaşılan adrestir. |
| `sub.title` | `title` | Uygulamaların gösterdiği profil adı. |
| `sub.updateHours` | `updateHours` | Uygulamalara ne sıklıkla yeniden çekeceği söylenir. |
| `sub.reverseProxyUri` | `reverseProxyUri` | Önde proxy varken genel ön ek. |
| `sub.listen` / `sub.port` / `sub.certFile` / `sub.keyFile` | `listen` / `port` / `certFile` / `keyFile` | Kendi dinleyicisi (port 0: panelinki). Başlangıçta uygulanır. |
| `sub.encode` | `encode` | Metin abonelikleri base64 döndürür. |
| `sub.supportUrl` / `sub.profileUrl` / `sub.announce` | `supportUrl` / `profileUrl` / `announce` | Müşteri uygulamasında gösterilir. |
| `sub.template` | `template` | Müşteri sayfasının tarayıcıdaki görünümü. |
| `sub.former` | `former` | Hâlâ yanıt verilen en fazla 5 eski adres; eski bağlantılar çalışır. |

### Yönlendirme (`routing.*`) {#routing-routing}

**Yönlendirme** sayfasında veya `PUT /api/routing` ile ayarlanır: `routing.blockBitTorrent`, `routing.blockIps`, `routing.blockDomains`, `routing.blockPorts`, `routing.directIps`, `routing.directDomains`, `routing.defaultOutbound`, `routing.ipv4Domains`, `routing.failClosed`, `routing.splitMode`, `routing.splitList`, `routing.splitOutbound`. Bkz. [Yönlendirme](/tr/panel/routing).

### Panelin kendisinin tuttukları {#kept-by-the-panel-itself}

Bunları form değil panel yazar. Düzenlemeyin.

| Anahtar | Tuttuğu |
|---|---|
| `engine.settings` | Tek JSON belgesi olarak motor ayarları (`GET` / `PUT /api/engine`). |
| `provider.warp`, `provider.nord`, `provider.pia` | WARP cihazı ve NordVPN ile PIA hesapları. |
| `nodes.mtls_ca_cert`, `nodes.mtls_ca_key`, `nodes.mtls_client_cert`, `nodes.mtls_client_key` | Bu panelin düğüm otoritesi ve istemci sertifikası. |
| `nodes.mtls_trust_ca` | Yönetici panelin sunması gereken otorite (`POST /api/nodes/mtls/trust`). |
| `nodes.panelTag` | 3x-ui ve Pasarguard düğümlerinde bu panelin etiketi. |
| `sharing.historyImport` | Sunucu günlüğünün paylaşım kaydına geri okunduğu. |
| `usage.files_since` | Dosya başına kullanım sayımının başladığı zaman. |

`auth.jwt_secret` emekliye ayrıldı: 3.0'dan beri oturum anahtarı `/var/lib/wui/keys/session.key` dosyasıdır ve satır başlangıçta kaldırılır.

## Yollar {#paths}

| Yol | Ne |
|---|---|
| `/usr/local/bin/wui` | Panel. |
| `/usr/local/bin/w-ui` | Menü. |
| `/etc/systemd/system/wui.service` | Birim. `wui-l2tp`, `wui-firewall` ve `wui-update` yanındaki root yardımcılardır. |
| `/etc/wui/` | `wui.env`, `db.env`, `certs/`, `install-result.env`. |
| `/var/lib/wui/` | `wui.db`, `keys/`, `openvpn/`, `l2tp/`, `geoip/`, `hops/`, `history.gob`. |
| `/var/lib/wui/keys/` | Oturum imzalama anahtarı ve yedek parolası. Asla arşivlenmez, üzerine asla geri yüklenmez. |
| `/var/backups/wui/` | Zamanlanmış yedekler. |
| `/var/log/wui/` | fail2ban'in engel günlüğü. |
| `/root/.acme.sh/` | acme.sh ve yenileme durumu. |

## Adım adım: paneli başka porta taşıma {#walkthrough-move-the-panel-to-another-port}

1. **Ayarlar → Genel**'i açın, portu ayarlayıp kaydedin. Ya da sunucuda: `wui setting set --port 2087`.
1. Paneli yeniden başlatın: **Yeniden başlat** düğmesi veya `systemctl restart wui`.
1. Yeni adresi açın. `wui setting show` onu `listen`, `port` ve `basePath` olarak yazdırır.
1. Güvenlik duvarı açıksa önce yeni portu açın: `w-ui` → 23.
