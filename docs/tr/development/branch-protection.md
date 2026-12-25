---
description: "CI'ın ve bir incelemenin görmediği hiçbir şeyin sürüme ulaşmaması için main ve sürüm etiketlerinde açılacak GitHub ayarları."
---

# main ve sürümleri koruma {#protecting-main-and-releases}

Bu sayfa sınanmamış kodu sürümden uzak tutan GitHub ayarlarını listeler: `main` dalı için bir kural seti, sürüm etiketleri için bir tane ve sürüm imzalama anahtarının nerede durması gerektiği. Depo bakımcıları içindir.

Dayandıkları iş akışları `.github/workflows` içindedir: `ci.yml` (`main`'e her push ve her pull request), `release.yml` (her `v*` etiketi) ve `docs.yml` (`docs/`'a dokunan her `main` push'unda bu siteyi GitHub Pages'e yayımlar).

Bunlar, deponun **Settings** bölümünde bir kez yapılan GitHub ayarlarıdır. Henüz açık değiller; aşağıdaki her CI işi `main` üzerinde en az bir kez geçince açın.

## `main` için kural seti {#a-ruleset-for-main}

**Settings → Rules → Rulesets → New branch ruleset**, hedef `main`:

- [ ] **Restrict deletions** ve **Block force pushes**.
- [ ] **Require a pull request before merging**: ikinci bir bakımcı olduğunda bir onay; yeni commit'ler gönderilince onaylar iptal.
- [ ] **Require status checks to pass**, **Require branches to be up to date** ile. Denetimler, her CI işinin gösterdiği adla:
  - *Frontend builds and matches the committed bundle*
  - *Go vet, static analysis and tests*
  - *Installer and menu behave*
  - *Clean install on …*: matristeki her girdi
  - *Upgrade from every earlier release (PostgreSQL)*
  - *Update from … by installer*, *by panel*, *by menu*: her girdi
  - *Panel and node across releases …*: her girdi
- [ ] **Require linear history**.
- [ ] Bypass: yok. Sahip de herkes gibi pull request ile birleştirir; acil düzeltme de öyle.

## `dev-latest` öncesinde aynı denetimler {#the-same-checks-before-dev-latest}

`.github/workflows/ci.yml` içinde `dev-release` işi beklediklerini `needs` altında listeler: bugün `go`, `frontend`, `installer` ve `install-matrix`. Yeşil çalıştıklarında `upgrade`, `upgrade-postgres` ve `node-compat` işlerini de ekleyin; böylece geliştirme kanalı yalnızca yükseltme testlerini de geçmiş derlemeleri taşır.

## Sürüm etiketleri için kural seti {#a-ruleset-for-release-tags}

**New tag ruleset**, hedef `v*`:

- [ ] Bakımcılara **Restrict creations**, **Restrict updates** ve **Restrict deletions**. Yayımlanmış bir etiket asla yerinden oynamaz.

Sürüm iş akışı ayrıca CI'ın `main` üzerinde commit'ini geçirmediği etiketi reddeder (bkz. [sürüm kontrol listesi](./release-checklist)).

## İmzalama anahtarı {#the-signing-key}

Bugün `release.yml` ve `dev-release` işi `WUI_SIGNING_KEY`'i depo sırrı olarak, açık yarısını da her ikiliye gömülen `WUI_SIGNING_PUBLIC_KEY` depo değişkeni olarak okuyor.

- [ ] `WUI_SIGNING_KEY`'i depo sırrından `release` adlı bir **ortama** taşıyın; **Required reviewers** ayarlı ve **Deployment branches and tags** `v*` etiketleriyle sınırlı olsun; sürüm işine `environment: release` ekleyin. O zaman başka bir ref üzerindeki iş akışı çalışması anahtarı okuyamaz.
- [ ] `dev-release` aynı anahtarla imzalıyor: ona aynı ortamı verin ya da geliştirme derlemeleri için kendi anahtarını.
