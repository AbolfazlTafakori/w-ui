---
description: "همهٔ متغیرهای محیطی که W-UI می‌خواند، همهٔ کلیدهای تنظیماتی که در دیتابیس نگه می‌دارد، پیش‌فرض‌ها و محدودیت‌هایشان، اینکه کدام برنده است و هر فایل کجاست."
---

# پیکربندی {#configuration}

این صفحه همهٔ چیزهایی را که W-UI را پیکربندی می‌کنند فهرست می‌کند: متغیرهای محیطی که هنگام شروع می‌خواند، تنظیماتی که در دیتابیسش نگه می‌دارد (همان‌هایی که صفحه‌های **تنظیمات** عوض می‌کنند)، پیش‌فرض‌ها و مقدارهای مجازشان، ترتیبی که بر هم غلبه می‌کنند، و فایل‌ها و پوشه‌هایی که پنل به کار می‌برد.

## دو جایی که پیکربندی زندگی می‌کند {#two-places-configuration-lives}

W-UI فایل پیکربندی‌ای ندارد که ویرایش کنید و هماهنگ نگه دارید. پیکربندی‌اش در دو جاست:

1. **متغیرهای محیطی.** متغیر محیطی مقداری نام‌دار است که هنگام شروع به برنامه داده می‌شود، مثل `WUI_LISTEN=0.0.0.0:2053`. W-UI فقط متغیرهایی را می‌خواند که نامشان با `WUI_` شروع می‌شود. نصاب آن‌ها را به‌صورت خط‌های `Environment=` در unit سیستم‌دی `/etc/systemd/system/wui.service` می‌نویسد؛ `/etc/wui/wui.env` بعد از unit خوانده می‌شود و بر آن مقدم است؛ `/etc/wui/db.env` دو متغیر دیتابیس را دارد و فقط root می‌تواند آن را بخواند. این‌ها تعیین می‌کنند پنل پیش از باز کردن دیتابیس چه لازم دارد: داده‌ها کجاست، کدام دیتابیس، چطور لاگ بنویسد.
1. **تنظیمات در دیتابیس.** هر چیزی که در صفحه‌های **تنظیمات** عوض می‌کنید به‌صورت یک ردیف در جدول `settings` ذخیره می‌شود ([دیتابیس](/fa/reference/database) را ببینید). بیشترشان زنده خوانده می‌شوند؛ جای شنود پنل یک بار هنگام شروع خوانده می‌شود.

## متغیرهای محیطی {#environment-variables}

| متغیر | پیش‌فرض | مقدار مجاز | معنی |
|---|---|---|---|
| `WUI_LISTEN` | `127.0.0.1:2096` | `host:port`، خالی نه | آدرسی که پنل روی آن سرویس می‌دهد. نصاب یک پورت آزاد تصادفی می‌گذارد. |
| `WUI_OWNER_LISTEN` | (خالی) | `host:port`، نه همان `WUI_LISTEN` | آدرس دوم فقط برای مالک (در نصب `--owner-port`؛ در تنظیمات هم **پورت مالک**). آن‌وقت `WUI_LISTEN` مال ادمین‌ها و نمایندگان است: صفحه‌های مالک آن‌جا `404` می‌دهند و مالک فقط این‌جا وارد می‌شود. هر پورت کوکی نشست و محدودیت ورود خودش را دارد. خالی: یک پورت برای همه. |
| `WUI_BASE_PATH` | `/` | یک بخش مسیر از حرف، رقم و `- _ . ~`؛ نه `api` | پیشوند مخفی آدرس که کل پنل روی آن جواب می‌دهد. `xyz`، `/xyz` و `/xyz/` همه یعنی `/xyz/`. هر مسیر بیرون از آن، حتی صفحهٔ ورود، `404` می‌دهد. |
| `WUI_TLS_CERT` / `WUI_TLS_KEY` | (خالی) | هر دو یا هیچ‌کدام؛ فایل‌های موجودی که جفت هم باشند | سرو HTTPS با این گواهی و کلید. هنگام شروع بررسی می‌شود: جفتی که جور نباشد پنل را با یک پیام متوقف می‌کند، به‌جای اینکه هر اتصالی شکست بخورد. |
| `WUI_TRUSTED_PROXIES` | `127.0.0.0/8`، `::1/128` | آدرس‌ها یا CIDRهای جداشده با ویرگول | ماشین‌هایی که اجازه دارند `X-Forwarded-For` و سرآیندهای forwarded دیگر را بگذارند. ردیفی که خوانده نشود در لاگ نوشته و رد می‌شود. |
| `WUI_DATA_DIR` | `./data` (نصاب: `/var/lib/wui`) | یک پوشه | دیتابیس SQLite و وضعیت پنل. |
| `WUI_DB_DRIVER` | `sqlite` | `sqlite`، `postgres` | موتور دیتابیس. |
| `WUI_DB_SOURCE` | `<data dir>/wui.db` برای SQLite | مسیر فایل، یا DSN پستگرس | جای دیتابیس. برای `postgres` الزامی است. همه‌جا با رمزِ جایگزین‌شده با `redacted` نشان داده می‌شود. |
| `WUI_BACKUP_DIR` | `<data dir>/backups` (نصاب: `/var/backups/wui`) | یک پوشه | جای بکاپ‌های زمان‌بندی‌شده. بیرون از پوشهٔ داده است، پس پاک کردن داده‌ها کپی‌ها را پاک نمی‌کند. |
| `WUI_COLLECT_INTERVAL` | `2s` | یک duration به سبک Go، دست‌کم `1s` | هر چند وقت مصرف خوانده و محدودیت‌ها ارزیابی شوند. دقت حجم به آن بستگی ندارد: کرنل محدودیت را بین تیک‌ها هم اعمال می‌کند. |
| `WUI_DEFAULT_LOCALE` | `en` | `en`، `fa`، `zh`، `ru`، `tr` | زبان رابط برای مدیران تازه. |
| `WUI_LOG_LEVEL` | `info` | `debug`، `info`، `warn`، `error` | اینکه پنل چقدر لاگ بنویسد. |
| `WUI_LOG_FORMAT` | `text` | `text`، `json` | قالب خط لاگ. |
| `WUI_PPROF` | (خالی، خاموش) | `host:port` | سرور پروفایل (pprof در Go) برای پیدا کردن نشتی یا گیر کردن. ورود نمی‌خواهد: فقط آدرس loopback مثل `127.0.0.1:6060` بدهید و بعد برش دارید. |
| `WUI_DEBUG` | (خالی) | فهرستی از بخش‌ها، `all`، یا `true`/`false` | پایین را ببینید. |
| `WUI_SIGNING_KEY` | (خالی) | مقداری که `wui keygen` چاپ کرده | فقط `wui sign` آن را می‌خواند، برای امضای بیلد ریلیز. پنل هیچ‌وقت نمی‌خواند. |

### `WUI_DEBUG` {#wui-debug}

`WUI_DEBUG` بسته به مقدارش دو معنی دارد:

- **فهرستی از بخش‌ها، جداشده با ویرگول**، یا `all`، خط‌های debug آن بخش‌ها را روشن می‌کند، هر چه `WUI_LOG_LEVEL` باشد. بخش‌ها `capacity` (واحدهای گرفته، داده و ردشده)، `traffic` (مصرف نوشته‌شده)، `cutoff` (مشتری‌های قطع‌شده و دلیلش)، `limit` (اتصال‌های شمرده و کنارگذاشته‌شده)، `nodes` (آنچه به نودها فرستاده شده و گفته‌اند) و `bot` (ربات‌های تلگرام و بله) هستند. مثال: `WUI_DEBUG=capacity,cutoff`. خاموش، هزینهٔ قابل‌اندازه‌گیری ندارد و هیچ خطی رمز، توکن، کلید یا لینک ندارد.
- **`true`**: لایهٔ دیتابیس هر دستور SQL را با مقدارهایش، کلیدها و توکن‌ها هم، لاگ می‌کند. فقط برای توسعه، هرگز روی سروری با مشتری واقعی.

### خطاهای هنگام شروع {#errors-at-start}

مقداری که پنل نتواند استفاده کند هنگام شروع آن را متوقف می‌کند، با خطی در `journalctl -u wui`، مثلاً `config: WUI_COLLECT_INTERVAL is 500ms, minimum is 1s`. همهٔ این پیام‌ها در [خطاها ← بالا آمدن پنل](/fa/reference/errors#starting-the-panel) هستند.

## کدام مقدار برنده است {#which-value-wins}

برای جای جواب دادن پنل (آدرس شنود، پورت، پورت مالک، مسیر پایه، گواهی، پراکسی‌های مورد اعتماد)، ترتیب این است:

1. آنچه صفحهٔ تنظیمات ذخیره کرده، از **تنظیمات ← عمومی**، `PUT /api/settings` یا `wui setting set`.
1. فایل `/etc/wui/wui.env`.
1. خط‌های `Environment=` در unit.
1. پیش‌فرض‌های بالا.

مقدار ذخیره‌شدهٔ خالی، مقدار محیط را دست نمی‌زند. پس پورتی که در پنل عوض شده بعد از نصب دوباره هم می‌ماند، و متغیرهای محیطی فقط چیزی است که نصب تازه با آن شروع می‌کند. این مقدارها در شروع بعدی اعمال می‌شوند: **راه‌اندازی مجدد** را در پنل بزنید (`POST /api/panel/restart`) یا `systemctl restart wui` را اجرا کنید. `wui setting show` نتیجه را چاپ می‌کند.

## تنظیمات پنل (جدول `settings`) {#panel-settings-settings-table}

هر ردیف یک `key` و یک `value` متنی است. ستون **JSON** نام فیلد در `GET` / `PUT /api/settings` است. مقدار ذخیره‌شده‌ای که خوانده نشود نادیده گرفته می‌شود، پس یک ردیف خراب هیچ‌وقت پنل را متوقف نمی‌کند.

### دسترسی و نمایش {#access-and-display}

| کلید | JSON | پیش‌فرض | محدودیت | معنی |
|---|---|---|---|---|
| `panel.listen` | `webListen` | (محیط) | یک آدرس IP | IP شنود. در شروع بعدی اعمال می‌شود. |
| `panel.domain` | `webDomain` | (خالی) | | دامنهٔ پنل. |
| `panel.port` | `webPort` | (محیط) | 0 تا 65535 | پورت پنل. در شروع بعدی اعمال می‌شود. |
| `panel.ownerPort` | `ownerPort` | 0 (هیچ) | 0 تا 65535، نه پورت پنل | پورتی فقط برای مالک. در شروع بعدی اعمال می‌شود. |
| `panel.basePath` | `webBasePath` | (محیط) | یک بخش، مثل `/panel/` | مسیر مخفی. در شروع بعدی اعمال می‌شود. |
| `panel.certFile` / `panel.keyFile` | `webCertFile` / `webKeyFile` | (محیط) | | جفت TLS. در شروع بعدی اعمال می‌شود. |
| `panel.trustedProxies` | `trustedProxyCIDRs` | (محیط) | آدرس‌ها یا CIDRها، با ویرگول | چه کسی می‌تواند سرآیندهای forwarded بگذارد. |
| `panel.sessionMinutes` | `sessionMaxAge` | 720 | 1 تا 525600 | مدت ماندن ورود، به دقیقه. `panel.sessionHours` واحد قدیمی است که یک بار برای انتقال خوانده می‌شود. |
| `panel.defaultLocale` | `defaultLocale` | `WUI_DEFAULT_LOCALE` | `en`، `fa` | زبان پیش‌فرض رابط. |
| `panel.outbound` | `panelOutbound` | (خالی: مستقیم) | تگ یک خروجی | خروجی‌ای که ترافیک خود پنل از آن می‌رود. |
| `panel.pageSize` | `pageSize` | 25 | 0 تا 1000؛ 0 همه را نشان می‌دهد | تعداد ردیف در هر صفحهٔ جدول. |
| `panel.timeLocation` | `timeLocation` | (خالی: منطقهٔ سرور) | منطقهٔ IANA، مثل `Asia/Tehran` | منطقهٔ زمانی‌ای که کارهای زمان‌بندی‌شده در آن اجرا می‌شوند. |
| `panel.datepicker` | `datepicker` | `gregorian` | `gregorian`، `jalalian` | تقویمی که تاریخ‌ها با آن نشان داده می‌شوند. |
| `panel.expireDiffDays` | `expireDiff` | 3 | 0 یا بیشتر | روزهای مانده‌ای که مشتری «رو به اتمام» حساب می‌شود. |
| `panel.trafficDiffGB` | `trafficDiff` | 1 | 0 یا بیشتر | GB مانده‌ای که مشتری «رو به اتمام» حساب می‌شود. |
| `panel.informEnable` / `panel.informURI` | `externalTrafficInformEnable` / `externalTrafficInformURI` | خاموش | URI با `http://` یا `https://` شروع شود | هر جمع‌آوری مصرف را به این آدرس POST کند. |

### پیش‌فرض‌های مشتری تازه {#defaults-for-new-customers}

| کلید | JSON | پیش‌فرض | محدودیت |
|---|---|---|---|
| `client.defaultQuotaBytes` | `defaultQuotaBytes` | 0 (نامحدود) | بایت |
| `client.defaultExpiryDays` | `defaultExpiryDays` | 0 (هرگز) | 0 تا 3650 |
| `client.defaultDeviceLimit` | `defaultDeviceLimit` | 1 | 1 تا 64 |
| `client.defaultRateBitsPerSec` | `defaultRateBitsPerSec` | 0 (بدون محدودیت سرعت) | بیت بر ثانیه |
| `client.defaultResetCycle` | `defaultResetCycle` | `none` | `none`، `daily`، `weekly`، `monthly` |
| `client.defaultInterfaceId` | `defaultInterfaceId` | 0 (هیچ) | شناسهٔ یک تونل |

### ربات تلگرام (`notify.*`) {#telegram-bot-notify}

| کلید | JSON | پیش‌فرض | معنی و محدودیت |
|---|---|---|---|
| `notify.enabled` | `notifyEnabled` | خاموش | وقتی روشن است شناسهٔ چت لازم دارد. |
| `notify.botToken` | `notifyBotToken` | | فقط نوشتنی: به‌صورت `********` برمی‌گردد؛ فرستادن `********` مقدار ذخیره‌شده را نگه می‌دارد. |
| `notify.chatId` | `notifyChatId` | | جایی که پیام‌ها می‌روند. |
| `notify.kinds` | `notifyKinds` | هیچ | نوع رویدادهایی که فرستاده شوند، جدا با ویرگول. |
| `notify.lang` | `notifyLang` | `en` | `en` یا `fa`. |
| `notify.apiServer` | `notifyAPIServer` | (مال خود تلگرام) | جایگزین `api.telegram.org`؛ با `http://` یا `https://` شروع می‌شود. |
| `notify.runTime` | `notifyRunTime` | `@daily` | زمان گزارش دوره‌ای: یک خط crontab، یا `@hourly`، `@daily`، `@weekly`، `@monthly`، `@every 30m`. |
| `notify.backup` / `notify.backupTime` | `notifyBackup` / `notifyBackupTime` | خاموش | دیتابیس را طبق این زمان‌بندی به چت بفرستد (همان شکل‌ها؛ زودتر از هر ۱۰ دقیقه نه؛ وقتی روشن است الزامی). |
| `notify.cpuThreshold` / `notify.memoryThreshold` / `notify.outboundDownThreshold` | `notifyCPUThreshold` / `notifyMemoryThreshold` / `notifyOutboundDownThreshold` | 80 / 80 / 50 | درصد، 0 تا 100. با ربات بله مشترک است. |
| `notify.backupLastAt` / `notify.backupLastSchedule` | | | ربات نگه می‌دارد: آخرین بکاپ خودکار کِی و با کدام زمان‌بندی رفت. |

### ربات بله (`bale.*`) {#bale-bot-bale}

بله پیام‌رسانی ایرانی است که API ربات آن با تلگرام یکی است. کلیدهایش همان کلیدهای تلگرام‌اند روی ربات و چت خودش: `bale.enabled` (`baleEnabled`، شناسهٔ چت لازم دارد)، `bale.botToken` (`baleBotToken`، فقط نوشتنی)، `bale.chatId` (`baleChatId`)، `bale.kinds` (`baleKinds`)، `bale.lang` (`baleLang`، پیش‌فرض `fa`)، `bale.runTime` (`baleRunTime`، پیش‌فرض `@daily`)، `bale.backup` / `bale.backupTime` (`baleBackup` / `baleBackupTime`، پیش‌فرض `@daily`) و `bale.backupLastAt` / `bale.backupLastSchedule` که ربات نگه می‌دارد.

### ایمیل (`mail.*`) {#email-mail}

| کلید | JSON | پیش‌فرض | محدودیت |
|---|---|---|---|
| `mail.enabled` | `mailEnabled` | خاموش | وقتی روشن است: سرور، آدرس فرستنده (یا نام کاربری) و گیرنده الزامی‌اند. |
| `mail.host` / `mail.port` | `mailHost` / `mailPort` | / 587 | پورت 0 تا 65535 |
| `mail.username` / `mail.password` | `mailUsername` / `mailPassword` | | رمز فقط نوشتنی است، مثل توکن ربات |
| `mail.from` / `mail.fromName` / `mail.to` | `mailFrom` / `mailFromName` / `mailTo` | | |
| `mail.encryption` | `mailEncryption` | `starttls` | `starttls`، `tls`، `none` |
| `mail.kinds` | `mailKinds` | هیچ | رویدادهایی که ایمیل شوند |

### بکاپ‌ها {#backups}

| کلید | JSON | پیش‌فرض | محدودیت |
|---|---|---|---|
| `backup.everyHours` | `backupEveryHours` | 24 | 0 تا 720؛ 0 یعنی خاموش |
| `backup.keep` | `backupKeep` | 7 | 0 تا 365 |

رمز بکاپ یک تنظیم نیست: فایل `backup.password` در `/var/lib/wui/keys/` است، هرگز در دیتابیس یا بکاپ. با `PUT /api/backups/password` بگذاریدش (دست‌کم 10 نویسه).

### سرویس سابسکریپشن (`sub.*`) {#subscription-service-sub}

در صفحهٔ تنظیمات **سابسکریپشن** یا `PUT /api/subscription` تنظیم می‌شود.

| کلید | JSON | معنی |
|---|---|---|
| `sub.enabled` | `enabled` | لینک مشتری‌ها سرو شود. |
| `sub.path` | `path` | جای جواب دادن سرویس، پیش‌فرض `/subscribe/`. از درخواست بعدی اعمال می‌شود. |
| `sub.host` | `host` | میزبانی که در هر لینک می‌آید؛ خالی یعنی آدرسی که پنل با آن باز شده. |
| `sub.title` | `title` | نام پروفایلی که برنامه‌ها نشان می‌دهند. |
| `sub.updateHours` | `updateHours` | به برنامه‌ها گفته می‌شود هر چند وقت دوباره بگیرند. |
| `sub.reverseProxyUri` | `reverseProxyUri` | پیشوند عمومی وقتی پراکسی‌ای جلو است. |
| `sub.listen` / `sub.port` / `sub.certFile` / `sub.keyFile` | `listen` / `port` / `certFile` / `keyFile` | شنوندهٔ جداگانهٔ خودش (پورت 0: پورت پنل). در شروع اعمال می‌شود. |
| `sub.encode` | `encode` | سابسکریپشن متنی به‌صورت base64 برگردد. |
| `sub.supportUrl` / `sub.profileUrl` / `sub.announce` | `supportUrl` / `profileUrl` / `announce` | در برنامهٔ مشتری نشان داده می‌شود. |
| `sub.template` | `template` | ظاهر صفحهٔ مشتری در مرورگر. |
| `sub.former` | `former` | تا 5 آدرس قبلی که هنوز جواب داده می‌شوند تا لینک‌های قدیمی کار کنند. |

### مسیریابی (`routing.*`) {#routing-routing}

در صفحهٔ **مسیریابی** یا `PUT /api/routing` تنظیم می‌شود: `routing.blockBitTorrent`، `routing.blockIps`، `routing.blockDomains`، `routing.blockPorts`، `routing.directIps`، `routing.directDomains`، `routing.defaultOutbound`، `routing.ipv4Domains`، `routing.failClosed`، `routing.splitMode`، `routing.splitList`، `routing.splitOutbound`. [مسیریابی](/fa/panel/routing) را ببینید.

### آنچه خود پنل نگه می‌دارد {#kept-by-the-panel-itself}

این‌ها را پنل می‌نویسد، نه یک فرم. ویرایششان نکنید.

| کلید | چه چیزی را نگه می‌دارد |
|---|---|
| `engine.settings` | تنظیمات موتور در یک سند JSON (`GET` / `PUT /api/engine`). |
| `provider.warp`، `provider.nord`، `provider.pia` | دستگاه WARP و حساب‌های NordVPN و PIA. |
| `nodes.mtls_ca_cert`، `nodes.mtls_ca_key`، `nodes.mtls_client_cert`، `nodes.mtls_client_key` | مرجع نود و گواهی کلاینت این پنل. |
| `nodes.mtls_trust_ca` | مرجعی که پنل مدیر باید ارائه کند (`POST /api/nodes/mtls/trust`). |
| `nodes.panelTag` | تگ این پنل روی نودهای 3x-ui و Pasarguard. |
| `sharing.historyImport` | اینکه لاگ سرور به سابقهٔ اشتراک‌گذاری خوانده شده. |
| `usage.files_since` | زمان شروع شمارش مصرف به‌ازای فایل. |

`auth.jwt_secret` بازنشسته شده: از 3.0 کلید نشست فایل `/var/lib/wui/keys/session.key` است و این ردیف هنگام شروع پاک می‌شود.

## مسیرها {#paths}

| مسیر | چیست |
|---|---|
| `/usr/local/bin/wui` | خود پنل. |
| `/usr/local/bin/w-ui` | منو. |
| `/etc/systemd/system/wui.service` | unit پنل. `wui-l2tp`، `wui-firewall` و `wui-update` سرویس‌های کمکی با دسترسی root در کنار آن‌اند. |
| `/etc/wui/` | `wui.env`، `db.env`، `certs/`، `install-result.env`. |
| `/var/lib/wui/` | `wui.db`، `keys/`، `openvpn/`، `l2tp/`، `geoip/`، `hops/`، `history.gob`. |
| `/var/lib/wui/keys/` | کلید امضای نشست‌ها و رمز بکاپ. هیچ‌وقت در آرشیو نمی‌رود و با بازگردانی عوض نمی‌شود. |
| `/var/backups/wui/` | بکاپ‌های زمان‌بندی‌شده. |
| `/var/log/wui/` | لاگ مسدودسازی‌های fail2ban. |
| `/root/.acme.sh/` | acme.sh و وضعیت تمدید آن. |

## گام‌به‌گام: بردن پنل روی پورت دیگر {#walkthrough-move-the-panel-to-another-port}

1. **تنظیمات ← عمومی** را باز کنید، پورت را بگذارید و ذخیره کنید. یا روی سرور: `wui setting set --port 2087`.
1. پنل را دوباره راه بیندازید: دکمهٔ **راه‌اندازی مجدد**، یا `systemctl restart wui`.
1. آدرس تازه را باز کنید. `wui setting show` آن را با `listen`، `port` و `basePath` چاپ می‌کند.
1. اگر فایروالی روشن است، اول پورت تازه را باز کنید: `w-ui` ← 23.
