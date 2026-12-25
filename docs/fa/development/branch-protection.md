---
description: "تنظیمات GitHub که برای main و تگ‌های ریلیز روشن می‌شوند، تا چیزی که CI و بازبینی ندیده‌اند به ریلیز نرسد."
---

# محافظت از main و ریلیزها {#protecting-main-and-releases}

این صفحه تنظیمات GitHub را فهرست می‌کند که کد آزمایش‌نشده را از ریلیز دور نگه می‌دارند: یک ruleset برای شاخهٔ `main`، یکی برای تگ‌های ریلیز، و جای درست کلید امضای ریلیز. مخاطبش نگه‌دارنده‌های مخزن است.

گردش‌کارهایی که این تنظیمات به آن‌ها تکیه دارند در `.github/workflows` هستند: `ci.yml` (هر push به `main` و هر pull request)، `release.yml` (هر تگ `v*`) و `docs.yml` (با هر push به `main` که `docs/` را تغییر دهد همین سایت را روی GitHub Pages منتشر می‌کند).

این‌ها تنظیمات GitHub هستند که یک بار در **Settings** مخزن انجام می‌شوند. هنوز روشن نیستند؛ وقتی هر جاب CI زیر حداقل یک بار روی `main` سبز شد روشنشان کنید.

## یک ruleset برای `main` {#a-ruleset-for-main}

**Settings ← Rules ← Rulesets ← New branch ruleset**، با هدف `main`:

- [ ] **Restrict deletions** و **Block force pushes**.
- [ ] **Require a pull request before merging**: یک تأیید وقتی نگه‌دارندهٔ دوم هست؛ با push کامیت تازه تأییدها رد شوند.
- [ ] **Require status checks to pass**، همراه با **Require branches to be up to date**. چک‌ها، با نامی که هر جاب CI نشان می‌دهد:
  - *Frontend builds and matches the committed bundle*
  - *Go vet, static analysis and tests*
  - *Installer and menu behave*
  - *Clean install on …*: هر ورودی ماتریس
  - *Upgrade from every earlier release (PostgreSQL)*
  - *Update from … by installer*، *by panel*، *by menu*: هر ورودی
  - *Panel and node across releases …*: هر ورودی
- [ ] **Require linear history**.
- [ ] Bypass: هیچ‌کس. مالک هم مثل بقیه از طریق pull request ادغام می‌کند؛ hotfix هم.

## همان چک‌ها قبل از `dev-latest` {#the-same-checks-before-dev-latest}

در `.github/workflows/ci.yml`، جاب `dev-release` زیر `needs` فهرست چیزهایی است که منتظرشان می‌ماند: امروز `go`، `frontend`، `installer` و `install-matrix`. وقتی `upgrade`، `upgrade-postgres` و `node-compat` سبز اجرا شدند اضافه‌شان کنید، تا کانال dev فقط بیلدهایی را ببرد که تست‌های ارتقا را هم گذرانده‌اند.

## یک ruleset برای تگ‌های ریلیز {#a-ruleset-for-release-tags}

**New tag ruleset**، با هدف `v*`:

- [ ] **Restrict creations** فقط برای نگه‌دارنده‌ها، **Restrict updates** و **Restrict deletions**. تگ منتشرشده هرگز جابه‌جا نمی‌شود.

گردش‌کار ریلیز علاوه بر این تگی را که CI روی کامیتش در `main` سبز نشده رد می‌کند (ببینید [چک‌لیست ریلیز](./release-checklist)).

## کلید امضا {#the-signing-key}

امروز `release.yml` و جاب `dev-release` کلید `WUI_SIGNING_KEY` را از secret مخزن می‌خوانند، و نیمهٔ عمومی آن را از متغیر مخزن `WUI_SIGNING_PUBLIC_KEY` که در هر باینری تعبیه می‌شود.

- [ ] `WUI_SIGNING_KEY` را از secret مخزن به یک **environment** به نام `release` ببرید، با **Required reviewers** و محدود کردن **Deployment branches and tags** به تگ‌های `v*`؛ و `environment: release` را روی جاب ریلیز بگذارید. آن‌وقت اجرای گردش‌کار روی هر ref دیگری نمی‌تواند کلید را بخواند.
- [ ] `dev-release` با همان کلید امضا می‌کند: یا همان environment را به آن بدهید، یا یک کلید جدا برای بیلدهای توسعه.
