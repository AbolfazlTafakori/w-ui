---
description: "Yedeğin ne içerdiği, elle veya zamanlanmış olarak nasıl alınacağı, nasıl şifreleneceği, panelden veya terminalden nasıl geri yükleneceği, bir şey değişmeden önce neyin denetlendiği ve arşivin SQLite ile PostgreSQL arasında ve sürümler arasında nasıl taşındığı."
---

# Yedekleme ve geri yükleme {#backup-and-restore}

Bu sayfa bir W-UI yedeğinin ne içerdiğini, yedek almanın her yolunu, parolayla nasıl korunacağını ve aynı ya da yeni bir sunucuya nasıl geri yükleneceğini anlatır. Ayrıca geri yüklemenin bir şeyi değiştirmeden önce yaptığı her denetimi (3.3.0'da derinleştirildi), arşivlerin iki veritabanı motoru ve sürümler arasında nasıl geçtiğini ve her dosyanın nerede durduğunu listeler.

**Yedek**, panelin veritabanını ve veri dizinini tutan tek bir arşiv dosyasıdır. Yeniden üretilemeyen tek şey budur: arayüzlerin özel anahtarları ve her müşterinin kimlik bilgileri. Bunları kaybederseniz her müşteriye yeni dosya verilmesi gerekir. İkili dosya, paketler ve sertifika değiştirilebilir; yedek değiştirilemez. Arşive parola dosyası gibi davranın.

## İçinde ne var {#what-is-in-it}

Tek bir `.tar.gz` (şifreliyse `.tar.gz.enc`):

- **`wui.db`**: tutarlı bir SQLite anlık görüntüsü; yazma sırasında yakalanabilecek ham bir kopya yerine `VACUUM INTO` ile alınır. Yalnızca SQLite panelinden alınan yedeklerde bulunur. Anlık görüntü alınamazsa yerine canlı dosya **arşivlenmez**, çünkü yazma öncesi günlükte (WAL) bekleyen değişiklikler eksik olabilir; veritabanını aşağıdaki döküm taşır. İkisi de olmayan bir yedek yazılmaz ve hata bildirilir.
- **`wui-dump/`**: tüm veritabanının akış hali, en fazla 8 MiB'lık parçalar halinde (`00001.jsonl`, `00002.jsonl`, …). Hangi motor olursa olsun her yedekte vardır; PostgreSQL'de veritabanının kendisidir. Motorları ve sürümleri aşan kopya budur: daha yeni bir panelin eklediği sütun varsayılanında bırakılır, kaldırdığı sütun yok sayılır.
  - **Tek an.** Her tablo tek bir salt okunur işlem (PostgreSQL'de REPEATABLE READ) içinde okunur; böylece müşteriler eklenip silinirken alınan yedek, müşterisi olmayan bir dosya asla tutmaz. Paneli bekleten bir kilit almaz.
  - **Bellekte küçük ve sabit.** Satırlar okundukça yazılır, bellekte bir seferde bir parça: yedi protokolde de dosyası olan 50.000 müşteriyle (2,4 milyon satır) ölçüldüğünde yedek 5 MiB'ın altında bellek tuttu; eski sürümlerin yazdığı JSON kopyası ise bir gigabayttan fazlaydı.
  - **Kesin.** Her sayı, en büyük bayt sayaçları dahil, saklandığı gibi yazılır; her zaman mikrosaniyesine kadar (iki motorun da tuttuğu hassasiyet).
  - **Denetlenmiş.** Her tablo satır sayısı ve satırlarının SHA-256 özetiyle biter, döküm de tamamlandığını söyleyen bir satırla biter. Arşiv denetimi ve her geri yükleme bir şeye dokunmadan önce onu son satırına kadar okur; kesik, bozuk veya değiştirilmiş döküm reddedilir.
  - Eski yedekler bunun yerine her tabloyu tek bir JSON belgesinde tutan **`wui-export.json`** taşır. Onlar da hâlâ geri yüklenir.
- **`/var/lib/wui` içindeki diğer her şey**, örneğin OpenVPN'in PKI ve sunucu dosyaları ile üretilen profiller. Yedeklerin kendisi, SQLite'ın yazma öncesi yan dosyaları, uygulanmayı bekleyen geri yükleme, güncelleme yardımcısını bekleyen güncelleme ve `keys/` dışarıda bırakılır.

::: tip Bir yedekteki hiçbir şey geldiği paneli açmaz
Oturumların imzalandığı anahtar ve yedek parolası, asla arşivlenmeyen ve üzerine asla geri yüklenmeyen `/var/lib/wui/keys/` içinde durur. 3.0'dan önce oturum anahtarı veritabanındaydı; bu yüzden bir yedek, panelinde sahip olarak oturum açmak için kullanılabiliyordu. 3.0 anahtarı dışarı taşıdı ve yenisini üretti; dolayısıyla önceden alınan her yedekteki anahtar hiçbir şeyi açmaz.
:::

## Şifreleme {#encryption}

**Ayarlar → Yedekler** altında bir **Yedek parolası** belirleyin; bundan sonra her arşiv, Telegram'a gönderilenler dahil, onunla şifrelenir. Parola en az 10 karakter olmalıdır.

1. **Ayarlar → Yedekler**'i açın.
2. Parolayı **Yedek parolası** alanına yazıp **Kaydet**'e basın. Panel "Yedek parolası kaydedildi; arşivler bundan sonra şifrelenir" yanıtını verir ve alanda **Arşivler şifreleniyor** görünür.
3. Parolayı bu sunucu dışında bir yere yazın.

Şifrelemeyi durdurmak için **Şifrelemeyi durdur**'a basın; panel "Arşivler artık şifrelenmiyor" gösterir.

Bilmeniz gerekenler:

- Şifreli arşivin adı `….tar.gz.enc` olur, parolasız okunamaz ve kesilmiş veya değiştirilmişse bütünüyle reddedilir.
- Parola `/var/lib/wui/keys/backup.password` içinde tutulur: ne veritabanında ne de herhangi bir yedekte. Ayarlanmadan önce alınan arşivler olduğu gibi kalır.
- **Şifreli arşiv yalnızca aynı parolanın ayarlı olduğu yerde geri yüklenir.** Yeni sunucuda önce parolayı ayarlayın, sonra arşivi yükleyin.
- Parola yoksa arşivler düz `.tar.gz` olur. Telegram botu onları gönderiyorsa bir parola ayarlanana kadar panelin güvenlik uyarıları ve sohbetteki her arşivin açıklaması bunu söyler.
- Uzmanlar için: 64 KiB'lık parçalarda AES-256-GCM; her parça yerine ve son parça olup olmadığına bağlıdır. Anahtar, parolanın ve arşiv başına rastgele bir tuzun scrypt (N=2¹⁵, r=8, p=1) türevidir.

::: danger Tehlike
Parolayı kaybederseniz her şifreli arşiv işe yaramaz olur. Panel dahil hiç kimse onu açamaz.
:::

## Yedek alma {#taking-a-backup}

| Nereden | Nasıl |
|---|---|
| Panel | **Genel bakış → Yedekleme ve geri yükleme → Yedeği indir**: arşiv bilgisayarınıza iner. Ya da **Ayarlar → Yedekler → Şimdi yedekle**: sunucudaki listeye yazar, oradan her arşiv indirilebilir. |
| Zamanlanmış | **Ayarlar → Yedekler**: **Şu sıklıkla yedek al** (sıfır zamanlanmış yedekleri kapatır) ve **Sakla** (kaç arşiv tutulacağı; eskileri her yedekten sonra silinir). `/var/backups/wui` içine yazılır. Zamanlama diskteki en yeni arşivden okunur, bu yüzden paneli yeniden başlatmak onu ertelemez. |
| Terminal | `w-ui backup` → **1. Create a backup**, arşivin yolunu yazdırır. Ya da panelin ortamıyla çalıştırılan `wui backup create` (menü sağlar). |
| Telegram | **Ayarlar → Telegram botu → Yedek** altında ayarlanan zamanda otomatik olarak ([Telegram botu](/tr/panel/telegram#automatic-backup)) ya da botun **💾 DB backup** düğmesiyle hemen. Bkz. [Telegram'a yedek alma](/tr/examples/backup-telegram). |
| Kaldırma | Bir şey silinmeden önce `/root/wui-last-copy-<date>.tar.gz` adlı son bir kopya yazılır. |

Aynı saniyede alınan iki yedek (örneğin zamanlanmış birinin yanında elle alınan, ya da ikisinin yanında bir geri yüklemenin güvenlik kopyası) birbirinin üzerine yazmak yerine farklı adlar (`…-2.tar.gz`) alır.

Sunucudaki arşivleri listelemek için: `w-ui backup` → **3. List backups**; her birinin adını, boyutunu ve zamanını yazdırır.

### Sunucu dışında bir kopya tutun {#keep-a-copy-off-the-server}

Aynı diskteki yedek diskle birlikte ölür. Arşivleri düzenli olarak başka yere kopyalayın. Kendi bilgisayarınızdan:

```bash
scp root@203.0.113.9:/var/backups/wui/*.tar.gz* ./wui-backups/
```

Ya da Telegram botu teslim etsin.

## Geri yükleme {#restoring}

**Geri yükleme**, bu sunucudaki her müşteriyi, anahtarı ve hesabı arşivdekiyle değiştirir. Canlı verinin üzerine asla açılmaz. Arşiv baştan sona denetlenir, önce mevcut durumun bir kopyası (**güvenlik kopyası**) alınır ve dosyalar veri dizininin yanında hazırlanır. **Bir sonraki başlatma** bunları uygular, çünkü veritabanını açık tutan hiçbir şeyin olmadığı tek an odur.

### Panelden {#from-the-panel}

1. Arşiv şifreliyse **Ayarlar → Yedekler → Yedek parolası**'nın arşivin alındığı parola olduğundan emin olun.
2. **Genel bakış → Yedekleme ve geri yükleme**'ye gidin.
3. **Bu sunucunun adreslerini koru** hakkında karar verin (varsayılan olarak açık; aşağıdaki [Adresler](#addresses) bölümüne bakın).
4. **Dosya seç**'e basın, arşivi seçin ve **Geri yükle**'yi onaylayın.
5. Panel arşivi denetler, güvenlik kopyasını alır ve kendini yeniden başlatır. Sayfa tahmini bir süre sonra değil, panel döndüğünde yeniden yüklenir.
6. **Arşivin** yönetici adı ve parolasıyla giriş yapın: hesaplar arşivden gelir.

Sunucuda zaten duran bir arşivi geri yüklemek için satırındaki **Ayarlar → Yedekler → Geri yükle**'yi kullanın. Oradaki **Arşiv yükle** başka bir sunucudan birini listeye ekler.

### Terminalden {#from-the-terminal}

1. Arşivi sunucuya kopyalayın, örneğin `/root/backup.tar.gz`.
2. `w-ui backup` çalıştırın, **2. Restore from a backup** seçip yolu verin.
3. Onaylayın. Menü neyi hazırladığını ve güvenlik kopyasının yerini söyler, paneli yeniden başlatır ve "Restored; the panel is running on the archive's data" der. Panel dönmezse bunu söyler ve `journalctl -u wui -n 50` komutunu işaret eder.

Ya da elle:

```bash
wui backup restore /root/backup.tar.gz
systemctl restart wui
```

`wui backup restore`, `staged N files from …; the current data is kept at …` ve ardından `restart the panel to apply it: systemctl restart wui` yazdırır. Bu sunucununki yerine arşivin adreslerini almak için `--move-addresses` ekleyin. Menü gibi root olarak çalıştırıldığında yazdıkları panelin kendi kullanıcısına verilir, böylece panel hazırlanan geri yüklemeyi okuyabilir.

::: warning Uyarı
Arşivi `tar` ile elle açmayın. Yolları veri dizinine görelidir ve elle açma aşağıdaki her denetimi, güvenlik kopyasını ve temizliği atlar.
:::

### Geri yüklemeden arşiv denetimi {#checking-an-archive-without-restoring}

```bash
wui backup check /root/backup.tar.gz
```

Arşivi baştan sona okur ve örneğin şunu yazdırır: `ok: the archive is whole; its database copy holds 42 tables and 180311 rows, every one matching its checksum (taken … on sqlite, version 3.3.0)`. Yalnızca SQLite dosyası veya `wui-export.json` içeren eski bir arşivde arşivin bütün olduğunu ve geri yüklemenin veritabanını yüklerken denetleyeceğini söyler.

### Neler denetlenir ve başarısız olursa ne olur {#what-is-checked-and-what-happens-if-it-fails}

Bu denetimler bir şey değişmeden önce çalışır. 3.3.0 birkaçını ekledi ve sıkılaştırdı.

- **Arşiv önce bütünüyle okunur.** Kesik, bozuk veya değiştirilmiş arşiv ya da doğru parolası olmayan şifreli arşiv reddedilir ve hiçbir şey hazırlanmaz.
- **Geri yüklenen arşiv asla silinmez**; önce alınan güvenlik kopyası onu tutulan yedek sayısının dışına itecek olsa bile.
- **Arşivdeki veritabanı dosyası önce açılıp denetlenir.** Bozuk olan ya da bu panelin bilmediği veritabanı değişiklikleri olan bir panelden gelen, o anda reddedilir ve hiçbir şey hazırlanmaz; başlamayan bir panelde asla ortaya çıkmaz.
- **Daha yeni bir panelden gelen veritabanı dökümü** bir şey yüklenmeden reddedilir. Önce bu paneli güncelleyin.
- **Yükleme tek bir işlemdir**; geri okunur ve saklanmadan önce yedeğe karşı denetlenir. Başlangıçta reddedilirse onunla geri yüklenen dosyalar eski haline konur ve panel kendi verisi ve kendi dosyalarıyla çalışır.
- **Panelin en son yazdıkları**, veritabanı dosyasının kendisi değiştirilmediği sürece korunur.
- **Yüklemeler** 8 GiB'a kadar arşiv alır; daha büyük dosya sınır adlandırılarak fazla büyük diye reddedilir.
- **Kapatılmış bir tünel veya düğüm ya da hiç cihaz izni olmayan bir müşteri içeren yedek** aynen geri yüklenir. 3.3.0'dan önce böyle bir yedek geri yüklemede reddediliyordu.

Geri yükleme yeniden başlatmadan sonra başarısız olursa önceki veriniz hâlâ `/var/backups/wui/` içindeki güvenlik kopyasındadır: o arşivi aynı şekilde geri yükleyin.

### Geri yüklemenin bu sunucudan koruduğu {#what-a-restore-keeps-from-this-server}

**Panele erişim biçimi asla değişmez.** Portu, URL yolu, alan adı, sertifika dosyaları, güvenilen proxy'ler ve abonelik servisinin kendi dinleyicisi, arşiv ne derse desin bu sunucudan korunur. Eski sürümler bunları arşivden alıyordu; bu da paneli güvenlik duvarının hiç açmadığı bir porta, kimsenin bilmediği bir yola koyabiliyor ya da burada var olmayan bir sertifika yoluyla başlamasını tamamen engelleyebiliyordu.

Müşteriler, anahtarlar ve **hesaplar** arşivden gelir.

### Adresler {#addresses}

Her tünel müşterilere hangi adrese bağlanacaklarını söyler (uç noktası). Varsayılan olarak bu sunucunun kendi adresleri arşivinkilerin yerine korunur: başka bir makinede geri yüklemenin olağan nedeni ilkinin, adresiyle birlikte, gitmiş olmasıdır. Bir makineyi diğerine kopyalayıp arşivin adreslerini korumak için panelde **Bu sunucunun adreslerini koru**'yu kapatın veya komut satırına `--move-addresses` ekleyin.

## Motorlar ve sürümler arasında {#across-engines-and-versions}

W-UI SQLite (tek dosya, varsayılan) veya PostgreSQL (çok büyük müşteri sayıları için bir veritabanı sunucusu) üzerinde çalışır. Herhangi birinden alınan arşiv ikisine de geri yüklenir.

| Yedeğin kaynağı | Geri yüklendiği yer | Ne olur |
|---|---|---|
| SQLite | SQLite | Anlık görüntü dosyası geri konur: birebir kopya. |
| SQLite | PostgreSQL | Döküm PostgreSQL'e yüklenir; kimlikler korunur ve diziler onların ötesine taşınır. |
| PostgreSQL | PostgreSQL | Döküm yüklenir. |
| PostgreSQL | SQLite | Döküm yeni bir SQLite dosyasına yüklenir. |
| Eski bir W-UI | Daha yeni | Önce şema taşınır, sonra veri içine yerleşir. |
| Daha yeni bir W-UI | Daha eski | Dökümün biçimi panelin anladığından yeniyse açık bir mesajla reddedilir. Önce paneli güncelleyin. |

Döküm **tek bir işlemde** yüklenir. Okunurken her tablonun sayısı ve sağlama toplamı denetlenir; sonra yazılanlar hâlâ işlemin içindeyken veritabanından geri okunup yedeğe karşı tutulur: her tablonun satırları ve her değer sağlama toplamıyla. Ancak o zaman onaylanır (commit). Bundan eksik her şey (bozuk dosya, motorun haber vermeden değiştireceği bir değer) her şeyi geri alır, panel sahip olduğu veriyle başlar ve döküm yanında `.restore-dump.jsonl.failed` olarak tutulur. 2,4 milyon satırda ölçüldü: 10 MiB'ın altında bellek, PostgreSQL'e yaklaşık bir buçuk dakika, SQLite'a dört dakikanın altında.

### SQLite ile PostgreSQL arasında geçiş {#moving-between-sqlite-and-postgresql}

`w-ui` → **25. PostgreSQL** (veya `w-ui postgres`):

| Seçenek | Ne yapar |
|---|---|
| **1** Install PostgreSQL | Sunucuyu kurar ve panelin `wui` veritabanını ve rolünü oluşturur. |
| **2** Migrate SQLite -> PostgreSQL | Panel verisini PostgreSQL'e taşır. |
| **9** Backup & Restore (either engine) | Yedek menüsünü açar. |
| **10** Migrate PostgreSQL -> SQLite | Geri taşır. |

Bir taşıma:

1. panelin üzerinde olduğu motorda yedek alır ve son satırına kadar denetler. Denetimden geçmeyen yedek hiçbir şeyi taşımaz;
2. geri yüklemeyi hâlâ o motordayken hazırlar; böylece bu sunucunun kendi adresleri gerçek veriden okunur;
3. bağlantıyı değiştirir, paneli başlatır ve yüklemeyi bildirmesini bekler, büyük panel ne kadar sürerse sürsün;
4. yükleme başarısız olursa veya panel durursa paneli eski motoruna ve verisine kendiliğinden geri döndürür.

Fikir değiştirme ihtimaline karşı eski motorun verisi olduğu yerde bırakılır. Tüneller baştan sona ayakta kalır: test sunucusunda iki yönde de taşınırken her WireGuard eşi ve OpenVPN oturumu korundu ve her müşterinin abonelik bağlantısı öncekiyle bayt bayt aynı yanıt verdi.

## Neler nerede {#where-things-are}

| Yol | Ne |
|---|---|
| `/var/backups/wui/` | Zamanlanmış yedekler ve panelin kendi yedekleri, saklama sınırıyla. Veri dizininin dışındadır; geri yükleme üzerlerine yazamaz, kaldırma da onları bırakır. |
| `/var/lib/wui/keys/` | Oturum anahtarı ve `backup.password`. Asla yedeğe girmez. |
| `/var/lib/wui/.restore-pending/` | Hazırlanmış geri yükleme; bir sonraki başlatmada uygulanıp silinir. |
| `/var/lib/wui/.restore-import.json` | Motorlar arası geri yükleme için yüklenmeyi bekleyen döküm. Yüklenince silinir; yüklenemezse `.failed` olarak tutulur. |
| `/root/wui-last-copy-*.tar.gz` | Kaldırmanın bıraktığı kopya. |

## İlgili {#related}

- [Paneli başka sunucuya taşıma](/tr/examples/move-server)
- [Telegram'a yedek alma](/tr/examples/backup-telegram)
- [Güvenlik](/tr/operations/security)
