---
description: "نصب W-UI با یک دستور: سیستم‌عامل‌های پشتیبانی‌شده، همهٔ سؤال‌های نصاب و معنای هر پاسخ، همهٔ پرچم‌ها و متغیرهای محیطی، آنچه نصب می‌شود، و رفع مشکلات."
---

# نصب {#install}

این صفحه شما را از یک سرور تازه به پنلی در حال اجرا می‌رساند: سرور چه لازم دارد، دستوری که W-UI را نصب می‌کند، همهٔ سؤال‌های نصاب و معنای هر پاسخ، پرچم‌ها و متغیرهای محیطی برای نصب بدون سؤال، هر چه نصاب روی سرور می‌گذارد، و راه رفع مشکلاتی که ممکن است پیش بیاید. اگر تا حالا با سرور کار نکرده‌اید، صفحه را از اول تا آخر بخوانید؛ اگر کرده‌اید، جدول‌ها مرجع شما هستند.

## پیش از شروع {#before-you-start}

چند واژه که در این صفحه می‌آید:

- **سرور** (یا VPS): رایانه‌ای در دیتاسنتر که اجاره می‌کنید و از راه شبکه در اختیار دارید. فرمان‌ها را از راه **SSH**، یک ترمینال امن از راه دور، روی آن می‌نویسید.
- **root**: حساب مدیر در سرور لینوکسی. نصاب باید با root اجرا شود.
- **پورت**: دری شماره‌دار روی سرور. هر برنامه‌ای که منتظر اتصال است پورت خودش را دارد، مثلاً 443 برای HTTPS.
- **تونل**: اتصال رمزشدهٔ میان دستگاه مشتری و سرور شما. WireGuard، OpenVPN و بقیه انواع تونل‌اند.
- **سرتیفیکیت** (TLS/SSL): چیزی که مرورگر با آن پنل را با `https://` و نشان قفل باز می‌کند تا رمز عبور شما در مسیر رمزشده برود.

## سرور چه لازم دارد {#what-the-server-needs}

| | |
|---|---|
| سیستم‌عامل | اوبونتو 22.04، 24.04 یا 26.04؛ دبیان 12 یا 13؛ AlmaLinux 9؛ Rocky Linux 9؛ Fedora 41. نصب تمیز روی همهٔ این‌ها در CI هر ریلیز آزموده می‌شود. |
| سیستم‌های دیگر | نصاب فایل `/etc/os-release` را می‌خواند. اوبونتو و دبیان و هر سیستمی که خود را شبیه آن‌ها معرفی کند، خانوادهٔ دبیان (apt) حساب می‌شوند؛ Fedora، RHEL، CentOS، AlmaLinux، Rocky، Oracle Linux و مشابه‌هایشان خانوادهٔ RHEL (dnf). هر چیز دیگر با `unsupported distribution` متوقف می‌شود. |
| معماری | x86-64 (`amd64`) یا arm64 (`aarch64`). غیر از این‌ها با `unsupported architecture` متوقف می‌شود. |
| کرنل | کرنلی با `nft_quota` برای محدودیت حجم دقیق و زمان‌بند HTB برای محدودیت سرعت. کرنل استاندارد اوبونتو، دبیان و بیشتر VPSها هر دو را دارند؛ نصاب آن‌ها را می‌آزماید و نتیجه را می‌گوید. |
| سیستم init | systemd. بدون آن (در برخی کانتینرها) نصب تمام می‌شود، اما فایل سرویس نوشته و اجرا نمی‌شود و نصاب می‌گوید پنل را چطور دستی اجرا کنید. |
| دسترسی | root، و دسترسی خروجی به GitHub و مخزن‌های بستهٔ توزیع |
| پورت‌ها | پورت پنل (TCP)، پورت سابسکریپشن (TCP)، یک پورت برای هر تونلی که بعداً می‌سازید، و TCP 80 در دسترس از اینترنت اگر سرتیفیکیت رایگان Let's Encrypt می‌خواهید |

::: tip
از سرور تازه استفاده کنید. W-UI مؤدبانه کنار برنامه‌های دیگر کار می‌کند (هیچ‌وقت پورت برنامهٔ دیگری را نمی‌گیرد و به سرویس‌ها و نقش‌های PostgreSQL پروژه‌های دیگر دست نمی‌زند)، اما سرور تمیز چیزی برای برخورد ندارد.
:::

## اجرای نصاب {#run-the-installer}

1. با SSH و حساب root (یا کاربری که `sudo` دارد) به سرور وصل شوید.
2. این را اجرا کنید:

   ```bash
   bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh)
   ```

   root نیستید؟ اول `sudo -i` بزنید، یا `curl -fsSL https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh | sudo bash`. در هر دو حالت سؤال‌ها در ترمینال شما می‌آیند.
3. به سؤال‌ها (پایین‌تر) جواب دهید. همه **اول کار** پرسیده می‌شوند، پیش از هر دانلودی؛ بعد از آخرین پاسخ می‌توانید آن را به حال خود بگذارید. نصب کامل چند دقیقه طول می‌کشد و ساختن AmneziaWG ممکن است چند دقیقهٔ دیگر اضافه کند.
4. وقتی تمام شد، خلاصهٔ پایانی را جای امنی نگه دارید. ببینید [پس از نصب](/fa/guide/after-install).

برای دیدن پرچم‌ها بدون نصب، اسکریپت را با `--help` اجرا کنید.

## سؤال اول: دستی یا خودکار {#first-question-manual-or-automatic}

```
How do you want to install?
  1) Manual     — you choose the port, the URL path, the administrator, the database,
                  the certificate and what is installed
  2) Automatic  — three questions (database, domain, certificate); everything else is
                  chosen and set up for you, and shown at the end (default)
▸ Choose [2]:
```

با **Enter** نصب خودکار انتخاب می‌شود. `--auto` یا `--manual` (یا `WUI_INSTALL_MODE=auto|manual`) از پیش به این سؤال جواب می‌دهد.

### نصب خودکار {#automatic-install}

سه سؤال می‌پرسد و بقیه را خودش تصمیم می‌گیرد.

1. **پایگاه داده.** SQLite یا PostgreSQL (ببینید [سؤال پایگاه داده](#the-database)). پیش‌فرض: SQLite.
2. **دامنه.** اگر دامنه‌ای دارید که رکورد `A` آن در DNS به این سرور اشاره می‌کند، آن را بنویسید تا پنل برایش سرتیفیکیت Let's Encrypt بگیرد (۹۰ روزه، با تمدید خودکار). نصاب رکورد را همان لحظه بررسی می‌کند. اگر هنوز به این سرور اشاره نکند، می‌گوید (`<domain> does not point at this server (<address>) yet`) و می‌پرسد **Use it anyway?** (پیش‌فرض: نه). اگر دامنه ندارید، خالی بگذارید.
3. **بدون دامنه:** *Get a free SSL certificate for this server's IP address? (recommended; 6 days, renews itself)* پیش‌فرض: بله. اگر آدرس عمومی سرور پیدا نشود یا «نه» بگویید، پنل تا وقتی از منو (`w-ui` ← 20) سرتیفیکیت بگیرید روی HTTP ساده کار می‌کند.

بقیه همان‌طور انتخاب می‌شود که اگر در نصب دستی همه‌جا Enter بزنید: پورت آزاد تصادفی برای پنل، پورت آزاد تصادفی برای سابسکریپشن، مسیر URL تصادفی ۱۸ نویسه‌ای، نام مدیر ۱۰ نویسه‌ای ساختگی با رمز ۱۶ نویسه‌ای ساختگی، و همهٔ پروتکل‌ها. نصاب سپس نشان می‌دهد چه می‌خواهد بکند (پورت‌ها، پایگاه داده، مدیر، آدرس، پروتکل‌ها) و بی‌آنکه چیز دیگری بپرسد اجرا می‌شود.

اگر سرتیفیکیت صادر نشود، نصب خودکار به‌جای پرسیدن از آن می‌گذرد. مثلاً اگر برنامهٔ دیگری روی سرور پورت 80 را گرفته باشد، به آن دست نمی‌زند و پنل روی HTTP ساده بالا می‌آید.

### نصب دستی {#manual-install}

همه‌چیز را به این ترتیب می‌پرسد، بعد پاسخ‌ها را برایتان می‌خواند و می‌پرسد **Start the install with these?** (پیش‌فرض: بله). با `n` نصاب با `cancelled — nothing was changed` متوقف می‌شود.

| # | سؤال | پیش‌فرض (Enter) | معنا |
|---|------|-----------------|------|
| 1 | *Choose the panel port yourself?* | نه: پورت آزاد تصادفی بین 1024 تا 62000 | پورتی که پنل را با آن باز می‌کنید. اگر «بله» بگویید، عددی از 1 تا 65535 بنویسید؛ پورتی که برنامهٔ دیگری رویش گوش می‌دهد با `port N is already served by <program> — pick another` رد می‌شود. Enter در همان جا هم پورت تصادفی می‌دهد. |
| 2 | *Choose the subscription port yourself?* | نه: پورت آزاد تصادفی | پورتی که در لینک‌های سابسکریپشن مشتری‌ها می‌آید. نمی‌تواند همان پورت پنل باشد. |
| 3 | *Choose the panel's URL path yourself?* | نه: مسیر تصادفی ۱۸ نویسه‌ای | مسیر مخفی پنل، مثل `/aBcDeFgHiJkLmNoPqR/`. هر نشانی بیرون از آن 404 می‌دهد، حتی صفحهٔ ورود. یک بخش از حروف، رقم و `- _ . ~`؛ اسلش‌های دو طرف حذف می‌شوند، `api` پذیرفته نمی‌شود، و خالی یعنی بدون مسیر (نصاب هشدار می‌دهد که آن‌وقت هر کسی پنل را پیدا می‌کند). |
| 4 | *Choose the administrator name and password yourself?* | نه: هر دو ساخته می‌شوند | اگر «بله»: *Administrator username* (پیش‌فرض `admin`) و رمزی که بی‌نمایش تایپ می‌شود، دست‌کم ۸ نویسه، دو بار. رمز خالی یعنی رمز ساختگی. |
| 5 | پایگاه داده | SQLite | [پایین‌تر](#the-database) را ببینید. |
| 6 | سرتیفیکیت | 2 (آدرس IP) | [پایین‌تر](#the-certificate) را ببینید. |
| 7 | *Install every protocol?* | بله | [پایین‌تر](#the-protocols) را ببینید. |

اگر در همهٔ سؤال‌ها Enter بزنید، هیچ‌چیزِ نتیجه قابل حدس نیست: پورت تصادفی، مسیر تصادفی، مدیر تصادفی، رمز ساختگی، و سرتیفیکیت برای آدرس خود سرور.

::: tip چرا تصادفی؟
پنلی روی پورت آشنا با نامی آشنا مثل `admin` اولین چیزی است که اسکنرها امتحان می‌کنند. مقدار تصادفی هزینه‌ای ندارد: نصاب همه را در پایان چاپ می‌کند و `w-ui settings` دوباره نشانشان می‌دهد.
:::

### پایگاه داده {#the-database}

```
Database
  1) SQLite      — one file, nothing to install; fine up to a few thousand customers (default)
  2) PostgreSQL  — for a large number of customers; installed and configured here
```

- **SQLite** همه‌چیز را در یک فایل، `/var/lib/wui/wui.db`، نگه می‌دارد و چیز دیگری نصب نمی‌کند. مگر اینکه چندین هزار مشتری در پیش داشته باشید، همین را انتخاب کنید.
- **PostgreSQL** یک سرور پایگاه داده است. نصاب آن را از توزیع شما نصب می‌کند (`postgresql` در دبیان/اوبونتو، `postgresql-server` در خانوادهٔ RHEL)، نقش `wui` و پایگاه دادهٔ `wui` را با رمز ساختگی ۳۲ نویسه‌ای می‌سازد و رشتهٔ اتصال را در `/etc/wui/db.env` (حالت 600) نگه می‌دارد. به `pg_hba.conf` خطوطی اضافه می‌کند که نقش `wui` را فقط از 127.0.0.1 و فقط به پایگاه دادهٔ خودش راه می‌دهد؛ هیچ خط، نقش یا پایگاه دادهٔ دیگری روی سرور تغییر نمی‌کند.

در این انتخاب گیر نمی‌افتید: پشتیبان هر کدام در دیگری بازگردانی می‌شود و منو (`w-ui` ← 25) میان آن دو مهاجرت می‌دهد. ببینید [پشتیبان‌گیری و بازگردانی](/fa/operations/backup-restore).

### سرتیفیکیت {#the-certificate}

```
SSL Certificate Setup (RECOMMENDED)
  1) Let's Encrypt for Domain (90-day validity, auto-renews)
  2) Let's Encrypt for IP Address (6-day validity, auto-renews)
  3) Custom SSL Certificate (path to existing files)
  4) Skip SSL (advanced — behind reverse proxy / SSH tunnel only)
Note: options 1 & 2 need port 80 reachable from the internet.
Note: option 4 serves the panel over plain HTTP.
▸ Choose [2]:
```

| گزینه | سؤال‌های بعدی | نتیجه |
|-------|---------------|-------|
| **1** دامنه | *Domain pointing at this server* (خالی: بدون سرتیفیکیت، HTTP ساده)، سپس *Email for expiry notices (optional)* | سرتیفیکیت ۹۰ روزهٔ Let's Encrypt برای دامنه. اگر دامنه به این سرور اشاره نکند، می‌پرسد **Try anyway?** (پیش‌فرض: نه). |
| **2** آدرس IP | *Is `<address>` the correct incoming public IPv4 address for this server?* (پیش‌فرض: بله؛ وگرنه خودتان بنویسید)، سپس *IPv6 address to include (blank to skip)* | سرتیفیکیت ۶ روزهٔ Let's Encrypt برای آدرس، با تمدید خودکار. دامنه لازم نیست. |
| **3** سفارشی | *Domain the certificate was issued for* (خالی: آدرس)، *Path to the certificate* (fullchain با پسوند `.crt` یا `.pem`)، *Path to the private key* | فایل‌های خودتان در همان جا به کار می‌روند. اگر حساب پنل، `wui`، نتواند آن‌ها را بخواند (کلید زیر `/etc/letsencrypt/live` فقط مال root است)، در `/etc/wui/certs/panel.crt` و `panel.key` کپی می‌شوند و پس از هر تمدید باید دوباره کپی‌شان کنید. |
| **4** رد کردن | *Bind the panel to 127.0.0.1 only?* (پیش‌فرض: نه) | HTTP ساده. رمز شما بی‌رمزنگاری می‌رود، مگر اینکه پراکسی معکوس یا تونل SSH جلوی پنل باشد. اگر یکی از این دو را دارید، «بله» بگویید. |

هر کدام را انتخاب کنید، پنل روی یک پورت جواب می‌دهد، هم با آدرس و هم با دامنه. جزئیات، تمدید و تغییرهای بعدی: [سرتیفیکیت‌ها](/fa/guide/certificates).

اگر هنگام گرفتن سرتیفیکیت پورت 80 گرفته باشد، نصب دستی می‌پرسد *Another port for the ACME listener (forward external 80 to it; blank to give up)*. Let's Encrypt همیشه به پورت 80 وصل می‌شود، پس باید پورت 80 بیرونی را به پورتی که می‌نویسید فوروارد کنید. پاسخ خالی یعنی بدون سرتیفیکیت.

### پروتکل‌ها {#the-protocols}

```
Protocols
  WireGuard always; besides it OpenVPN, AmneziaWG, L2TP/IPsec, IKEv2, PPTP,
  OpenConnect, and xray with sing-box for the proxy protocols. Each stays off
  until a tunnel uses it.
▸ Install every protocol? [Y/n]:
```

با `n` هر کدام جداگانه پرسیده می‌شود (پیش‌فرض همه: بله): **OpenVPN?**، **AmneziaWG (obfuscated WireGuard; builds a kernel module)?**، **L2TP/IPsec?**، **IKEv2?**، **PPTP?**، **OpenConnect (Cisco AnyConnect compatible)?**، **xray and sing-box (proxy outbounds: VLESS, VMess, Trojan, Shadowsocks...)?** جواب «نه» یعنی [اینباندهای پراکسی](/fa/panel/proxies) مربوط به Xray و Sing-box هم برنامه‌شان را ندارند.

پروتکلی که کنار بگذارید از دست نمی‌رود: پنل آن را هنگام ساختن اولین تونل از همان نوع نصب می‌کند. نصب همه فقط فضای دیسک می‌گیرد، چون تا تونلی از آن استفاده نکند هیچ‌کدام اجرا نمی‌شود.

## نصب بدون سؤال: پرچم‌ها و متغیرهای محیطی {#unattended-installs-flags-and-environment}

وقتی ترمینالی در کار نیست (cloud-init، CI، اسکریپت) یا `-y` می‌دهید، چیزی پرسیده نمی‌شود: هر پاسخ از یک پرچم، یک متغیر محیطی یا پیش‌فرض می‌آید.

| پرچم | اثر |
|------|-----|
| `--auto` / `--manual` | انتخاب حالت نصب بی‌پرسش |
| `-y`، `--yes` | هیچ نپرس؛ پرچم‌ها، محیط و پیش‌فرض‌ها را به کار ببر |
| `--port N` | پورت پنل (پیش‌فرض تصادفی). در نصب بی‌سؤال، پورت گرفته‌شده نصب را با `pass --port with a free one` متوقف می‌کند. |
| `--sub-port N` | پورت سابسکریپشن (پیش‌فرض تصادفی) |
| `--owner-port N` | پورت دومی فقط برای مالک. ادمین‌ها و ریسلرها آن‌وقت روی پورت پنل وارد می‌شوند و صفحه‌های مالک (تنظیمات، تونل‌ها، نودها، پشتیبان‌ها) را نمی‌بینند. پیش‌فرض: ندارد، یک پورت برای همه. باید با پورت پنل فرق کند. |
| `--db sqlite\|postgres` | پایگاه داده (پیش‌فرض `sqlite`) |
| `--path SEG` / `--no-path` | مسیر URL، یا بدون مسیر |
| `--username NAME` / `--password PASS` | مدیر (پیش‌فرض: هر دو ساختگی) |
| `--domain NAME` | سرتیفیکیت Let's Encrypt برای این دامنه |
| `--ip-cert [ADDR]` | سرتیفیکیت ۶ روزهٔ Let's Encrypt برای آدرس سرور؛ اگر ندهید خودش پیدا می‌کند |
| `--email ADDR` | نشانی‌ای که Let's Encrypt هشدار انقضا را به آن می‌فرستد |
| `--tls-cert PATH` / `--tls-key PATH` | سرتیفیکیتی که از قبل دارید و کلیدش |
| `--no-tls` | HTTP ساده؛ فقط پشت پراکسی یا تونل SSH |
| `--local-only` | فقط روی 127.0.0.1 گوش بده |
| `--no-amnezia`، `--no-openvpn`، `--no-l2tp`، `--no-ikev2`، `--no-pptp`، `--no-openconnect`، `--no-proxy-cores` | بسته‌های آن پروتکل را نصب نکن |
| `--local PATH` | نصب باینری‌ای که خودتان ساخته‌اید (باید برنامهٔ لینوکسی برای معماری همین سرور باشد) |
| `--from-source` | ساختن پنل از سورس، با نصب Go در صورت نیاز |
| `--uninstall` | حذف سرویس، باینری و unit؛ پایگاه داده می‌ماند |
| `--purge` | حذف همه‌چیز، همراه پایگاه داده (پیش از آن یک نسخهٔ آخر در `/root` ذخیره می‌شود) |
| `-h`، `--help` | چاپ پرچم‌ها |

متغیرهای محیطی همین کار را می‌کنند:

| متغیر | معادل |
|-------|-------|
| `WUI_INSTALL_MODE=auto\|manual` | `--auto` / `--manual` |
| `WUI_SUB_PORT`، `WUI_OWNER_PORT` | `--sub-port`، `--owner-port` |
| `WUI_DB_DRIVER=sqlite\|postgres` | `--db` |
| `WUI_ADMIN_USER`، `WUI_ADMIN_PASSWORD` | `--username`، `--password` |
| `WUI_BASE_PATH` | `--path` |
| `WUI_LISTEN_ADDR` | نشانی شنود (`127.0.0.1` همان `--local-only` است) |
| `WUI_DOMAIN`، `WUI_ACME_EMAIL` | `--domain`، `--email` |
| `WUI_SSL_MODE=ip`، `WUI_SERVER_IP`، `WUI_SSL_IPV6` | `--ip-cert`، با آدرس اختیاری و یک آدرس IPv6 برای افزودن |
| `WUI_TLS_CERT`، `WUI_TLS_KEY` | `--tls-cert`، `--tls-key` |
| `WUI_ENABLE_FAIL2BAN=false` | راه‌اندازی fail2ban انجام نشود |
| `WUI_REPO`، `WUI_BRANCH` | نصب از فورک یا آینه (پیش‌فرض `AbolfazlTafakori/w-ui` و `main`) |

اگر هیچ گزینهٔ سرتیفیکیتی ندهید، نصب بی‌سؤال روی HTTP ساده بالا می‌آید. نمونه:

```bash
# cloud-init: سرتیفیکیت برای آدرس، پنل روی 2053، بدون سؤال
WUI_SSL_MODE=ip bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh) --port 2053 -y
```

## نصاب چه می‌کند {#what-the-installer-does}

پس از سؤال‌ها این مرحله‌ها اجرا می‌شوند و هر کدام به شکل `==> step` چاپ می‌شود:

1. **بسته‌های پایه:** `curl`، `ca-certificates`، `gnupg`، `tar`، `iproute2`، `nftables`، `iptables`، `procps` و `qrencode` (در خانوادهٔ RHEL از EPEL؛ اگر نباشد پنل خودش QR می‌سازد). پیش از آن، `dpkg` نیمه‌کاره یا PPA خراب AmneziaWG مانده از اجرای قبلی را درست می‌کند.
2. **WireGuard:** `wireguard-tools` (و در دبیان/اوبونتو `wireguard`)، و ماژول کرنل را بار می‌کند.
3. **AmneziaWG**، وایرگارد پنهان‌شده: ماژول کرنل از راه DKMS (`ppa:amnezia/ppa` در اوبونتو، یا COPR `amneziavpn/amneziawg` در خانوادهٔ RHEL) همراه هدرهای کرنل. جایی که ماژول ساخته یا بار نشود، `amneziawg-go` را می‌سازد که همان پروتکل را در فضای کاربر اجرا می‌کند: کمی کندتر، اما کار می‌کند. سرویس `wui-amnezia-kmod.service` را هم نصب می‌کند که پس از ارتقای کرنل، هنگام بوت ماژول را دوباره می‌سازد.
4. **OpenVPN** همراه `easy-rsa`، و اطمینان از وجود `/dev/net/tun`.
5. **L2TP/IPsec** (strongSwan، `xl2tpd`، `ppp`)، **IKEv2** (strongSwan و افزونه‌های EAP آن)، **PPTP** (`ppp`)، **OpenConnect** (`ocserv`): نصب، سپس متوقف و غیرفعال، تا تا وقتی تونلی از آن‌ها استفاده نکند پورتی نگیرند. سرویسی از همین نوع که از قبل در حال اجرا بوده مال شماست و دست نمی‌خورد. اگر UDP 500، 4500 یا 1701 دست برنامهٔ دیگری باشد، به شما گفته می‌شود.
6. **xray** (v26.3.27، از ریلیز GitHub پروژهٔ XTLS) و **sing-box** (1.14.7، بیلد خود W-UI از همان سورس با آمار به‌ازای کاربر، از ریلیزهای W-UI)، هر کدام سنجیده با SHA-256. فقط amd64 و arm64.
7. **فورواردینگ:** فورواردینگ IPv4 و IPv6 روشن و در `/etc/sysctl.d/99-wui.conf` نوشته می‌شود تا پس از ری‌بوت بماند.
8. **بررسی اعمال محدودیت:** کار کردن `nft`، پشتیبانی کرنل از quota (محدودیت حجم دقیق) و HTB (محدودیت سرعت).
9. **پنل:** باینری از آخرین ریلیز در `/usr/local/bin/wui`، سنجیده با `SHA256SUMS` ریلیز (ناهمخوانی نصب را متوقف می‌کند). منوی `w-ui` در `/usr/local/bin/w-ui`.
10. **حساب سرویس** `wui` (بدون شل ورود) و پوشه‌های `/var/lib/wui` (داده)، `/etc/wui` (پیکربندی) و `/var/backups/wui` (پشتیبان‌ها).
11. **پایگاه داده** و **سرتیفیکیت**، همان‌طور که انتخاب کردید.
12. **unitهای systemd:** `wui.service`، سخت‌گیرانه، با کاربر `wui` و فقط `CAP_NET_ADMIN` و `CAP_NET_BIND_SERVICE`؛ `wui-update.path` (پنل می‌تواند به‌روزرسانی خودش را نصب کند)؛ `wui-l2tp.path` (تونل‌های L2TP، PPTP، IKEv2 و OpenConnect را وقتی وجود دارند اجرا می‌کند)؛ `wui-firewall.path` (پورت تونل‌های VPN را در ufw یا firewalld باز می‌کند)؛ `wui-xray-agent.path`، `wui-singbox-agent.path` و `wui-masque.path` ([اینباندهای پراکسی](/fa/panel/proxies#on-the-server) را وقتی وجود دارند اجرا می‌کنند)؛ و `wui-cert-renew.timer` وقتی سرتیفیکیت Let's Encrypt گرفته شده باشد.
13. **حساب مدیر** و **سرویس سابسکریپشن** که روی پورت خودش با سرتیفیکیت پنل روشن می‌شود، تا لینک مشتری از همان دقیقهٔ اول کار کند.
14. **فایروال:** اگر ufw یا firewalld فعال باشد، پورت پنل، پورت سابسکریپشن، پورت مالک و (برای Let's Encrypt) TCP 80 باز می‌شوند. اگر هیچ‌کدام فعال نباشد، یادآوری می‌کند پورت‌ها را در فایروال ارائه‌دهنده باز کنید.
15. **اجرا**، یک **توکن API** به نام `installer`، و **fail2ban** برای فرم ورود (با `WUI_ENABLE_FAIL2BAN=false` انجام نمی‌شود).
16. **خلاصه.** خط‌به‌خط آنچه نشان می‌دهد: [پس از نصب](/fa/guide/after-install).

## پشت nginx یا پراکسی دیگر {#behind-nginx-or-another-proxy}

1. در نصب دستی، در سؤال سرتیفیکیت **4** را انتخاب کنید و به *Bind the panel to 127.0.0.1 only?* جواب **بله** بدهید (بی‌سؤال: `--no-tls --local-only`).
2. پراکسی را به `http://127.0.0.1:PORT/` بفرستید و TLS را همان جا پایان دهید.
3. در پنل، نشانی پراکسی را در **تنظیمات ← عمومی ← CIDRهای پراکسی مورد اعتماد** بگذارید تا پنل آدرس واقعی مشتری‌ها را از `X-Forwarded-For` بخواند.

## اجرای دوبارهٔ نصاب {#running-the-installer-again}

روی سروری که پنل دارد، نصاب یک **به‌روزرسانی** است و می‌گوید:

```
A panel is already installed and running on this machine.
This will upgrade it, keeping its port, its path and its data.
```

چیزی نمی‌پرسد؛ پورت، مسیر، سرتیفیکیت، پایگاه داده، مدیر و پروتکل‌های نصب‌شده را نگه می‌دارد، باینری را عوض می‌کند و سرویس را ری‌استارت می‌کند. پنل دوم نمی‌سازد: دو پنل روی یک ماشین قوانین فایروال هم را بازنویسی می‌کنند، پس دومی بالا نمی‌آید. نود یعنی پنلی دیگر روی ماشینی دیگر. ببینید [به‌روزرسانی](/fa/guide/update).

## رفع مشکلات {#troubleshooting}

### Secure Boot ماژول AmneziaWG را نمی‌پذیرد {#secure-boot-refuses-the-amneziawg-module}

روی ماشینی که **Secure Boot** روشن است (رایج در VMware ESXi، Proxmox و برخی ابرها)، کرنل فقط ماژول‌هایی را بار می‌کند که با کلیدی ثبت‌شده در فِرم‌ویر امضا شده باشند. DKMS ماژول AmneziaWG را با کلیدی که روی همین ماشین ساخته امضا می‌کند، پس ماژول ساخته می‌شود ولی بار نمی‌شود. نصاب می‌نویسد:

```
! Secure Boot is on, and it refuses the AmneziaWG kernel module:
!   the key DKMS signed it with is not enrolled in this machine's firmware
```

چیزی از کار نیفتاده: تونل‌های پنهان در این مدت روی `amneziawg-go` کار می‌کنند، فقط کندتر. برای استفاده از ماژول کرنل با Secure Boot روشن:

1. `mokutil --import /var/lib/shim-signed/mok/MOK.der` را اجرا کنید (با DKMS 3 کلید ممکن است `/var/lib/dkms/mok.pub` باشد؛ نصاب مسیر درست را چاپ می‌کند) و یک رمز یک‌بارمصرف انتخاب کنید.
2. ری‌بوت کنید؛ در کنسول خود ماشین (کنسول VM در ESXi یا Proxmox؛ SSH کافی نیست) صفحهٔ آبی MOK می‌آید: **Enroll MOK ← Continue ← Yes ←** همان رمز **← Reboot**.
3. از آن پس ماژول هنگام بوت خودش بار می‌شود. لازم نیست چیزی را دوباره اجرا کنید.

یا Secure Boot را در تنظیمات فِرم‌ویر یا VM خاموش کنید. پس از هر بوت، `wui-amnezia-kmod` شرح ماجرا را در `/var/log/wui-amnezia-kmod.log` می‌نویسد.

### مشکلات دیگر {#other-problems}

| آنچه می‌بینید | چرا | چه کنید |
|---|---|---|
| `error: run as root` | root نیستید | `sudo -i`، سپس دوباره اجرا کنید |
| `unsupported distribution` / `unsupported architecture` | سیستم در فهرست پشتیبانی نیست | سیستم‌عامل پشتیبانی‌شده روی x86-64 یا arm64 |
| `no headers for kernel …` / `amneziawg failed to build against kernel …` | هدر کرنل جاری نیست، یا کرنل برای ماژول خیلی تازه است | کاری لازم نیست؛ AmneziaWG به `amneziawg-go` برمی‌گردد. پس از ارتقای کرنل و ری‌بوت ماژول دوباره امتحان می‌شود. |
| `AmneziaWG has no packages for <release> yet` | PPA هنوز برای نسخهٔ اوبونتوی شما بسته ندارد | کاری لازم نیست؛ AmneziaWG فضای کاربر به کار می‌رود. نصاب هرگز PPAای که apt را خراب کند اضافه نمی‌کند. |
| `some package sources could not be refreshed` | یک مخزن apt شخص ثالث خراب است | نصب از مخزن خود توزیع ادامه می‌یابد؛ منبع نام‌برده را بعداً درست یا حذف کنید |
| `this kernel has no nft_quota support` | کرنل سفارشی، حداقلی یا کانتینری | محدودیت حجم با نمونه‌برداری اعمال می‌شود و مشتری پرسرعت ممکن است از سقف بگذرد. از کرنل استاندارد ارائه‌دهنده استفاده کنید. |
| `this kernel has no HTB scheduler` | همان | محدودیت سرعت ثبت می‌شود ولی اعمال نمی‌شود |
| `/dev/net/tun is missing` | کانتینر بدون TUN | TUN را نزد ارائه‌دهنده روشن کنید؛ `modprobe tun` |
| `port 80 is already served by …` | وب‌سرور دیگری روی 80 | نصب دستی: پورت دیگری بدهید و 80 را به آن فوروارد کنید. یا آن سرور را متوقف کنید و بعد `w-ui` ← 20. |
| `the certificate was not issued` و پس از آن متن خطای خود Let's Encrypt | پورت 80 نزد ارائه‌دهنده بسته است، یا DNS به این سرور اشاره نمی‌کند | TCP 80 را باز کنید، رکورد DNS را درست کنید، سپس `w-ui` ← 20 (دامنه: 1، آدرس: 6). پنل تا آن موقع روی HTTP ساده است. |
| `checksum mismatch` | دانلود خراب یا دست‌کاری‌شده | دوباره اجرا کنید؛ اگر تکرار شد، شبکه یا آینه را بررسی کنید |
| `no answer — the terminal closed before the questions were finished` | SSH وسط سؤال‌ها قطع شد | دوباره اجرا کنید؛ هنوز چیزی نصب نشده بود |
| `service failed to start — see: journalctl -u wui -n 50 --no-pager` | پنل بالا نیامد | همان فرمان را اجرا کنید و خطوط آخر را بخوانید |
| `Fail2ban setup did not finish` | fail2ban نصب نشد | پنل کار می‌کند؛ بعداً از `w-ui` ← 22 راهش بیندازید |

بیشتر: [عیب‌یابی](/fa/help/troubleshooting).

## قدم بعد {#next}

[پس از نصب](/fa/guide/after-install) خلاصهٔ پایانی را توضیح می‌دهد؛ سپس [اولین ورود](/fa/guide/first-login).
