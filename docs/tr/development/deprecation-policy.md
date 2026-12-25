---
description: "W-UI'nin neyi bozmayacağına söz verdiği ve gitmesi gereken her şeyin nasıl emekliye ayrıldığı: API, ayarlar, abonelik bağlantıları, CLI, dosyalar ve düğüm protokolü."
---

# Kullanımdan kaldırma politikası {#deprecation-policy}

Bu sayfa W-UI'nin sürümler arasında neyi bozmayacağına söz verdiğini (API, abonelik bağlantıları, ayarlar, veritabanı, yedekler, komutlar, diskteki dosyalar ve düğüm protokolü), her sözü hangi testlerin tuttuğunu ve bir şeyin kaldırılmadan önce geçmesi gereken adımları anlatır.

Binlerce sunucu, bugün yaptıklarına dayanan betikler, istemci uygulamaları ve başka paneller varken başında kimse olmadan güncellenir. Güvenebilecekleri şunlardır.

## Neler kapsanır {#what-is-covered}

| Sözleşme | Sabitleyen |
|---|---|
| REST API: yollar, yöntemler, alanlar, durum kodları, kimin neyi çağırabileceği | `internal/api/testdata/routes.golden`, `cmd/wui/testdata/contract/` |
| Abonelik bağlantıları ve sundukları | sözleşme testleri ve yükseltme testleri (v1.0.0'dan itibaren her bağlantı) |
| Ayarlar, saklanan anahtar ve değere göre | yükseltme fixture'ları, varsayılan olmayan değerli her anahtar |
| Veritabanı | geçişler yalnızca ekler (`TestMigrationsOnlyAdd`) |
| Yedek arşivleri | her eski sürümün yedeği geri yüklenir (`TestEveryEarlierBackupRestores`) |
| `wui` ve `w-ui` komutları, kurulum bayrakları | kurulum testleri; belgeler |
| `/etc/wui` ve `/var/lib/wui` altındaki dosyalar, systemd birimleri, nftables adları ve işaretleri | yükseltme CI işinin öncesi-sonrası karşılaştırması |
| Panelden düğüme protokol | düğüm uyumluluk CI işi |

## Kurallar {#the-rules}

1. **Varsayılan olarak eklemeli.** Yeni bir alan, uç nokta, ayar, bayrak veya dosya eskilerin yanına eklenir. Önceki bir sürümün yazdığı veya yanıtladığı hiçbir şey yeniden adlandırılmaz.
2. Aşağıdaki adımlar olmadan **yama veya ara sürümde hiçbir şey kaldırılmaz**. Büyük sürümdeki (3.0) kaldırma da onları izler.
3. **Önce yazılı olarak kullanımdan kaldırılır.** CHANGELOG'a yerine neyin geçtiğini söyleyen bir *Deprecated* girdisi gelir; belgeler işaretler; panel her kullanımda bir uyarı yazar ve kullanımdan kaldırılan API uç noktası `Deprecation: true` başlığıyla yanıtlar. Bugün kullanımdan kaldırılmış bir şey yok, dolayısıyla böyle bir uyarı veya başlık da henüz yok.
4. Kullanımdan kaldıran sürümden sonra **en az iki ara sürüm ve 90 gün** (hangisi daha uzunsa) **çalışır halde tutulur**.
5. Yerine ne yapılacağını söyleyen bir *Removed* girdisiyle **kaldırılır**; operatörün bir şey yapması gerekiyorsa *Updating* altında.

## Asla {#never}

- **Müşteriye verilmiş bir abonelik bağlantısı**, operatör onu döndürmedikçe müşteri var olduğu sürece **çalışmayı bırakmaz**. Token, abonelik portundaki yol ve istemci uygulamasının okuduğu (yapılandırma, `Subscription-Userinfo`, `Profile-Title`) biçimini korur.
- **Bir ayar yeniden adlandırılmaz.** Yeni anahtar eklenir, eskisi yedek olarak okunur ve ikisini de yedekler taşır.
- **Bir geçiş sütun, tablo veya indeks silmez veya yeniden adlandırmaz**; bilerek değiştirilen bir indeks hariç, o da nedeniyle `internal/database/additive_test.go` içinde listelenir.
- **Bir panel, bir ara sürüm gerisindeki düğümü yönetmeyi bırakmaz** veya bir düğüm bir ara sürüm gerisindeki panele yanıt vermeyi kesmez.
- **Yayımlanmış sürüm etiketi taşınmaz veya silinmez.**

## Ayrıntılı olarak ayar anahtarları ve CLI {#settings-keys-and-the-cli-in-detail}

- Bir ayar anahtarı, desteklenen herhangi bir sürüm onu yazmış olabildiği sürece eski adıyla okunur.
- Kaldırılan bir CLI alt komutu veya bayrağı, yerine neyin geçtiğini yazdıran bir takma ad olarak çalışmayı sürdürür.
- Bir kurulum bayrağı artık bir şey yapmıyorsa kurulumu başarısız kılmak yerine kabul edilir ve bir notla yok sayılır.
