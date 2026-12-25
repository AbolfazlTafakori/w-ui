---
description: "خلاصهٔ پایانی نصاب خط‌به‌خط، فایل install-result، کارهای دیگری که نصاب کرده، و اگر رمز را گم کردید."
---

# پس از نصب {#after-the-install}

نصاب با هر چه لازم دارید در یک صفحه تمام می‌شود. این صفحه هر خط آن خلاصه را توضیح می‌دهد، همراه با فایلی که همان مقدارها را برای اسکریپت‌ها نگه می‌دارد، کارهای دیگری که نصاب انجام داده، و راه بازیابی رمز گمشده. پیش از بستن ترمینال خلاصه را جای امنی کپی کنید: رمز ساختگی فقط همین‌جا نشان داده می‌شود.

## خلاصه {#the-summary}

سه بخش دارد. اول، نمای کلی:

```
────────────────────────────────────────────────────────────
  W-UI is installed

  Panel      https://203.0.113.9:41234/aBcDeFgHiJkLmNoPqR/
  Subs       https://203.0.113.9:52811/subscribe/<token>
  Username   kQz8mR2pLw
  Password   Hn4vT9xB2cWq7sYe

  This password was generated and is shown once. Write it down.

  Installed
    WireGuard    v1.0.20210914
    AmneziaWG    v1.0.20241018
    OpenVPN      2.6.12
    L2TP/IPsec   installed, off until used
    IKEv2        installed, off until used
    PPTP         installed, off until used
    OpenConnect  installed, off until used
    xray         26.3.27
    nftables     v1.0.9
    forwarding   on
    listening    0.0.0.0:41234
    URL path     /aBcDeFgHiJkLmNoPqR/ — nothing else on this address answers
    certificate  Let's Encrypt for 203.0.113.9, 6 days, renews itself every 6 hours

  Commands
    w-ui                        the management menu
    systemctl status wui        service state
    journalctl -u wui -f        live log
    systemctl restart wui       restart
    bash <installer> --uninstall   remove (keeps the database)

  Next open the panel, add an interface, then add clients.
────────────────────────────────────────────────────────────
```

(نسخه‌ها نمونه‌اند.) در فهرست **Installed**، نسخه یا «installed» سبز است، **not installed** زرد (کنارش گذاشتید یا نصب نشد؛ پنل با اولین تونل از همان نوع نصبش می‌کند)، و **missing** یا **off** قرمز است و رسیدگی می‌خواهد.

سپس کادر اطلاعات ورود:

```
  ═══════════════════════════════════════════
       Panel Installation Complete!
  ═══════════════════════════════════════════
  Username:    kQz8mR2pLw
  Password:    Hn4vT9xB2cWq7sYe
  Port:        41234
  Sub Port:    52811
  WebBasePath: aBcDeFgHiJkLmNoPqR
  Database:    SQLite (/var/lib/wui/wui.db)
  Access URL:  https://203.0.113.9:41234/aBcDeFgHiJkLmNoPqR/
  API Token:   wui_Qm3…
  ═══════════════════════════════════════════
  ⚠ IMPORTANT: Save these credentials securely!
  ⚠ SSL Certificate: Enabled and configured
  Install result written to /etc/wui/install-result.env (mode 600).
```

بدون سرتیفیکیت، هشدار آخر چنین است: `SSL Certificate: Skipped — panel is HTTP-only. Use a reverse proxy or SSH tunnel.`

و در آخر، کادر زیرفرمان‌های `w-ui` (پایین‌تر).

## هر خط چیست {#what-each-line-is}

| خط | چیست | بعداً کجا عوضش کنید |
|----|------|---------------------|
| Username / Password | حساب مدیر | `w-ui` ← 7، یا **تنظیمات ← احراز هویت** |
| Port | تنها پورتی که پنل با آدرس و دامنه رویش جواب می‌دهد | `w-ui` ← 10 |
| Owner Port | فقط با `--owner-port`: پورت جدای مالک | **تنظیمات ← عمومی** |
| Sub Port | پورت سرویس سابسکریپشن که در لینک مشتری‌ها می‌آید | **تنظیمات ← سابسکریپشن** |
| WebBasePath | مسیر مخفی؛ بیرون از آن هیچ‌چیز جواب نمی‌دهد | `w-ui` ← 8 |
| Database | SQLite و فایلش، یا PostgreSQL (`wui` روی 127.0.0.1، اطلاعات اتصال در `/etc/wui/db.env`) | `w-ui` ← 25 |
| Access URL | آدرسی که در مرورگر باز می‌کنید | |
| API Token | توکن bearer به نام `installer`، برای خودکارسازی | **تنظیمات ← احراز هویت ← توکن API**، یا `wui token issue` |

اگر حساب از پیش ساخته نشود، پنل در اولین اجرا یکی می‌سازد و رمزش را در لاگ می‌نویسد؛ خلاصه آن را نشان می‌دهد، یا می‌گوید `journalctl -u wui | grep -A6 "First run"` را اجرا کنید.

## `/etc/wui/install-result.env` {#etc-wui-install-result-env}

همان مقدارها به شکلی که اسکریپت می‌خواند، فقط برای root (حالت 600). اسکریپت cloud-init یا بنر ورود می‌تواند از اینجا برشان دارد:

```bash
WUI_USERNAME=kQz8mR2pLw
WUI_PASSWORD=Hn4vT9xB2cWq7sYe
WUI_PANEL_PORT=41234
WUI_WEB_BASE_PATH=aBcDeFgHiJkLmNoPqR
WUI_ACCESS_URL=https://203.0.113.9:41234/aBcDeFgHiJkLmNoPqR/
WUI_API_TOKEN=wui_Qm3…
WUI_SUB_PORT=52811
WUI_SUB_URL=https://203.0.113.9:52811/subscribe/
WUI_DB_TYPE=sqlite
```

فقط نصب این فایل را می‌نویسد. به‌روزرسانی، از هر راهی، آن را دست‌نخورده می‌گذارد و توکن تازه نمی‌سازد. نصاب در اجراهای بعدی `WUI_SUB_PORT` را از آن می‌خواند؛ پس اگر رمز را از آن پاک می‌کنید، خود فایل یا نسخه‌ای از آن را نگه دارید.

::: warning
این فایل رمز را بی‌رمزنگاری نگه می‌دارد. وقتی مقدارها جای امن‌تری رسیدند، خط `WUI_PASSWORD` یا کل فایل را پاک کنید.
:::

## کارهای دیگری که نصاب کرد {#what-else-the-installer-set-up}

- **fail2ban** با یک jail که لاگ ورود پنل را می‌پاید. مدیریت از `w-ui` ← 22؛ برای نصب نکردنش هنگام نصب `WUI_ENABLE_FAIL2BAN=false` بدهید.
- **تمدید سرتیفیکیت**، با cron خود acme.sh و با `wui-cert-renew.timer`، هر شش ساعت. پنل سرتیفیکیت تمدیدشده را خودش برمی‌دارد و چیزی ری‌استارت نمی‌شود. ببینید [سرتیفیکیت‌ها](/fa/guide/certificates).
- **سرویس سابسکریپشن**، روشن روی Sub Port با سرتیفیکیت پنل.
- **قوانین فایروال** در ufw یا firewalld، اگر یکی فعال باشد، برای پورت پنل، پورت سابسکریپشن و TCP 80. اگر ارائه‌دهندهٔ شما فایروال خودش را دارد («security group»)، همین پورت‌ها را آنجا هم باز کنید.
- **عامل‌های پراکسی**، `wui-xray-agent.path`، `wui-singbox-agent.path` و `wui-masque.path`، که تا وقتی [اینباند پراکسی](/fa/panel/proxies) وجود نداشته باشد چیزی را اجرا نمی‌کنند.
- **فرمان `w-ui`.** نصاب با چاپ زیرفرمان‌های اصلی آن تمام می‌شود:

```
  ╭───────────────────────────────────────────────────────╮
  │  The w-ui command                                     │
  │                                                       │
  │  w-ui             - Admin Management Script           │
  │  w-ui start       - Start                             │
  │  w-ui stop        - Stop                              │
  │  w-ui restart     - Restart                           │
  │  w-ui status      - Current Status                    │
  │  w-ui settings    - Current Settings                  │
  │  w-ui enable      - Enable Autostart on OS Startup    │
  │  w-ui disable     - Disable Autostart on OS Startup   │
  │  w-ui log         - Check logs                        │
  │  w-ui banlog      - Check Fail2ban ban logs           │
  │  w-ui update      - Update                            │
  │  w-ui legacy      - Legacy version                    │
  │  w-ui install     - Install                           │
  │  w-ui uninstall   - Uninstall                         │
  ╰───────────────────────────────────────────────────────╯
```

فهرست کامل، با `restart-tunnels`، `update-dev`، `backup`، `postgres` و بقیه، در [مرجع فرمان w-ui](/fa/reference/w-ui) است.

## بررسی اجرا {#check-that-it-is-running}

```bash
systemctl status wui      # باید active (running) بگوید
journalctl -u wui -f      # لاگ زنده؛ با Ctrl+C خارج شوید
```

اگر مرورگر به پنل نمی‌رسد، علت معمول فایروال ارائه‌دهنده است که پورت پنل را باز نکرده. آنجا بازش کنید.

## رمز را گم کرده‌اید؟ {#lost-the-password}

منو را باز کنید و **7. Reset username and password** را بزنید:

```bash
w-ui
```

یا مستقیم بازنشانی کنید؛ فرمان یک رمز ساختگی تازه را یک بار چاپ می‌کند:

```bash
wui admin reset --username admin
```

## قدم بعد {#next}

[اولین ورود](/fa/guide/first-login)، سپس [اولین تونل، اولین مشتری](/fa/guide/first-steps).
