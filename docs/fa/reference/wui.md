---
description: "باینری wui: بدون آرگومان خود پنل است؛ با زیردستور، یک ابزار. همهٔ زیردستورها و فلگ‌ها، آنچه هر کدام چاپ می‌کند و سیگنال‌هایی که جواب می‌دهد."
---

# باینری `wui` {#the-wui-binary}

این صفحه خود برنامهٔ `wui` را مستند می‌کند: اجرای پنل، همهٔ زیردستورها و فلگ‌ها، آنچه هر کدام چاپ می‌کند و چه وقت شکست می‌خورد، زیردستورهایی که systemd برای شما اجرا می‌کند، و سیگنال‌هایی که پنلِ در حال اجرا جواب می‌دهد.

## چیست {#what-it-is}

`wui` یک فایل است، `/usr/local/bin/wui`: یک باینری ایستا با رابط وب تعبیه‌شده، بدون نیاز به کتابخانهٔ دیگر. بدون آرگومان، خود پنل **است**. با زیردستور، ابزاری است که منوی `w-ui`، نصاب و شما از ترمینال به کار می‌برید.

::: tip زیردستور روی کدام پنل کار می‌کند
`setting`، `admin`، `token` و `backup` روی پنل نصب‌شدهٔ همین سرور کار می‌کنند: جای دیتابیسش را از سرویس آن، `wui.service`، می‌خوانند. با root اجرایشان کنید. برای پنلی دیگر، محیط `WUI_*` آن را تنظیم کنید ([پیکربندی](/fa/reference/configuration) را ببینید):
```bash
set -a; . /etc/wui/wui.env 2>/dev/null; . /etc/wui/db.env; set +a
WUI_DATA_DIR=/var/lib/wui wui setting show
```
منوی `w-ui` همین کارها را انجام می‌دهد. تا نسخهٔ 3.4.4 زیردستوری که بدون آن محیط اجرا می‌شد یک دیتابیس خالی در `./data` می‌ساخت و روی همان اعلام موفقیت می‌کرد. اجرای `wui` تنها وقتی سرویس روشن است پنل دومی را شروع می‌کند که خودداری می‌کند: `another W-UI panel is already running here`.
:::

## همهٔ زیردستورها {#every-subcommand}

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

پیکربندی‌ای را که پنل واقعاً با آن اجرا می‌شود چاپ می‌کند: محیط، با مقدارهای ذخیره‌شدهٔ صفحهٔ تنظیمات روی آن، همان‌طور که خود پنل هنگام شروع می‌کند. هر خط یک `name: value` است که اسکریپت `w-ui` می‌خواند:

| خط | معنی |
|---|---|
| `listen`، `listenIP`، `port` | آدرسی که پنل روی آن جواب می‌دهد. |
| `basePath` | مسیر مخفی. |
| `scheme`، `cert`، `key` | `http` یا `https` و فایل‌های گواهی. |
| `subEnabled`، `subPort`، `subPath` | سرویس سابسکریپشن. |
| `dataDir`، `dbDriver`، `dbSource` | داده‌ها و دیتابیس (رمز به‌صورت `redacted`). |
| `collectInterval`، `defaultLocale`، `logLevel`، `logFormat` | از محیط. |
| `admin` | نام کاربری اولین مدیر، یا `(none)`. |
| `interfaces`، `clients`، `activeClients`، `accounts` | تعدادها. |

`--json` یک شیء JSON با کلیدهای `listen`، `dataDir`، `dbDriver`، `dbSource`، `collectInterval`، `defaultLocale`، `logLevel`، `logFormat`، `scheme`، `tls`، `tlsCert`، `tlsKey`، `basePath`، `subEnabled`، `subPort`، `subPath`، `admin`، `interfaces`، `clients`، `accounts`، `activeClients` چاپ می‌کند.

## `setting set` {#setting-set}

همان مقدارهای **تنظیمات ← عمومی** و تنظیمات سابسکریپشن را بدون مرورگر ذخیره می‌کند. بر محیط غلبه می‌کنند و در شروع بعدی اعمال می‌شوند.

| فلگ | معنی |
|---|---|
| `--listen ADDR` | آدرسی که به آن متصل شود (`0.0.0.0` برای همهٔ آدرس‌ها). |
| `--port N` | پورت. |
| `--base-path PATH` | مسیر مخفی پنل. |
| `--cert FILE` | گواهی برای سرو TLS. |
| `--key FILE` | کلید خصوصی‌اش. |
| `--no-tls` | گواهی را فراموش کن و HTTP ساده سرو کن. |
| `--sub-enable` | لینک سابسکریپشن مشتری‌ها سرو شود. |
| `--sub-disable` | سرو نشود. |
| `--sub-port N` | پورت جداگانهٔ سرویس سابسکریپشن (`0`: پورت پنل). |
| `--sub-listen ADDR` | آدرسی که به آن متصل می‌شود (پیش‌فرض: همه). |
| `--sub-cert FILE` | گواهی آن پورت (پیش‌فرض: مال پنل). |
| `--sub-key FILE` | کلید خصوصی‌اش. |

جواب می‌دهد پنل کجا خواهد بود، مثلاً `saved; from the next start the panel answers at https://vpn.example.com:2053/k3x9/`، و برای سرویس سابسکریپشن `saved; the subscription service is off` یا جایی که سرو می‌شود. بعد `systemctl restart wui` را اجرا کنید.

## `setting reset` {#setting-reset}

همهٔ تنظیمات پنل (پورت، مسیر، گواهی، مدت نشست، پیش‌فرض‌ها) را فراموش می‌کند و مدیر و همهٔ مشتری‌ها را نگه می‌دارد. `reset N panel settings; the environment's values apply from the next start` را چاپ می‌کند. گزینهٔ 9 منوی `w-ui` همین را اجرا می‌کند.

## `admin reset` {#admin-reset}

ورود مدیر را بازنشانی می‌کند، یا اگر مدیری نیست یکی می‌سازد.

| فلگ | معنی |
|---|---|
| `--username NAME` | نام مدیر (پیش‌فرض: همان فعلی). |
| `--password PASS` | رمز تازه، دست‌کم 8 نویسه (پیش‌فرض: یکی ساخته و چاپ می‌شود). |
| `--password-stdin` | رمز از ورودی استاندارد خوانده شود تا در فهرست فرایندها دیده نشود. همراه `--password` نه. |
| `--reset-two-factor` | راز ورود دومرحله‌ای هم فراموش شود تا حساب فقط با رمز وارد شود. |
| `--quiet` | در صورت موفقیت چیزی چاپ نشود. |

`username: …` و `password: …` را چاپ می‌کند، و وقتی رمز را ساخته `note: this password was generated and is shown once`. خطاها: `admin reset: use --password or --password-stdin, not both`، `admin reset: --password-stdin was given nothing to read`، `admin reset: password must be at least 8 characters`.

```bash
echo 'a-long-new-password' | wui admin reset --password-stdin --reset-two-factor
```

## `token issue` {#token-issue}

```
wui token issue --name NAME [--quiet]
```

یک توکن API مالک (`wui_…`) برای خودکارسازی می‌سازد: `token "NAME" issued; it is shown once:`، خود توکن و روش فرستادنش (`Authorization: Bearer <token>`). `--quiet` فقط توکن را چاپ می‌کند. بدون `issue`: `token: want "issue --name NAME"`. [API](/fa/reference/api) را ببینید.

## `backup` {#backup}

| زیردستور | کار |
|---|---|
| `create [--dir DIR]` | همان آرشیوی را می‌نویسد که زمان‌بند پنل می‌نویسد و مسیرش را چاپ می‌کند: snapshot دیتابیس SQLite اگر باشد، فایل‌های سرور، و dump قابل‌حمل دیتابیس؛ پس روی پنلی با هر کدام از دو موتور و روی W-UI جدیدتر بازگردانی می‌شود. اگر رمز بکاپ تنظیم شده باشد مهر می‌شود. پوشهٔ پیش‌فرض: `WUI_BACKUP_DIR`. |
| `list [--dir DIR]` | هر آرشیو یک خط: نام، اندازه به بایت و زمان گرفتنش. |
| `check FILE` | آرشیو را بدون بازگردانی کامل می‌خواند: سالم بودن کل آن و جور بودن نسخهٔ دیتابیسش با checksum هر جدول. `ok: …` با تعداد جدول‌ها و ردیف‌ها چاپ می‌کند. |
| `restore FILE [--move-addresses]` | آرشیو را در پوشهٔ بکاپ کپی و بررسی می‌کند، از داده‌های فعلی کنارش کپی نگه می‌دارد و آماده‌اش می‌کند؛ شروع بعدی اعمالش می‌کند. `staged N files from …; the current data is kept at …` و `restart the panel to apply it: systemctl restart wui` را چاپ می‌کند. |

بازگردانی به‌طور پیش‌فرض آدرس‌های خود این سرور (اندپوینت تونل‌ها) را بر مال آرشیو مقدم می‌داند، چون دلیل معمول بازگردانی رفتن ماشین قدیمی است. `--move-addresses` مال آرشیو را هم می‌گیرد، برای کپی کردن یک ماشین روی دیگری. راه رسیدن به خود پنل در هر دو حالت حفظ می‌شود. فایل می‌تواند قبل یا بعد از فلگ‌ها بیاید. [بکاپ و بازگردانی](/fa/operations/backup-restore) را ببینید.

## امضای ریلیز {#release-signing}

این سه برای ساختن و بررسی ریلیزها هستند؛ اپراتور به‌ندرت لازمشان دارد.

| دستور | کار |
|---|---|
| `wui keygen` | جفت‌کلید Ed25519 تازه چاپ می‌کند: نیمهٔ عمومی برای ساختن ریلیز (`-ldflags "-X github.com/abolfazl/w-ui/internal/update.PublicKey=…"`) و نیمهٔ خصوصی به شکل `WUI_SIGNING_KEY=…`. چیزی ذخیره نمی‌شود. |
| `wui sign <binary>` | بیلد را با `WUI_SIGNING_KEY` امضا می‌کند و `<binary>.sig` را می‌نویسد. |
| `wui verify <binary> <sig>` | بیلد را با کلیدی که این پنل با آن ساخته شده بررسی می‌کند. اگر امضا شده باشد `signature ok` چاپ و با 0 خارج می‌شود. |

پنل فقط به‌روزرسانی‌ای را نصب می‌کند که امضایش با کلید تعبیه‌شده در خودش بخواند؛ [به‌روزرسانی](/fa/guide/update) را ببینید.

## اجرا توسط systemd {#run-by-systemd}

این‌ها را دستی اجرا نمی‌کنید.

| دستور | اجراکننده | کار |
|---|---|---|
| `wui apply-update DATA_DIR` | `wui-update.service`، با root | به‌روزرسانی‌ای را که پنل در `DATA_DIR/update` دانلود کرده نصب و دوباره راه می‌اندازد. |
| `wui l2tp-agent DATA_DIR` | `wui-l2tp.service`، با root، تا چنین تونلی هست | تونل‌های L2TP/IPsec، PPTP، IKEv2 و OpenConnect را که پنل در `DATA_DIR/l2tp` توصیف کرده اجرا می‌کند. [اعمال محدودیت چطور کار می‌کند](/fa/reference/how-it-works) را ببینید. |
| `wui pptpd CONF` | عامل | سرور PPTP خود W-UI، با پیکربندی یک تونل. |
| `wui xray-agent DATA_DIR` | `wui-xray-agent.service`، با root، تا اینباند Xray هست | پیکربندی xray را از `DATA_DIR/xray` می‌نویسد و آن را به‌صورت `wui-xray.service` اجرا می‌کند. |
| `wui singbox-agent DATA_DIR` | `wui-singbox-agent.service`، با root، تا اینباند sing-box هست | همان برای `DATA_DIR/singbox` و `wui-singbox.service`. |
| `wui masque-agent DATA_DIR` | `wui-masque.service`، با root، تا اینباند MASQUE هست | خود سرور MASQUE است، از `DATA_DIR/masque`. |
| `wui firewall-sync DATA_DIR` | `wui-firewall.service`، با root | پورت تونل‌ها را از ufw یا firewalld عبور می‌دهد، اگر یکی روشن باشد. |

## سیگنال‌ها {#signals}

| سیگنال | اثر |
|---|---|
| `SIGHUP` (`systemctl reload wui`) | همهٔ تونل‌ها را بدون توقف پنل از پیکربندی ذخیره‌شده دوباره راه می‌اندازد. |
| `SIGTERM` / `SIGINT` (`systemctl stop wui`) | پنل را متوقف می‌کند و تونل‌ها را روشن می‌گذارد. |
