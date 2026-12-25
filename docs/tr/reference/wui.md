---
description: "wui ikili dosyası: argümansız çalıştırınca panelin kendisi; alt komutla bir araç. Her alt komut, her bayrak, her birinin yazdırdığı ve yanıtladığı sinyaller."
---

# `wui` ikili dosyası {#the-wui-binary}

Bu sayfa `wui` programının kendisini belgeler: paneli çalıştırma, her alt komut ve bayrak, her birinin ne yazdırdığı ve ne zaman başarısız olduğu, systemd'nin sizin için çalıştırdığı alt komutlar ve çalışan panelin yanıtladığı sinyaller.

## Nedir {#what-it-is}

`wui` tek bir dosyadır, `/usr/local/bin/wui`: web arayüzü içine gömülü, başka kütüphane istemeyen statik ikili. Argümansız çalıştırılınca **panelin kendisidir**. Alt komutla çalıştırılınca `w-ui` menüsünün, kurulum betiğinin ve sizin terminalden kullanabileceğiniz bir araçtır.

::: tip Alt komut hangi panelde çalışır
`setting`, `admin`, `token` ve `backup` bu sunucuda kurulu panelde çalışır: veritabanının yerini servisinden, `wui.service`'ten okurlar. root olarak çalıştırın. Başka bir panel için onun `WUI_*` ortamını ayarlayın (bkz. [Yapılandırma](/tr/reference/configuration)):
```bash
set -a; . /etc/wui/wui.env 2>/dev/null; . /etc/wui/db.env; set +a
WUI_DATA_DIR=/var/lib/wui wui setting show
```
`w-ui` menüsü aynı işleri yapar. 3.4.4'e kadar bu ortam olmadan çalıştırılan alt komut `./data` içinde boş bir veritabanı oluşturup onun üzerinde başarı bildiriyordu. Servis çalışırken yalın `wui` çalıştırmak ikinci bir panel başlatır, o da reddeder: `another W-UI panel is already running here`.
:::

## Her alt komut {#every-subcommand}

```
wui                              run the panel
wui setting show                 print the effective configuration
wui setting show --json          the same, as JSON
wui setting set [flags]          change where the panel answers (applied at the next start)
wui setting reset                forget every panel setting; the admin account and the customers are kept
wui admin reset [flags]          reset the administrator account
wui token issue --name NAME      mint an API token, printed once
wui backup create [--dir DIR]    take a backup, the same archive the panel takes; prints its path
wui backup list [--dir DIR]      the backups in that directory
wui backup check FILE            read an archive through without restoring it
wui backup restore FILE          stage a restore; applied when the panel next starts
wui version                      print the version (also -v, --version)
wui help                         print the usage (also -h, --help)
wui keygen                       make a release-signing key pair
wui sign <binary>                sign a build, for a release
wui verify <binary> <sig>        check a build against the key this panel was built with
wui apply-update DATA_DIR        run by wui-update.service
wui l2tp-agent DATA_DIR          run by wui-l2tp.service
wui pptpd CONF                   started by the l2tp agent
wui xray-agent DATA_DIR          run by wui-xray-agent.service
wui singbox-agent DATA_DIR       run by wui-singbox-agent.service
wui masque-agent DATA_DIR        run by wui-masque.service
wui firewall-sync DATA_DIR       run by wui-firewall.service
```

## `setting show` {#setting-show}

Panelin gerçekte çalıştığı yapılandırmayı yazdırır: ortam, üzerine panelin başlangıçta yaptığı gibi ayar sayfasının kaydedilmiş değerleri serilmiş. Satır başına bir `name: value`; `w-ui` betiği bunu ayrıştırır:

| Satır | Anlamı |
|---|---|
| `listen`, `listenIP`, `port` | Panelin yanıt verdiği adres. |
| `basePath` | Gizli yol. |
| `scheme`, `cert`, `key` | `http` veya `https` ve sertifika dosyaları. |
| `subEnabled`, `subPort`, `subPath` | Abonelik servisi. |
| `dataDir`, `dbDriver`, `dbSource` | Veri ve veritabanı (parola `redacted` olarak). |
| `collectInterval`, `defaultLocale`, `logLevel`, `logFormat` | Ortamdan. |
| `admin` | İlk yöneticinin kullanıcı adı veya `(none)`. |
| `interfaces`, `clients`, `activeClients`, `accounts` | Sayılar. |

`--json` `listen`, `dataDir`, `dbDriver`, `dbSource`, `collectInterval`, `defaultLocale`, `logLevel`, `logFormat`, `scheme`, `tls`, `tlsCert`, `tlsKey`, `basePath`, `subEnabled`, `subPort`, `subPath`, `admin`, `interfaces`, `clients`, `accounts`, `activeClients` anahtarlarıyla tek JSON nesnesi yazdırır.

## `setting set` {#setting-set}

**Ayarlar → Genel** ve abonelik ayarlarıyla aynı değerleri tarayıcısız kaydeder. Ortama üstün gelir ve sonraki başlatmada uygulanır.

| Bayrak | Anlamı |
|---|---|
| `--listen ADDR` | Bağlanılacak adres (her adres için `0.0.0.0`). |
| `--port N` | Port. |
| `--base-path PATH` | Panelin sunulduğu gizli yol. |
| `--cert FILE` | TLS sunulacak sertifika. |
| `--key FILE` | Özel anahtarı. |
| `--no-tls` | Sertifikayı unutup düz HTTP sunar. |
| `--sub-enable` | Müşteri abonelik bağlantılarını sunar. |
| `--sub-disable` | Sunmayı durdurur. |
| `--sub-port N` | Abonelik servisinin kendi portu (`0`: panel portu). |
| `--sub-listen ADDR` | Bağlandığı adres (varsayılan: her adres). |
| `--sub-cert FILE` | O port için sertifika (varsayılan: panelinki). |
| `--sub-key FILE` | Özel anahtarı. |

Panelin nerede olacağıyla yanıtlar, örneğin `saved; from the next start the panel answers at https://vpn.example.com:2053/k3x9/`, abonelik servisi için `saved; the subscription service is off` veya nerede sunulacağı. Sonra `systemctl restart wui` çalıştırın.

## `setting reset` {#setting-reset}

Her panel ayarını (port, yol, sertifika, oturum süresi, varsayılanlar) unutur, yöneticiyi ve her müşteriyi korur. `reset N panel settings; the environment's values apply from the next start` yazdırır. `w-ui` menüsünün 9. öğesi bunu çalıştırır.

## `admin reset` {#admin-reset}

Yöneticinin oturum bilgisini sıfırlar ya da yoksa oluşturur.

| Bayrak | Anlamı |
|---|---|
| `--username NAME` | Yöneticinin adı (varsayılan: güncelini koru). |
| `--password PASS` | Yeni parola, en az 8 karakter (varsayılan: üretip yazdır). |
| `--password-stdin` | Parolayı süreç listesinde görünmesin diye standart girdiden okur. `--password` ile birlikte kullanılmaz. |
| `--reset-two-factor` | İki adımlı sırrı da unutur; hesap yalnızca parolayla girer. |
| `--quiet` | Başarıda hiçbir şey yazdırmaz. |

`username: …` ve `password: …` yazdırır, parolayı ürettiyse `note: this password was generated and is shown once`. Hatalar: `admin reset: use --password or --password-stdin, not both`, `admin reset: --password-stdin was given nothing to read`, `admin reset: password must be at least 8 characters`.

```bash
echo 'a-long-new-password' | wui admin reset --password-stdin --reset-two-factor
```

## `token issue` {#token-issue}

```
wui token issue --name NAME [--quiet]
```

Otomasyon için sahibin API tokenını (`wui_…`) basar: `token "NAME" issued; it is shown once:`, token ve nasıl gönderileceği (`Authorization: Bearer <token>`). `--quiet` yalnızca tokenı yazdırır. `issue` olmadan: `token: want "issue --name NAME"`. Bkz. [API](/tr/reference/api).

## `backup` {#backup}

| Alt komut | Yaptığı |
|---|---|
| `create [--dir DIR]` | Panelin zamanlayıcısının yazdığı arşivin aynısını yazıp yolunu yazdırır: varsa SQLite anlık görüntüsü, sunucu dosyaları ve taşınabilir veritabanı dökümü; her iki veritabanı motorundaki panele ve daha yeni W-UI'ye geri yüklenir. Yedek parolası ayarlıysa mühürlü. Varsayılan dizin: `WUI_BACKUP_DIR`. |
| `list [--dir DIR]` | Arşiv başına bir satır: ad, bayt boyutu ve ne zaman alındığı. |
| `check FILE` | Arşivi geri yüklemeden okur: bütün mü, veritabanı kopyası her tablonun sağlama toplamıyla uyuşuyor mu. `ok: …` ile tablo ve satır sayısını yazdırır. |
| `restore FILE [--move-addresses]` | Arşivi yedek dizinine kopyalar, denetler, güncel verinin kopyasını yanında tutar ve hazırlar; sonraki başlatma uygular. `staged N files from …; the current data is kept at …` ve `restart the panel to apply it: systemctl restart wui` yazdırır. |

Geri yükleme varsayılan olarak bu sunucunun kendi adreslerini (tünel uç noktaları) arşivinkilerin yerine korur, çünkü geri yüklemenin olağan nedeni eski makinenin gitmiş olmasıdır. `--move-addresses` bir makineyi diğerine kopyalamak için arşivinkileri de alır. Panele erişim biçimi her durumda korunur. Dosya bayraklardan önce veya sonra gelebilir. Bkz. [Yedekleme ve geri yükleme](/tr/operations/backup-restore).

## Sürüm imzalama {#release-signing}

Bu üçü sürüm derlemek ve denetlemek içindir; operatör nadiren ihtiyaç duyar.

| Komut | Yaptığı |
|---|---|
| `wui keygen` | Yeni Ed25519 anahtar çifti yazdırır: sürümleri derlemek için açık yarı (`-ldflags "-X github.com/abolfazl/w-ui/internal/update.PublicKey=…"`) ve `WUI_SIGNING_KEY=…` olarak özel yarı. Hiçbir şey saklanmaz. |
| `wui sign <binary>` | Derlemeyi `WUI_SIGNING_KEY` ile imzalayıp `<binary>.sig` yazar. |
| `wui verify <binary> <sig>` | Derlemeyi bu panelin derlendiği anahtara karşı denetler. İmzalıysa `signature ok` yazdırıp 0 ile çıkar. |

Panel güncellemeyi yalnızca imzası içine gömülü anahtarla uyuşunca kurar; bkz. [Güncelleme](/tr/guide/update).

## systemd'nin çalıştırdıkları {#run-by-systemd}

Bunları elle çalıştırmazsınız.

| Komut | Çalıştıran | Yaptığı |
|---|---|---|
| `wui apply-update DATA_DIR` | root olarak `wui-update.service` | Panelin `DATA_DIR/update` içine indirdiği güncellemeyi kurup yeniden başlatır. |
| `wui l2tp-agent DATA_DIR` | böyle bir tünel varken root olarak `wui-l2tp.service` | Panelin `DATA_DIR/l2tp` içinde tarif ettiği L2TP/IPsec, PPTP, IKEv2 ve OpenConnect tünellerini çalıştırır. Bkz. [Sınırlar nasıl uygulanır](/tr/reference/how-it-works). |
| `wui pptpd CONF` | Ajan | W-UI'nin kendi PPTP sunucusu, bir tünelin yapılandırmasıyla. |
| `wui xray-agent DATA_DIR` | bir Xray girişi varken root olarak `wui-xray-agent.service` | xray yapılandırmasını `DATA_DIR/xray`'den yazıp `wui-xray.service` olarak çalıştırır. |
| `wui singbox-agent DATA_DIR` | bir sing-box girişi varken root olarak `wui-singbox-agent.service` | Aynısı, `DATA_DIR/singbox` ve `wui-singbox.service` için. |
| `wui masque-agent DATA_DIR` | bir MASQUE girişi varken root olarak `wui-masque.service` | `DATA_DIR/masque`'den MASQUE sunucusudur. |
| `wui firewall-sync DATA_DIR` | root olarak `wui-firewall.service` | ufw veya firewalld açıkken tünel portlarını geçirir. |

## Sinyaller {#signals}

| Sinyal | Etkisi |
|---|---|
| `SIGHUP` (`systemctl reload wui`) | Paneli durdurmadan her tüneli saklı yapılandırmasından yeniden başlatır. |
| `SIGTERM` / `SIGINT` (`systemctl stop wui`) | Paneli durdurur, tünelleri çalışır bırakır. |
