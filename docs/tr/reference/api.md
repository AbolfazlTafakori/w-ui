---
description: "W-UI HTTP API'sinin her uç noktası: nasıl giriş yapılır veya token kullanılır, kim neyi çağırabilir, istek, yanıt ve hataların biçimi ve tam rota tablosu."
---

# API {#api}

Bu sayfa panelin HTTP API'sinin tam başvurusudur: bir programın nasıl giriş yaptığı, her uç noktaya hangi tür çağıranın ulaşabileceği, istek ve yanıtın neye benzediği, hataların nasıl döndüğü ve panelin kaydettiği 202 rotanın her biri, etki ettiklerine göre gruplu.

## API nedir ve neden kullanırsınız {#what-an-api-is-and-why-you-would-use-it}

**API** (uygulama programlama arayüzü), bir kişinin değil bir programın paneli kullanma yoludur. Betiğiniz bir HTTP isteği gönderir, örneğin "10 GB'lık Ali adlı bir müşteri oluştur", ve panel programların kolayca okuduğu düz metin biçimi olan JSON ile yanıtlar. Kendi dükkânınız veya botunuzdan satmak, toplu müşteri oluşturmak veya paneli bir izleme sisteminden izlemek için kullanırsınız.

Panelin kendi web arayüzü tam olarak bu API'yi kullanır. Arayüzün kullanıp çağıranların kullanamadığı özel bir yol yoktur; tıklayabildiğiniz her şeyi program yapabilir.

## Adres {#the-address}

Her uç nokta panelin gizli yolunun (**temel yol**, `WUI_BASE_PATH` veya **Ayarlar → Genel**) altında, sonra `/api/`. Panel `https://vpn.example.com:2053/k3x9/` ise müşteriler şurada listelenir:

```
https://vpn.example.com:2053/k3x9/api/clients
```

Müşterilerin abonelik bağlantıları istisnadır: temel yolun dışında, abonelik yolunda (varsayılan `/subscribe/`, yani `/subscribe/<token>`) sunulur; panelin gizli yolu müşterilere asla verilmez. Bkz. [Abonelikler](#subscription-links-outside-api).

::: tip Panel kendini belgeler
Panelin kenar çubuğundaki **API** her uç noktayı gruplu olarak, örnek gövde ve panele ulaştığınız adresi taşıyan bir `curl` komutuyla listeler. `GET /api/docs` (giriş yapılmış) aynısını JSON olarak döner: `baseUrl`, `groups` (her biri `name` ve `routes` ile) ve `auth`. Rotaların kaydedildiği aynı tablodan üretildiği için yalnızca var olan uç noktaları anlatabilir. Bu sayfa da o tablodan üretilir ve `internal/api/testdata/routes.golden`'a karşı denetlenir.
:::

## Giriş yapma {#signing-in}

Kim olduğunuzu kanıtlamanın iki yolu vardır.

### 1. API tokenı (betikler için) {#_1-an-api-token-for-scripts}

**Token**, parolanın yerine geçen uzun rastgele bir sırdır. Her istekte `Authorization` başlığında gönderin:

```
Authorization: Bearer wui_…
```

İki tür vardır:

| Ön ek | Veren | Ulaştığı |
|---|---|---|
| `wui_` | Sahip: kurulum betiği bir tane yazdırır (ve `/etc/wui/install-result.env`'e yazar), **Ayarlar → Kimlik doğrulama → API tokenı**, `POST /api/tokens` veya `wui token issue --name NAME`. | Sahibin ulaştığı, giriş yapmış kişi gerektiren işaretli rotalar hariç (aşağıya bakın). Bir panelin diğerini [düğüm](/tr/panel/nodes) olarak yönetmek için kullandığı token da budur. Sahibin kendi portu varsa operatör portunda kabul edilmez. |
| `wuo_` | Operatör: `POST /api/operator/tokens`. Yönetici kendisi veya bayileri için kendi token kapasitesinden; sahip herkes için; bayi veremez. | O operatörün her istekteki durumuyla ulaştığı: duraklatılınca token hemen durur. Hesap, operatörler, ayarlar veya diğer tokenlar asla. `days` gün geçerli (yoksa: 90; `0`: hiç bitmez; en fazla 365). |

Sır bir kez gösterilir ve yalnızca özet olarak saklanır; tekrar gösterilemez. Kaybettiyseniz iptal edip yenisini verin.

::: warning Tokenın yapamayacakları
Token bir makinenindir. Kodda **operator** işaretli rota `403 this needs a signed-in administrator, not an API token` yanıtlar: kendi hesabınız ve iki adımlı doğrulama, token verme veya iptal, yedekler, düğüm kaydı ve güveni, panel ayarları ve şablon, yeniden başlatma, ve bir tüneli oluşturma, değiştirme, yeniden başlatma veya silme — WireGuard tünelinin PostUp'ı sunucuda shell çalıştırır. Müşteriler, cihazlar, ana makineler, giden bağlantılar ve yönlendirme sahip tokenına açıktır; bunun için vardır.
:::

### 2. Oturum (tarayıcı için) {#_2-a-session-for-a-browser}

Kullanıcı adı ve parolayla `POST /api/auth/login`, `{"token":"…","expiresAt":"…","admin":{…}}` döner ve aynı anda bir `HttpOnly` çerez ayarlar (`wui_bind`; sahibin kendi portu varsa `wui_bind_owner` veya `wui_bind_op`). Sonraki her istekte **iki yarı da gereklidir**: `Authorization: Bearer …` içindeki token ve çerez. Yalnızca tokenı tutan betik reddedilir. Betikler için bunun yerine API tokenı kullanın; oturum kullanmanız gerekiyorsa çerez kavanozu tutun:

```bash
curl -c jar -X POST 'https://vpn.example.com:2053/k3x9/api/auth/login' \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"…"}'
# then: curl -b jar -H "Authorization: Bearer <token>" …
```

İki adımlı doğrulama açıkken `code` olmadan giriş `{"needCode":true}` yanıtlar ve oturum oluşturmaz; `"code":"123456"` ile yeniden gönderin. Oturum **Ayarlar → Oturum süresi** kadar sürer (varsayılan 720 dakika). Parolanızı değiştirmek bu dahil her oturumu bitirir.

### Çok fazla yanlış parola {#too-many-wrong-passwords}

Bir adresten 5 başarısız girişten sonra sıradaki 30 saniye `429` ile reddedilir ve bekleme her ek hatada ikiye katlanarak 15 dakikaya çıkar. Hata yapmayı bırakan adres bir saat sonra unutulur. Mesaj ne kadar bekleneceğini söyler.

## Kim neyi çağırabilir {#who-may-call-what}

Panelde üç tür kişi ve makineler vardır:

- paneli kuran ve makineyi denetleyen **sahip**;
- müşteriler üzerinde ikinci bir çift el olan, sunucu ayarlarına ulaşamayan **yönetici**;
- sahibin koyduğu sınırlar içinde yalnızca kendi müşterilerini gören ve satan **bayi**;
- **token**: aşağıdaki tablolarda `wui_` sahip tokenı. Operatörün `wuo_` tokenı operatörünün ulaştığına ulaşır.

**Kim** sütununda: **O** sahip, **A** yönetici, **R** bayi, **T** sahibin API tokenı, **anyone** hiç giriş gerekmez. Listede olmayana `401` (giriş yapılmamış) veya `403` (reddedildi) yanıtlanır.

Üstüne uygulanan kurallar:

- Bayi ve yönetici yalnızca kendi müşterilerine (yönetici için bayilerinin müşterilerine de) ulaşır; veritabanının kendisi her listeyi daraltır.
- Sahibinin menüsünde bir sayfanın işaretini kaldırdığı yönetici o sayfanın rotalarından reddedilir: **Müşteriler** müşteri, client ve `GET /api/operator/servers` rotalarını, **Gruplar** grup rotalarını, **Bayiler** operatör rotalarını kapılar.
- `GET /api/operator/sharing`, `GET /api/operator/sharing/history` ve `GET /api/operator/activity`, sahibin o sayfayı yönetici veya bayiye vermesini ister.
- Sahibin kendi portu varsa (`WUI_OWNER_LISTEN`, **Owner port**) her yalnız-sahip rotası operatör portunda, giriş yapılmış olsa da olmasa da, `404` yanıtlar.

## İstekler ve yanıtlar {#requests-and-answers}

- Gövdeler JSON'dur (`Content-Type: application/json`), `POST /api/backups/upload` hariç; o arşivi `archive` adlı alanda taşıyan `multipart/form-data`'dır.
- Gövde en fazla 1 MiB olabilir; büyüğü `413 that request is too large`.
- Bilinmeyen alan yok sayılmaz reddedilir: `this request carried a field this server does not know: …. The panel and its interface are probably different versions`. (Düğüm rotaları bilinmeyen alanları kabul eder; farklı sürümlü paneller konuşabilsin.)
- Boyutlar bayttır (`quotaBytes`: 10 GiB `10737418240`'tır), hızlar saniyede bit, zamanlar RFC 3339 (`2026-01-01T00:00:00Z`).
- Liste uç noktası `page` ve `perPage` alır; `GET /api/clients/ids` aynı süzgecin eşleştiği her kimliği sayfalar arasında döner.
- Birçok toplu işlem `"dryRun": true` alır; ne olacağını bildirir ve hiçbir şeyi değiştirmez.

## Hatalar {#errors}

Başarısız istek anlamını söyleyen bir durum ve JSON gövdesiyle yanıtlanır:

```json
{"error": "This customer already has a device called \"Phone\"", "field": "name", "code": "invalid"}
```

`field` yalnızca hata tek girdiye aitse bulunur; form onu o girdinin altında gösterebilsin.

| Durum | Anlamı |
|---|---|
| `400` | İstek yanlış; cümle nasıl olduğunu söyler. |
| `401` | Giriş yapılmamış veya token ya da oturum geçersiz. |
| `403` | Giriş yapılmış ama buna izin yok. |
| `404` | Yok veya görmeniz için sizin değil. Operatör portunda her yalnız-sahip rotası da. |
| `413` | Gövde 1 MiB'dan büyük. |
| `429` | Çok fazla başarısız giriş; mesajın dediği kadar bekleyin. |
| `503` | `database.busy`: başka bir değişiklik veritabanını tutuyordu; hiçbir şey değişmedi. Yanıt `Retry-After: 5` taşır. |
| `500` | Panelin kendi hatası. Yanıt bir referans verir; tam hata günlükte onun altındadır (`journalctl -u wui`, `ref=` içeren `request failed` satırı). |

`code` değerleri sabittir; cümle değişse de betik onlarla eşleşebilir: `invalid`, `notFound`, `capacity.insufficient`, `tokens.none`, `tokens.insufficient`, `tokens.resellerCannotIssue`, `operator.paused`, `client.deviceLimit`, `interface.addressesExhausted`, `database.busy`, `internal`. Her mesaj [Hatalar](/tr/reference/errors)'da listelenir.

## Adım adım: müşteri oluşturup bağlantısını alma {#walkthrough-create-a-customer-and-fetch-their-link}

1. Sahip tokenı alın: sunucuda `wui token issue --name shop` veya **Ayarlar → Kimlik doğrulama → API tokenı**. `wui_…` değerini kopyalayın.
1. Tünel kimliklerini bulun:
   ```bash
   curl -s -H "Authorization: Bearer $TOKEN" https://vpn.example.com:2053/k3x9/api/interfaces
   ```
1. Müşteriyi tünel 1 ve 2'de 10 GiB ve iki cihazla oluşturun:
   ```bash
   curl -s -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
     -d '{"name":"Ali","interfaceIds":[1,2],"quotaBytes":10737418240,"deviceLimit":2,"resetCycle":"none","deviceNames":["Phone","Laptop"]}' \
     https://vpn.example.com:2053/k3x9/api/clients
   ```
   Yanıt yeni müşteriyi `id`'siyle tutar.
1. Göndermek için abonelik bağlantısını alın: `GET /api/clients/{id}/subscription`.
1. Sonra 30 gün ekleyin: `{"ids":[ID],"kind":"time","days":30}` ile `POST /api/clients/extend`.

## Her rota {#every-route}

Aşağıdaki tablolar bu sürüm itibarıyla panelin kaydettiği her rotadır. **Ne yapar** sütunundaki metin panelin rotayı anlatan kendi açıklamasıdır, gövde alıyorsa örneğiyle.

### Kimlik doğrulama {#authentication}

| Uç nokta | Kim | Ne yapar |
|---|---|---|
| `POST /api/auth/login` | anyone | Kullanıcı adı ve parolayı tokenla değiştirir. Kod yalnızca iki adımlı doğrulama açıkken gerekir. Onsuz yanıt {"needCode":true}'dur ve oturum oluşturulmaz. Gövde: `{"username":"admin","password":"…","code":"123456"}` |
| `GET /api/meta` | anyone | Giriş sayfası için bu sunucunun desteklediği. |
| `GET /api/i18n/{locale}` | anyone | Bir dil için arayüz metinleri. |
| `GET /api/auth/me` | O A R | Giriş yapmış yönetici. |
| `PATCH /api/auth/me` | O A R | Kendi tercihlerinizi değiştirir. Gövde: `{"locale":"fa"}` |
| `POST /api/auth/password` | O A R | Kullanıcı adınızı, parolanızı veya ikisini değiştirir. Bu dahil her oturum sona erer. Gövde: `{"currentPassword":"…","newUsername":"…","newPassword":"…"}` |
| `POST /api/auth/totp/start` | O A R | İkinci faktör kaydını başlatır. Bir sır ve otpauth URI döner. Kod onaylanana kadar hiçbir şey saklanmaz. |
| `POST /api/auth/totp/confirm` | O A R | Kodun çalıştığını kanıtlayıp sırrı saklar. Gövde: `{"secret":"…","code":"123456"}` |
| `POST /api/auth/totp/disable` | O A R | İkinci faktörü kapatır. Ödünç alınan oturum kaldıramasın diye parola yeniden istenir. Gövde: `{"password":"…"}` |
| `GET /api/operator/tokens` | O A R | Kendi API tokenlarınız; sahip için her operatörünki, yönetici için kendisinin ve bayilerininki. Sır tutulmadığından hiçbiri listelenmez: yalnızca ayırt etmek için bir ön ek, ne zaman biteceği ve en son ne zaman kullanıldığı. |
| `POST /api/operator/tokens` | O A R | API tokenı verir: yönetici kendisi veya bayilerinden biri için, yöneticinin token kapasitesinden; sahip herkes için. Bayi veremez: 403. Verilen her token yöneticinin bir tokenını harcar, iptal hiçbir şey geri vermez. Operatörünün ulaştığına, her istekteki durumuyla ulaşır; operatör duraklatılınca hemen durur; hesap, operatörler, ayarlar veya diğer tokenlara asla. days: yoksa 90, 0 hiç, en fazla 365. Sır bir kez döner ve yalnızca özet olarak saklanır. Gövde: `{"name":"shop","days":90,"forAdminId":0}` |
| `DELETE /api/operator/tokens/{id}` | O A R | API tokenını iptal eder: kendinizinki, sahip olarak herkesinki, yönetici olarak bayilerinizinki. |

### Müşteriler {#customers}

| Uç nokta | Kim | Ne yapar |
|---|---|---|
| `GET /api/clients` | O A R T | Müşterileri listeler. page, perPage, search, status, group ve sort alır. |
| `POST /api/clients` | O A R T | Müşteri ve cihazlarını oluşturur. interfaceIds bu müşterinin kullanabileceği her sunucudur; kota, süre ve cihaz sınırı hepsinde ortaktır; biri engellenince gerisi aynı satın almayla çalışır. interfaceId tek sunucu için hâlâ çalışır. İlk bağlantıda saati başlatmak için durationDays ile startOnFirstUse ayarlayın. Gövde: `{"name":"Ali","interfaceIds":[1,2],"quotaBytes":10737418240,"deviceLimit":2,"resetCycle":"none","deviceNames":["Phone","Laptop"]}` |
| `GET /api/clients/{id}` | O A R T | Cihazlarıyla bir müşteri. |
| `GET /api/clients/{id}/profiles` | O A R T | Müşterinin tuttuğu her cihazın her yapılandırması tek yanıtta. GET /api/devices/{id}/profiles'ın her cihaz için verdiği, hepsi birden: müşteri, her tünel ve ana makineleri cihaz başına değil bir kez okunur. |
| `PATCH /api/clients/{id}` | O A R T | Müşterinin planını, durumunu veya ulaştığı sunucuları değiştirir. interfaceIds göndermek sunucu kümesini değiştirir: eklenen sunucuda her cihaz için kimlik bilgisi verilir, çıkarılanınkiler silinir. Kullanım ve süre dokunulmaz. Gövde: `{"quotaBytes":21474836480,"status":"active","interfaceIds":[1,3]}` |
| `DELETE /api/clients/{id}` | O A R T | Müşteriyi siler ve adreslerini serbest bırakır. |
| `POST /api/clients/{id}/devices` | O A R T | Müşterinin ulaştığı her sunucuda bir cihaz daha verir. Sunucu başına bir hesap döner. Cihaz sınırı hesapları değil cihazları sayar. Gövde: `{"name":"Tablet"}` |
| `POST /api/clients/{id}/rotate-keys` | O A R T | Bu müşterinin dosyaları için taze kimlik bilgisi verir: yeni WireGuard anahtar çifti ve ön paylaşımlı anahtar, yeni OpenVPN parolası. Önce dağıtılan her şey saniyeler içinde çalışmaz. Adresler, kullanıcı adları ve kullanım korunur. Boş gövde her dosyayı döndürür; user tek kullanıcının dosyalarına, protocol tek türe, accountIds adlandırılan dosyalara daraltır, subToken abonelik bağlantısını da döndürür. Gövde: `{"accountIds":[],"user":0,"protocol":"","subToken":false}` |
| `POST /api/clients/{id}/reset` | O A R T | Bir müşterinin kullanımını sıfırlar. |
| `GET /api/clients/{id}/configs` | O A R T | Her cihazın yapılandırması zip olarak. Abonelik biçimleri için ?format=base64 veya ?format=plain ekleyin. |
| `POST /api/clients/bulk` | O A R T | Birçoğunu aynı anda etkinleştirir, devre dışı bırakır, sıfırlar veya siler. Gövde: `{"action":"disable","ids":[1,2,3]}` |
| `POST /api/clients/servers/attach` | O A R T | Seçili müşterilere, sahip olduklarını koruyarak bu sunucuları verir. Değiştirmez ekler: müşteri sahip olduğu her sunucuyu korur, çünkü birkaç tane olmasının nedeni biri engellenince gerisinin kalmasıdır. Gövde: `{"ids":[1,2,3],"interfaceIds":[2]}` |
| `POST /api/clients/servers/detach` | O A R T | Bu sunucuları seçili müşterilerden alır. Hiç sunucusu kalmayacak müşteri reddedilip adlandırılır. Gövde: `{"ids":[1,2,3],"interfaceIds":[1]}` |
| `POST /api/clients/adjust` | O A R T | Birçoğunun planını aynı anda uzatır veya değiştirir. Süresi dolmuş müşteride addDays eski tarihten değil şimdiden sayar. Gövde: `{"ids":[1,2],"addDays":30,"quotaBytes":53687091200}` |
| `POST /api/clients/extend` | O A R T | Seçili müşterilere süre veya trafik ekler ya da geri alır. Ay 30 gündür; trafik 1024'lük sayılır. Sınırsız müşteriler atlanır. Süre her müşterinin kendi bitiş tarihini kaydırır; ilk bağlantıda başlayan ve başlamamış plan includeWaiting ayarlanmadıkça atlanır. Geri alınan trafik müşterinin kullandığında durur. dryRun ne olacağını söyler. Gövde: `{"ids":[1,2],"kind":"time","months":0,"days":3,"hours":12} or {"ids":[1,2],"kind":"traffic","gb":10,"subtract":false}` |
| `POST /api/clients/transfer` | O A R T | Müşterileri başka operatöre veya sahibe geri verir. Sahip herkesi herkese; yönetici kendisi ile kendi bayileri arasında; bayi hiçbir şey devredemez. Alıcının kullanıcıları satış gibi alınır, yoksa reddedilir ve müşteriler onun satış kurallarına uymalıdır. Tam alıcının sunucularına konur: korunur, eklenir veya çıkarılır; alıcı sahip ya da her tünelde yönetici ise sahip olduklarını korurlar. Trafik taşımadan itibaren alıcıya sayılır; carryUsage öncekini de sayar. Bağlantılar ve kimlik bilgileri dokunulmaz. dryRun ne olacağını söyler. Gövde: `{"ids":[1,2],"to":7,"carryUsage":false}` |
| `GET /api/clients/ids` | O A R T | Listenin süzgecinin eşleştiği her müşteri, her sayfada. GET /api/clients ile aynı sorguyu alır; "tümünü seç"in seçtiği. |
| `POST /api/clients/reset-all` | O A R T | Her müşterinin kullanımını sıfırlar. |
| `POST /api/clients/purge` | O A R T | Verilen durumdaki her müşteriyi siler. Gövde: `{"status":"expired"}` |
| `POST /api/clients/batch` | O A R T | Tek şablondan birçok müşteri oluşturur. Gövde: `{"prefix":"user","count":25,"interfaceId":1,"quotaBytes":10737418240}` |
| `GET /api/clients/export` | O A R T | Müşteri listesini indirir. Anahtar veya kullanım sayacı taşımaz: kime ne satıldığını kaydeder. |
| `POST /api/clients/import` | O A R T | Müşteri listesini geri yükler. onConflict skip, rename veya replace'tir. Varsayılan skip'tir ve asla üzerine yazmaz. Gövde: `{"interfaceId":1,"onConflict":"skip","clients":[…]}` |

### Cihazlar {#devices}

| Uç nokta | Kim | Ne yapar |
|---|---|---|
| `GET /api/devices/{id}/profile` | O A R T | Bir cihazın yapılandırması. Dosyanın kendisi için ?download=1 ekleyin. |
| `GET /api/devices/{id}/profiles` | O A R T | Cihaza verilen her yapılandırma: arayüzündeki ana makine başına, ana makine adıyla. |
| `DELETE /api/devices/{id}` | O A R T | Cihazı kaldırır ve adresini boşaltır. |
| `GET /api/l2tp/devices` | O A R T | L2TP rehberi olan her sistem, yönlendirici ve modem ve hangi listede olduğu. group device, router (IPsec ile) veya plain (IPsec'siz; yalnızca kabul eden tünelde listelenir). Cihazın doldurulmuş kendi alanları profil rehberleridir. |

### Gruplar {#groups}

| Uç nokta | Kim | Ne yapar |
|---|---|---|
| `GET /api/groups` | O A R T | Toplamlarıyla gruplar. |
| `GET /api/groups/names` | O A R T | Yalnızca adlar, seçici için. |
| `POST /api/groups` | O A R T | İçinde biri olan veya olmayan grup oluşturur. Gövde: `{"name":"reseller-a","note":"north region"}` |
| `POST /api/groups/delete` | O A R T | Grubu siler. Müşterileri gruptan çıkar, silinmez. Müşterileri de silmek müşteriler sayfasında ayrı bir işlemdir. Gövde: `{"name":"reseller-a"}` |
| `POST /api/groups/rename` | O A R T | Grubu yeniden adlandırır. Gövde: `{"from":"reseller-a","to":"reseller-north"}` |
| `POST /api/groups/assign` | O A R T | Müşterileri gruba ekler ya da remove ile çıkarır; diğer grupları kalır. Gövde: `{"group":"reseller-a","ids":[1,2],"remove":false}` |
| `POST /api/groups/action` | O A R T | Grubun her üyesine işlem uygular. Gövde: `{"group":"reseller-a","action":"disable"}` |

### Arayüzler (tüneller) {#interfaces-tunnels}

| Uç nokta | Kim | Ne yapar |
|---|---|---|
| `GET /api/interfaces` | O A R T | Bu sunucudaki tünelleri listeler. |
| `POST /api/interfaces` | O | Tünel oluşturur. Anahtarlar ve sertifikalar burada üretilir. Gövde: `{"name":"wg0","protocol":"wireguard","listenPort":51820,"subnet":"10.66.0.0/16","endpointHost":"vpn.example.com","natInterface":"eth0"}` [Proxy girişi](/tr/panel/proxies) için `protocol` `xray-native`, `hysteria2`, `tuic`, `anytls`, `shadowtls` veya `masque`'dir; ayarları `xrayNative`, `hysteria2`, `tuic`, `anytls`, `shadowtls` veya `masque` içindedir; `dataLimitBytes`, `resetCycle`, `expiresAtMs` ve `preserveClientTraffic` kotasını ayarlar. |
| `GET /api/interfaces/awg-draw` | O T | Bir sunucudaki tünel için diğer tünellerinden farklı bir AmneziaWG gizleme profili çeker. Sorgu: nodeId (0 = bu sunucu), mtu (0 = sunucuya uyan), level (modern veya classic), except (var olan tünel için). Sunucunun çıkış yoluna göre boyutlanır: yanıt o hattın taşıdığı linkMtu'yu ve ona uyan tünel MTU'su mtu'yu taşır; ikisi de profilin parçası değil. Hiçbir şey saklanmaz: form gösterir ve tünelle geri gönderilir. |
| `PATCH /api/interfaces/{id}` | O | Tüneli değiştirir. transport yalnızca OpenVPN'dir ve üzerindeki her müşteriyi taşır; yapılandırmalarını yeniden almaları gerekir. Gövde: `{"dns":"1.1.1.1","mtu":1420,"transport":"tcp"}` |
| `GET /api/interfaces/{id}/profile` | O T | Bu tünel için tek OpenVPN dosyası, üzerindeki her müşteri için aynı. Yalnızca OpenVPN. Bir kez verin; kimlik bilgisi oluşturarak erişim satın. WireGuard profili cihaz başınadır ve /api/devices/{id}/profile'dan gelir. |
| `POST /api/interfaces/{id}/restart` | O | Paneli yeniden başlatmadan tünel sürücüsünü yeniden açar. Kalkamayan tünel (alınmış port, eksik araç) için. Birini düzeltmek için paneli yeniden başlatmak diğer tüm arayüzlerdeki her müşteriyi koparırdı. |
| `DELETE /api/interfaces/{id}` | O | Tüneli ve üzerindeki her şeyi siler. |
| `POST /api/interfaces/{id}/reset-usage` | O T | Bu tüneldeki herkesin kullanımını sıfırlar. Müşteriler başka dokunulmaz. Birkaç tüneldeki müşterinin tek toplamı vardır, o yüzden hepsini temizler. |
| `POST /api/interfaces/{id}/clear` | O T | Her müşteriyi bu tünelden çıkarır. Tünel kaldırılmadan önce olması gereken. Hiç sunucusu kalmayacak olan reddedilip adlandırılır. |
| `POST /api/interfaces/{id}/remove` | O T | Tüneli müşterileriyle tek adımda kaldırır. Başka sunucusu olan müşteriler onu korur, yalnızca bunu yitirir. Yalnız bu tünelde olanlar moveTo'ya taşınır (alone "move") veya silinir (alone "delete"); kimse sunucusuz kalmaz. dryRun kimin etkilendiğini söyler ve hiçbir şeyi değiştirmez. Gövde: `{"alone":"move","moveTo":2,"dryRun":true}` |
| `POST /api/interfaces/{id}/clone` | O T | Aynı ayarlarla başka tünel yapar. Kendi adı, portu, alt ağı ve anahtarları. Müşteriler kopyalanmaz ve AmneziaWG kopyası yeni gizleme profili alır; paylaşmak iki tünelin de aynı kuralla engellenmesi demektir. Gövde: `{"name":"wg1","listenPort":51821,"subnet":"10.67.0.0/16"}` |

### Ana makineler {#hosts}

| Uç nokta | Kim | Ne yapar |
|---|---|---|
| `GET /api/hosts` | O T | Müşterilere verilen genel adresler, arayüze göre. |
| `POST /api/hosts` | O T | Bir arayüz için genel adres ekler. Ana makine yapılandırılmamışsa arayüz eskisi gibi kendi uç noktasını kullanır. Gövde: `{"interfaceId":1,"name":"cdn","address":"edge.example.com","port":443,"priority":10}` |
| `PATCH /api/hosts/{id}` | O T | Ana makineyi değiştirir. Gövde: `{"name":"cdn","address":"edge.example.com","port":443,"enabled":true}` |
| `DELETE /api/hosts/{id}` | O T | Ana makineyi kaldırır. |
| `POST /api/hosts/{id}/check` | O T | Ana makineye müşterinin yapacağı gibi ulaşmayı dener. |
| `GET /api/hosts/groups` | O T | Ana makineler sayfası: her girdi birkaç adres ve arayüz üzerinde tek addır. |
| `POST /api/hosts/groups` | O T | Ana makine ekler: ad, adresleri ve uygulandığı arayüzler. Arayüz başına adres başına bir satır saklanır. O arayüzlerdeki WireGuard müşterisi ana makine başına, onun adıyla bir yapılandırma alır; arayüzün kendi adresi artık tek başına verilmez. Yalnızca arayüzün adresini devralıp yeniden adlandıran ana makine için adresleri boş bırakın. Gövde: `{"remark":"cdn-front","description":"","interfaceIds":[1,2],"hosts":["cdn.example.com","cdn2.example.com:443"],"port":0,"tags":["EU"],"enabled":true,"excludeFormats":[],"shuffle":false}` |
| `PUT /api/hosts/groups/{gid}` | O T | Ana makineyi formun şimdi söylediğiyle değiştirir. Gövde: `{"remark":"cdn-front","interfaceIds":[1],"hosts":["cdn.example.com"],"port":0,"enabled":true}` |
| `DELETE /api/hosts/groups/{gid}` | O T | Ana makineyi ve arkasındaki her satırı kaldırır. |
| `POST /api/hosts/groups/bulk` | O T | Birkaç ana makineyi aynı anda etkinleştirir, devre dışı bırakır veya siler. Gövde: `{"action":"disable","groupIds":["a1b2","fallback_3"]}` |
| `POST /api/hosts/groups/reorder` | O T | Ana makinelerin verildiği sırayı ayarlar: tüm liste, ilk önce. Gövde: `{"groupIds":["a1b2","c3d4"]}` |
| `GET /api/hosts/tags` | O T | Bir ana makinede kullanılan her etiket. |
| `POST /api/hosts/bulk` | O T | Birkaç adresi aynı anda etkinleştirir, devre dışı bırakır veya siler. Gövde: `{"action":"disable","ids":[1,2,3]}` |
| `POST /api/hosts/reorder` | O T | Müşteriye ilk hangi adresin verileceğini ayarlar. Tek taşıma değil tüm sıra gönderilir: birer satırı iten iki istek iki operatörün de istemediği bir sıraya yarışır. Gövde: `{"ids":[3,1,2]}` |

### Giden bağlantılar, sağlayıcılar ve giden abonelikler {#outbounds-providers-and-outbound-subscriptions}

| Uç nokta | Kim | Ne yapar |
|---|---|---|
| `GET /api/outbounds` | O T | Bu sunucudan her çıkış yolu, denendikleri sırayla. |
| `POST /api/outbounds` | O T | Çıkış yolu ekler: başka WireGuard sunucusu veya SOCKS ya da HTTP proxy. Yerleşik direct ve blocked oluşturulamaz veya kaldırılamaz. Gövde: `{"tag":"frankfurt","kind":"wireguard","address":"de.example.com:51820","privateKey":"…","peerPubKey":"…","hopAddress":"10.9.0.2/32"}` |
| `PATCH /api/outbounds/{id}` | O T | Giden bağlantıyı değiştirir. Yeniden adlandırmak onu işaret eden her kuralı taşır. Boş sırlar saklıları korur. Gövde: `{"tag":"frankfurt","kind":"wireguard","address":"de.example.com:51820","enabled":true}` |
| `DELETE /api/outbounds/{id}` | O T | Giden bağlantıyı kaldırır. Yönlendirme kuralları işaret ederken reddedilir. |
| `POST /api/outbounds/order` | O T | Giden bağlantıların listelenme sırasını ayarlar. Gövde: `{"ids":[1,4,2,3]}` |
| `POST /api/outbounds/{id}/check` | O T | Bir giden bağlantının yanıt süresini ölçer. WireGuard uç noktası UDP'dir; ölçülen tünelin ayakta olup olmadığı değil ana makinenin erişilebilirliğidir. |
| `POST /api/outbounds/check` | O T | Her giden bağlantıyı aynı anda ölçer. |
| `POST /api/outbounds/{id}/reset` | O T | Bir giden bağlantının trafik sayaçlarını sıfırlar. |
| `POST /api/outbounds/reset` | O T | Her giden bağlantının trafik sayaçlarını sıfırlar. |
| `POST /api/routing/apply` | O T | Giden bağlantıları ve yönlendirme kurallarını şimdi çekirdeğe iter. Panel bunu birkaç saniyede bir kendisi yapar; aynı iş hemen. |
| `POST /api/outbounds/parse` | O T | Paylaşım bağlantısı, WireGuard .conf, OpenVPN profili veya Xray giden JSON'unu giden bağlantıya okur. Gövde: `{"text":"vless://..."}` |
| `GET /api/outbounds/{id}/config` | O T | Giden bağlantının çalıştığı profil veya Xray giden nesnesi. |
| `POST /api/wgkey` | O T | WireGuard anahtar çifti yapar veya özel anahtarın açık anahtarını türetir. Gövde: `{"privateKey":""}` |
| `GET /api/outbound-subs` | O T | Giden abonelikleri listeler. |
| `POST /api/outbound-subs` | O T | Abonelik ekleyip çeker. Gövde: `{"remark":"HK nodes","url":"https://example.com/list","tagPrefix":"hk-","intervalMin":10,"enabled":true,"allowPrivate":false,"prepend":false}` |
| `PATCH /api/outbound-subs/{id}` | O T | Aboneliği değiştirir. Gövde: `{"remark":"HK nodes","url":"https://example.com/list","tagPrefix":"hk-","intervalMin":10,"enabled":true}` |
| `DELETE /api/outbound-subs/{id}` | O T | Aboneliği ve ürettiği giden bağlantıları kaldırır. |
| `POST /api/outbound-subs/order` | O T | Aboneliklerin listelenme sırasını ayarlar. Gövde: `{"ids":[2,1]}` |
| `POST /api/outbound-subs/preview` | O T | Bir URL'yi çekip kaydetmeden ne üreteceğini gösterir. Gövde: `{"url":"https://example.com/list","tagPrefix":"hk-"}` |
| `POST /api/outbound-subs/{id}/refresh` | O T | Bir aboneliği şimdi çeker. |
| `POST /api/outbound-subs/refresh` | O T | Etkin her aboneliği şimdi çeker. |
| `GET /api/providers/warp` | O T | WARP cihazı, Cloudflare'deki kaydı ve ondan yapılan giden bağlantı. |
| `POST /api/providers/warp/register` | O T | Yeni bir WARP cihazı kaydeder. |
| `POST /api/providers/warp/license` | O T | Cihaza WARP+ lisans anahtarı ekler. Gövde: `{"license":"xxxxxxxx-xxxxxxxx-xxxxxxxx"}` |
| `POST /api/providers/warp/change-ip` | O T | WARP yeni adres versin diye taze anahtar kaydeder. |
| `POST /api/providers/warp/outbound` | O T | WARP'tan çıkan WireGuard atlamasını yapar veya yeniler. |
| `DELETE /api/providers/warp` | O T | WARP cihazını unutur. |
| `GET /api/providers/nord` | O T | NordVPN hesabı ve ondan yapılan giden bağlantılar. |
| `POST /api/providers/nord/login` | O T | Erişim tokenıyla NordLynx anahtarını çeker. Gövde: `{"token":"..."}` |
| `POST /api/providers/nord/key` | O T | Elle yazılan NordLynx özel anahtarını saklar. Gövde: `{"privateKey":"..."}` |
| `POST /api/providers/nord/countries` | O T | WireGuard sunuculu ülkeler. |
| `POST /api/providers/nord/servers` | O T | Bir ülkenin WireGuard sunucuları. Gövde: `{"countryId":81}` |
| `POST /api/providers/nord/outbound` | O T | Bir NordVPN sunucusuna atlamayı yapar veya yeniler. Gövde: `{"hostname":"de1234.nordvpn.com","publicKey":"..."}` |
| `DELETE /api/providers/nord` | O T | NordVPN hesabını unutur. |
| `GET /api/providers/pia` | O T | PIA hesabı ve ondan yapılan giden bağlantılar. |
| `POST /api/providers/pia/login` | O T | PIA kullanıcı adı ve parolasını tokenla değiştirir. Gövde: `{"username":"p1234567","password":"..."}` |
| `POST /api/providers/pia/regions` | O T | PIA'nın bölgeleri ve WireGuard sunucuları. |
| `POST /api/providers/pia/outbound` | O T | Bir PIA sunucusuna anahtar kaydedip atlamayı yapar veya yeniler. Gövde: `{"regionId":"de_frankfurt","hostname":"frankfurt401"}` |
| `DELETE /api/providers/pia` | O T | PIA hesabını unutur. |

### Yönlendirme ve dengeleyiciler {#routing-and-balancers}

| Uç nokta | Kim | Ne yapar |
|---|---|---|
| `GET /api/routing` | O T | Tüm ilke: anahtarlar, listeler ve değerlendirme sırasıyla kurallar. |
| `PUT /api/routing` | O T | Anahtar ve liste yönlendirmesini kaydeder. Adresler CIDR, çıplak adres veya private ya da bogon gibi adlandırılmış grup alır. Gövde: `{"blockBitTorrent":true,"blockIps":["private"],"blockDomains":["ads.example.com"],"directIps":["1.1.1.1"],"defaultOutbound":"direct"}` |
| `POST /api/routing/rules` | O T | Kural ekler. Kurallar sırayla değerlendirilir ve ilk eşleşme karar verir. Ölçütler: sourceIps, sourcePorts, network, destIps, domains, ports, clients, groups, interfaces. Verilen her biri eşleşmeli. Gövde: `{"name":"stream via de","domains":"netflix.com","network":"tcp","outboundTag":"frankfurt"}` |
| `PATCH /api/routing/rules/{id}` | O T | Kuralı değiştirir. Gövde: `{"name":"stream via de","domains":"netflix.com","outboundTag":"frankfurt","enabled":true}` |
| `DELETE /api/routing/rules/{id}` | O T | Kuralı kaldırır. |
| `POST /api/routing/rules/order` | O T | Değerlendirme sırasını ayarlar. İlk eşleşme kazandığı için davranışı değiştirir. Gövde: `{"ids":[3,1,2]}` |
| `GET /api/balancers` | O T | Dengeleyicileri listeler: trafiği birkaç giden bağlantıya yayan etiketler. |
| `POST /api/balancers` | O T | Dengeleyici ekler. Strateji random (akış, özetle bir üyeye) veya leastPing'dir. Gövde: `{"tag":"eu","strategy":"random","members":["frankfurt","paris"]}` |
| `PATCH /api/balancers/{id}` | O T | Dengeleyiciyi değiştirir. Yeniden adlandırmak onu işaret eden her kuralı taşır. Gövde: `{"tag":"eu","strategy":"leastPing","members":["frankfurt","paris"],"enabled":true}` |
| `DELETE /api/balancers/{id}` | O T | Dengeleyiciyi kaldırır. Kurallar işaret ederken reddedilir. |
| `POST /api/balancers/{id}/override` | O T | Dengeleyiciyi tek üyeye sabitler veya boş target ile sabitlemeyi kaldırır. Gövde: `{"target":"de-1"}` |
| `POST /api/routing/test` | O T | Bir bağlantıyı hangi giden bağlantının taşıyacağını ve nedenini sorar. Hiçbir şey gönderilmez. Gövde: `{"target":"netflix.com","port":443,"protocol":"tcp"}` |

### Motor ve yapılandırma şablonu {#the-engine-and-the-configuration-template}

| Uç nokta | Kim | Ne yapar |
|---|---|---|
| `GET /api/engine` | O T | Motor ayarları, varsayılanlar ve çözümleyicinin yanıt verdiği yer. |
| `PUT /api/engine` | O T | Motor ayarlarını kaydeder. Çoğu hemen; toplama aralığı ve günlük biçimi sonraki yeniden başlatmada. Gövde: `{"domainStrategy":"AsIs","outboundTestUrl":"https://www.cloudflare.com/cdn-cgi/trace","dns":{"enabled":true,"servers":[{"address":"1.1.1.1"}]}}` |
| `POST /api/engine/reset` | O T | Motor ayarlarını varsayılana döndürür. |
| `GET /api/template` | O | Tüm yapılandırma tek JSON belgesi olarak: girişler, giden bağlantılar, yönlendirme, dengeleyiciler, DNS. |
| `PUT /api/template` | O | Yapılandırma belgesi uygular. section=complete&#124;inbounds&#124;outbounds&#124;routing alır. Satırlar ada veya etikete göre eşleşir: bilinenler güncellenir, yeniler oluşturulur. Hiçbir şey silinmez. Gövde: `{"inbounds":[…],"outbounds":[…],"routing":{"basic":{…},"rules":[…]},"balancers":[…],"dns":{…}}` |

### Abonelikler {#subscriptions}

| Uç nokta | Kim | Ne yapar |
|---|---|---|
| `GET /api/subscription` | O T | Abonelik servisinin açık olup olmadığı ve nerede yanıtladığı. |
| `PUT /api/subscription` | O T | Abonelik servisini açar ve yolunu seçer. Yol sonraki istekte geçerli olur; yeniden başlatma gerekmez. Gövde: `{"enabled":true,"path":"/subscribe/","title":"My VPN","updateHours":12}` |
| `POST /api/subscription/preview` | O T | Bir şablonu örnek sayılarla gösteren tek kullanımlık bağlantı. Bağlantı bir dakika ve bir açılış için geçerlidir; gösterdiği sayfa uydurmadır, müşterinin değil. Gövde: `{"template":"aurora"}` |
| `GET /api/clients/{id}/subscription` | O A R T | Bir müşterinin bağlantısı; tokenı yoksa oluşturur. |
| `POST /api/clients/{id}/subscription/rotate` | O A R T | Yeni bağlantı verir. Eskisinin her kopyası hemen çalışmaz olur. |
| `GET /api/clients/{id}/subscription/users` | O A R T | Birkaç kişilik planda her kullanıcının kendi bağlantısı; verilmemişleri verir. Kullanıcının bağlantısı yalnızca o kullanıcının dosyalarını, tarayıcıda sayfa, uygulamada yapılandırma olarak taşır. Müşterinin bağlantısı yine her kullanıcınınkini taşır. |
| `POST /api/clients/{id}/subscription/users/{user}/rotate` | O A R T | Bir kullanıcıya yeni bağlantı verir. Eskisi hemen çalışmaz; müşterinin ve diğer kullanıcıların değişmez. |

### Operatörler (yöneticiler ve bayiler) {#operators-admins-and-resellers}

| Uç nokta | Kim | Ne yapar |
|---|---|---|
| `GET /api/admins` | O A | Giriş yapabilen her operatör, tavanı ve ne kadarının harcandığıyla. |
| `POST /api/admins` | O A | Operatör ekler. Bayi yalnızca oluşturduğu müşterileri, burada adlandırılan sunucularda görür ve üç tavandan biri dolunca durdurulur. Müşterileri bayiye hiç gösterilmeyen, sahibin bir grubunda dosyalanır. "admin" rolü her müşteri üzerinde ikinci bir çift eldir; tavanı yok, makineye ulaşamaz. Gövde: `{"username":"reza","password":"…","role":"reseller","clientLimit":50,"quotaBytes":1099511627776,"expiresAt":"2026-01-01T00:00:00Z","interfaceIds":[1,2]}` |
| `GET /api/admins/{id}` | O A | Bir operatör. |
| `PATCH /api/admins/{id}` | O A | Operatörü değiştirir: tavanı, sunucuları, parolası veya kapatma. Kapatmak tuttuğu her müşteriyi hemen durdurur, müşterilerin kendi anahtarlarına dokunmadan; yeniden açmak bilerek durdurulmuş planları canlandırmak yerine sahip oldukları hizmeti geri verir. Yeni parola açık oturumlarını bitirir. Gövde: `{"enabled":false}` |
| `DELETE /api/admins/{id}` | O A | Operatörü kaldırır. Müşterilerini devralmak için ?clients=keep, onları da silmek için ?clients=delete ekleyin. Hâlâ müşterisi varken ikisinden biri olmadan reddedilir, çünkü iki yanıtı da yanlış vermek pahalıdır. |
| `POST /api/admins/bulk` | O A | Bir bayi seçimini aynı anda değiştirir. action enable, disable, resetUsage, extend (days), setQuota (quotaBytes), setClientLimit (clientLimit), addServers veya removeServers (interfaceIds) ya da delete (mode: keep veya delete). Her bayi tek başına değiştirilirkenki aynı kurallardan geçer; yanıt değişenleri sayar ve her başarısızı adlandırır. Gövde: `{"action":"extend","ids":[2,3],"days":30}` |
| `POST /api/admins/{id}/reset-usage` | O A | Bayinin kotasını ödediği bir sonraki ay için yeniden başlatır. |
| `POST /api/admins/{id}/move` | O | Bir bayiyi tüm müşterileriyle başka yöneticinin altına taşır. Yalnızca sahip. to yöneticinin kimliği ya da doğrudan sahibin altı için 0'dır. Müşteriler, bağlantıları ve sunucuları olduğu gibi kalır. Bayiye verilen kullanıcılar boş olması gereken yeni yöneticiden alınır ve eskisine döner (tüketilebilirse yalnızca harcanmamışlar). Duraklatılmış yönetici reddedilir. carryUsage bayinin geçmiş trafiğini de yeni yöneticiye sayar. dryRun ne olacağını söyler. Gövde: `{"to":4,"carryUsage":false,"dryRun":true}` |

### Düğümler ve makine tokenları {#nodes-and-machine-tokens}

| Uç nokta | Kim | Ne yapar |
|---|---|---|
| `POST /api/node/sync` | O T | Bir tünelin istenen durumunu alıp bu paneli ona uydurur. Her seferinde tüm durum, asla komut değil; erişilemeyen düğüm sonraki başarılı çağrıda yetişir ve iki kez gelen eşitleme ikincide bir şey yapmaz. Kota, süre veya müşteri adı taşımaz: düğümün gerektirdiği tek uygulama enabled'dır. Gövde: `{"interface":{"originId":1,"name":"wg0","protocol":"wireguard","listenPort":51820,"subnet":"10.66.0.0/16","endpointHost":"de.example.com"},"clients":[{"originId":7,"enabled":true,"accounts":[…]}]}` |
| `POST /api/node/usage` | O T | Her müşterinin burada harcadığını bildirip sayaçları sıfırlar. Sıfırlayan okuma, tek işlemde. İsteyen panel bunları her düğümü kapsayan toplama ekler; iki kez dönen sayı müşteriye hiç göndermediği trafiği faturalardı. |
| `POST /api/node/sessions` | O T | Hangi yönetilen kimlik bilgilerinin şu an burada canlı olduğunu bildirir. Canlı oturum başına birkaç bayt, birkaç saniyede bir sorulur; panel müşteriyi her sunucuda aynı anda bağlantı sınırında tutabilsin. Her girdi hesabı paneldeki kimliğiyle, kaç cihaz taşıdığı ve ne kadardır canlı olduğuyla adlandırır. |
| `POST /api/node/hold` | O T | Panelin kararıyla cihazları bir zamana kadar bekletir. Müşterinin sahibi panel planın izin verdiğinden fazla bağlantı saymış ve en yenisini adlandırmıştır. Buradaki oturumu sonlandırılır ve eşi o zamana kadar dışarıda tutulur. Gövde: `{"holds":[{"originId":12,"until":"2026-01-01T12:00:00Z"}]}` |
| `POST /api/node/handover` | O T | Bu panelin kendi tünelleri ve müşterileri, tam olarak, yönetici panelin içeri alması için. Anahtarlar, parolalar ve planlar dahil: yönetici panel aynı kayıtları yapar, müşterinin elindeki hiçbir şey değişmez. Yalnızca bu panelin kendisinin yaptığı tüneller; ona verilenler değil. |
| `POST /api/node/handover/claim` | O T | Yönetici panelin devraldığı tünelleri, müşterileri ve dosyaları onun kimlikleri altında yönetiliyor olarak işaretler. Hepsi veya hiçbiri: tünel üzerindeki her müşteriyle gider, çünkü sonraki eşitleme taşımadığını kaldırır. Devredilen sayaçlar bu panelinkinden düşülür, iki kez yazılmaz. Gövde: `{"tunnels":[{"localId":3,"originId":41}],"clients":[{"localId":9,"originId":120,"used":1048576}],"accounts":[{"localId":15,"originId":388}]}` |
| `GET /api/nodes` | O T | Bu panelin izlediği her sunucu, son yoklamanın bulduğuyla. |
| `POST /api/nodes` | O | Başka bir W-UI panelini düğüm olarak kaydeder. Token o panelde Ayarlar altında verilir. Hemen yoklanır. Gövde: `{"name":"frankfurt","address":"https://vpn2.example.com:2096","token":"wui_…"}` |
| `PATCH /api/nodes/{id}` | O | Düğümü değiştirir. Boş token saklıyı korur. Gövde: `{"name":"frankfurt","address":"https://…","enabled":true}` |
| `POST /api/nodes/{id}/remove` | O | Sunucuyu tünelleri ve müşterileriyle tek adımda kaldırır. Tünel kaldırmanın kuralları, tüm tünelleri üzerinde: bu sunucu dışında hiçbirinde olmayan müşteriler başka sunucudaki moveTo'ya taşınır veya silinir. W-UI düğümüne bu panelin verdiğini indirmesi söylenir. dryRun kimin etkilendiğini söyler ve hiçbir şeyi değiştirmez. Gövde: `{"alone":"move","moveTo":2,"dryRun":true}` |
| `DELETE /api/nodes/{id}` | O | Düğümü kaldırır. Hâlâ arayüz taşırken reddedilir. |
| `GET /api/nodes/{id}/inbound-kinds` | O T | 3x-ui veya Pasarguard düğümüne sürümüne göre verilebilecek giriş türleri ve hangilerinin müşteri aldığı. |
| `GET /api/nodes/{id}/users` | O | W-UI, 3x-ui veya Pasarguard düğümünün kendi kullanıcıları, getirilebilecek müşteriler olarak; getirilmişler işaretli. |
| `POST /api/nodes/{id}/users/import` | O | W-UI, 3x-ui veya Pasarguard düğümünün kendi kullanıcılarını kimlik bilgileri ve bağlantılarını koruyarak müşteri olarak getirir. keys yoksa henüz getirilmemiş her kullanıcı getirilir. Her kullanıcının kotası, kullanımı ve süresi onunla gelir ve o andan bu panelindir; oradaki kendi sınırları temizlenir. W-UI düğümünden tünel üzerindeki her müşteriyle gelir, burada oradaki gibi yapılır ve düğüm devreder; getirilen her müşteri yanıttadır. Gövde: `{"keys":["alice","bob"]}` |
| `POST /api/xray/keys` | O T | Giriş formu için anahtar çeker: reality, wireguard, shadowsocks (method ile), uuid, mtproto (domain ile). Gövde: `{"kind":"reality"}` |
| `POST /api/nodes/{id}/probe` | O T | Zamanlamayı beklemeden bir düğüme şimdi sorar. |
| `GET /api/tokens` | O | Makine kullanımı için verilen erişim tokenları. |
| `POST /api/tokens` | O | Başka bir panelin buna karşı kullanabileceği token verir. Sır bir kez döner ve yalnızca özet olarak saklanır. Gövde: `{"name":"frankfurt panel"}` |
| `DELETE /api/tokens/{id}` | O | Tokenı iptal eder. |
| `PATCH /api/tokens/{id}` | O | Tokenı yeniden vermeden duraklatır veya sürdürür. Gövde: `{"enabled":false}` |
| `POST /api/nodes/{id}/update` | O T | Düğümden kendi panelini güncellemesini ister. Buradan ikili gitmez: düğüm sürümü kendisi çekip imzayı denetler; bu paneli ele geçirmek her düğümde istediğiniz kodu çalıştırmak demek değildir. |
| `GET /api/nodes/mtls/authority` | O T | Düğüme yapıştırmak için bu panelin düğüm otoritesi. Yalnızca açık yarı; anahtar burada kalır, bu yüzden sertifika tokendan değerlidir. İlk istendiğinde üretilir. |
| `POST /api/nodes/mtls/trust` | O | Bunu yöneten panelin istemci sertifikası sunmasını zorunlu kılar. Yönetici panelden otoriteyi yapıştırın. Boş değer zorunluluğu kapatır ve tek denetim tokendır. Gövde: `{"caCert":"-----BEGIN CERTIFICATE----- …"}` |
| `POST /api/nodes/fetch-pin` | O T | Bir adresin sunduğu sertifika parmak izini okur. Okurken hiçbir şey doğrulanmaz; o an kim yanıtlarsa onu kaydeder. Güvendiğiniz bir ağdan yapın ve yapabiliyorsanız parmak izini düğümün kendisiyle karşılaştırın. Gövde: `{"address":"https://vpn2.example.com:2096"}` |

### Sunucu {#the-server}

| Uç nokta | Kim | Ne yapar |
|---|---|---|
| `GET /api/security/warnings` | O T | Bir saldırganın bu kurulumda fark edeceği şeyler. Salt okunur. Buradaki hiçbir şey bir şeyi değiştirmez; her uyarı nerede düzeltileceğini söyler. |
| `GET /api/overview` | O A R T | Ana makine ölçümleri. |
| `GET /api/overview/full` | O T | Ölçümler, panel durumu ve envanter tek çağrıda. Sayfa üç ayrı andan üç okuma gösteremesin diye tek istek. |
| `GET /api/health` | anyone | Panelin işini yapıp yapmadığı: {"ok":true} ile 200 veya 503. Çalışma süresi denetleyicisi için. Panelin kendi yolu altında; yabancıya yalnızca ok olup olmadığı söylenir, giriş yapana nedeni de. |
| `GET /api/metrics` | O T | Tüneller, döngü, kullanım yazımları, düğümler ve yedekler, Prometheus metin biçiminde. |
| `GET /api/system` | O T | Sürümler, yapılandırma ve sınırların uygulanıp uygulanmadığı. |
| `GET /api/configs` | O T | Panelin çekirdekten çalıştırmasını istediği programlar, metin olarak. Salt okunur. Eşitleyici her turda veritabanından yeniden yazar. |
| `GET /api/logs` | O T | Son günlük satırları. limit ve level alır. |
| `GET /api/operator/servers` | O A R T | Sattığınız sunucular: her birinin adı, protokolü ve ayakta olup olmadığı, üzerinde kaç müşterinizin olduğu ve çevrimiçi olanlar. Bayi veya yönetici için yalnızca sahibin verdiği tüneller ve yalnızca kendi müşterileriniz sayılır. status up, off (sahip kapatmış) veya down'dır (açık ama çalışmıyor). |
| `GET /api/operator/sharing` | O A T | Kendi müşterilerinizin aynı anda birkaç yerden görülen cihazları, ağa göre. Sahibin paylaşım sayfasını verdiği yönetici veya bayi için. Adresler ağı olarak (/24 veya IPv6 için /48) içinde kaç tane olduğuyla verilir, asla tam olarak. |
| `GET /api/operator/sharing/history` | O A T | Kendi müşterilerinizin paylaşım kaydı, silinmişler dahil, en yeni önce. limit alır. /api/operator/sharing gibi: ağa göre, adresin tamamı asla. |
| `GET /api/operator/activity` | O A T | Yöneticilerin ve bayilerin değiştirdikleri: yöneticinin kendisininki ve bayilerininki, bayinin kendisininki, sahip için her operatörünki. limit alır. Sahibin etkinlik sayfasını verdiği operatör için. İşlem yönlendirildiği gibi ve sonucu; gönderilen veya yanıtlanan asla. 90 gün tutulur. Sahibin kendi değişiklikleri panel günlüğündedir. |
| `GET /api/problems` | O A R T | Şu an ters giden şeyler, her biri sabit kodla: döngü, güvenlik duvarı tablosu, yazılmayan kullanım, koparılmayan bekletilen cihaz, ulaşılamayan veya sayılmayan düğümler, kapalı tüneller. Kodlar: loop.failed, enforce.failed, usage.notWritten, limit.disconnectFailed, node.unreachable, node.limitPartial, tunnel.down. Sahibe neyin başarısız olduğu (detail) söylenir; yönetici veya bayiye yalnızca kendi müşterileri ve sattığı sunucular hakkında, ayrıntısız. |
| `GET /api/operator/ledger` | O A R T | Kapasite defteriniz, en yeni önce: kullanıcı veya token hareketlerinin her biri (yapılan, uzatılan, bitirilen, ücretlendirilen, aşağı verilen), kimin yaptığı ve hangi müşteri veya token için olduğu. Yönetici kendi hesabını ve bayilerinkini, bayi kendisininkini, sahip her hesabı görür. kind (users veya tokens), limit (en fazla 500) ve before (geri sayfalamak için girdi kimliği) alır. Bir hesabın satırlarının toplamı bakiyesidir. |
| `GET /api/sharing` | O T | Aynı anda birkaç yerden görülen kimlik bilgileri. Gösterge, kanıt değil. Hiçbir şey otomatik koparılmaz. |
| `GET /api/sharing/history` | O T | Bir cihazın aynı anda birkaç yerde görüldüğü veya planını aştığı için bekletildiği her durum. Canlı rapor ilerledikten ve müşteri silindikten sonra tutulur. limit alır. Bu sürümden önceki zaman sunucu günlüğünden bir kez geri okunur. |
| `POST /api/sharing/history/import` | O | Sunucu günlüğünü paylaşım kaydına yeniden okur. Günlüğü ilk seferde okunamayan sunucu için. Hiçbir şey iki kez eklenmez. |
| `GET /api/system/history` | O T | Bu sunucunun zaman içindeki okumaları, azalan çözünürlükte. range alır: 5m, 1h, 6h, 24h, 48h veya 7d. Yeniden başlatmalarda korunur; son saat için kesin, ötesinde ortalama. |
| `POST /api/tunnels/restart` | O T | Bu sunucudaki her tüneli yeniden açar. Hiçbir kayda dokunmaz: kotalar, tarihler ve durum değişmez; önce izinli olan sonra da izinlidir. |
| `POST /api/tunnels/stop` | O T | Bu sunucudaki her tüneli kapatır. Yeniden açılana kadar kimse bağlanamaz ve yeniden başlatmada da kapalı kalırlar. Bu bir arıza değil, hizmet kararıdır. |
| `POST /api/tunnels/start` | O T | Kapalı her tüneli yeniden açar. |
| `GET /api/system/update` | O T | Hangi sürümün mevcut olduğu ve bu derlemenin kurup kuramayacağı. Sürüm imzalama anahtarı olmayan derleme hiçbir şey kuramaz ve bunu düğmeye basılınca değil burada söyler. |
| `POST /api/system/update` | O T | En yeni sürümü çeker, imzasını denetler, kurar ve yeniden başlatır. Hemen 202 yanıtlar ve arka planda kurar; /api/system/update/progress'ten izleyin. Panel sürümü kendisi indirir ve bu ikiliye gömülü anahtara karşı doğrular. İmzasız hiçbir şey diske yazılmaz. |
| `GET /api/system/update/progress` | O T | Güncellemenin ne kadar ilerlediği ve çalışan sürüm. stage downloading, verifying, installing, restarting veya failed'dir; panel başladığından beri bir şey kurulmadıysa boş. Farklı bir current, panelin yeni derlemede döndüğüdür. |

### Ayarlar ve yedekler {#settings-and-backups}

| Uç nokta | Kim | Ne yapar |
|---|---|---|
| `GET /api/settings` | O A R T | Panel ayarları ve gelen varsayılanlar. Bot tokenı yer tutucu olarak döner, tam olarak asla. |
| `PUT /api/settings` | O | Panel ayarlarını kaydeder. Token yer tutucusunu geri göndermek saklı tokenı korur. Gövde: `{"sessionMaxAge":720,"defaultLocale":"en","defaultDeviceLimit":1,"defaultResetCycle":"none"}` |
| `POST /api/panel/restart` | O | Kaydedilen dinleme, yol ve sertifika ayarları uygulansın diye paneli yeniden başlatır. Süreç çıkar, servis yöneticisi yeniden başlatır; birkaç saniye yokluk bekleyin. |
| `POST /api/settings/notify/test` | O T | Bir test bildirimi gönderip ne olduğunu bildirir. |
| `POST /api/settings/bale/test` | O T | Bale botundan bir test mesajı gönderip ne olduğunu bildirir. Kaydedilen ayarları kullanır; test etmeden kaydedin. |
| `POST /api/settings/mail/test` | O T | Bir test e-postası gönderip ne olduğunu bildirir. Kaydedilen ayarları kullanır; test etmeden kaydedin. Yanlış parola sunucunun sorun çıkardığı gece değil burada bildirilir. |
| `GET /api/backups` | O | Diskteki yedekler, en yeni önce. |
| `POST /api/backups` | O | Şimdi yedek alır. |
| `GET /api/backups/{name}` | O | Arşiv indirir. Her anahtar ve kimlik bilgisini tutar. Parola dosyası gibi davranın. |
| `DELETE /api/backups/{name}` | O | Arşivi siler. |
| `GET /api/backups/password` | O | Arşivlerin yedek parolasıyla mühürlenip mühürlenmediği. |
| `PUT /api/backups/password` | O | Bundan sonraki her arşivi parolayla mühürler veya boş parolayla durdurur. Sunucuda tutulur, asla veritabanında veya yedekte değil. Onunla mühürlenen arşiv yalnızca aynı parolanın ayarlı olduğu yerde geri yüklenir: not edin. Gövde: `{"password":"at least ten characters"}` |
| `POST /api/backups/upload` | O | Başka sunucuda alınmış arşivi yükler. JSON değil, arşiv "archive" adlı alanda multipart/form-data olarak gönderilir. Tutulmadan önce denetlenir ve siz isteyene kadar geri yüklenmez. |
| `POST /api/backups/{name}/restore` | O | Her şeyi arşivin içeriğiyle değiştirir. Güncel durum önce kaydedilir, böylece geri alınabilir. Panel kendini yeniden başlatır; systemd altında hemen döner. |


## Abonelik bağlantıları (`/api/` dışında) {#subscription-links-outside-api}

Abonelik servisi `GET` ve `HEAD`'i kendi yolunda (**Abonelikler** ayarları, varsayılan `/subscribe/`), ardından müşterinin veya tek kullanıcının tokenıyla, panelin temel yolu dışında ve ayarlanmışsa kendi portu ve alan adında yanıtlar. Giriş gerekmez: sır tokendır. Dinleme alan adı ayarlıysa başka her ana makine adı `404` yanıtlanır.

| Sorgu | Yanıt |
|---|---|
| (yok, tarayıcıda) | Müşteri sayfası: kullanım, süre ve QR kodlu her yapılandırma. |
| (yok, proxy uygulamasından) | `links`, uygulamanın `User-Agent`'ından seçilir. |
| `?format=conf` | Yapılandırma dosyası. |
| `?format=base64` | Paylaşım bağlantıları base64 kodlu, satır başına bir. |
| `?format=links` | Düz metin paylaşım bağlantıları. |
| `?format=zip` | Her dosya zip'li. |
| `?format=wui` | W-UI'nin kendi uygulamasının okuduğu JSON profili (bkz. [Gizli taşıma yöntemleri](/tr/reference/stealth)). |

Başka her değer `400 unknown format; it is conf, base64, links, zip or wui`'dir. Yalnızca dosyalardan oluşan aboneliğin bağlantısı yoktur: biçimsiz istek `404 this subscription has several files and no links; open this link in a browser, or add ?format=zip` yanıtlar. Tek `POST`, sayfanın kendi kopyala düğmesinin gönderdiği `?view=reveal`'dır; başka yöntem yanıtlanmaz.

## Sorun kodları {#problem-codes}

`GET /api/problems` şu an ters giden şeyleri sabit `code`'larıyla listeler. Sahip `detail` da alır; yönetici veya bayi yalnızca kendi müşterileri ve sunucuları hakkındaki sorunları ayrıntısız görür.

| Kod | Ne yanlış |
|---|---|
| `loop.failed` | Uygulama döngüsünün son turu başarısız oldu. |
| `enforce.failed` | Güvenlik duvarı tablosu yazılamadı. |
| `usage.notWritten` | Kullanım veritabanına yazılamadı. |
| `limit.disconnectFailed` | Çok fazla bağlantı için bekletilen cihaz koparılamadı. |
| `node.unreachable` | Bir düğüm yanıt vermedi. |
| `node.limitPartial` | Bir düğümün oturumları sayılamadı; bağlantı sınırları o olmadan sayıldı. |
| `tunnel.down` | Açık bir tünel çalışmıyor. |

## Sağlık ve metrikler {#health-and-metrics}

- `GET /api/health` çalışma süresi denetleyicisi için giriş istemez: `200 {"ok":true}` veya `503`. Giriş yapmış birine neden ok olmadığı da söylenir. Temel yolun altındadır; denetleyiciye gizli yol gerekir.
- `GET /api/metrics` (sahip veya sahip tokenı) Prometheus metnidir: her tünelin ayakta veya kapalı olduğu, döngünün son çalışması, başarısız kullanım yazımları, erişilebilir düğümler ve tutulan yedekler.

## İlgili sayfalar {#related-pages}

- [Hatalar](/tr/reference/errors): bir uç noktanın döndürebileceği her mesaj.
- [Yapılandırma](/tr/reference/configuration): `PUT /api/settings`'in değiştirdiği ayarlar ve altlarındaki ortam.
- [`wui` ikili dosyası](/tr/reference/wui): `wui token issue` ve diğer komutlar.
