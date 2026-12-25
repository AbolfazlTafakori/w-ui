---
description: "Bir W-UI sürümü nasıl yapılır: önce main yeşil, dev-latest'te bekletme, etiket yalnızca CI o commit'te geçtikten sonra ve çıktıktan sonra ne kontrol edilir."
---

# Sürüm kontrol listesi {#release-checklist}

Bu sayfa bakımcının bir W-UI sürümü yapmak için sırayla izlediği listedir: önce ne yazılmalı, hangi CI işleri yeşil olmalı, `dev-latest` derlemesinde bekletme, etiketi gönderme ve sürüm çıkınca ne kontrol edilmeli. İş akışları `.github/workflows/ci.yml` ve `.github/workflows/release.yml`'dir.

Bir sürüm, panelinde **Update**'e basan, `w-ui update` çalıştıran veya sıfırdan kuran her sunucuya ulaşır. Bu listede isteğe bağlı bir şey yoktur.

## 1. Bir şey etiketlenmeden önce {#_1-before-anything-is-tagged}

- [ ] **CHANGELOG**: değişenleri *Added*, *Fixed*, *Changed*, *Deprecated*, *Removed* veya *Updating* altında anlatan bir `## [X.Y.Z] — YYYY-MM-DD` bölümü. Sürüm iş akışı bölümü olmayan etiketi reddeder ve metni sürüm notları olur. Operatörün elle yapması gereken her şey (güncelleme sırası, kendini güncellemesi gereken düğüm) *Updating* altına, sade sözlerle yazılır.
- [ ] CHANGELOG'un altındaki `[X.Y.Z]` karşılaştırma bağlantısı ve ileri alınmış `[Unreleased]`.
- [ ] `docs/reference/w-ui.md` ve `docs/fa/reference/w-ui.md` içindeki menü başlığında gösterilen sürüm.
- [ ] Operatörün gördüğü her şey için İngilizce, Farsça, Rusça, Türkçe ve Çince belge; yeni her mesaj için `docs/reference/errors.md` (bir test, belgelenen her mesajın kaynakta olduğunu denetler).
- [ ] API, ayar, bağlantı veya CLI değişikliği [kullanımdan kaldırma politikasına](./deprecation-policy) uyar.

## 2. main yeşil {#_2-main-is-green}

- [ ] Commit ve boş bir `W-UI X.Y.Z` commit'i `main`'de ve gönderilmiş.
- [ ] **O commit'te her CI işi yeşil**: ön yüz (`npm run lint`, `npm test`, bir derleme), Go (gofmt, vet, staticcheck, govulncheck, `scripts/coverage-floor.sh`, `go test -race -short`, SQLite ve PostgreSQL'e karşı tam `go test` ve amd64 ile arm64 için çapraz derleme), kurulum betiği (`bash -n`, `scripts/test-install-questions.sh`, `scripts/test-install-output.sh`, shellcheck), her dağıtımda temiz kurulumlar, yükseltme işleri (kurulum betiği, panelin düğmesi ve menü; önceki sürümden ve v1.1.0'dan), her eski sürümden PostgreSQL yükseltmesi ve panel-düğüm uyumluluk işi.
- [ ] Başarısız olup bir golden dosya veya fixture yeniden üretilerek "düzeltilen" test tekrar incelenir: golden dosyalar (`internal/api/testdata/routes.golden`, `cmd/wui/testdata/contract/`) yalnızca değişikliğin amacı bu olduğunda değişir.

## 3. dev-latest'te bekletme {#_3-a-soak-on-dev-latest}

`dev-latest` ön sürümü, `main`'e yapılan her yeşil push'tan yeniden derlenir. Etiketten önce:

- [ ] Önceki sürümü çalıştıran bir test sunucusunda: `w-ui` → 3, **Update to the dev channel (latest commit)**. Panel geri gelir, müşteriler bağlı kalır veya yükseltme işinin bildirdiği sürede yeniden bağlanır, bağlantılar yanıt verir.
- [ ] Her türden bir müşteri bağlanır: WireGuard, AmneziaWG, OpenVPN, OpenConnect, IKEv2, L2TP/IPsec ve PPTP.
- [ ] Düğümlerle: panel her düğüme ulaşır ve panelde eklenen müşteri düğümde görünür.

## 4. Etiket {#_4-the-tag}

```bash
git tag -a vX.Y.Z -m "W-UI X.Y.Z"
```

```bash
git push origin vX.Y.Z
```

Yalnızca 2. adım yeşil olunca. Sürüm iş akışı yine de denetler: ilk işi `main` üzerindeki CI'ın tam olarak etiketlenen commit için bitmesini bekler, her 30 saniyede 30 dakikaya kadar bakar ve yeşil bitmedikçe hiçbir şey derlenmez. Kırmızı bittiyse, hiç çalışmadıysa veya bekleme süresi dolduğunda hâlâ sürüyorsa sürüm durur; CI yeşil olunca iş akışını Actions sekmesinden yeniden çalıştırın. Ardından ön yüzü kaynaktan yeniden derler, `go test ./...`'i tekrar çalıştırır, açık anahtar gömülü iki ikiliyi derler, imzalar, sürüm notlarını CHANGELOG bölümünden alır ve yayımlar. İmzalama anahtarı olmadan yayımlamayı reddeder.

- [ ] Sürümde sekiz dosya var: `wui-linux-amd64` ve `wui-linux-arm64`, her birinin yanında bir `.sig`, `SHA256SUMS`, `install.sh`, `w-ui.sh`, `update.sh`.

## 5. Çıktıktan sonra {#_5-after-it-is-out}

- [ ] Önceki sürümdeki bir sunucuda panel güncellemeyi önerir ve kurar.
- [ ] Sürüm, varsa *Updating* bölümüyle duyurulur.
- [ ] Yükseltme fixture'ı eklenir: `scripts/upgrade/make-fixtures.sh vX.Y.Z`; ona ait girdiler `cmd/wui/upgrade_test.go` içindeki `newSinceNewestFixture`'dan kaldırılır ve yükseltme işinin başlangıç sürümü ileri alınır.
- [ ] Yayımlanmış bir etiket asla taşınmaz veya silinmez. Hata X.Y.Z+1 olarak yayımlanır.

## Sürüm yapmadan sürüm korumasını sınama {#testing-the-release-guard-without-releasing}

Sürüm iş akışının ilk çalıştırdığı denetim elle de çalıştırılabilir; yalnızca okur:

```bash
GITHUB_TOKEN=<a token that can read Actions> go run ./tools/release ci-passed -repo AbolfazlTafakori/w-ui -sha "$(git rev-parse HEAD)"
```

CI hâlâ sürerken bekler (`-every`, `-timeout`), sonra yeşil çalışmayı veya neden olmadığını yazdırır. Testleri (`go test ./tools/release`) yeşil bir çalışmayı, kırmızı olanı, sürüp sonra yeşil veya kırmızı olanı, bekleme süresini aşanı, yeniden çalıştırmayı, başka bir dalı ve başka bir commit'i kapsar; ayrıca `release.yml`'nin bunu beklediğini ve imzalama anahtarı olmadan başarısız olduğunu denetler.
