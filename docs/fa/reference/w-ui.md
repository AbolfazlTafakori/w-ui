---
description: "منوی مدیریت w-ui: همهٔ گزینه‌ها و زیرگزینه‌ها، کار و پرسش‌های هر کدام، و همهٔ زیردستورهایی که بدون منو اجرا می‌شوند."
---

# منوی `w-ui` {#the-w-ui-menu}

این صفحه `w-ui`، منوی مدیریتِ نصب‌شده کنار پنل، را مستند می‌کند: همهٔ گزینه‌های شماره‌دار و گزینه‌های زیرمنوها، کار و پرسش‌های هر کدام، و زیردستورهایی که یک کار را بدون منو انجام می‌دهند.

## چیست {#what-it-is}

`w-ui` یک اسکریپت شل در `/usr/local/bin/w-ui` است، برای کارهایی که خودِ سرور را لازم دارند، نه مرورگر: به‌روزرسانی، بازنشانی رمز فراموش‌شده، گرفتن گواهی، باز کردن فایروال، خواندن لاگ‌ها. با root و از SSH اجرا کنید:

```bash
w-ui
```

یک منوی شماره‌دار نشان می‌دهد؛ شماره را بنویسید و Enter بزنید. `w-ui <subcommand>` یک کار را انجام می‌دهد و برمی‌گردد؛ اسکریپت‌ها همین را به کار می‌برند. منو همان منوی کلاسیک است، شماره به شماره؛ آنچه آن‌جا هسته است این‌جا تونل‌هاست.

```text
  W-UI  ·  WireGuard · OpenVPN · OpenConnect · IKEv2 · L2TP · PPTP   v3.4.4

  ╭──────────────────────────────────────────────────────╮
  │   0  Exit                                            │
  ├──────────────────────────────────────────────────────┤
  │ Install and update                                   │
  │   1  Install                                         │
  │   2  Update                                          │
  │   3  Update to the dev channel (latest commit)       │
  │   4  Update this menu                                │
  │   5  Install an older version                        │
  │   6  Uninstall                                       │
  ├──────────────────────────────────────────────────────┤
  │ Access                                               │
  │   7  Reset username and password                     │
  │   8  Reset the URL path                              │
  │   9  Reset settings                                  │
  │  10  Change the port                                 │
  │  11  Show current settings                           │
  ├──────────────────────────────────────────────────────┤
  │ Service                                              │
  │  12  Start                                           │
  │  13  Stop                                            │
  │  14  Restart                                         │
  │  15  Restart tunnels                                 │
  │  16  Status                                          │
  │  17  Logs                                            │
  │  18  Enable start on boot                            │
  │  19  Disable start on boot                           │
  ├──────────────────────────────────────────────────────┤
  │ Server                                               │
  │  20  SSL certificate                                 │
  │  21  Cloudflare SSL certificate                      │
  │  22  Connection limit                                │
  │  23  Firewall                                        │
  │  24  SSH port forwarding                             │
  │  25  PostgreSQL                                      │
  │  26  Enable BBR                                      │
  │  27  Update geo files                                │
  │  28  Speedtest by Ookla                              │
  ├──────────────────────────────────────────────────────┤
  │ Panel                  ● Running                     │
  │ Start on boot          Yes                           │
  │ WireGuard wg0          udp/443  ● Running            │
  │ OpenVPN OpenVpn        tcp/2053  ● Running           │
  ╰──────────────────────────────────────────────────────╯
```

زیر جعبه: اینکه پنل در حال اجراست یا نه، با بوت بالا می‌آید یا نه، و یک خط برای هر تونل با پروتکل، پورت و وضعیتش.

## هر گزینه چه می‌کند {#what-each-one-does}

| # | می‌کند | می‌پرسد |
|---|------|------|
| 1 | نصاب را اجرا می‌کند | — |
| 2 | آخرین ریلیز را می‌گیرد، تأییدش می‌کند، باینری و همین اسکریپت را عوض و دوباره راه‌اندازی می‌کند. چیزی نمی‌پرسد؛ پورت، مسیر، گواهی، دیتابیس و مدیر می‌مانند. به پنلی که گواهی ندارد یکی پیشنهاد می‌شود | تأیید |
| 3 | همان، از بیلد چرخشی `dev-latest` آخرین کامیت | تأیید |
| 4 | همین اسکریپت را با نسخهٔ منتشرشده برای نسخهٔ نصب‌شده عوض می‌کند | تأیید |
| 5 | یک نسخهٔ قدیمی‌تر مشخص را نصب می‌کند | نسخه |
| 6 | پنل، داده و unit را حذف می‌کند، **بعد از کپی داده‌ها به `/root/wui-last-copy-…`** | تأیید، پیش‌فرض نه |
| 7 | نام کاربری و رمز تازه (ساخته‌شده مگر بنویسید)، و اینکه ورود دومرحله‌ای برداشته شود یا نه | هر دو، 2FA، بعد اینکه دوباره راه بیفتد یا نه |
| 8 | یک مسیر URL تصادفی تازه | تأیید |
| 9 | همهٔ تنظیمات پنل به مقادیر محیط برمی‌گردد؛ مدیر و مشتری‌ها می‌مانند | تأیید، پیش‌فرض نه |
| 10 | پورت، که در راه‌اندازی بعدی اعمال می‌شود | پورت |
| 11 | listen، پورت، مسیر، گواهی، دیتابیس و **Access URL**، و پیشنهاد گرفتن گواهی IP اگر گواهی‌ای نیست | — |
| 12–14 | start / stop / restart سرویس | — |
| 15 | همهٔ تونل‌ها دوباره از پیکربندی‌شان؛ پنل بالا می‌ماند | — |
| 16 | `systemctl status wui` | — |
| 17 | دنبال کردن لاگ debug، یا پاک کردن همهٔ لاگ‌های journal | کدام |
| 18–19 | فعال / غیرفعال کردن در بوت | — |
| 20 | گرفتن گواهی برای دامنه یا IP، باطل کردن، تمدید اجباری، فهرست، مسیر دلخواه | [گواهی](/fa/guide/certificates) |
| 21 | گواهی wildcard از طریق DNS API کلادفلر | دامنه، توکن |
| 22 | fail2ban روی فرم ورود: نصب، مدت مسدودی، آزاد کردن همه، لاگ مسدودی، مسدود / آزاد کردن یکی، لاگ زنده، وضعیت، راه‌اندازی مجدد، حذف | کدام |
| 23 | ufw: نصب، فهرست، باز کردن، حذف، فعال، غیرفعال، وضعیت | کدام |
| 24 | بستن پنل روی 127.0.0.1 و چاپ دستور `ssh -L` برای رسیدن به آن | کدام |
| 25 | PostgreSQL: نصب سرور و دیتابیس پنل، انتقال داده از SQLite به PostgreSQL یا برعکس، وضعیت، استارت، استاپ، راه‌اندازی مجدد، اجرای خودکار، لاگ، و بکاپ و بازگردانی | کدام |
| 26 | فعال / غیرفعال کردن BBR | کدام |
| 27 | تازه کردن فهرست‌های کشور که قواعد مسیریابی به کار می‌برند، یا گرفتن یکی | کدام |
| 28 | نصب و اجرای speedtest اوکلا | — |

## زیرمنوها {#the-sub-menus}

هر زیرمنو با **0 Back to Main Menu** تمام می‌شود.

### 17 لاگ‌ها {#_17-logs}

| # | گزینه | کار |
|---|---|---|
| 1 | Debug Log | لاگ پنل را در سطح debug دنبال می‌کند (`journalctl -u wui -f -p debug`) تا Ctrl+C. |
| 2 | Clear All logs | ژورنال systemd را می‌چرخاند و همهٔ رکوردهای قدیمی را پاک می‌کند، برای همهٔ سرویس‌ها، نه فقط پنل. |

### 20 گواهی SSL {#_20-ssl-certificate}

| # | گزینه | کار |
|---|---|---|
| 1 | Get SSL (Domain) | با acme.sh برای یک دامنه گواهی Let's Encrypt می‌گیرد، روی پورت 80 مگر دیگری انتخاب کنید، و پیشنهاد می‌کند برای پنل بگذارد. |
| 2 | Revoke & Remove | گواهی‌ای را که از فهرست انتخاب می‌کنید باطل و حذف می‌کند. |
| 3 | Force Renew | گواهی انتخابی را همین الان تمدید می‌کند. |
| 4 | Show Existing Domains | گواهی‌ها، نام‌هایی که هر کدام می‌پوشاند و تایمر تمدید `wui-cert-renew.timer` را فهرست می‌کند. |
| 5 | Set Cert paths for the panel | پنل را به یک گواهی وصل می‌کند: گواهی‌ای که acme.sh برای پنل ساخته، یا مسیر فایل‌هایی که تایپ می‌کنید (certbot، `/etc/letsencrypt/...`). |
| 6 | Get SSL for IP Address (6-day cert, auto-renews) | گواهی کوتاه‌عمر برای آدرس IP سرور، اگر IPv6 بدهید برای آن هم. |

[گواهی‌ها](/fa/guide/certificates) را ببینید.

### 21 گواهی SSL کلادفلر {#_21-cloudflare-ssl-certificate}

با DNS کلادفلر گواهی، از جمله wildcard، صادر می‌کند. دامنه را می‌پرسد، بعد یا توکن API کلادفلر (پیشنهادی، محدود به Zone:DNS:Edit) یا Global API Key با ایمیل حساب. پیشنهاد می‌کند `--reloadcmd` acme.sh را عوض کند و گواهی را برای پنل بگذارد. تمدید خودکار است.

### 22 محدودیت اتصال (fail2ban) {#_22-connection-limit-fail2ban}

| # | گزینه | کار |
|---|---|---|
| 1 | Install Fail2ban and configure IP Limit | fail2ban و jailی را نصب می‌کند که آدرس‌های حدس‌زننده در فرم ورود را مسدود می‌کند. |
| 2 | Change Ban Duration | دقیقه‌ها را می‌پرسد (پیش‌فرض 30). |
| 3 | Unban Everyone | همهٔ مسدودی‌ها را برمی‌دارد. |
| 4 | Ban Logs | لاگ مسدودی در `/var/log/wui/`. |
| 5 | Ban an IP Address | آدرس را می‌پرسد. |
| 6 | Unban an IP Address | آدرس را می‌پرسد. |
| 7 | Real-Time Logs | لاگ fail2ban را دنبال می‌کند. |
| 8 | Service Status | وضعیت سرویس fail2ban. |
| 9 | Service Restart | fail2ban را دوباره راه می‌اندازد. |
| 10 | Uninstall Fail2ban and IP Limit | دو انتخاب دارد: **Only remove IP Limit configurations** یا **Uninstall Fail2ban and IP Limit**. |

### 23 فایروال (ufw) {#_23-firewall-ufw}

| # | گزینه | کار |
|---|---|---|
| 1 | Install Firewall | ufw را نصب می‌کند و پیش از روشن کردن، SSH، HTTP، HTTPS، پورت پنل و پورت تونل‌ها را مجاز می‌کند. |
| 2 | Port List [numbered] | قواعد، شماره‌دار. |
| 3 | Open Ports | پورت‌ها را می‌پرسد، مثل `80,443,2053` یا بازه `400-500`. |
| 4 | Delete Ports from List | با **Rule numbers** یا **Ports**. |
| 5 | Enable Firewall | ufw را روشن می‌کند. |
| 6 | Disable Firewall | خاموشش می‌کند. |
| 7 | Firewall Status | روشن بودنش و قواعدش. |

### 24 فوروارد پورت SSH {#_24-ssh-port-forwarding}

پنل را روی یک آدرس می‌بندد تا فقط از تونل SSH در دسترس باشد و دستور باز کردنش را چاپ می‌کند، مثل `ssh -L 2222:127.0.0.1:PORT root@SERVER`؛ بعد در کامپیوتر خودتان `http://localhost:2222/…` را باز کنید. بدون گواهی هشدار می‌دهد که پنل امن نیست.

| # | گزینه | کار |
|---|---|---|
| 1 | Set listen IP | **Use default IP (127.0.0.1)** یا **Set a custom IP**. |
| 2 | Clear listen IP | دوباره روی همهٔ آدرس‌ها گوش دهد. |

### 25 PostgreSQL {#_25-postgresql}

موتور فعلی پنل زیر گزینه‌ها با عنوان **Panel database now** نشان داده می‌شود.

| # | گزینه | کار |
|---|---|---|
| 1 | Install PostgreSQL (server + wui database) | سرور را نصب و نقش و دیتابیس `wui` را می‌سازد. |
| 2 | Migrate SQLite -> PostgreSQL | داده‌های پنل را به PostgreSQL می‌برد و پنل را به آن وصل می‌کند. |
| 3 | Status (server & port 5432) | اینکه سرور اجرا می‌شود و گوش می‌دهد یا نه. |
| 4 | Start PostgreSQL | |
| 5 | Stop PostgreSQL | |
| 6 | Restart PostgreSQL | |
| 7 | Enable Autostart on boot | |
| 8 | View PostgreSQL Log | |
| 9 | Backup & Restore (either engine) | منوی بکاپ پایین. |
| 10 | Migrate PostgreSQL -> SQLite | داده‌ها را به یک فایل SQLite برمی‌گرداند. |

### بکاپ و بازگردانی (`w-ui backup`) {#backup-restore-w-ui-backup}

| # | گزینه | کار |
|---|---|---|
| 1 | Create a backup | بکاپ می‌گیرد و مسیر آرشیو را چاپ می‌کند. |
| 2 | Restore from a backup | مسیر آرشیو را می‌پرسد، آماده‌اش می‌کند و با راه‌اندازی دوباره اعمال می‌کند. |
| 3 | List backups | آرشیوهای پوشهٔ بکاپ. |

آرشیو دیتابیس، کلید همهٔ تونل‌ها و اعتبارنامهٔ همهٔ مشتری‌ها را دارد: مثل فایل رمز با آن رفتار کنید. بکاپ هر نسخهٔ W-UI، روی SQLite یا PostgreSQL، این‌جا بازگردانی می‌شود. [بکاپ و بازگردانی](/fa/operations/backup-restore) را ببینید.

### 26 فعال کردن BBR {#_26-enable-bbr}

| # | گزینه | کار |
|---|---|---|
| 1 | Enable BBR | کنترل ازدحام TCP را به BBR عوض می‌کند. |
| 2 | Disable BBR | تنظیم قبلی را برمی‌گرداند. |

### 27 به‌روزرسانی فایل‌های geo {#_27-update-geo-files}

| # | گزینه | کار |
|---|---|---|
| 1 | ipverse country lists (every country in use) | فهرست آدرس کشورهایی که قواعد مسیریابی به کار می‌برند را تازه می‌کند. |
| 2 | Fetch one country now (e.g. ir, ru, cn) | کد دو حرفی کشور را می‌پرسد. |

## زیردستورها {#subcommands}

```
w-ui start | stop | restart | restart-tunnels | status
w-ui settings                 what the panel is actually running with
w-ui enable | disable         start on boot, or not
w-ui log | banlog             the panel's log; fail2ban's ban log
w-ui update | update-dev      update to the latest release, or to the dev build
w-ui legacy                   install an older version
w-ui install | uninstall
w-ui update-all-geofiles      refresh the country lists; restarts the panel if any changed
w-ui backup                   the Backup & Restore menu
w-ui postgres                 the PostgreSQL menu (also: postgresql)
w-ui setup-fail2ban           install and configure fail2ban's sign-in jail
```

هر واژهٔ دیگری همین فهرست را چاپ می‌کند.

::: tip کسی نیست که جواب بدهد
سؤالی که اسکریپت بپرسد و کسی نباشد که جواب دهد، مثلاً وقتی ورودی pipe شده یا از cron است، **نه** حساب می‌شود. اجرای غیرتعاملی هرگز نمی‌تواند تصادفی چیزی را نصب، به‌روز یا حذف کند.
:::

## گام‌به‌گام: رمز پنل را فراموش کرده‌اید {#walkthrough-you-forgot-the-panel-password}

1. با SSH و root به سرور وصل شوید.
1. `w-ui` را اجرا کنید و **7** (**Reset username and password**) را انتخاب کنید.
1. نام کاربری و رمز تازه بنویسید، یا Enter بزنید تا ساخته شوند.
1. جواب دهید ورود دومرحله‌ای خاموش شود یا نه (بله، اگر برنامهٔ احراز هویت را هم گم کرده‌اید).
1. بگذارید پنل دوباره راه بیفتد، بعد با آنچه چاپ کرده وارد شوید. **11** را بزنید تا آدرس پنل را دوباره ببینید.
