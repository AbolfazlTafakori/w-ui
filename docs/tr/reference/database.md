---
description: "W-UI veritabanının nerede durduğu (SQLite veya PostgreSQL), içindeki her tablo, yedeklerin taşıdığı taşınabilir döküm biçimi ve içine güvenle nasıl bakılacağı."
---

# Veritabanı {#database}

Bu sayfa W-UI veritabanını anlatır: üzerinde çalıştığı iki motor, her tablo ve ne tuttuğu, yedeğin taşıdığı taşınabilir döküm, şemanın nasıl yükseltildiği ve bir şeyi bozmadan veriyi kendiniz nasıl okuyacağınız.

## Veritabanı ne için {#what-the-database-is-for}

**Veritabanı**, bir programın kayıtlarını tuttuğu yerdir. W-UI bildiği her şeyi orada tutar: müşteriler, cihazları ve anahtarları, tüneller, bayiler, ayarlar, kullanım geçmişi. **Doğruluk kaynağıdır**: çekirdekteki güvenlik duvarı kuralları ve tünel ayarları ondan her iki saniyede bir yeniden kurulur (bkz. [Sınırlar nasıl uygulanır](/tr/reference/how-it-works)); veritabanı ne diyorsa sunucu onu yapar.

## İki motor {#the-two-engines}

| Motor | Ne zaman | Nerede |
|---|---|---|
| **SQLite** (varsayılan) | Müşteri sayısı birkaç bine kadar olan her panel. Kurulacak veya çalıştırılacak bir şey yok. | Tek dosya, `/var/lib/wui/wui.db`; panel çalışırken `-wal` ve `-shm` eşlikçileriyle. Yalnızca panelin kendi kullanıcısı okuyabilir. |
| **PostgreSQL** | Kullanım yazıcısının ekleme hızının tek dosyayı aştığı büyük paneller. | Aynı makinede veya başka yerde bir sunucu. Bağlantı dizesi `/etc/wui/db.env` içindeki `WUI_DB_SOURCE`'tur; yalnızca root okuyabilir. |

PostgreSQL'i kurulumda `--db postgres` ile veya sonradan `w-ui` → 25 (**PostgreSQL**) → 1 (sunucuyu ve `wui` veritabanını kurar) ve 2 (**Migrate SQLite -> PostgreSQL**) ile seçin. 10. öğe geri taşır. Motor `WUI_DB_DRIVER`'dır (bkz. [Yapılandırma](/tr/reference/configuration)). Sürekli entegrasyon ikisini de kurup sınar.

## Tablolar {#tables}

Panelin oluşturduğu biçimiyle her tablo. Adlar `internal/database/model` içindeki model adlarıdır; çoğul ve alt çizgili.

| Tablo | Tuttuğu |
|---|---|
| `nodes` | Bu panel ve yönettiği her sunucu: W-UI panelleri, 3x-ui ve Pasarguard düğümleri, adresleri, token özeti ve son yoklama. |
| `interfaces` | Tüneller: ad, protokol, port, alt ağ, kip, anahtarlar, AmneziaWG parametreleri, OpenVPN'in otoritesi ve sunucu sertifikası, gizli taşıma ve her protokolün kendi ayarları. |
| `clients` | Müşteriler: ad, kota, kullanım, bitiş tarihi veya süre, cihaz sınırı (`device_limit`), sıfırlama döngüsü, hız sınırı, durum, abonelik tokenı, Telegram kimliği, sahibi. |
| `accounts` | Tünel başına müşteri cihazı başına bir satır: anahtarları veya oturum bilgisi, adres, taşıma sırrı, son el sıkışma. |
| `user_subs` | Birkaç kişilik bir plandaki tek tek kullanıcıların bağlantıları: kullanıcı başına, adıyla bir satır. |
| `traffic_samples` | Kullanım geçmişi. |
| `ip_leases` | Hangi tünel adresinin hangi cihaza verildiği. |
| `admins` | Sahip, yöneticiler ve bayiler: bcrypt parola özeti, ikinci faktör, rol, üst sınırlar ve açık olup olmadıkları. |
| `admin_interfaces` | Her bayinin veya yöneticinin hangi tüneller üzerinde satış yapabileceği. |
| `admin_menu_permissions` | Sahibin her yöneticiye izin verdiği sayfalar. |
| `api_tokens` | Sahibin makine tokenlarının (`wui_`) özetleri. |
| `operator_tokens` | Operatörlerin kendi tokenlarının (`wuo_`) özetleri, bitiş ve son kullanım bilgisiyle. |
| `operator_actions` | Yöneticilerin ve bayilerin neyi değiştirdiği: işlem ve nasıl sonuçlandığı; gönderilen içerik asla. 90 gün tutulur. |
| `capacity_accounts` | Her operatörün kullanıcıları ve tokenları: verilen, kullanımda, aktarılan. |
| `capacity_entries` | Bu sayıların her hareketi; her sayı girdilerinin toplamıdır. |
| `groups` | Gruplar, notlarıyla. |
| `client_groups` | Kim hangi grupta: grup başına müşteri başına bir satır. |
| `account_endpoints` | Her cihazın en son nereden görüldüğü, paylaşım tespiti için. |
| `sharing_events` | Paylaşım geçmişi: bir cihazın birkaç yerden görüldüğü veya beklemeye alındığı her durum; müşteri silindikten sonra da tutulur. |
| `outbounds` | Sunucudan çıkış yolları: WireGuard atlamaları, proxy'ler, sağlayıcı atlamaları ve yerleşik `direct` ile `blocked`. |
| `outbound_subs` | Giden abonelikler: zamanlanmış olarak çekilip giden bağlantı üreten bir URL. |
| `balancers` | Trafiği birkaç giden bağlantıya yayan etiketler. |
| `routing_rules` | Değerlendirme sırasıyla yönlendirme kuralları. |
| `hosts` | Tünel başına müşterilere verilen genel adresler. |
| `settings` | Her panel ayarı `key` / `value` olarak. Her anahtar [Yapılandırma](/tr/reference/configuration#panel-settings-settings-table) sayfasında listelenir. |
| `schema_migrations` | Bu veritabanının hangi şema geçişlerinden geçtiği. |

Oturumların imzalandığı anahtar ve yedek parolası veritabanında değildir: `/var/lib/wui/keys/` içindeki dosyalardır; çalınan bir yedek ikisini de taşımaz.

## Şema yükseltmeleri {#schema-upgrades}

Panel başlarken modellerindeki yeni tabloları, sütunları ve indeksleri ekler, sonra numaralı geçişlerini birer kez çalıştırıp `schema_migrations` içine kaydeder. Hiçbir şey asla silinmez; böylece eski bir yedek daha yeni bir panele geri yüklenir. Panelin artık kullanmadığı ayarlar başlangıçta kaldırılır (bugün: `auth.jwt_secret`).

## Döküm biçimi {#the-dump-format}

Yedek, mümkün olduğunda veritabanını iki kez taşır: SQLite dosyasının kendisi ve iki motora da, daha yeni bir W-UI'ye de geri yüklenen **taşınabilir döküm**. PostgreSQL'de döküm tek kopyadır. Tek bir salt okunur anlık görüntüden, bir seferde bir tablo olmak üzere okundukça yazılır; böylece müşteriler değişirken bile tutarlıdır.

Arşivin içinde döküm `wui-dump/` altında parçalar halindedir (`00001.jsonl`, `00002.jsonl`, …, her biri en fazla 8 MiB); sırayla okunduğunda tek bir JSON satırı akışıdır:

```
{"wui":"dump","format":2,"version":"3.2.1","driver":"postgres","takenAt":"..."}
{"table":"clients","columns":["id","name",...]}
[1,"alice",...]
{"end":"clients","rows":1,"sha256":"..."}
...
{"complete":true,"tables":24,"rows":12345}
```

| Satır | Anlamı |
|---|---|
| Başlık | Her zaman ilk, `{"wui":"dump"` ile başlar. `format` `2`'dir; okuyan daha yenisini reddeder. |
| `{"table":…,"columns":[…]}` | Bir tablo başlar; sütun adları sırayla. |
| `[…]` | Bir satır, değerler sütun sırasıyla. Dizeler, mantıksal değerler ve `null` JSON olarak; sayılar saklandığı gibi; zamanlar nanosaniyeli RFC 3339; baytlar `{"b":"<base64>"}` olarak. |
| `{"end":…,"rows":N,"sha256":"…"}` | Tablo biter: satır sayısı ve satır satırlarının SHA-256'sı. |
| `{"complete":true,…}` | Akış tamdır. |

Yükleme ilerledikçe her sayıyı ve sağlama toplamını denetler ve tek bir işlemde çalışır: kesik, bozuk veya değiştirilmiş dosya reddedilir ve veritabanı olduğu gibi kalır, asla yarım yüklenmez. `wui backup check FILE` aynı denetimi geri yüklemeden çalıştırır. Eski sürümlerden arşivler bunun yerine `wui-export.json` (her tablo tek JSON belgesinde) taşır; onlar da hâlâ geri yüklenir.

## İçine bakmak {#looking-inside}

SQLite için:

```bash
apt install sqlite3
sqlite3 /var/lib/wui/wui.db '.tables'
sqlite3 -header /var/lib/wui/wui.db 'select id,name,status,quota_bytes,used_bytes from clients;'
```

PostgreSQL için DSN'yi `/etc/wui/db.env` dosyasından okuyup onunla `psql` kullanın.

::: danger Rahatça okuyun; yalnızca panel durmuşken yazın
Panel veritabanı ne diyorsa onu uygular. Satırları yalnızca panel durmuşken (`systemctl stop wui`), yalnızca nedenini biliyorsanız ve önce yedek alarak değiştirin. Neredeyse her şeyin onu güvenle değiştiren bir API uç noktası vardır; onu tercih edin.
:::

## Yedekler {#backups}

Zamanlanmış yedekler `/var/backups/wui/` içine `wui-backup-YYYYMMDD-HHMMSS.tar.gz`, yedek parolası ayarlıysa `….tar.gz.enc` olarak gider. **Ayarlar → Yedekler** ne sıklıkla ve kaç tane tutulacağını belirler; Telegram veya Bale botu her birini alabilir. Panelden veya menüden geri yükleyin, arşivi asla elle açarak değil: **Yedekleme ve geri yükleme** → **Dosya seç**, `w-ui backup` → 2 veya `wui backup restore FILE`. Bkz. [Yedekleme ve geri yükleme](/tr/operations/backup-restore).

## Başka sunucuya taşıma {#moving-to-another-server}

Yeni sunucuya kurup yedeği orada geri yükleyin. Tüneller aynı anahtar ve portlarla açılır; DNS veya uç nokta adresi yeni makineyi gösterince müşteri yapılandırmaları çalışmaya devam eder. Bkz. [Paneli başka sunucuya taşıma](/tr/examples/move-server).
