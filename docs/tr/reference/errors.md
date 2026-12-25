---
description: "Panelin, kurulum betiğinin, güncelleme betiğinin ve w-ui menüsünün gösterebileceği her mesaj, her birinin anlamı ve ne yapılacağı."
---

# Hatalar {#errors}

W-UI'nin gösterdiği her hata, neyin yanlış olduğunu adlandıran bir cümledir. Bu sayfa hepsini, nerede karşılaştığınıza göre, anlamı ve yapılacaklarla listeler. Mesajlar aynen alıntılanır; `…` değişen bir değer (ad, sayı, yol) yerine geçer.

## Hatalar nerede görünür {#where-errors-appear}

| Nerede | Nasıl |
|---|---|
| **The panel** | Kırmızı bir bildirim ya da yazdığınız alan için o girdinin altındaki mesaj. |
| **The API** | JSON: `{"error": "…", "code": "…"}`; tek bir girdi için ayrıca `"field": "name"`. Durum `400` hatalı girdi, `401` giriş yapılmamış, `403` reddedildi, `404` yok, `413` fazla büyük, `429` kilitlendi, `503` veritabanı meşguldü (tekrar deneyin), `500` panelin kendi hatası (ayrıntılar yanıtta asla değil, günlüktedir). |
| **The panel's log** | `journalctl -u wui`. `level=ERROR` başarısız olan bir şeydir; `level=WARN` bilmeye değer bir şeydir; ikisi de altta yatan nedeni `error=` ile taşır. |
| **The installer** | Kırmızıyla `error: …` ve kurulum durur. Öncesindeki her şey yapılmıştır; sonrasındaki hiçbir şey. |
| **`update.sh`** | Aynısı; başarısız güncelleme eski paneli çalışır bırakır. |
| **The `w-ui` menu** | Kırmızıyla `[ERR] …`. |

### Hata kodları {#error-codes}

Bir reddin yanındaki `code` sabittir: betik durumları ondan ayırabilir, cümle ise değişebilir.

| Kod | Anlamı |
|---|---|
| `invalid` | Girdi yanlış; cümle (ve varsa `field`) hangisi olduğunu söyler. |
| `notFound` | Adı verilen şey orada yok ya da çağıranın görebileceği bir şey değil. |
| `capacity.insufficient` | Bu değişiklik için yeterli kullanıcı kalmadı. |
| `tokens.none` / `tokens.insufficient` | API tokenı yok ya da verilecek kalmadı. |
| `tokens.resellerCannotIssue` | Bayinin tokenlarını yöneticisi verir. |
| `operator.paused` | Operatör veya üstündeki biri duraklatılmış. |
| `client.deviceLimit` | Cihaz sınırı aralık dışında. |
| `interface.addressesExhausted` | Tünelde adres kalmadı. |
| `database.busy` | Başka bir değişiklik veritabanını tutuyordu; hiçbir şey değişmedi. Birkaç saniye sonra tekrar deneyin. |
| `internal` | Panelin kendi hatası; cümlenin verdiği referansla günlüğe yazılır. |

**internal error** diyen bir hata hatalı girdi değil, bir hata veya bozuk sunucudur: `journalctl -u wui -n 50` içinde `request failed` ile başlayan satırı okuyun ve o satırla bildirin.

### Sorun kodları {#problem-codes}

Bazı arızalar bir isteğe yanıt değil sunucunun bir durumudur. **Genel bakış** onları gösterir ve `GET /api/problems` her biri sabit kodla listeler:

| Kod | Anlamı | Ne yapmalı |
|---|---|---|
| `loop.failed` | Uygulama döngüsünün son turu başarısız oldu. | `journalctl -u wui -n 50`; bkz. [Uygulama motoru](#the-enforcement-engine). |
| `enforce.failed` | Güvenlik duvarı tablosu yazılamadı. | `nft`'nin çalıştığını ve çekirdek modüllerinin yüklü olduğunu kontrol edin. |
| `usage.notWritten` | Kullanım veritabanına yazılamadı. | Disk alanı; PostgreSQL'de sunucunun ayakta olduğunu kontrol edin. |
| `limit.disconnectFailed` | Çok fazla bağlantı nedeniyle bekletilen bir cihaz koparılamadı. | Ayrıntı hangi tünel olduğunu söyler; yeniden başlatın. |
| `node.unreachable` | Bir düğüm yanıt vermedi. | Düğümün ayakta ve bu sunucudan erişilebilir olduğunu kontrol edin. |
| `node.limitPartial` | Bir düğümün oturumları sayılamadı; bağlantı sınırları o olmadan sayıldı. | Yukarıdaki gibi; düğüm yanıt verince kalkar. |
| `tunnel.down` | Açık olan bir tünel çalışmıyor. | Tüneli **Yeniden başlat**ın; hatası neden durduğunu söyler. |

## Giriş ve oturumlar {#signing-in-and-sessions}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `incorrect username or password` | Biri yanlış. İkisi için de bilerek aynı yanıt; böylece bir ad tek başına tahmin edilemez. | İkisini de kontrol edin. `w-ui` → 7 veya `wui admin reset --username NAME` ile sıfırlayın. |
| `that code is not right` / `that code is not right. Check your phone's clock is correct and try the next one.` | İki adımlı doğrulama kodu uyuşmadı. Kodlar 30 saniyeliktir; saati kayan bir telefon sunucunun reddettiği kodlar üretir. | Sonraki kodu bekleyin. Telefon saatini otomatiğe alın. Doğrulayıcı kaybolduysa: `w-ui` → 7 ve iki adımlı doğrulamayı kapatmaya **y** deyin. |
| `that password or code is not right` | İki adımlı doğrulamayı açmak veya kapatmak mevcut parolanızı (açıkken kodu da) ister. | Yeniden yazın. |
| `too many attempts from this address; try again in … ` (429) | Art arda hatalardan sonra giriş adres ve hesap başına sınırlanır. | Gösterilen süreyi bekleyin. Siz değilseniz `w-ui` → 22 kimin kapıyı çaldığını gösterir. |
| `your session has ended; sign in again` | Token gönderilmedi ya da tokenın çerezi eksik; bir tarayıcıdan diğerine kopyalanan token tek başına çalışmaz. | Bu tarayıcıda yeniden giriş yapın. |
| `this needs a signed-in administrator, not an API token` (403) | Bir makineye ait API tokenı yalnızca yöneticinin yapabileceği bir şey denedi: yöneticinin kendi hesabı veya iki adımlı doğrulaması, token verme, yedekler, düğüm kaydı, panel ayarları, yeniden başlatma. | Panele giriş yapmış olarak yapın. Token otomasyon için ve bu paneli düğüm olarak kullanan başka bir panel içindir. |
| `too many requests` (429, subscription link) | Bu adres var olmayan birçok abonelik bağlantısı istedi: bir tarama. Gerçek bağlantılar yine sunulur; yalnızca tahmin yavaşlatılır. | `Retry-After` içindeki süreyi bekleyin. |
| `session expired, sign in again` | Tokenın ömrü doldu (Ayarlar → Genel → Oturum süresi) ya da bu panelin verdiği bir token değil. | Yeniden giriş yapın. |
| `you were signed out everywhere; sign in again` | Bu token verildikten sonra parola değişti veya **Sign out everywhere** kullanıldı. | Yeniden giriş yapın. |
| `that access token is not valid` | İptal edilmiş veya hiç var olmamış bir `wui_…` API tokenı. | API sayfasından ya da `wui token issue --name NAME` ile bir tane verin. |
| `not signed in` | `/api/auth/me` oturum olmadan çağrıldı. | Giriş yapın. |
| `the current password is incorrect` (403) | Parolayı değiştirmek eskisini ister. | Yeniden yazın; unutulduysa: `w-ui` → 7. |
| `the new password must be at least 8 characters` | Yeni parola çok kısa. | Daha uzun bir tane seçin. |
| `a username of at least 3 characters` / `that username is too long` / `a username uses letters, digits, and - _ . only` / `"…" is taken` | Yeni operatörle aynı kurallar, büyük/küçük harfe bakılmaz. | Başka bir ad. |
| `give a new username, a new password, or both` | Değiştirme formu boş gönderildi. | Neyin değişeceğini doldurun. |

## Panelin okuyamadığı istekler {#requests-the-panel-cannot-read}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `the request body could not be read as JSON` | Gövde geçerli JSON değil. | Betikten: tırnaklamayı kontrol edin; `Content-Type: application/json` gönderin. Panelden: sayfayı yenileyin; sürüm uyumsuzluğudur. |
| `the request had no body` | Boş bir POST/PUT geldi. | Belgeyi gönderin. |
| `that request is too large` (413) | Gövdeler 1 MB ile sınırlıdır; yüklemelerin (yedekler, profiller) kendi, daha büyük sınırları vardır. | Yedek için yükleme uç noktasını kullanın; başka her şey için istek yanlıştır. |
| `this request carried a field this server does not know: …. The panel and its interface are probably different versions` | JSON'da sunucunun kullanmadığı bir anahtar var. | Güncellemeden sonra paneli yenileyin; betikten alanı çıkarın. |
| `unsupported language "…"; available: …` | Gelmeyen bir dil için `/api/i18n/xx`. | `en`, `fa`, `ru`, `tr` veya `zh` kullanın. |
| `that is not a range this panel keeps. Ask for 5m, 1h, 6h, 24h, 48h or 7d` | Geçmiş, deposunda olmayan bir aralık için istendi. | Onlardan birini kullanın. |
| `action must be enable, disable or delete` | Bilinmeyen fiille toplu işlem. | Üçünden biri. |
| `no file was sent` / `that file could not be read: it did not arrive whole, or was not sent as a file` | Dosya parçası olmayan veya yolda kesilmiş yükleme. | Dosyayı ekleyip yeniden gönderin. |
| `that file is larger than %d MB, the largest backup this panel accepts` (413) | Panelin okuduğu en büyük arşivi aşan yükleme. | Bu kadar büyük dosya W-UI yedeği değildir; doğru dosya olduğunu kontrol edin. |
| `this panel runs without permission to replace its own binary, and the update helper is not installed on this server. …` (412) | Panel ayrıcalıksız çalışıyor ve bu sunucuda henüz `wui-update.path` yok: 2.3.2 öncesinde kurulan her sunucu. | Mesajın verdiği komutu bir kez root olarak çalıştırın: `bash <(curl -fsSL https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/update.sh)`. |
| `this build carries no release-signing key, so it will not install an update` / `the downloaded panel is not signed by this project` / `that release has no signature beside its build` / `that release has no build for …` / `could not reach the release list: …` / `this project has published no releases yet` / `the release list answered …` / `already on the newest release` | Panelden güncelleme. Hiçbir şey değişmedi. | Sonra tekrar deneyin ya da `update.sh` ile güncelleyin. |
| `the update helper did not answer. Check it on the server: systemctl status wui-update.path wui-update.service` / `could not ask the helper: …` / `the new panel did not start: …` | Yardımcı başarısız oldu; eski panel çalışmaya devam eder. | Gösterilen komutu çalıştırın. |
| `the update helper did not answer. Check it on the server: …` | Sürüm yardımcıya bırakıldı ve iki dakika içinde hiçbir şey yanıt vermedi. | `systemctl status wui-update.path wui-update.service`; `journalctl -u wui-update -n 30`. |
| `… is not newer than the installed …; nothing was installed` | Yardımcı, imzalı olsa bile geriye gitmeyi reddeder. | Yapılacak bir şey yok; panel sürümünü korur. |
| `an update is already being installed` (409) | Bir kurulum sürerken, başka bir sekmede veya yenilemeden önce *Install* basıldı. | Bekleyin: pencere süreni gösterir ve bitince sayfa yenilenir. |
| `the download stopped at … of … bytes` | Sürüm bütünüyle gelmeden GitHub bağlantısı kapandı. Hiçbir şey kurulmadı. | *Try again* deyin; GitHub'a yolu güvenilmez olan sunucuda daha sakin bir saatte deneyin. |
| `the panel's database was busy writing another change and did not free up in time, so nothing was changed. Try again in a few seconds` | Başka büyük bir değişiklik veritabanını tutuyordu (503, `database.busy` kodu). | Birkaç saniye bekleyip tekrarlayın. |

## Müşteriler (client) {#customers-clients}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `name is required` | Ad boş. | Müşteriye bir ad verin. |
| `at most … characters` / `no line breaks or control characters` | Müşteri veya cihaz adı ya da not sütunundan uzun (ad 128, cihaz 64, not 512) veya satır sonu içeriyor. | Kısaltın; tek satırda tutun. |
| `choose at least one server for this customer` | Hiçbir arayüz işaretlenmedi. | Müşterinin kullanabileceği tünel(ler)i işaretleyin. |
| `Not found: …` | Var olmayan bir arayüz kimliği, genellikle silmeden sonra bayat sayfa. | Yenileyin; var olan bir tünel seçin. |
| `one of those interfaces does not exist` / `choose at least one interface` | Aynısı, toplu oluşturmada. | En az bir arayüz işaretleyin; biri silindiyse yenileyin. |
| `device limit must be between 0 and 50` | **Kullanıcılar**: aynı anda bağlantı; 0 sınırsız. | O aralıkta bir sayı. |
| `… devices requested; at most … per customer` | Cihaz dosyaları 64 ile sınırlıdır. | Bu müşteri için daha az cihaz. |
| `expiry is in the past` | Bitiş tarihi zaten geçmiş. | Gelecekte bir tarih seçin ya da süre olmasın diye boş bırakın. |
| `unknown reset cycle "…"` | Trafik sıfırlama döngüsü panelin bildiği bir döngü değil. | `none`, `daily`, `weekly` veya `monthly`. |
| `the duration cannot be negative` | İlk kullanımda başlama günü sıfırın altında. | Sıfır veya daha fazla. |
| `this customer already has a device called "…"` | Cihaz adları müşteri başına benzersizdir. | Başka bir ad. |
| `there is no group called "…"` | Bir kural veya toplu işlem var olmayan bir grubu adlandırdı. | Önce grubu oluşturun veya adı düzeltin. |
| `a group called "…" already exists` / `a group needs a name` / `that name is too long` | Grup adı alınmış, boş veya fazla uzun. | Başka bir ad seçin; en fazla 64 karakter. |
| `a tag prefix can only contain letters, digits, - and _` / `a tag cannot contain a comma or a space` | Toplu oluşturma ön ekinde veya etikette izin verilmeyen bir karakter var. | Harf, rakam, `-` ve `_` kullanın. |
| `a username and password only apply when the customer is on an OpenVPN or L2TP tunnel` | Hiç OpenVPN veya L2TP tüneli işaretlenmemiş bir müşteri için oturum bilgisi yazıldı. | Bir OpenVPN veya L2TP tüneli işaretleyin ya da alanları boş bırakın. |
| `an OpenVPN username is 3 to 48 characters` / `an OpenVPN username can only contain letters, digits, - _ . and @ (found "…")` | Kullanıcı adı kurallara uymuyor. | `roya` veya `roya.k` gibi bir şey. |
| `two users were given the same username "…"; each logs in as themselves` | Kimlik bilgileri sekmesindeki iki satır aynı kullanıcı adını taşıyor. | Kullanıcı başına farklı bir tane. |
| `the username "…" is already used on …` | Kullanıcı adları OpenVPN tüneli başına benzersizdir. | Başka bir ad. |
| `an OpenVPN password is 6 to 64 characters` / `an OpenVPN password cannot contain spaces` | Parola kurallara uymuyor. |  |
| `a subscription id is 8 to 64 characters` / `a subscription id can only contain letters, digits, - and _ (found "…")` | Kimlik bilgileri sekmesine yazılan abonelik kimliği. | `roya-2024-link` gibi bir şey ya da biri üretilsin diye boş bırakın. |
| `that subscription id cannot be used; choose another, or leave it empty for one to be drawn` | Her bağlantı tüm panelde benzersizdir; kimin olduğu söylenmez. | Başka bir kimlik ya da hiç. |
| `too many subscription ids refused; wait a while, or leave it empty for one to be drawn` | Bir bayiden bir saatte beş alınmış kimlik: hangi bağlantıların var olduğunu sormanın bir yolu. | Boş bırakın. |
| `device limit reached` (400) | Müşteri zaten 64 cihaz dosyası tutuyor; en fazlası budur. | Bir cihaz kaldırın. |
| `address pool exhausted` (400) | Tünelin alt ağında boş adres yok. | Arayüzde daha büyük bir alt ağ ya da başka bir arayüz. |
| `no interfaces configured; create one before adding customers` (log) | Herhangi bir tünelden önce müşteri oluşturuldu. | Önce bir arayüz oluşturun. |
| `every address on … is in use. Give it a wider subnet, or remove devices that are no longer needed` | Yeni cihaz için adres kalmadı. | Yazdığı gibi. |
| `this customer already has … devices (…), which is the most one can hold` | Tek müşterinin cihaz sınırı. | Bir cihaz kaldırın. |
| `customers cannot be added to a … inbound (…) of a 3x-ui panel` / `the inbound … was removed on its 3x-ui panel` | Düğümün o girişi müşteri almaz. | Başka bir tünel seçin. |
| `no clients selected` / `… clients selected, limit is 1000` / `nothing to change` / `unknown action …` | Seçimsiz, çok fazla seçimli veya yapacak bir şeyi olmayan toplu işlem. | En fazla 1000 seçin ve bir değişiklik belirleyin. |
| `refusing to bulk delete … clients` | O müşteri grubu tek adımda silinemez. | Onları seçip silin. |
| `how many is between 1 and 200` / `a name prefix is required for this naming` / `the prefix and postfix together are at most 48 characters` | Toplu oluşturma. | Adı verilen alanı düzeltin. |
| `created … of … before failing: …` | Toplu oluşturma yarıda durdu. Yapılmış müşteriler kalır. | İki noktadan sonraki nedeni okuyun; gerisini yapın. |
| `an L2TP password is printable characters with no spaces, quotes, # or backslash` | Parola sunucunun sırlar dosyasını bozardı. | O karakterleri çıkarın. |
| `no customer called …` | Bot veya bir istek var olmayan bir müşteriyi adlandırdı. | Adı kontrol edin. |
| `no devices to configure` / `no configuration could be produced for …: its interfaces are not running` | Müşterinin cihazı yok veya hiçbir tüneli çalışmıyor. | Bir cihaz ekleyin veya tüneli başlatın. |
| `no key of kind …` | API'den var olmayan bir anahtar türü üretmesi istendi. | İsteğin sunduğu bir tür kullanın. |
| `the traffic allowance can be at most 1 PiB` / `the duration can be at most … days` / `that is more than a hundred years` / `that is more than a pebibyte` / `kind is time or traffic` | İmkânsız bir değerle süre veya trafik ekleme. | Daha küçük bir değer. |
| `days must not be zero` / `no group named` / `the new name cannot be empty` / `group names are limited to 64 characters` / `that name is not available` / `which group?` | Bir grup işlemi. | Değeri düzeltin. |
| `the file contains no clients` / `unknown conflict policy …` | Bir içe aktarma. | Müşteri içeren bir dosya ve formun sunduğu bir ilke. |
| `one of those files does not belong to this customer` / `this customer has no files to rotate` / `this customer holds no … file to rotate` / `a protocol is …, …, …, …, … or …` | Seçilen dosyalar için yeni anahtar üretme. | Bu müşterinin dosyalarını seçin. |
| `this customer has no user …` | Bir istek, planda o kullanıcısı olmayan bir planın kullanıcısını adlandırdı. | Müşteriyi yeniden yükleyin. |
| `each sale of yours is held to … days, so a customer needs an end date` / `each sale of yours is held to … days; this gives …` / `each sale of yours is held to … of traffic, so a customer needs a traffic limit` / `each sale of yours is held to … of traffic; this gives …` | Sahip veya yöneticiniz en uzun ve en büyük satışı belirlemiş. | İçinde kalın veya yükseltilmesini isteyin. |
| `no users left` / `new credentials hand this plan on, and cost …; you have … left` | Kullanıcılarınız tükendi. | Daha fazlasını isteyin. |

### Müşterileri başka bir operatöre aktarma {#handing-customers-to-another-operator}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `no customers selected` | Hiçbir şey işaretlenmedi. | Önce müşterileri işaretleyin. |
| `only the owner and an admin hand customers to another operator` / `an admin hands customers to themselves or their own resellers` / `customers go to an admin or a reseller` | Kimin müşteri aktarabileceği ve kime. | İzin verilen bir operatör seçin. |
| `no operator …` / `… of the customers selected` | Operatör veya bazı müşteriler yok ya da sizin değil. | Yenileyip yeniden seçin. |
| `the operator receiving them has no servers to sell; give them one first` | Alıcı onlara hizmet veremezdi. | Ona bir sunucu verin. |

## Bayiler ve operatörler {#resellers-and-operators}

Bir bayiye ne söylendiği ve sahibe Bayiler sayfasında ne söylendiği.

### Bayinin kendi hesabı {#a-reseller-s-own-account}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `your account has been switched off` | Girişte: sahip bu hesabı kapattı. Üzerindeki her müşteri de kapalı. | Sahipten yeniden açmasını isteyin. |
| `your account has been switched off` / `your account's term has ended` / `your data allowance is used up` | Herhangi bir değişiklikte: yeni müşteri, düzenleme, sıfırlama, yeni cihaz. Hesap duraklatıldığı için müşterileri kapalıdır ve yenilenene kadar hiçbir şeyleri değiştirilemez. Okumak yine çalışır. | Sahipten yeniden açmasını, tarihi uzatmasını veya kotayı yeniden başlatmasını isteyin. |
| `that server is not one of yours` | Seçilen sunucu sahibin bu bayiye verdiklerinden biri değil veya geri alınmış. Üzerindeki müşteriler çalışmaya devam eder ve yine düzenlenebilir veya başka yere taşınabilir. | Sunulan listeden bir sunucu seçin. |
| `this needs … at once and … of your … are free; remove or let a customer end, or ask for more` | Kullanıcılarınız aynı anda koltuk olarak sayılır ve bu müşteri, onun canlandırılması veya ek kullanıcıları için boş yok. Dört kullanıcılık müşteri dört koltuk tutar. | Bir müşteri silin, birinin süresi bitsin, bir müşterinin kullanıcısını azaltın ya da daha fazla kullanıcı isteyin. |
| `this needs … and you have … left; ask for more to be added` | Kullanıcılarınız harcanan birim olarak sayılır: müşteri yapmak, uzatmak ve kullanıcı eklemek birim harcar ve hiçbiri geri gelmez. | Yöneticinizden veya sahipten daha fazla kullanıcı eklemesini isteyin. |
| `your customers are counted in users, so each is for a number of users: give 1 or more` | Bir müşteriye aynı anda sınırsız kullanıcı verildi; kullanıcı tavanı bunu sayamaz. | Müşteriye bir kullanıcı sayısı verin. |
| `too many subscription ids refused; wait a while, or leave it empty for one to be drawn` | Bir saat içinde kullanımdaki beş abonelik kimliği seçildi. | Kimliği boş bırakın; müşteri için biri üretilir. |
| `this part of the panel is the owner's` | Yalnızca sahibin kullanabileceği bir sayfa veya istek. v2.0.0 ile v2.6.0 arasındaki bir düğümde ayrıca yönetici panelinden gelen her istek; bu yüzden düğüm ulaşılamaz görünür. | Böyle bir düğümde: düğüm sunucusunda bir kez `w-ui update`. |

### Bayiler sayfası {#the-resellers-page}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `only the panel's owner manages operators` | Bayi eklemek, değiştirmek veya kaldırmak yalnızca sahibindir. | Sahip olarak giriş yapın. |
| `a username of at least 3 characters` / `a username uses letters, digits, and - _ . only` / `"…" is taken` | Kullanıcı adı kurallara uymuyor veya başka bir operatörde var; herhangi bir harf büyüklüğüyle. | Başka bir tane seçin; oluştur düğmesi uyanını üretir. |
| `a password of at least 8 characters` | Parola çok kısa. | Oluştur düğmesini kullanın. |
| `a term of 1 to … days` | *On hold*'a aralık dışında bir gün sayısı verildi. | 1 ile 3650 girin ya da *On hold*'u kapatıp bir tarih seçin. |
| `another reseller's customers are already filed under "…"` | Tek grup altındaki iki bayi müşteri listesinde ayırt edilemezdi. | Başka bir grup adı seçin. |
| `"…" is one of this reseller's own groups` | Grup, sahibinkiyle birlikte bayiden gizlenir ve kendi grubu sayfasından kaybolurdu. | Başka bir ad seçin. |
| `a reseller's customers have to be filed under something` | Grup temizlendi. | Bir grup adı girin. |
| `one of those servers no longer exists` | Pencere açıkken bir sunucu silindi. | Pencereyi yeniden açın. |
| `one of those servers is on a machine reserved for another operator` | Onu çalıştıran düğüm başka bir bayiye ayrılmış. | Başka bir düğümde sunucu seçin veya düğümün sahibini değiştirin. |
| `the panel has one owner and it cannot be handed over from here` / `the owner's role cannot be changed` / `the owner cannot be switched off` / `the panel's owner cannot be deleted` | Sahip; rütbesi düşürülemeyen, duraklatılamayan ve kaldırılamayan tek hesaptır. | — |
| `change your own account from the security settings, not from here` / `you cannot delete the account you are signed in with` | Sahibin kendi satırı bu sayfadan düzenlenmez. | Ayarlar → Güvenlik. |
| `… has … customers: say whether to keep them under your own account or delete them with the operator` | Müşterisi olan bayiyi kaldırmak onlar hakkında karar gerektirir. | *Keep them, under me* veya *Delete them too* seçin. |
| `only the owner grants pages` / `only the owner and admins manage resellers` / `this page is not one of yours` / `could not check your pages` | Bir operatör kendisine verilmeyen bir sayfa veya işlem kullandı. | Sayfayı sahipten isteyin. |
| `you have no API tokens: an admin is given them by the owner, a reseller is issued one by their admin` / `a reseller's API tokens are issued by their admin: ask your admin for one` / `you have no tokens left to issue; ask the owner for more` | Tokenlar aşağıya dağıtılır. | Üstünüzdekine sorun. |
| `this needs you signed in, not an API token` | İşlem yalnızca giriş yapmış bir kişi içindir. | Panelde yapın. |
| `give the token a name of up to 64 characters, so you know what it is for` / `a token lasts up to 365 days, or 0 for no end` / `tokens are given as a number from 0 to …` / `token capacity is an admin's; a reseller's tokens are issued by their admin` | Bir token formu. | Değeri düzeltin. |
| `users are given as a number from 0 to …` / `a reseller under an admin with a user ceiling is given a number of users` / `that is … more users than you have free (…)` / `only users the reseller has not used can be taken back: …` | Kullanıcı dağıtma. | Sahip olduğunuzun içinde bir sayı. |
| `that server is not one of yours to hand down` / `that is more traffic than you have left to hand down` | Bir yönetici bir bayiye kendisindekinden fazlasını verdi. | Yalnızca elinizdekini verin. |
| `only an admin can be let see every customer or every server` / `only the owner lets an admin see past their own customers and servers` / `an admin may create resellers only` / `an admin cannot change a reseller's role` / `only the owner sets how many tokens an admin has` / `… is not a role this panel has` / `… is not a page that can be granted` | Yalnızca sahipte olan bir izin veya bilinmeyen bir değer. | Sahibe sorun. |
| `the longest sale is 0 (no rule) to … days` / `the most traffic one sale gives is at most a petabyte` / `your own sales are held to … days, so your reseller's are too: 1 to …` / `your own sales are held to a traffic limit, so your reseller's are too, no larger than yours` / `a new link or password costs you users, so it costs your reseller too` | Bayinin satış kuralları sizinkilerden gevşek olamaz. | Kendinizinkilerin içinde belirleyin. |

### Bir bayiyi taşıma {#moving-a-reseller}

Sahip bir bayiyi, her müşterisiyle birlikte, başka bir yöneticinin altına taşır. Bkz. [Bayiler](/tr/panel/operators). `POST /api/admins/{id}/move`, `dryRun` ile ne olacağını söyler.

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `only the panel's owner moves a reseller to another admin` | Bir yönetici veya bayi denedi. | Sahip olarak giriş yapın. |
| `only a reseller is moved under an admin` / `no operator …` | Taşınan hesap bayi değil veya yok. | Bir bayi seçin. |
| `the reseller is already there` | Hedef zaten bulundukları yer. | Başka birini seçin. |
| `that admin no longer exists` / `a reseller goes under an admin, or back to you` | Hedef yok veya yönetici değil. | Bir yönetici veya doğrudan sizin altınız seçin. |
| `that admin is paused, and every customer of … would go off with them` | Duraklatılmış bir yöneticinin altına taşımak herkesi keserdi. | Önce yöneticiyi devam ettirin. |
| `counting the past usage would use up the traffic of … and pause them` | **Count past traffic** yöneticinin kotasını tüketirdi. | Kapalı bırakın veya kotayı yükseltin. |
| `that admin has a user ceiling and … has none; give the reseller a number of users first` | Yönetici kullanıcı sayıyor ve bayinin sayısı yok. | Bayiye kullanıcı verin, sonra taşıyın. |
| `that admin has … users free, and … was given …` | Yeni yöneticide yeterli boş kullanıcı yok. | Yöneticiye daha fazla verin veya bayinin sayısını düşürün. |
| `the reseller was moved by someone else just now; try again` | Aynı anda iki taşıma. | Yenileyip tekrar deneyin. |

### Birçoğu için aynı anda süre ve trafik {#time-and-traffic-for-many-at-once}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `select the customers first` | Hiçbir şey seçilmedi; seçimsiz hiçbir şey değişmez. | Müşterileri işaretleyin ya da başlığı işaretleyip *Select all* seçin. |
| `enter an amount of time` / `enter an amount of traffic` | Her alan boş veya 0'dı. | Ay, gün veya saat ya da TB, GB veya MB girin. |
| `… is a number of zero or more; choose add or take back for the direction` | Negatif veya sayısal olmayan bir değer. | Miktarı olduğu gibi girin ve çıkarmak için *Take back* seçin. |
| `… customers selected; at most … at once` / `more than … customers match; narrow the filter` | Tek isteğin aldığından büyük bir seçim. | Grup, durum veya arama ile daha aza süzün. |

### Aynı anda birçok bayi {#many-resellers-at-once}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `no resellers selected` / `… resellers selected; at most … at once` | Boş veya tek isteğin aldığından büyük bir seçim. | Yeniden seçin; çok büyük seçimi bölün. |
| `the panel's owner is not changed from a selection` / `your own account cannot be part of a selection; change it from the security settings` | Sahibin satırı toplu olarak asla değiştirilmez. | Ayarlar → Güvenlik'ten değiştirin. |
| `a panel administrator has no ceiling to change` | Uzatma, tavan veya sunucu belirleme yalnızca bayilere uygulanır. | Yöneticileri seçimin dışında bırakın. |
| `give the traffic allowance, or 0 for no limit` / `give the customer limit, or 0 for no limit` / `choose at least one server` | İşlemin gerektirdiği değer verilmedi. | Pencerede doldurun. |
| `say whether to keep their customers under your own account or delete them too` | Bayileri toplu silmek tek bayiyi silmekle aynı kararı gerektirir. | *Keep them, under me* veya *Delete them too* seçin. |

## Arayüzler (tüneller) {#interfaces-tunnels}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `the endpoint host can only contain letters, digits, . and - (found "…")` / `the endpoint host is too long` / `an IPv6 endpoint goes in brackets, as in [2001:db8::1]` | Her müşterinin dosyasının Endpoint satırına giden şey: ana makine adı veya adres, başka bir şey değil. | `vpn.example.com`, `203.0.113.5` veya `[2001:db8::1]`. |
| `DNS "…" is not an IP address; give one or more, separated by commas` | DNS alanı çözümleyici adresleri taşır. | `1.1.1.1` veya `1.1.1.1, 8.8.8.8`. |
| `a device name is at most 15 characters` / `a device name can only contain letters, digits, . - and _ (found "…")` | NAT arayüzü bir çekirdek aygıtı adıdır. | `eth0`, `ens3`. |
| `a tunnel needs a name` / `name is required` | Ad boş. | Tünele bir ad verin. |
| `a tunnel called "…" already exists on …` / `a tunnel called "…" already exists on this server` | Adlar sunucu başına benzersizdir. | Başka bir ad. |
| `a tunnel name is at most 15 characters; "…" is …` / `a tunnel name can only contain letters, digits, - and _ (found "…"); it names a network device, not a host` | Ad çekirdek aygıtı olur (`wg0`); buraya yazılan bir alan adı kaldırmada başarısız olurdu. | `wg0` veya `ir443` gibi bir şey; alan adı **Uç nokta** alanına yazılır. |
| `… overlaps …, the subnet of tunnel "…"; every tunnel on a server needs its own range` | Tek aralıkta iki tünel çekirdeğe aynı adreslere iki rota verir. | `10.67.0.0/16` gibi farklı bir aralık. |
| `… overlaps … on …, a network already on this server — another program's, such as Docker or another VPN, or the server's own; pick a range nothing here uses` | Aralık makinenin kendi ağ aygıtlarından birinde zaten var: Docker köprüsü, başka bir VPN arayüzü, sunucunun kendi ağı. Üzerindeki tünel o trafiği tünele alırdı. | Sunucuda hiçbir şeyin kullanmadığı bir aralık; `ip -brief address` neyin olduğunu listeler. |
| `"…" is too small for the … devices on this tunnel` | Yeni alt ağ verilmiş cihazları tutamaz. | Daha büyük bir aralık. |
| `unknown protocol "…"` | API'ye panelin sunmadığı veya bir düğümde olmayan bir protokol verildi. | `wireguard` veya `openvpn`. |
| `no driver available for "…" on this server` | O protokolün çekirdek desteği veya ikilisi burada eksik (`wg`/`awg`/`openvpn`). | Kurun: kurulum betiğini yeniden çalıştırın. |
| `listen port … is out of range` | Port aralık dışında. | 1–65535. |
| `port … is already in use on this server (…).` `Something else is listening there — another VPN, or another program.` `Choose a different port` | UDP/TCP portuna bağlanılamadı. | Başka bir port veya onu tutanı durdurun (`ss -lunp`). |
| `the panel is not allowed to bind port … (…). ` | Yetki olmadan 1024'ün altında. | Kurulumun birimi `CAP_NET_BIND_SERVICE` verir; elle yazılmış birimin de vermesi gerekir. |
| `subnet "…": …` | CIDR değil veya fazla küçük. | `10.9.0.0/24` gibi. |
| `endpoint host is required` / `endpoint host is required; it is what clients dial` | Müşterilerin bağlandığı adres. | Sunucunun genel adı veya adresi. |
| `"…" needs a port, as in vpn.example.com:51820` / `"…" has no host part` / `"…" is not an address the panel can read` | Bozuk bir uç nokta veya ana makine. | Bir ana makine adı veya adres yazın; portu yalnızca alan istediği yerde ekleyin. |
| `MTU … is out of range (576-9000)` | Paket boyutu tünelin izin verdiğinin dışında. | Aralıkta bir sayı girin; bkz. [Arayüzler](/tr/panel/interfaces#sizing-the-mtu). |
| `AmneziaWG mode applies to WireGuard only` / `unknown mode "…"` | Başka bir protokol için AmneziaWG istendi veya mod bilinmiyor. | `standard` kullanın ya da AmneziaWG için WireGuard. |
| `a tunnel called … already exists on …` | Adlar sunucuda benzersizdir. | Başka bir ad. |
| `endpoint host is required; it is what clients dial` | **Uç nokta** boş. | Ana makine adı veya IP. |
| `port … is already in use on this server (…). Something else is listening there — another VPN, or another program. Choose a different port` | Portu başka bir şey tutuyor. | Başka bir port veya onu durdurun (`ss -ltnup`). |
| `the panel is not allowed to bind port … (…). Ports below 1024 need CAP_NET_BIND_SERVICE` | Elle yapılmış birimde yetki yok. | Ekleyin veya 1024'ün üstünde bir port seçin. |
| `… … is already the … port of the tunnel … on this server` / `… … is already the port of the tunnel … on this server` / `… … is held by IPsec, L2TP or PPTP themselves; choose another port, or … for the standard one` | Başka bir tünel almış. | Başka bir port. |
| `OpenConnect's DTLS needs UDP … too, or turn DTLS off` / `L2TP needs UDP 1701 and nothing else can hold it` / `PPTP needs TCP 1723 and nothing else can hold it` | Protokolün o porta da ihtiyacı var. | Boşaltın veya mesaj ne diyorsa onu yapın. |
| `transport must be udp or tcp, not …` / `only OpenVPN and WireGuard have a choice of transport` | Taşıma alanı. | `udp` veya `tcp` ya da boş bırakın. |
| `advanced WireGuard options apply to WireGuard tunnels only` / `obfuscation settings apply to AmneziaWG tunnels only` / `a pre-shared key applies to L2TP tunnels only` / `L2TP without IPsec applies to L2TP tunnels only` / `these settings apply to OpenConnect tunnels only` / `ways of signing in apply to IKEv2 tunnels only` | Başka bir protokolün ayarı gönderildi. | İstekten çıkarın. |
| `the pre-shared key is … to … printable characters, with no spaces, quotes, # or backslash` | L2TP'nin anahtarı. | Düzeltin. |
| `an OpenConnect MTU is … to …; … leaves room for DTLS on most links` / `an … MTU is … to …; … leaves room for its headers` / `with S4 = … an MTU of … makes every data packet too big for the link; at most …, or lower S4 first` | MTU. | Aralıkta bir değer. |
| `… already has an … tunnel; a server carries one, because the clients use fixed ports` | L2TP, PPTP ve IKEv2 sunucu başına birer tanedir. | Var olanı kullanın. |
| `… runs …; … needs W-UI 3.0 or later on the node. Update it first` / `… runs …; identifier ranges and I1-I5 need W-UI 3.0 or later on the node. Update it first` | Düğüm fazla eski. | Düğümü güncelleyin. |
| `… is switched off; turn it on before putting a tunnel on it` | Düğüm kapalı. | Açın. |
| `unknown traffic reset cycle …` | Bir tünelin API sıfırlama döngüsü. | `none`, `hourly`, `daily`, `weekly` veya `monthly`. |
| `a command may not contain a null byte` / `the hook is … characters; keep it under 4000` | WireGuard'ın PostUp veya PostDown'ı. | Kısaltın veya temizleyin. |
| `an L2TP subnet is IPv4 with room for at least two devices` | Alt ağ çok küçük. | /30 veya daha büyük. |
| `an inbound of a 3x-ui or Pasarguard node; change it on that panel` / `an inbound of a 3x-ui or Pasarguard node; remove it on that panel` | Diğer panele aittir. | Orada yapın. |
| `choose the tunnel to move them to` / `there is no tunnel … to move them to` / `the tunnel … is on the server being removed; choose a tunnel on another` / `the tunnel … is an inbound of another panel; choose one of this panel's tunnels` / `customer(s) are on … and no other server: move them to another tunnel, or remove them` | Müşterisi olan bir tünel veya düğümü kaldırmak. | Başka bir tünel seçin veya müşterileri kaldırın. |
| `no free internal subnet for the inbound` | Proxy girişi için adres aralığı kalmadı. | Kullanılmayan tünelleri kaldırın. |
| `this panel's own server cannot be removed` | Yerel sunucu kalıcıdır. | — |
| `… belongs to another panel and cannot be copied here` | Bir düğümün girişini kopyalamak. | O panelde yapın. |
| `… needs AmneziaWG, and this kernel has no …` | Gizlemeli mod `amneziawg` modülünü veya `amneziawg-go`'yu ister. | Kurulum betiğini yeniden çalıştırın (ikisini de kurar) ya da düz WireGuard. |
| `… already exists and belongs to another WireGuard …` / `… already exists and is not a tunnel this panel …` | O adda bir çekirdek arayüzü var ve bizim değil. | Başka bir ad ya da başıboş arayüzü kaldırın (`ip link del`). |
| `… did not come up within …` / `interface did not start` (log) | Sürücü bağlantıyı kaldıramadı. | Günlük satırının `error=`'ü: genellikle bir port, modül veya izin. |
| `… still carries … interface(s); remove the server with its tunnels and customers, which does it in one step` | Hâlâ tüneli olan düğümü silmek. | Düğümde **Sunucuyu kaldır** kullanın; müşterilerini ve tünellerini tek adımda taşır veya kaldırır (`POST /api/nodes/{id}/remove`). |
| `… device(s) still use "…"; remove it with its customers, which moves or removes them in the same step` | Müşterisi olan arayüzü silmek. | **Tüneli kaldır** kullanın; müşterilerin diğer sunucularını korur ve yalnız onda olanları taşır veya kaldırır (`POST /api/interfaces/{id}/remove`). |
| `an L2TP subnet is IPv4 with room for at least two devices (a /30 or larger)` | Aralık IPv6 veya fazla küçük. | `10.77.0.0/16` gibi /30 veya daha büyük bir IPv4 aralığı. |
| `udp … is this tunnel's … port` | Bu tünel için seçilen ikinci port zaten kullandığı bir port. | Başka bir port seçin. |
| `… is an inbound of a 3x-ui or Pasarguard node; change it on that panel, and it is read here within a minute` / `… is an inbound of a 3x-ui or Pasarguard node; remove it on that panel` | Giriş diğer panele ait. | Orada değiştirin veya kaldırın. |
| `a WireGuard profile is per device, because it carries that device's own key` | API'den bütün bir tünel için tek WireGuard dosyası istendi. | Bir cihazın dosyasını isteyin. |
| `… customer(s) are on … and no other server: move them to a tunnel on another, or remove them` | Kaldırılan sunucu bu müşterilerin tek sunucusu. | Nereye gideceklerini seçin veya onlarla birlikte kaldırın. |

### Gizli taşıma yöntemleri {#stealth-transports}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `a WireGuard tunnel's transport is udp, veil, anchor, drift, relay, mold, bare or mirror, not …` | Taşıma yöntemi bilinmiyor. | Onlardan biri. |
| `plain UDP is on the tunnel's own port and takes no other` / `a port of its own is needed for …, beside the tunnel's` / `port … is the tunnel's own; … needs one beside it` | Taşımanın portu. | İkinci bir port verin; `udp` için hiç. |
| `only a standard WireGuard tunnel takes …; AmneziaWG's packets are its own` / `only a WireGuard tunnel's stealth transport takes a port of its own` | Protokol bunu almaz. | Standart WireGuard kullanın. |
| `… is not an address or a range` | Bir proxy listesi girdisi. | Bir IP veya CIDR. |

## Proxy protokolleri {#proxy-protocols}

Panel bir değeri ait olduğu alanla reddeder. Bkz. [Proxy protokolleri](/tr/panel/proxies).

### Herhangi bir proxy girişi {#any-proxy-inbound}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `native xray settings apply to an xray tunnel only` / `Hysteria2 settings apply to a Hysteria2 tunnel only` / `TUIC settings apply to a TUIC tunnel only` / `AnyTLS settings apply to an AnyTLS tunnel only` / `ShadowTLS settings apply to a ShadowTLS tunnel only` / `MASQUE settings apply to a MASQUE tunnel only` | API bir protokolün bloğunu diğerine gönderdi. | Yalnızca kendisininkini gönderin. |
| `only a native xray inbound carries xray settings` / `only a Hysteria2 inbound carries Hysteria2 settings` / `only a TUIC inbound carries TUIC settings` / `only an AnyTLS inbound carries AnyTLS settings` / `only a ShadowTLS inbound carries ShadowTLS settings` / `only a MASQUE inbound carries MASQUE settings` | Aynısı, düzenlemede. | Yalnızca kendisininkini gönderin. |

### Xray girişleri {#xray-inbounds}

Formdan veya API'den gelen mesajlar `xray:` ile başlar.

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `xray: unknown variant …` / `xray: unknown transport …` / `xray: unknown security …` / `xray: unknown flow …` / `xray: unknown fingerprint …` / `xray: unknown alpn …` / `xray: unknown tls version …` / `xray: unknown mkcp header …` / `xray: unknown xhttp mode …` / `xray: unknown routing mode …` | API'nin sunmadığı bir değer. | Formun sunduklarından biri. |
| `xray: reality is for vless or trojan, not …` / `xray: reality cannot wrap the … transport` | Reality TCP, gRPC veya XHTTP üzerinde VLESS veya Trojan ister. | Türü veya taşımayı değiştirin ya da TLS kullanın. |
| `xray: reality needs a dest to borrow a handshake from` / `xray: reality needs at least one server name` / `xray: reality xver is 0, 1 or 2, not …` | **Reality sitesi** boş veya PROXY sürümü yanlış. | Bir site girin. |
| `xray: reality needs its key pair` / `xray: reality post-quantum needs its ml-dsa-65 pair` / `xray: shadowsocks needs its server key` / `xray: VLESS Encryption needs its key pair` / `xray: ECH needs its key pair` | Panelin ürettiği bir anahtar eksik. | Seçeneği kapatıp yeniden açın ya da girişi yeniden oluşturun. |
| `xray: VLESS Encryption is for vless, not …` / `xray: ECH is a TLS feature, not for …` / `xray: ECH needs a public (cover) name` | Bir seçenek uymuyor. | Türü veya güvenliği değiştirin; adı verin. |
| `xray: a fallback is for vless or trojan, not …` / `xray: a fallback needs the tcp transport` / `xray: unknown fallback alpn …` / `xray: fallback xver is 0, 1 or 2, not …` | **Geri dönüşler**. | TCP üzerinde VLESS veya Trojan. |
| `xray: shadowsocks needs one of its AES 2022 ciphers, not …` / `xray: shadowsocks takes no transport security` / `xray: shadowsocks is served over tcp` / `xray: unknown shadowsocks network …` | Shadowsocks ayarları. | Bir 2022 AES şifresi, güvenlik yok, TCP. |
| `xray: a flow is for vless over tls or reality, not …/…` | Akış (flow) uymuyor. | Akışı panele bırakın. |
| `xray: tls needs a certificate, or the panel's own` | Sertifikasız TLS. | Bir tane yapıştırın veya yollarını verin. |
| `the panel has no certificate in date for "…". Issue one for that name, set the server name to the one it has, or turn the panel's certificate off and give the inbound its own` / `the panel has no certificate in date for a TLS xray inbound; issue one, or give the inbound its own` (log) | **Panelin sertifikasını kullan** açık ve panelin o ad için sertifikası yok. | `w-ui` menüsünden bir tane alın, **Sunucu adı (SNI)**'yi düzeltin veya sertifika yapıştırın. |
| `only an inbound on the panel's own server takes the panel's certificate: its key would have to go to the node with it. Give this one a certificate of its own` | Giriş bir düğümde. | Panelin sertifikasını kapatın ve kendisininkini verin. |
| `xray: listen address … is not an IP` | **Adres**. | Bir IP veya boş. |
| `xray: unknown share address strategy …` / `xray: a custom share address needs an address` / `xray: a share address is a host only, no scheme, port or path` / `xray: subscription sort order cannot be negative` | **Abonelik** alanları. | Yazdığı gibi. |
| `xray: raw settings: …` / `xray: raw streamSettings: …` / `xray: raw sniffing: …` / `xray: xhttp extra: …` / `not a JSON object: …` | Ham bir kutu JSON nesnesi değil. | JSON'u düzeltin veya boşaltın. |
| `xray: unknown sockopt tproxy …` / `xray: unknown sockopt tcpcongestion …` / `xray: unknown sockopt domainStrategy …` / `xray: unknown sniffing target …` | Soket veya koklama değerleri. | Formun sunduklarından biri. |
| `xray: unknown allocate strategy …` / `xray: allocate refresh cannot be negative` / `xray: allocate concurrency cannot be negative` | **Port ayırma**. | Değeri düzeltin. |
| `xray: external proxy …: …` / `a front needs a destination to dial` / `port … is out of range` / `unknown forceTls …` / `unknown fingerprint …` / `unknown alpn …` | **Harici proxy'ler**'in bir satırı; numara onu adlandırır. | Satırı düzeltin. |
| `xray: unknown geo mode …` / `xray: geo source must be an http or https URL` | **Coğrafi veri**. | Düzeltin. |
| `xray: unknown routing domainStrategy …` / `xray: unknown dns queryStrategy …` / `xray: an outbound has no tag` / `xray: outbound tag … is reserved` / `xray: duplicate outbound tag …` / `xray: outbound … has unknown protocol …` / `xray: outbound … settings: …` / `xray: outbound … streamSettings: …` / `xray: routing rule … has no outbound` / `xray: routing rule … names unknown outbound …` / `xray: routing rule … has unknown network …` / `xray: routing rule … names unknown protocol …` | Girişin kendi yönlendirmesi. | Adı verilen kuralı veya giden bağlantıyı düzeltin. |

### Hysteria2, TUIC, AnyTLS, ShadowTLS ve MASQUE {#hysteria2-tuic-anytls-shadowtls-and-masque}

Mesaj protokolle başlar, `hysteria2: …` gibi.

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `tls: unknown certificate mode …` / `tls: unknown min version …` / `tls: unknown max version …` / `tls: the file mode needs a certificate and a key path` / `tls: the inline mode needs a certificate and a key` | TLS bloğu. | İkisini de doldurun veya kendinden imzalıyı seçin. |
| `hysteria2: unknown obfs type …` / `hysteria2: obfs packet size cannot be negative` / `hysteria2: obfs min packet size cannot exceed max` / `hysteria2: obfs packet size is only for the gecko obfuscator` | Gizleme (obfuscation). | Değeri düzeltin. |
| `hysteria2: unknown masquerade type …` / `hysteria2: the proxy masquerade needs a URL` / `hysteria2: the file masquerade needs a directory` | Maskeleme. | Gerektirdiğini doldurun. |
| `hysteria2: unknown bbr profile …` / `hysteria2: bandwidth cannot be negative` / `hysteria2: ignore-client-bandwidth and the up/down caps cannot both be set` | Bant genişliği. | Birini veya diğerini ayarlayın. |
| `tuic: unknown congestion control …` / `tuic: unknown udp relay mode …` / `tuic: heartbeat cannot be negative` / `tuic: auth timeout cannot be negative` | TUIC ayarı. | Değeri düzeltin. |
| `shadowtls: unknown inner shadowsocks method …` / `shadowtls: handshake port out of range` / `shadowtls: unknown wildcard sni mode …` / `shadowtls: a per-SNI handshake needs a server name` / `shadowtls: per-SNI handshake port out of range for …` | ShadowTLS. | Değeri düzeltin. |

### Motorlar ve ajanlar {#engines-and-agents}

Panel bunları tünelde gösterir ve günlüğüne yazar; ajanların kendi satırları [birimlerinin](/tr/panel/proxies#on-the-server) `journalctl` çıktısındadır.

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `the xray engine service is not answering` / `the sing-box engine service is not answering` / `the MASQUE engine service is not answering` / `its report is stale` | Ajan çalışmıyor veya rapor vermeyi kesmiş. `yet; it is starting` bekleyin demektir. | Ajanın birimini ve günlüğünü kontrol edin. |
| `installing xray` / `installing the sing-box engine` / `installing the MASQUE engine` | İlk başlatma. | Bekleyin. |
| `xray is not installed; put the xray binary on this server` / `sing-box is not installed; put the sing-box binary on this server` | Program eksik. | Kurulum betiğini `--no-proxy-cores` olmadan çalıştırın. |
| `xray refused the config: …` / `sing-box refused the config: …` | Motor bu girişin ayarlarını okumuyor. Dışarıda bırakılır, diğerleri çalışır. | İki noktadan sonraki metin ayarı adlandırır; genellikle ham geçersiz kılmadır. |
| `… port … cannot be taken: …` | Girişin portunu başka bir program tutuyor. Yalnızca bu giriş kapalı. | O programı durdurun (`ss -lntup`) veya portu değiştirin. Her dakika yeniden denenir. |
| `xray did not stay up: …` / `sing-box did not stay up: …` / `xray stopped; starting it again` / `sing-box stopped; starting it again` | Motor başlatıldıktan sonra kapandı. Panel çalışan duruma döner ve bir dakika sonra yeniden dener. | `journalctl -u wui-xray -n 50` veya `journalctl -u wui-singbox -n 50`. |
| `sing-box refused the config: …` | sing-box ayarları reddetti; çalışan devam ediyor. | Metin alanı adlandırır; çoğunlukla bir sertifika yolu veya dolgu kuralı. |
| `starting xray: …` / `starting sing-box: …` / `writing the xray config: …` / `writing the sing-box config: …` / `writing the xray unit: …` / `writing the sing-box unit: …` | Ajan motoru başlatamadı. | Motor biriminin `journalctl`'i. |
| `preparing geo data: …` / `a geosite/geoip rule is set but … is not in …; place it there or set geo data to automatic` / `fetching …: …` / `the download was empty` / `the file is larger than the …-byte ceiling` | Geo dosyaları. | Yerine koyun veya kaynağı kontrol edin. |
| `adding devices: …` / `removing devices: …` / `building the devices to add: …` | xray canlı bir değişikliği reddetti; bir sonraki turda yeniden başlatılır. | Tekrarlanırsa xray günlüğüne bakın. |
| `a device cut off is still connected and nothing else ends it; restarting xray` | Kesilen bir müşteri, çekirdeğin sonlandıramadığı açık bir bağlantıda kalmıştı. | Bir şey yapmayın: xray'deki herkes bir an sonra yeniden bağlanır. |
| `could not end the connections of devices cut off` / `this server's kernel cannot end a connection` | Kesilen bir müşteri, xray yeniden başlatılana kadar açık bağlantıda kalabilir. | Bir şey yapmayın; neden çekirdekse daha yenisi onları hemen sonlandırır. |
| `an xray device was left out: it has no identity` (log) / `an xray device was left out: its identity is not unique` (log) | Bozuk bir cihaz. | Silip yeniden ekleyin. |
| `could not read the panel's routing for native xray; this inbound keeps its own` (log) | Veritabanı okunamadı. | Panelin veritabanını kontrol edin. |
| `reading the panel's state: …` / `the panel's state was refused: …` / `state version …, this build reads …` | Ajan ile panel uyuşmuyor. | Güncellemeden sonra ajanı yeniden başlatın. |
| `could not read xray's usage` (log) / `could not read sing-box usage` (log) / `could not read MASQUE usage` (log) / `could not write the report` (log) | Bir turda sayım başarısız oldu. | Motoru ve diski kontrol edin. |
| `reconciling the MASQUE server: …` / `opening the tunnel device: …` / `listening on udp …: …` / `the inbound carries no certificate` / `loading the certificate: …` / `enabling ip forwarding: …` / `has no host address` | Bir MASQUE girişi başlamadı. | UDP portu, `/dev/net/tun`, sertifika veya alt ağ. |
| `a device has no valid overlay address; skipped` (log) / `could not proxy a device` (log) / `could not assign an address` (log) / `could not advertise the route` (log) / `the MASQUE listener stopped` (log) | MASQUE oturumları. | `error=` nedeni adlandırır. |
| `protocol "…"` | Sing-box veya MASQUE cihazı olan müşterinin QR veya bilgi penceresi; 3.4.4 sınırı. | Müşterinin abonelik sayfasını kullanın. |

## Ana makineler ve ana makine grupları {#hosts-and-host-groups}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `a host has to belong to an interface` / `there is no interface …` | Ana makine hiç tünel adlandırmıyor veya silinmiş birini. | Tüneli seçin. |
| `give the host a name so the list can be read later` / `give the host a name; it is what the config is called` | Ana makinenin adı yok. | Bir ad verin. |
| `a host needs the address customers will dial` / `"…" is not a host name or address` / `"…" is not an address` | Adres alanı boş veya ana makine değil. | Ana makine adı veya IP. |
| `… is not a port number` | Port aralık dışında. | 1–65535, tünelinkini devralmak için 0. |
| `… already has a host called "…"` | Ana makine adları arayüzde benzersizdir. | Başka bir ad. |
| `the name is longer than 256 characters` / `the description is longer than 64 characters` | Bir ana makine alanı fazla uzun. | Kısaltın. |
| `"…" is not a format; the formats are …` | Var olmayan bir yapılandırma biçimini hariç tutmak. | Listelenen biçimlerden biri. |
| `… should be just a hostname or address; the port goes in its own field` | Adres port veya şema ile yazılmış. | Oraya yalnızca adı veya adresi, portu **Port** alanına yazın. |

### AmneziaWG değerleri {#amneziawg-values}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `no line breaks or #` / `text outside a tag; every part is a tag such as <b 0x01ff> or <r 16>` / `a tag is not closed with >` / `an empty or malformed tag` / `<b> takes bytes in hex, as <b 0x01ff>` / `<t> takes nothing` / `is not a tag both AmneziaWG implementations know; use b, r, rc, rd or t` / `an empty packet` / `the packet is … bytes; at most … fits the link` | Bir I1-I5 paketi yanlış yazılmış. | Etiketi düzeltin veya yeni profil oluşturun. |
| `no AmneziaWG profile fits MTU … beside this server's other tunnels` / `a profile is … or …` | Profil oluşturma. | Daha düşük bir MTU. |
| `… is not whole bytes in hex` / `… takes a length, as …` / `the length is 1 to …` / `is not a tag both AmneziaWG implementations know; use b, r, rc, rd or t` | Bir imza paketi (I1 ile I5) yanlış yazılmış. | Adı verilen etiketi düzeltin, `<b 0xf6ab>` veya `<r 16>` gibi. |

## Giden bağlantılar, dengeleyiciler ve yönlendirme {#outbounds-balancers-and-routing}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `an outbound needs a tag; routing rules refer to it by that name` | Giden bağlantının etiketi yok. | Bir ad verin. |
| `a tag can only contain letters, digits, - and _ (found "…")` / `that tag is too long` | Etiket kurallara uymuyor. | Harf, rakam, `-` ve `_`, daha kısa. |
| `"…" is the name of a built-in outbound` | `direct` ve `block` ayrılmıştır. | Başka bir etiket. |
| `an outbound called "…" already exists` / `an outbound is already called "…"` | Etiketler benzersizdir. | Başka bir etiket. |
| `"…" is not an outbound kind this panel serves` | Tür panelin çalıştırdıklarından değil. | Formun sunduğu bir tür. |
| `an outbound of this kind needs an address to reach` / `"…" is not a URL. It should look like https://vpn2.example.com:2096` | Adres eksik veya bozuk. | Tam adresi, port dahil, girin. |
| `a WireGuard hop needs the upstream peer's public key` / `that is not a WireGuard key` | Anahtarlar 44 karakterlik base64'tür. | Anahtarı karşı tarafın yapılandırmasından yapıştırın. |
| `an OpenVPN outbound needs the client profile (.ovpn)` / `the OpenVPN profile has no remote line` | OpenVPN profili eksik veya sunucusu yok. | Profilin tamamını yapıştırın. |
| `a … outbound needs its outbound object; paste the JSON or a share link` | Giden bağlantının yapılandırması yok. | Onu veya bir paylaşım bağlantısı yapıştırın. |
| `not a share link, a WireGuard configuration, an OpenVPN profile or an Xray outbound` / `nothing to import` | İçe aktarma kutusu metni tanımadı. | Onlardan biri, bütün olarak. |
| `that … link is malformed` / `that vmess link is not base64` / `that vmess link does not carry JSON` / `that ss link has no host and port` / `that is not valid JSON: …` | Ayrıştırılamayan bir paylaşım bağlantısı. | Geldiği yerden yeniden kopyalayın. |
| `"…" links are not something this panel can run` / `protocol "…" is not one this panel can run` | Panelin motoru olmayan bir şema. | Formun sunduğu bir protokol kullanın. |
| `an MTU of … is outside the usable range of 576 to 1500` / `a keepalive of … seconds is outside 0 to 65535` / `"…" is not a range; it should look like 0.0.0.0/0` | Bir WireGuard giden bağlantı değeri aralık dışında veya bozuk. | Adı verilen değeri düzeltin. |
| `"…" does not resolve, so there is nothing to test` / `give a domain or address to test` / `"…" is not a member of …` | Test penceresi. | Adı ve üye listesini kontrol edin. |
| `could not bring up an outbound hop` (log) / `outbound hop process died; restarting` (log) | Atlamanın süreci başarısız oldu. | `error=` adlandırır: hatalı anahtar, ulaşılamayan karşı taraf, eksik ikili. |
| `a balancer needs a tag; rules refer to it by that name` / `a balancer called "…" already exists` | Dengeleyicinin etiketi yok veya alınmış. | Başka bir etiket. |
| `a balancer needs at least one outbound to send traffic to` / `there is no outbound called "…"` / `"…" has no device to balance over; a balancer's members are hops` | Üyeler var olan atlama giden bağlantıları olmalıdır. | Üye olarak var olan bir atlama giden bağlantısı ekleyin. |
| `"…" is not a strategy; use random or leastPing` | Strateji bilinmiyor. | `random` veya `leastPing`. |
| `"…" has no device; the fallback has to be a hop` | Yedek bir atlama değil. | Bir atlama giden bağlantısı seçin. |
| `balancer "…" still includes "…"; remove it from the balancer first` / `… routing rule(s) still send traffic to "…"; change or remove them first` | Hâlâ başvurulan bir şeyi silmek. | Önce başvuruları kaldırın. |
| `"…" is built in and cannot be removed` | Yerleşik bir giden bağlantı silinecekti. | Kalır; kuralları başka yere çevirin. |
| `give the rule a comment so the list can be read later` | Kuralların adı gerekir. | Yorumu doldurun. |
| `the outbound JSON is not valid: …` / `the JSON says protocol … but the outbound is …` | Yapıştırılan giden bağlantı. | Düzeltin. |
| `that wireguard link is malformed` / `the WireGuard file needs PrivateKey, a peer PublicKey and an Endpoint` | Bir WireGuard içe aktarımı. | Dosyanın veya bağlantının tamamını yapıştırın. |
| `a WireGuard hop needs the private key this server presents to the upstream peer` / `a WireGuard hop needs the address the upstream issued this server, such as 10.2.0.2/32` / `it should look like 10.2.0.2/32` / `a password was given with no username` | Giden bağlantı alanları. | Doldurun. |
| `already exists as a built-in outbound and cannot be created again` / `is built in and cannot be switched off; rules would have nowhere to point` | Yerleşik giden bağlantılar kalır. | Başka bir etiket kullanın. |
| `is not a split-tunnel mode; use …` / `is not a domain name or an address` / `the tunnel cannot be the blocked outbound; pick an exit traffic can leave through` / `is switched off, so the split tunnel would route nothing` / `is switched off; everything not matched by a rule would stop working` / `does not look like a domain name; enter just the name, as in example.com` | Yönlendirme sayfası. | Açık bir çıkış ve düz bir ad seçin. |
| `is not one the router matches` / `icmp has no ports to match` / `ends before it starts` / `or one of the named groups (…)` / `country lists are not available on this panel` / `is not a country code` / `no list is published for …` | Bir yönlendirme kuralının değerleri. | Değeri düzeltin. |
| `the test URL answered …` / `this hop has no routing mark yet` / `nothing to send through a … outbound` / `the trace did not say where the request came from` / `a WireGuard hop can only be probed on Linux` / `probing is not available` | Bir giden bağlantıyı test etme. | Atlama kapalı veya test edilemiyor; test URL'sini kontrol edin. |
| `the longest interval is a week` / `is a private address; turn on "Allow private address" to use it` / `the URL answered …` / `no outbounds found at this URL` / `expected a JSON array of outbounds` / `still carry routing rules and were kept` | Giden abonelikleri. | URL ve aralığı kontrol edin; önce kuralları kaldırın. |
| `log in to NordVPN first` / `log in to PIA first` / `enter the PIA username and password` / `pick a country` / `PIA did not return a token` / `the PIA token has expired; log in again` / `PIA rejected the token; log in again` / `that server is not in PIA's list` / `the PIA server could not be reached: …` / `the selected server does not advertise a NordLynx public key` / `NordVPN did not return a NordLynx private key` | NordVPN ve PIA giden bağlantıları. | Yeniden giriş yapın veya başka sunucu seçin. |
| `a WARP+ key is 26 characters` / `no WARP device is registered` / `register a WARP device first` / `WARP answered without a device id and token` | WARP. | Bir cihaz kaydedin; anahtarı kontrol edin. |
| `is OpenVPN, which xray cannot carry; its customers on this node leave from the node itself` / `an outbound is left out of native xray routing; xray cannot carry it` (log) / `a routing rule is left out of native xray; its outbound is gone or disabled` (log) | xray o giden bağlantıyı veya kuralı kullanamaz. | Başka bir giden bağlantı türü kullanın. |
| `the kernel does not support policy routing here (…)` / `packet marking and policy routing are Linux-only, and this panel is running on …` / `customers cannot reach anything outside the tunnel until this is applied: …` (log) | Çekirdek kurala göre yönlendiremiyor. | Stok bir Linux çekirdeği; `error=` adlandırır. |
| `the rule matches nothing as written; fill in at least one criterion` | Her eşleşme alanı boş. | Kaynak, hedef, alan adı, port, müşteri, grup, arayüzden en az biri. |
| `"…" is not a network the router matches; use tcp, udp or icmp` / `icmp has no ports; drop the ports or pick tcp or udp` | Ağ veya portlar kurala uymuyor. | `tcp`, `udp` veya `icmp`; `icmp` ile port olmaz. |
| `there is no outbound or balancer called "…"` | Kural var olmayan bir hedefi adlandırıyor. | Listeden birini seçin. |
| `a client is named by id here, and "…" is not one` / `an interface is named by id here, and "…" is not one` / `there is no interface with id …` | Kurallar müşterilere ve tünellere numarayla başvurur. | Listedeki kimlik. |
| `"…" is a balancer; the default has to be an outbound. Point a rule at the balancer instead` | Varsayılan olarak dengeleyici seçildi. | Bir giden bağlantı seçin. |
| `"…" has no dot in it, so it is not a domain name` / `"…" is too long to be a domain name` | Metin bir alan adı değil. | `example.com` gibi. |
| `unknown domain strategy "…"` / `unknown query strategy "…"` | DNS stratejisi bilinmiyor. | Formun sunduklarından biri. |
| `DNS needs at least one server to forward to` / `DNS server …: port … is out of range` | DNS ayarları eksik. | Bir sunucu ekleyin; portlar 1-65535'tir. |
| `traffic routing inactive: outbounds and routing rules are stored but not applied` (log) | Yönlendirme motoru başlayamadı (`nftables` ve `CAP_NET_ADMIN` ister). | `error=`'ün adlandırdığını düzeltin; o zamana kadar trafik doğrudan çıkar. |
| `that vless link is malformed` / `that trojan link is malformed` / `that ss link is malformed` / `that hysteria2 link is malformed` / `that proxy link is malformed` | Yapıştırılan bağlantı yarım veya bozuk. | Bağlantının tamamını geldiği yerden yeniden kopyalayın. |
| `… is not an address or range; it should look like 10.2.0.2/32` | Bir WireGuard giden bağlantısının tünel adresi bozuk. | Sağlayıcının verdiği adres, `/32` ile. |
| `port range … is not usable` | Bir yönlendirme kuralının portları bozuk. | `443`, `80,443` veya `1000-2000` gibi. |

## Abonelik ayarları {#subscription-settings}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `"…" is already used by the panel itself` / `the path cannot start with /api/, which the panel serves` | Abonelik yolu paneli gölgelerdi. | `/subscribe/` gibi başka bir yol. |
| `a path can only contain letters, digits, - and _ (found "…")` / `that path is too short to be worth having` | Yol kurallara uymuyor. | En az iki karakter. |
| `an update interval of … hours is outside the useful range of 1 to 168` | Aralık sınır dışında. | 1 ile 168. |
| `"…" is not a template; choose one of …` | Şablon yok. | Listelenen şablonlardan biri. |
| `that notice is too long` / `that title is too long` | Bir abonelik metni fazla uzun. | Kısaltın. |
| `a certificate and its key go together` | Bir yol diğeri olmadan. | İkisi birden ya da hiçbiri. |
| `"…" is not an IP address` | Dinleme adresi. | Bir adres ya da tümü için boş. |
| `… is not a port number` | Port aralık dışında. | 1-65535. |
| `a subscription needs a URL to fetch` / `that is not an http or https URL` / `too many redirects` / `outbound subscription fetch failed` (log) | Giden abonelikleri. | URL'yi bir tarayıcıda kontrol edin. |
| `subscription certificate is unusable; serving it plain` (log) | Abonelik dinleyicisinin sertifika dosyaları okunamadı. | Yolları veya izinleri düzeltin (`chown wui`). |
| `subscription listener failed` (log) | Portuna bağlanılamadı. | Başka bir port veya boşaltın. |
| `this should be the full public address, beginning with http:// or https://` / `this should be a full address, beginning with http:// or https://` / `is not a path the service can answer on` | Bir abonelik adresi veya yolu. | Düzeltin. |
| `unknown format; it is conf, base64, links, zip or wui` (400) | Abonelik bağlantısında `?format=`. | Onlardan biri. |
| `this subscription has several files and no links; open this link in a browser, or add ?format=zip` | Bir proxy uygulaması istedi ve dosyaların hiçbirinde okuyabileceği bağlantı yok; sing-box protokolleri uygulamalara listelenmez. | Bağlantıları müşterinin sayfasından kopyalayın. |
| `no such subscription` / `no subscription token` / `no such device on this subscription` | Bağlantı yanlış veya döndürülmüş. | Müşteriye güncel bağlantıyı gönderin. |

## Panel ayarları {#panel-settings}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `panel port … is out of range` | Port aralık dışında. | 1–65535. |
| `owner port … is out of range` / `the owner's port must differ from the panel's port` | **Owner port**: yalnızca sahip için bir port. | 1–65535 ve panelin kendi portu olmayan; 0 kapatır. |
| `listen IP "…" is not an address` | Dinleme adresi IP değil. | Bir adres veya boş. |
| `the URI path is one segment, like /panel/` | Temel yolun ortasında eğik çizgi var. | Tek parça. |
| `session duration must be between 1 and … minutes` / `page size must be between 0 and 1000` | Sayı aralık dışında. | Aralıkta bir sayı girin. |
| `unknown language "…"` / `unknown time zone "…"` / `unknown calendar "…"` / `unknown log level "…"` / `unknown log format "…"` | Değer panelin bildiği bir değer değil. | Formun sunduklarından biri. |
| `trusted proxy "…" is not an address or a CIDR` | Girdi adres veya aralık değil. | `10.0.0.5` veya `10.0.0.0/8` gibi. |
| `the collection interval is 0 to 3600 seconds` / `the online window is 10 to 86400 seconds` / `the probe interval is 10 to 86400 seconds` / `the stale TTL cannot be negative` | Bir motor aralığı sınır dışında. | Aralıkta bir değer girin. |
| `expiry must be between 0 and … days` / `device limit must be between 1 and …` | Yeni müşterilerin varsayılanları. | Aralıkta bir sayı. |
| `backup interval must be between 0 and … hours` / `keep between 0 and 365 backups` | Bir yedek sayısı aralık dışında. | Aralıkta bir sayı girin. |
| `notifications need a chat id` / `unknown bot language "…"` / `notification thresholds cannot be negative` / `a threshold is a percentage, 0 to 100` / `notification time: …` | Telegram ayarları. | Adı verilen alanı düzeltin; bot dili `en` veya `fa`. |
| `backup time: …` / `… is more often than a backup may be taken, once every … minutes` / `… does not come round within a year` / `choose when the automatic backup is sent` | Ayarlar → Telegram botu → Yedek: botun tutamayacağı bir zaman veya açıkken zaman yok. | Sunulan zamanlardan birini ya da 10 dakikadan sık olmayan bir crontab satırı seçin. |
| `could not take the automatic backup` / `could not send the automatic backup` (log, and said in the chat) | Arşiv yapılamadı veya Telegram reddetti: 50 MB üstü hiç gönderilmez. | `error=`; büyük veritabanı bunun yerine panelden indirilir. Sonraki bir sonraki zamanda gider. |
| `could not read when the last automatic backup went` / `could not record when the automatic backup went` (log) | Veritabanı okunamadı veya yazılamadı. | Veritabanını kontrol edin: disk alanı, izinler. |
| `the Bale bot needs a chat id` / `unknown Bale bot language "…"` / `Bale report time: …` / `Bale backup time: …` | Ayarlar → Bale botu: sohbet olmadan açıldı veya kullanamayacağı bir dil ya da zaman. | Sohbet kimliğini doldurun; `en` veya `fa`; formun sunduğu bir zaman. |
| `the Telegram API server must begin with http:// or https://` / `the external traffic URI must begin with http:// or https://` / `the test URL must begin with http:// or https://` | Adreste şema eksik. | `http://` veya `https://` ile başlatın. |
| `a mail server is required to send email` / `a from address is required to send email` / `at least one recipient is required to send email` / `mail port … is out of range` / `unknown mail encryption "…"` | E-posta ayarları eksik. | Adı verilen alanı doldurun. |
| `could not deliver a notification` / `telegram bot could not send` / `telegram bot could not poll` (log) | Telegram'a ulaşılamadı veya token yanlış. | `error=`: 401 hatalı tokendır; zaman aşımı ağdır. |
| `notifications are not available` / `backups are not available` / `the Bale bot is not available` | Panel o parça olmadan başlatıldı. | Başlangıçtaki günlüğü kontrol edin. |
| `is not an interval like 30m or 6h` / `a crontab line has 5 or 6 fields, … has …` / `bad step in …` / `bad range in …` / `is out of range in …` | Bir zamanlama. | Crontab satırını düzeltin. |

## Düğümler {#nodes}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `a node needs a name` / `a node called "…" already exists` | Ad eksik veya alınmış. | Başka bir ad. |
| `a node needs an address` / `"…" is not a URL. It should look like https://vpn2.example.com:2096` | Düğüm adresi eksik veya bozuk. | Diğer panelin port dahil tam URL'si. |
| `"…" is a private address; turn on …` | Geri döngü veya özel adres düğüm olarak reddedildi. | Genel adresi kullanın veya Ayarlar'da özel düğümleri açın. |
| `a node needs an access token. Create one on that …` / `an access token is needed` | Düğümün tokenı yok. | Diğer panelde: API → yeni token. |
| `pinning needs a certificate to pin. Fetch it from the node, or paste a sha256/… fingerprint` | Sertifikasız sabitleme (pinning) seçildi. | Çekin veya parmak izini yapıştırın. |
| `there is no server with id …` / `this panel's own entry cannot be removed` | Sunucu yok veya bu panelin kendisi. | Sayfayı yenileyin; bu panel kaldırılamaz. |
| `this node only accepts a managing panel that presents a client certificate` (401) / `that client certificate was not signed by the authority this node trusts` | Düğüm mTLS istiyor ve bu panel sertifika sunmadı veya yanlışını sundu. | İki tarafta da Ayarlar → Düğümler: sertifikayı yeniden değiş tokuş edin. |
| `node became unreachable` / `node is not in step with this panel` (log) | Düğüm yanıt vermeyi bıraktı veya verisi ayrıştı. | Düğümün kendi panelini kontrol edin; bir sonraki yoklamada eşitleme çalışır. |
| `node address is plain HTTP; its token travels unencrypted` (log) | Düğüme TLS'siz ulaşılıyor. | Düğüme sertifika verip `https://` kullanın. |
| `the TLS name is a host name: letters, digits, dots and hyphens, up to 253` / `the address must start with http:// or https://` / `a node is a W-UI, 3x-ui or Pasarguard panel` / `a node's certificate is either verified, pinned, or not checked at all` / `the allowance can start again on day 1 to 28 of the month, or 0 to never reset` / `a coefficient of … would charge nothing for traffic through this server` / `a coefficient of … charges a hundred times what the customer used` | Bir düğüm formu değeri. | Düzeltin. |
| `a 3x-ui node needs an API token. Make one on that panel under Settings, API tokens, then paste it here` / `a Pasarguard node needs an API key. Make one on that panel under API keys, then paste it here` / `give it an API token, or a username and password` / `3x-ui before 2.8 has no API token: give it the panel's username and password` / `3x-ui 3.1 and later is reached by API token: make one under Settings, API tokens` | Diğer panelin oturum bilgisi. | Yazdığı gibi. |
| `customer file(s) are on …; take them off it first, so their clients there are removed` / `this panel's own entry cannot be edited` / `give the token a name so you know what it is for` | Bir düğümü kaldırmak veya düzenlemek ya da bir token. | Yazdığı gibi. |
| `that address is inside this server's own network` / `no usable address for …` / `is not an address this panel can dial` | Düğüm adresi özel veya çözümlenemiyor. | Genel bir adres veya özel düğümlere izin verin. |
| `could not reach it: …` / `it answered …` / `the token was refused; issue a new one on that panel` / `it answered, but not like a W-UI panel` / `it refused: …` / `that panel is older than this one` / `it has no node endpoint` / `it answered, but not like a 3x-ui panel` / `it answered, but not like a Pasarguard panel` / `the API key was refused; make a new one on that Pasarguard panel under API keys` / `the API token was refused; make a new one on that 3x-ui panel under Settings, API tokens` / `the username or password was refused` / `nothing answered there; the address needs that panel's secret path, as in its access URL` / `it refused the sign-in itself (403)` | Bir düğümü test etme veya eşitleme. | URL'yi, tokenı ve diğer panelin ayakta ve güncel olduğunu kontrol edin. |
| `the node presented no certificate at all` / `the node's certificate is not the one pinned for it: expected …, it presented …` / `this node is set to accept one certificate, but no fingerprint is stored for it` / `there is no certificate to read: … is not an https address` / `that does not look like a certificate: paste the whole block, from BEGIN CERTIFICATE to END CERTIFICATE` / `this panel has no client certificate yet; open the node's settings and copy the authority once, which mints it` | Düğümün TLS'i. | Sertifikayı yeniden çekin veya ayarı düzeltin. |
| `this panel updates itself from its own page, not as a node` | Düğüm olan bu sunucudan güncelleme istendi. | **Genel bakış**'tan güncelleyin. |
| `this panel cannot read another panel's users` / `users are brought in only from a 3x-ui or Pasarguard node` / `users are brought in only from a W-UI, 3x-ui or Pasarguard node` / `did not hand its customers over` / `cannot hand its customers over until its panel is updated to this version` / `nothing to hand over` / `a tunnel without both ids` / `may have been handed over already` | Bir düğümden kullanıcı getirme. | Düğümü güncelleyin; yeniden denemeden önce mesajı izleyin. |
| `inbounds are made here only on 3x-ui and Pasarguard nodes` / `this panel cannot make inbounds on …` / `an inbound needs a name` / `is a … panel: choose one of its protocols` / `a port is from 1 to 65535` / `port … is already an inbound's on …` / `an inbound tagged … is already on that Pasarguard panel` / `the Pasarguard panel has no core to put the inbound in` / `the Pasarguard panel refused the inbound: …` / `the 3x-ui panel refused the inbound: …` / `has no … inbound` | Başka bir panelde giriş oluşturma. | Değeri düzeltin veya o panele bakın. |
| `its xray did not run with this inbound` / `its xray did not run with the outbound … (…); its settings were put back as they were` / `its xray is not running: …` / `it refused the xray settings: …` / `its subscription service is off; turn it on under Settings, Subscription, where its links come from` / `before 3.1 a client's links come from the panel's settings, read signed in: give it the panel's username and password too` / `before 3.3 its xray settings are reached signed in: give it the panel's username and password too, for the outbound` / `it gave no subscription link` / `none of its nodes is connected` / `it has no node of its own to carry anything` | Diğer panelde bir şey. | Orada düzeltin. |
| `a node needs an access token. Create one on that panel under Settings, then paste it here` | Token alanı boş. | Düğümün panelinde bir API tokenı oluşturup yapıştırın. |
| `the username or password was refused by the Pasarguard panel` / `the username or password was refused (a panel with two-factor sign-in needs an API token instead)` | Düğümün paneli oturum bilgisini kabul etmedi. | Düzeltin; o panelde iki adımlı doğrulama varsa API tokenı kullanın. |
| `it refused the sign-in itself (403); check the address and that this panel's address may sign in there` | 3x-ui paneli parolaya bakılmadan önce isteği engelliyor. | Adresi ve temel yolu, o paneldeki IP kısıtlamasını kontrol edin. |
| `… answered but presented no certificate` | Adres TLS'siz yanıtlıyor; sabitlenecek sertifika yok. | HTTPS portunu veya `http://` adresi kullanın. |
| `port … is already an inbound's on that Pasarguard panel` | İki giriş orada aynı portu paylaşamaz. | Başka bir port. |
| `this panel cannot hold another panel's inbounds` | Bir 3x-ui veya Pasarguard girişi kendisi düğüm olan bir panele gönderildi. | Ana panelden oluşturun. |
| `it has no subscription id there, so that panel gives it no links` | 3x-ui panelindeki istemcinin abonelik kimliği yok. | O panelde bir tane verin. |
| `the outbound … could not be read for xray` / `its xray settings could not be read` | Bir düğümün trafiği için kullanılan giden bağlantı bozuk. | **Giden bağlantılar** altında açın, düzeltip kaydedin. |
| `a tunnel named is not one of this panel's own; it may have been handed over already` / `the handover leaves out …; a tunnel goes with every customer on it` | Tünellerin bir düğüme devri artık bu panelde olanla uyuşmuyor. | Sayfayı yenileyip devri yeniden başlatın. |
| `…, brought in from that panel, is no longer there` | Düğümden içe aktarılan orada sonradan silinmiş. | İçe aktarmayı yeniden çalıştırın. |

## Yedekleme ve geri yükleme {#backup-and-restore}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `"…" is not a backup file` / `"…" not found` | Ad bizim değil veya yok. | Listeden seçin. |
| `"…" is not a gzip archive` / `"…" is damaged: …` | Yarım indirme veya yanlış dosya. | Yeniden indirin. |
| `"…" holds no database, so it is not a W-UI backup` | Arşivde ne `wui.db` ne de taşınabilir döküm var. | W-UI arşivi değil. |
| `"…" contains a file far too large to be one of ours` / `"…" expands to more than this can restore` | Kurgulanmış arşive karşı boyut korumaları. | Dosyanın W-UI yedeği olduğunu kontrol edin. |
| `"…" tries to write outside the data directory` | Arşivde yol geçişi (path traversal). | W-UI arşivi değil. |
| `the uploaded file is empty` | Hiçbir şey gelmedi. | Dosyayı yeniden gönderin. |
| `could not save the current state before restoring: …` | Güvenlik kopyası başarısız oldu, hiçbir şey geri yüklenmedi. | Disk alanı veya yedek dizininde izinler. |
| `this backup was written by a newer panel (format …); update first` | Taşınabilir döküm bu panelin anladığından yeni. | `w-ui update`, sonra geri yükleyin. |
| `not a portable backup: …` | `wui-export.json` okunamıyor. | Bu panelin yaptığı bir yedek kullanın. |
| `the restored backup could not be loaded into the database; the panel is running on the data it had` (log) | Döküm içe aktarılmadı; `.restore-import.json.failed` olarak tutuldu. | `error=` tablo ve sütunu adlandırır; bildirin. |
| `the archive holds neither a database file for this engine nor a portable dump; only the other files are restored` (log) | Eski bir arşiv diğer motora geri yüklendi. | Bir SQLite paneline geri yükleyin, orada yeni yedek alın, onu geri yükleyin. |
| `restored, but this server's own addresses could not be put back` (log) | Arşivin adresleri kaldı. | Her arayüzün uç noktasını kontrol edin. |
| `scheduled backup failed` / `could not snapshot the database; archiving the live file instead` (log) | Otomatik yedek veya veritabanı kopyası başarısız oldu. | Disk alanı veya izinler; ikincisi yalnızca uyarıdır. |
| `backup: the database could not be copied, so no backup was written; see the log for why` | Ne SQLite'ın tutarlı anlık görüntüsü ne de taşınabilir döküm alınabildi. Yedek, veritabanı olmadan tutulmaktansa yazılmaz, çünkü geri yükleme onu reddederdi. Telegram raporu da söyler. | Hemen öncesindeki günlük satırlarını okuyun; genellikle dolu disk (`df -h /var/backups`) veya panelin okuyamadığı veritabanı. |
| `a backup password is at least … characters` / `this archive is encrypted; set its backup password under Settings → Backup first` / `the backup password does not open this archive, or the file was changed` / `not an encrypted archive` / `the archive is too short to be one: …` | Yedek parolası. | Arşivin yapıldığı parolayı ayarlayın. |
| `holds no files` / `cannot be restored: …` / `the archive contains an entry with no name` / `the archive contains an absolute path (…); it was not written by this panel` / `the uploaded file is larger than … MB, the largest backup this panel reads` | Arşiv bizim değil veya fazla büyük. | Bu panelin yazdığı bir arşiv kullanın. |
| `the backup's database copy is damaged or incomplete` / `not a W-UI database dump` / `it ends before it is complete` / `it ends inside table …` / `the backup's database file is damaged: …` / `the backup's database file cannot be opened: …` / `the backup's database file cannot be read: …` / `the database did not take the backup exactly` | İçindeki veritabanı bozuk. | Başka bir yedek kullanın. |
| `this backup was written by a newer panel (dump format …); update the panel first` / `with changes to the database this panel does not know; update this panel first` | Daha yeni bir yedek. | `w-ui update`, sonra geri yükleyin. |
| `holds a NUL character, which PostgreSQL cannot store; remove it on the panel the backup came from` | PostgreSQL'e taşıma. | O metni kaynak panelde düzeltin. |
| `its database copy is out of order at …` | Bozuk bir arşiv. | Başka bir yedek kullanın. |
| `larger than the 50 MB Telegram accepts from a bot` | Yedek Telegram'a gönderilmeyecek kadar büyük. | Panelde **Yedek**'tan veya `/var/backups/wui` içinden alın. |

## Panelin başlatılması {#starting-the-panel}

Bunlar süreci sonlandırır; `journalctl -u wui -n 30` gösterir.

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `another W-UI panel is already running here: …` `Two panels on one machine overwrite each other's firewall rules, and neither notices, so this one will not start` | İkinci bir kopya başlatıldı. | Diğerini durdurun veya onu kullanın. Servis çalışırken `wui`'yi elle çalıştırmak bunu yapar. |
| `config: WUI_LISTEN must not be empty` / `config: WUI_OWNER_LISTEN is the same address as WUI_LISTEN; …` / `config: unknown database driver "…", want sqlite or postgres` / `config: WUI_DB_SOURCE is required for driver "…"` / `config: unsupported locale "…", want one of en, fa, zh, ru, tr` | `/etc/systemd/system/wui.service` veya `/etc/wui/*.env` içindeki ortam. | Değişkeni düzeltin. |
| `config: WUI_BASE_PATH "…" must be a single path segment` / `config: WUI_BASE_PATH "…" may only contain letters, digits, and - _ . ~` / `config: WUI_BASE_PATH may not be "…"; it collides with the API` | Temel yol kullanılamaz. | Harf, rakam, `-`, `_`, `.`, `~` içeren tek parça; `api` değil. |
| `config: WUI_TLS_CERT is set without WUI_TLS_KEY` / `config: WUI_TLS_KEY is set without WUI_TLS_CERT` / `config: the certificate and key do not form a usable pair: …` | TLS dosyaları kullanılabilir bir çift değil. | İki dosya da, eşleşen. |
| `config: WUI_COLLECT_INTERVAL is …, minimum is 1s` | Aralık fazla kısa. | `1s` veya daha fazla. |
| `database: open …: …` | Veritabanı açılamadı. | SQLite: `/var/lib/wui` izinleri; PostgreSQL: sunucu kapalı veya `db.env` yanlış. `w-ui` → 25 → 3 ile kontrol edin. |
| `database: migrate: …` | Şema güncellenemedi. | Satırla birlikte bildirin; son yedeğin geri yüklenmesi geri dönüş yoludur. |
| `http server: …` | Panelin portuna bağlanılamadı. | Başka bir port veya boşaltın (`ss -ltnp`). |
| `config: WUI_OWNER_LISTEN is the same address as WUI_LISTEN; give the owner a port of their own or leave it empty` | Sahibin portu panelinkine eşit. | Birini değiştirin. |
| `keyfile: … is … bytes, not the … of a key this panel made` | Veri dizinindeki bir anahtar dosyası bozuk. | Yedekten geri yükleyin. |
| `SQLite is in … mode, not WAL` | Veritabanı değiştirilemedi. | Diski ve izinleri kontrol edin. |
| `logger: unknown level …` / `logger: unknown format …, want text or json` | `WUI_LOG_LEVEL` veya biçim. | Düzeltin. |
| `frontend placeholder embedded; run npm run build in web/ and rebuild` (log) | Web arayüzü olmadan derlenmiş bir ikili. | Bir sürüm derlemesi kullanın. |
| `created first admin account; this password is shown once` (log) | Hata değil: boş veritabanı bir yönetici oluşturdu. | Parolayı not edin. |

## Uygulama motoru {#the-enforcement-engine}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `this kernel has no nft_quota support` / `quota enforcement inactive: limits are recorded but not applied` | Çekirdekte `nft_quota` yok; veri sınırları yoklamaya döner ve aşılır. | Stok dağıtım çekirdeği; `modprobe nft_quota`. Genel bakış sayfası modu gösterir. |
| `…: nft not found on PATH; install nftables` / `…: cannot read the ruleset (needs CAP_NET_ADMIN): …` | Güvenlik duvarı aracı eksik veya izinli değil. | Kurulum betiği nftables'ı kurar ve yetkiyi verir; elle yapılan birim ikisine de ihtiyaç duyar. |
| `…: nftables is Linux-only and this panel is running on …` | Sunucu Linux değil. | Paneli Linux'ta çalıştırın. |
| `rate limiting inactive: speed limits are recorded but not applied` / `this kernel has no HTB scheduler` | Çekirdekte HTB yok. | `sch_htb`'li bir çekirdek; o zamana kadar hız sınırları uygulanmaz. |
| `something cleared our ruleset; rewriting it` / `the shaping hierarchy disappeared; rebuilding` (log) | Başka bir program nftables veya tc'yi temizledi. | Panel yeniden kurdu; neyin temizlediğini (`ufw`, başka bir VPN paneli) bulup durdurun. |
| `enforce: reduced enforcement` | Kural kümesinin bir kısmı uygulanamadı. | `error=` satırı. |
| `this server has no journalctl, so only the panel's own buffer is available` / `this panel's user cannot read the system journal` | Günlük penceresi sistem günlüğünü okuyamıyor. | Panelin son satırlarını yine gösterir. Gerisine izin vermek için mesajın verdiği `usermod` komutunu çalıştırın; bu panele diğer servislerin günlüklerini de okutur. |

## Çalışma sırasında tüneller {#tunnels-at-run-time}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `wgdriver: WireGuard is only available on Linux` / `ovpndriver: OpenVPN is only available on Linux` | Sunucu Linux değil. | Paneli Linux'ta çalıştırın. |
| `ovpndriver: openvpn is not installed` / `ovpndriver: /dev/net/tun is missing; load the tun module` | Tünelin gerektirdiği bir program veya aygıt eksik. | Kurulum betiğini yeniden çalıştırın veya `modprobe tun`. |
| `ovpndriver: interface … has no certificates; recreate it` | Tünelin PKI'sı yok (onsuz bir arşivden geri yüklenmiş veya silinmiş). | Tüneli silip yeniden oluşturun; müşteriler yeni profil alır. |
| `ovpndriver: the server process would not start` / `ovpndriver: the server process is not running (last pid …)` | OpenVPN başlamadı veya durdu. | `journalctl -u wui` yanında OpenVPN'in kendi çıktısını da tutar. |
| `wgdriver: awg syncconf …` / `wgdriver: configure …` | Çekirdek yapılandırmayı reddetti. | Genellikle yinelenen adres veya bir eşte geçersiz anahtar; `error=` hangisi olduğunu söyler. |
| `some peers were skipped because their keys could not be parsed` (log) | Bir müşterinin hesabında hatalı anahtar var. | O cihazı silip yeniden ekleyin. |
| `openvpn transport changed; every customer needs their configuration again` (log) | Tünel UDP ile TCP arasında taşındı. | Yeni profiller dağıtın. |
| `this server has used its whole transfer allowance; customers are off it` (log) | Düğümün kendi kotası (Ayarlar → Düğümler) bitti. | Yükseltin veya sıfırlanmayı bekleyin. |
| `a PPTP tunnel was made; its encryption has been broken for years` (log) | Bir uyarı. | Başka bir protokol tercih edin. |
| `tunnel has used its whole allowance; it is off until the allowance resets` (log) / `tunnel has reached its expiry; it is off` (log) | Bir tünelin kendi tavanı veya bitişi. | Tavanı yükseltin, sıfırlayın veya tarihi taşıyın. |
| `the root agent that runs L2TP, PPTP, IKEv2 and OpenConnect tunnels (wui-l2tp) is not answering` / `the PPP and IKEv2 service (wui-l2tp) is not answering` / `the tunnel service (wui-l2tp) is not answering` | Servis çalışmıyor. | `systemctl status wui-l2tp.path wui-l2tp.service`. |
| `the tunnel lets no device in; turn on a way of signing in` / `the tunnel has no certificates; recreate it` / `the tunnel has no pre-shared key; recreate it` / `the tunnel has no certificate; recreate it` | Tünel eksik. | Yazdığı gibi. |
| `installing strongSwan and its EAP plugins` / `installing strongSwan, xl2tpd and pppd` / `installing pptpd and pppd` / `installing ocserv` / `engine is starting` | Bir türün ilk tüneli programlarını kurar. | Birkaç dakika bekleyin. |
| `apt-get install: …: …` / `install … yourself: this distribution (…) is not one the agent knows how to install for` / `still missing after installing: …` / `ocserv refused its configuration: …` / `ocserv did not come up; is the port free? …` / `ocserv refused its new configuration, the running one is kept: …` / `pppd is not installed` | Ajanın günlüğü. | Adı verileni düzeltin; `journalctl -u wui-l2tp`. |
| `needs AmneziaWG, and this kernel has no amneziawg module` / `already exists and is not a tunnel this panel can manage; give the interface a different name` / `already exists and belongs to another WireGuard configuration` / `ip (install iproute2)` / `tc is not installed (install iproute2)` / `already has a … qdisc that this panel did not create; leaving it alone` | Bir tünel veya hız sınırı kurulamıyor. | Adı verileni kurun veya yeniden adlandırın. |
| `this panel's user cannot read the system journal. To allow it, run: usermod -aG systemd-journal wui && systemctl restart wui` / `this server has no journalctl` / `could not read the system journal: …` | Günlük görüntüleyici. | Komutu çalıştırın veya günlükleri `journalctl` ile okuyun. |
| `no swanctl configuration directory; is strongSwan's swanctl installed?` | strongSwan panelin kullandığı parça olmadan kurulu. | Kurulum betiğini yeniden çalıştırın. |
| `ipam: address pool exhausted` (log) | Tünelin her adresi dağıtılmış. | Daha büyük bir alt ağ veya başka bir tünel. |
| `required tool not installed` / `could not prepare the interface` | WireGuard araçları eksik veya çekirdek aygıtı reddetti. | Kurulum betiğini yeniden çalıştırın; satırın gerisi hangisi olduğunu söyler. |

## `wui` komutu {#the-wui-command}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `setting: unknown subcommand …, want "show" or "set"` / `token: want "issue --name NAME"` / `admin: unknown subcommand, want "reset"` / `backup: want "create", "list" or "restore"` / `backup: unknown subcommand …` | Komut yanlış yazıldı. | `wui help`. |
| `setting set: nothing to change; see wui help` / `setting set: --cert and --key go together` / `setting set: --sub-cert and --sub-key go together` / `setting set: --sub-enable and --sub-disable contradict` / `setting set: --sub-port is not a port` | `wui setting set` bayrakları. | Düzeltin. |
| `admin reset: use --password or --password-stdin, not both` / `admin reset: --password-stdin was given nothing to read` / `admin reset: password must be at least 8 characters` | `wui admin reset`. | Yazdığı gibi. |
| `the installed panel's settings (…) are root's to read; run this with sudo` | `wui` komutunu panelin ayarlarını okuyamayan bir kullanıcı çalıştırdı. | `sudo` ile çalıştırın. |
| `backup check: give the archive's path` / `backup restore: give the archive's path` | Dosya adı verilmedi. | Yolu ekleyin. |
| `firewall-sync takes the panel's data directory` / `firewall-sync runs as root: the firewall is root's` / `l2tp-agent runs as root: pppd and xl2tpd will not start otherwise` / `pptpd runs as root: GRE and pppd need it` | Elle çalıştırılan bir servis komutu. | Bunları sistem çalıştırır; `systemctl` kullanın. |
| `xray-agent takes the panel's data directory` / `xray-agent runs only on Linux` / `xray-agent runs as root: xray and systemd need it` | Elle çalıştırılan xray ajanı. | `systemctl status wui-xray-agent.path`. |
| `singbox-agent takes the panel's data directory` / `singbox-agent runs only on Linux` / `singbox-agent runs as root: sing-box and systemd need it` | Elle çalıştırılan sing-box ajanı. | `systemctl status wui-singbox-agent.path`. |
| `masque-agent takes the panel's data directory` / `masque-agent runs only on Linux` / `masque-agent runs as root: the tunnel device and NAT need it` | Elle çalıştırılan MASQUE ajanı. | `systemctl status wui-masque.path`. |
| `keygen takes no arguments` / `sign takes one file: wui sign <binary>` / `verify: want a binary and its .sig` / `set WUI_SIGNING_KEY to the private half from …` | Kendi sürümlerinizi imzalama. | Yazdığı gibi. |
| `installed …, but restarting the panel failed: …: …` | Güncelleme yerinde ama çalışmıyor. | `systemctl restart wui`. |

## Kurulum betiği {#the-installer}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `run as root (sudo bash …)` | Kurulum betiği root ister. | `sudo`. |
| `unsupported distribution: …` / `unsupported architecture: …` / `cannot read /etc/os-release; unsupported system` | Yalnızca amd64 veya arm64'te Debian/Ubuntu/RHEL ailesi. | Desteklenen bir sistem kullanın. |
| `unknown option: …` | Betikte olmayan bir bayrak. | `bash install.sh --help`. |
| `--db must be sqlite or postgres, not …` | Veritabanı bayrağı yanlış. | `--db sqlite` veya `--db postgres`. |
| `port … is already served by …; pass --port with a free one` | Panel portu başka bir şeyce alınmış. | `--port N` ya da kendisi seçsin. |
| `could not install base packages` / `wireguard-tools did not install; the panel cannot serve WireGuard without it` / `nft missing; quota enforcement cannot run without nftables` | apt/dnf başarısız oldu. | Ağı ve paket kaynaklarını kontrol edin; nedenini görmek için gösterilen komutu elle çalıştırın. |
| `download failed` / `checksum mismatch for …: the download is not the file that was released` | Bir indirme bozuldu veya değiştirildi. | Tekrar deneyin; süren uyuşmazlık oynanmış bir aynadır, o yüzden kurmayın. |
| `--from-source needs Go on PATH` / `could not install Go; use --local <path> with a prebuilt binary` / `build failed` / `could not fetch the source` / `could not unpack the source` / `the source archive does not look like this project` | Kaynaktan derleme. | Bir sürüm veya kendi derlediğiniz ikiliyle `--local` kullanın. |
| `no such file: …` / `installed binary is not executable` | `--local` kullanılabilir bir şeyi göstermedi. | Bu sunucu için derlenmiş bir panel ikilisinin yolunu verin. |
| `could not install PostgreSQL` / `could not initialise PostgreSQL` / `PostgreSQL did not come up; see: journalctl -u postgresql` / `could not create the database role` / `could not create the database` / `could not set the database password` | PostgreSQL adımı. | Adı verilen günlük; SQLite tek bayrak uzakta (`--db sqlite`). |
| `service failed to start — see: journalctl -u wui -n 50 --no-pager` | Panel açılmadı. | Günlüğün son satırları yukarıdaki *Starting the panel* mesajlarından biridir. |
| `no answer — the terminal closed before the questions were finished` | Soru ortasında stdin bitti. | Bir terminalde çalıştırın veya `-y` ve bayraklar verin. |
| `cancelled — nothing was changed` / `nothing was deleted` | Hayır dediniz. | İstiyorsanız yeniden çalıştırın. |
| `cannot read randomness from /dev/urandom` | Sistemde rastgelelik kaynağı yok. | Bozuk bir konteyner; oraya kurmayın. |
| `port 80 is already served by …` + `no terminal to ask for another port — skipping the certificate` | Let's Encrypt 80 portunu ister ve alınmış; gözetimsiz kurulum TLS'siz devam eder. | Sonrasında: alternatif port soran `w-ui` → 20. |
| `the install mode is manual or auto, not …` | Yanlış bir kurulum modu. | `manual` veya `auto`. |
| `--owner-port is a number from 1 to 65535` / `the owner's port must differ from the panel port (…)` | Sahibin portu geçersiz veya panelin kendisininki. | Başka boş bir port. |
| `… is not a Linux … program; build it for this server (GOARCH=…)` | `--local`'a başka bir sistemin ikilisi verildi. | Bu sunucunun mimarisi için derleyin. |
| `Go is still not on PATH after installing it` | Kaynaktan derleme ve Go kullanılamadı. | Yeni bir kabuk açıp yeniden çalıştırın veya bir sürüm kurun. |

## `update.sh` {#update-sh}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `W-UI is not installed on this machine; run install.sh instead` | Güncellenecek panel yok. | `install.sh` çalıştırın. |
| `no release … with a build for … was found` | Etiket yok veya bu mimari için ikilisi yok. | Etiket adını kontrol edin; sürekli derleme için `dev-latest`. |
| `download failed` / `checksum mismatch for …` | Bir indirme bozuldu veya değiştirildi. | Tekrar deneyin. |
| `signature check failed: the download is not a build this project signed` | İkilinin imzası projenin anahtarıyla uyuşmuyor. Hiçbir şey kurulmadı. | Kurmayın. Kendi sürümlerinizi derliyorsanız kendi anahtarınızla imzalayın. |
| `the installed panel cannot check signatures; the checksum is what was verified` (warning) | Kurulu panel açık anahtar olmadan derlenmiş. | Zararsız; bu güncellemeden sonraki imza denetiminden geçer. |
| `the panel did not come back — see: journalctl -u wui -n 50 --no-pager` | Yeni panel başlamadı. | *Starting the panel* mesajları. |

## `w-ui` menüsü {#the-w-ui-menu}

| Mesaj | Anlamı | Ne yapmalı |
|---|---|---|
| `Please install the panel first` / `Panel installed, Please do not reinstall` | Seçenek panel ister ya da zaten bir paneliniz var. | Önce kurun veya güncelleme seçeneğini kullanın. |
| `Please enter the correct number [0-28]` | Menü numarası değil. | Listeden bir numara yazın. |
| `get current settings error, please check logs` | `wui setting show` başarısız: veritabanı açılamadı. | `journalctl -u wui`; PostgreSQL'de çalışıyor mu? |
| `panel Failed to start, Probably because it takes longer than two seconds to start, Please check the log information later` / `Panel restart failed, …` / `Panel stop failed, …` | Durum iki saniyede değişmedi. | Bir an sonra `w-ui status`; sonra günlük. |
| `w-ui Failed to set Autostart` / `w-ui Failed to cancel autostart` | `systemctl enable/disable` başarısız. | Birim dosyası eksik: kurulum betiğini yeniden çalıştırın. |
| `Failed to download script, Please check whether the machine can connect Github` / `could not fetch the installer` | GitHub'a ulaşılamadı. | GitHub'a ağ erişimi. |
| `Could not download … from GitHub. Nothing was changed; check the server's connection and try again.` | Güncelleme veya kurulum betiği bütün gelmedi. | Bağlantıyı kontrol edip tekrarlayın. |
| `The update did not finish; the reason is above.` / `The dev update did not finish; the reason is above.` | Güncelleme başarısız; hiçbir şey yapıldı denmiyor. | Üstünde yazdırılan nedeni giderin. |
| `Domain name cannot be empty. Please try again.` / `Invalid domain format: …` / `No domain given; cancelled` | Girilen alan adı boş veya bozuk. | `vpn.example.com` gibi bir alan adı girin. |
| `Port … is busy; cannot proceed with issuance.` / `Invalid port provided.` | ACME doğrulaması için port. | Başka boş bir port; internetten erişilebilir olmalı. |
| `Certificate issuance failed, script exiting...` / `Issuing certificate failed, please check logs` / `Failed to issue certificate for IP: …` / `IP certificate setup failed.` | Let's Encrypt reddetti veya sunucuya ulaşamadı. | 80 portu (veya verdiğiniz) internetten açık; DNS burayı gösteriyor; hız sınırına takılmamış (ad başına haftada 5). acme.sh günlüğü `/root/.acme.sh/` içindedir. |
| `Certificate installation failed, script exiting...` / `Installing certificate failed, exiting.` / `Certificate files not found after installation` / `Error: Certificate or private key file not found for …` | Dosyalar `/etc/wui/certs/<name>/` içine düşmedi. | İzinler; seçeneği yeniden çalıştırın. |
| `Failed to install acme.sh` / `Install acme failed, please check logs.` / `Installation of acme.sh failed.` / `install socat failed, please check logs` | acme.sh veya socat kurulamadı. | Ağ; elle `curl https://get.acme.sh`. |
| `Auto renew failed, certificate details:` / `Auto update setup failed, script exiting...` | acme.sh'ın yenileme veya yükseltme kancası. | Altında yazdırılan ayrıntılar. |
| `Backup failed: …` / `backup failed: …` / `Restore failed: …` / `restore failed: …` | `wui backup`'tan; iki noktadan sonraki metin panelin *Backup and restore* altında listelenen kendi mesajıdır. | İki noktadan sonraki mesajı [Yedekleme ve geri yükleme](#backup-and-restore) altında okuyun. |
| `The panel did not come back; see: journalctl -u … -n 50` | Geri yüklemeden sonra. | Günlük; önceki durum korundu. |
| `the backup does not check out, so nothing was moved: …` / `restore failed, so nothing was moved: …` | Motorlar arası taşıma, bir şey değişmeden önce. | İki noktadan sonraki metin; panel olduğu gibi. |
| `the panel could not load the data into …` / `the panel stopped while loading the data into …` | Motorlar arası taşıma. Panel zaten eski motoruna ve verisine geri konmuş. | Altında yazdırılan satırlar ve `journalctl -u wui`. |
| `the panel has not finished loading after 30 minutes; it is left running on …` | Çok büyük bir panelin taşınması veya fazla yavaş bir veritabanı sunucusu. | `journalctl -u wui`; sonraki satır nasıl geri dönüleceğini söyler. |
| `PostgreSQL is not installed` / `PostgreSQL is not set up for the panel yet; choose 1 first` / `PostgreSQL install failed` | PostgreSQL adımı eksik veya başarısız. | Önce 25 → 1 seçeneği. |
| `No such file` | Geri yükleme yolu yok. | Yolu kontrol edin. |
| `ERROR: You must be root to run this script!` | Menü root ister. | `sudo w-ui`. |
