---
description: "گذاشتن nginx یا Caddy جلوی پنل: چه وقت ارزشش را دارد، نصب پنل برای این حالت، بلوک‌های دقیقی که کار می‌کنند، تنظیم پراکسی مورد اعتماد، و مسیر سابسکریپشن."
---

# پراکسی معکوس {#reverse-proxy}

این صفحه نشان می‌دهد چطور یک وب‌سرور مثل nginx یا Caddy را جلوی پنل بگذارید تا پنل پورت 443 را با سایت‌های دیگرتان شریک شود. اینکه چه وقت ارزشش را دارد، نصب پنل برای این حالت، پیکربندی‌هایی که کار می‌کنند، تنها تنظیم پنل که باید عوضش کنید، و درست نگه داشتن لینک‌های سابسکریپشن را پوشش می‌دهد.

**پراکسی معکوس** وب‌سروری است که درخواست بازدیدکننده‌ها را می‌گیرد و به برنامه‌ی دیگری، این‌جا پنل، می‌رساند. پنل به پراکسی **نیازی ندارد**: خودش روی پورت خودش HTTPS ارائه می‌دهد، هم برای آدرس IP و هم برای دامنه. فقط وقتی از پراکسی استفاده کنید که از قبل برای سایت‌های دیگر یکی دارید.

## ۱. نصب پنل برای این حالت {#_1-install-the-panel-for-it}

موقع نصب، **4. Skip SSL (advanced — behind reverse proxy / SSH tunnel only)** را انتخاب کنید و به **Bind the panel to 127.0.0.1 only?** جواب **yes** بدهید. یا بدون سؤال نصب کنید:

```bash
bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh) --no-tls --local-only --port 2053 -y
```

`--no-tls` پنل را با HTTP ساده ارائه می‌دهد (که فقط پشت پراکسی معقول است)، `--local-only` پنل را روی 127.0.0.1 می‌بندد تا فقط خود این سرور به آن برسد، و `--port 2053` پورت را ثابت می‌کند. بررسی کنید:

```bash
w-ui settings | grep -E '^(listen|scheme|basePath)'
```

باید `listen: 127.0.0.1:2053`، `scheme: http` و مسیر آدرس (`basePath`) را ببینید، که در مرورگر به آن نیاز دارید.

## ۲. به پراکسی اعتماد کنید {#_2-trust-the-proxy}

**تنظیمات ← عمومی ← CIDRهای پراکسی مورد اعتماد** را باز کنید، `127.0.0.1/32` را وارد کنید و **ذخیره** را بزنید. این‌ها آدرس‌هایی هستند که اجازه دارند هدرهای forwarded مربوط به میزبان، پروتکل و آدرس کلاینت را بگذارند. بدون این تنظیم، محدودسازی ورود و «آخرین بار از» هر بازدیدکننده را 127.0.0.1 می‌بینند، و تلاش‌های ناموفق یک مهاجم ورود همه را محدود می‌کند.

## ۳الف. nginx {#_3a-nginx}

```nginx [/etc/nginx/sites-available/panel]
server {
    server_name panel.example.com;

    location / {
        proxy_pass         http://127.0.0.1:2053;
        proxy_http_version 1.1;
        proxy_set_header   Host              $host;
        proxy_set_header   X-Real-IP         $remote_addr;
        proxy_set_header   X-Forwarded-For   $proxy_add_x_forwarded_for;
        proxy_set_header   X-Forwarded-Proto $scheme;
        proxy_read_timeout 300s;
        proxy_buffering    off;
    }
    client_max_body_size 16m;

    listen 80;
}
```

فعالش کنید و گواهی بگیرید:

```bash
ln -s /etc/nginx/sites-available/panel /etc/nginx/sites-enabled/
nginx -t && systemctl reload nginx
certbot --nginx -d panel.example.com
```

`certbot --nginx` نیمه‌ی `listen 443 ssl` را اضافه می‌کند و تمدیدش را هم انجام می‌دهد.

- `proxy_buffering off` و زمان خواندن طولانی مهم‌اند: پنل جریان‌هایی را باز نگه می‌دارد، و پراکسی‌ای که بافر می‌کند آنها را معطل نگه می‌دارد.
- `client_max_body_size` حجم آپلود از راه پراکسی را محدود می‌کند. بازگردانی بکاپ با آپلود به اندازه‌ای به بزرگی آرشیو نیاز دارد (خود پنل تا ۸ گیگابایت را می‌پذیرد)؛ آن را بالا ببرید، یا به جایش از ترمینال بازگردانی کنید.

اگر خود پنل HTTPS ارائه می‌دهد، که نصب پیش‌فرض همین‌طور است، با HTTPS به آن پراکسی کنید:

```nginx
proxy_pass https://127.0.0.1:2053;
proxy_ssl_server_name on;
```

## ۳ب. Caddy {#_3b-caddy}

```caddyfile [/etc/caddy/Caddyfile]
panel.example.com {
    reverse_proxy 127.0.0.1:2053
}
```

```bash
systemctl reload caddy
```

Caddy خودش گواهی را صادر و تمدید می‌کند و هدرهای forwarded را هم به‌طور پیش‌فرض می‌فرستد.

## ۴. بررسی کنید {#_4-check-it}

`https://panel.example.com/<basePath>/` را در مرورگر باز کنید و وارد شوید. از روی سرور:

```bash
curl -sI https://panel.example.com/<basePath>/ | head -1
```

پاسخ `200` یعنی کار می‌کند. پاسخ `404` روی دامنه‌ی خالی طبیعی است: هر مسیری بیرون از مسیر آدرس پنل 404 می‌دهد. `502 Bad Gateway` یعنی پراکسی به پنل نمی‌رسد: `systemctl status wui` و پورت داخل `proxy_pass` را بررسی کنید.

## مسیر سابسکریپشن {#the-subscription-path}

لینک‌های سابسکریپشن مشتری‌ها آدرس عمومی پنل را دارند. پشت پراکسی، **تنظیمات ← سابسکریپشن ← پروکسی معکوس URI مسیر** را روی `https://panel.example.com/subscribe/` بگذارید تا لینک‌ها به پراکسی اشاره کنند، یا به سرویس سابسکریپشن پورت جداگانه بدهید و آن را هم پشت پراکسی ببرید. لینک‌های سابسکریپشن عمداً بیرون از مسیر آدرس پنل می‌مانند تا مسیر مخفی هیچ‌وقت به دست مشتری‌ها نرسد.

## پورت خود پنل را بسته نگه دارید {#keep-the-panel-s-own-port-closed}

وقتی پراکسی جلوی پنل است، هیچ چیز بیرونی نباید مستقیم به پنل برسد. پنل را، همان‌طور که بالا آمد، روی 127.0.0.1 ببندید و پورتش را در فایروال باز نکنید (`w-ui` ← **23. Firewall**). [پورت‌ها و فایروال](/fa/operations/ports-firewall) را ببینید.
