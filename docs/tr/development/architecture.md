---
description: "W-UI'nin nasıl bir araya geldiği: HTTP API'den çekirdeğe katmanlar, hangi paketin neye sahip olduğu ve testlerin her değişikliği tuttuğu kurallar."
---

# Mimari {#architecture}

Bu sayfa geliştiriciler içindir. W-UI kodunun nasıl düzenlendiğini anlatır: HTTP API'den Linux çekirdeğine katmanlar, hangi paketin hangi kurala sahip olduğu ve test paketinin her değişiklikte uyguladığı mimari kurallar.

W-UI tek bir Go ikilisidir. Her şeyi tek veritabanında tutar ve bir döngü çekirdeği ona uydurur. Bu sayfa haritadır: her şeyin nerede yaşadığı ve orada tutan kurallar. Kurallar her `go test ./...` çalıştırmasında `internal/archtest/arch_test.go` tarafından denetlenir; birini bozan değişiklik incelemede değil CI'da başarısız olur.

## Katmanlar {#the-layers}

Her katman yalnızca altındakileri kullanır.

```
 Entry points      api (HTTP)   tgbot   cmd/wui (CLI and the start)   web (Vue)
 ─────────────────────────────────────────────────────────────────────────────────
 Reporting         oversight: the security audit, the daily report, reminders
 ─────────────────────────────────────────────────────────────────────────────────
 Domain services   service: customers, tunnels, subscriptions, groups, the engine
                   operators: the owner, administrators and resellers, sign-in
                   fleet: the nodes as the panel keeps them, and what each is sent
                   egress: outbounds, providers, balancers, routing rules
                   nodes: probing and syncing the other servers
                   endpoints: the addresses customers' files point at (hosts)
                   panelconf: the panel's own settings
 ─────────────────────────────────────────────────────────────────────────────────
 Applying it       reconciler: the loop that makes the kernel match the database
                   backend + one driver per protocol, sharing agentkit
                   enforce (nftables), shaper (tc), routing (fwmark, hops)
 ─────────────────────────────────────────────────────────────────────────────────
 Data              database (+ model, numbered migrations), scope, ipam, backup
 ─────────────────────────────────────────────────────────────────────────────────
 Small pieces      fault, listfield, tunnelport, idset, optional, membership,
                   keyfile, wgkey, totp, certfile, each protocol's conf package,
                   devguide, handover (a node handing its own customers over)
```

**Root ajan** (`l2tpagent`, `wui-l2tp` servisi) pppd, strongSwan ve ocserv root istediği için panelden ayrı, root olarak çalışır. Panel asla çalışmaz. Veri dizinindeki dosyalar üzerinden konuşurlar: panel her tünelin ne olması gerektiğini yazar, ajan her saniye rapor yazar. `agentkit` bunun panel tarafıdır.

Proxy girişlerinin aynı kalıpta kendi root ajanları vardır: `internal/xrayagent`, `internal/singboxagent` ve `internal/masqueagent`. `internal/xraygen` ve `internal/singboxgen` motorların yapılandırmalarını, `internal/xraylink`, `internal/sblink` ve `internal/masquelink` müşterinin içe aktardığını yazar.

## Her katman ne yapabilir {#what-each-layer-may-do}

- **Giriş noktası okur, kimin sorduğunu denetler ve yanıtlar.** İşleyici isteği çözer, bir servis çağırır ve sonucu yazar. İşleyicide yaşayan kuralı bot, CLI ve düğüm eşitlemesi tutmaz. `api` veritabanını asla sorgulamaz; servisleri kurmak için yalnızca `api.go` onu adlandırır.
- **Alan servisi kurallarının sahibidir.** Bayinin döneminin ilk girişte başlaması `operators.Admins`'ındır; her tüneli kapatmak `service.DataPlane`'in. Tek kural, tek yer.
- **Servisin hatasının bir türü vardır.** API'nin 400, 404 ve doğru girdinin altındaki mesaja çevirdiği `fault.ErrInvalid`, `fault.ErrNotFound` ve `fault.FieldError`'dır (form alanını adlandırır).
- **Bayinin sorguları onun için daraltılır.** `scope` müşteriler, cihazlar ve gruplar üzerindeki her sorguya sahibi ekler. O tablolarda ham SQL, çağrı yeri sahibe göre daralttığını gösterdikten sonra kefil olmadıkça (`scope.Vouch`) reddedilir.
- **Veritabanı yalnızca büyür.** Tablolar her başlangıçta modellerden sütun ve indeks kazanır; önceki bir sürümün yaptığı hiçbir şey kaldırılmaz (1.0'dan beri her sürümün yazdığı veritabanına karşı `additive_test.go`). Fazlası `database/migrate.go` içinde bir kez çalışıp `schema_migrations`'a kaydedilen numaralı geçiştir.
- **JSON bir karardır.** Modeller API'nin yanıtladığıdır; bu yüzden her modelin JSON'u `model/testdata/json-shape.golden`'da, rotalar ve her birine kimin ulaşabileceği `api/testdata/routes.golden`'da, tam yanıtlar `cmd/wui/testdata/contract`'ta sabitlenir. Birinde değişiklik golden dosya `-update` ile yeniden yazılıp fark incelenene kadar başarısız olur.

## Testlerin uyguladığı kurallar {#the-rules-the-tests-enforce}

| Kural | Neden |
|--|--|
| Hiçbir paketin fonksiyon tutan dışa açık değişkeni yoktur | Başka yerden ayarlanan kanca paketin ne yapacağına karar verir ve son ayarlayan kazanır. Bağımlılık ona ihtiyaç duyan örneğe verilir. |
| Başka paketin değişkenini yalnızca `cmd/wui` yazar | Düz bir ayar (dosyaların gideceği yer) başlangıçta bir kez, bir şey okumadan önce ayarlanır. |
| Hiçbir tünel sürücüsü diğerini içe aktarmaz | Sürücülerin paylaştığı `backend/agentkit`'tedir; bir protokolü değiştirmek diğerini bozamaz. |
| `api` veritabanını sorgulamaz | Yukarıya bakın: işleyiciler servislere sorar. |
| `egress`, `fault`, `listfield`, `tunnelport`, `backend`, `idset`, `optional`, `membership`, `endpoints`, `panelconf` ve `handover` `service`, `operators` veya `fleet`'in hiçbirini içe aktarmaz | Alanlar bunların üzerine kurulur, tersi değil. |
| `service`, `operators` ve `fleet` birbirini içe aktarmaz | Kardeştirler. Birinin diğerinden gerektirdiği, tanımladığı küçük bir arayüz (`service.Clients`'ın yanıtladığı `operators.Customers`) veya hepsinin altındaki bir pakettir (`membership`, fonksiyonları çağıranın işlemini alır; böylece bayinin müşterileri bayiyi silen aynı işlemde devredilir). |
| `service` ve `egress` `oversight`'ı içe aktarmaz | Panel hakkında rapor veren onu okur; asla geri çağrılmaz. |
| Hiçbir veritabanı hatası atılmaz (`TestNoDatabaseErrorIsIgnored`) | `_ = db.Find(&x).Error`, veritabanı meşgulken hiçten bir yanıt üretir. |

## Hâlâ tek paket olan ve nedeni {#what-is-still-one-package-and-why}

`service` hâlâ müşteriler, tüneller, abonelikler, gruplar, motor sayfası ve 3x-ui ile Pasarguard tarafıdır; testleri hariç yaklaşık 16.000 satır. Sıradaki ayrılacaklar müşteriler ve tünellerdir ve dosya taşıyarak ayrılmazlar:

- Müşteri tarafı bir yerde tünel servisinin kendisini sürer (`Interfaces`, `CreateInterfaceInput`) ve tünellerin kendi hatalarıyla (`ErrPoolExhausted`, `ErrDeviceLimit`) ve AmneziaWG hazır ayarıyla yanıtlar.
- Tünel tarafı kimin çevrimiçi olduğunu (`onlineWithin`) ve müşterilerin dosya kullanımını okur.
- `xui.go` ve `subscription.go` ikisine de oturur: her taraf bir kısmını kullanır.

Ayırmak iki yönde küçük birer arayüz ve 3x-ui kodunun ikiye bölünmesi demektir, müşterinin yapılandırmasının kurulduğu yollarda. Bu taşıma olarak değil, 2.6.4'ten bayt bayt aynı yükseltmeye karşı kendi başına tasarlanıp ölçülecek bir değişikliktir.

## Bağlantılama {#wiring}

`cmd/wui/main.go`'nun `run`'ı başlangıçtır, sırayla, her adım `start.go` içinde bir fonksiyon. Uzun ömürlü her nesne orada bir kez yapılır ve kullanana verilir: tek `service.Clients`, tek `service.Interfaces`, tek `egress.Tuning` (motor sayfasının yönettiği), tek dengeleyici kümesi. Testler kendilerininkini kurar ve verilmeyen her şey (`SetLive`, `SetRemote`) bir CLI'nin sahip olacağına düşer.

## Çalışmasını izleme {#watching-it-run}

`GET /api/health` çalışma süresi denetleyicisi için `200` veya `503`'tür; `GET /api/metrics` giriş yapmış biri için Prometheus metnidir: her tünel, döngünün son çalışması, başarısız kullanım yazımları, düğümler, yedekler.

## Yeni bir şey nereye konur {#where-to-put-a-new-thing}

- **Müşteriler, tüneller, operatörler veya düğümler hakkında yeni kural**: tablonun sahibi servise (`service`, `operators`, `fleet`) bir metot, o pakette testle.
- **Yeni uç nokta**: `api/routes.go` tablosunda bir girdi (kendini belgeler), servisi çağıran bir işleyici ve `go test ./internal/api -run TestTheRouteTable -update`.
- **Yeni protokol**: `wgdriver` ve diğerlerinin yanında `internal/backend` içinde `backend.Backend`'i uygulayan, `cmd/wui`'de kaydedilen, root ajan çalıştırıyorsa `agentkit` kullanan sürücü paketi.
- **Yeni sütun**: modelde, yalnızca API göstermeliyse JSON etiketiyle, sonra `go test ./internal/database/model -update` ve farka bakış.
- **Eski veriyi değiştirme**: listenin sonunda, iki kez çalıştırmanın hiçbir şeyi değiştirmeyeceği biçimde yazılmış yeni numaralı geçiş.

## Kapsam tabanları {#coverage-floors}

Girişi, bayi yalıtımını, yedekleri ve faturalamayı koruyan paketlerin kapsamının `scripts/coverage-floor.sh` içinde bir tabanı vardır; CI altında başarısız olur.

| Paket | Taban | Koruduğu |
|---|---|---|
| `internal/radiusd` | %85 | bir IKEv2 veya OpenConnect oturumunun kimi içeri aldığı |
| `internal/scope` | %80 | bayi yalnızca kendi müşterilerini görür |
| `internal/keyfile` | %60 | oturum anahtarı ve yedek parolası |
| `internal/backup` | %70 | mühürlü arşivler ve geri yüklemeler |
| `internal/database` | %50 | geçişler ve taşınabilir döküm |
| `internal/backend/agentkit` | %50 | root ajanın panel tarafı |
| `internal/listfield` | %95 | tek alanda saklanan liste (etiketler, alan adları, adresler) |

Test ekledikten sonra tabanı yükseltmek hoş karşılanır; düşürmek inceleme kararıdır.
