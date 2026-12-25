---
description: "نصب بدون ترمینال، از cloud-init، یک اسکریپت آماده‌سازی یا ابزار مدیریت چند سرور، و برداشتن نتیجه از یک فایل."
---

# نصب بدون سؤال با cloud-init {#unattended-install-with-cloud-init}

این راهنما W-UI را بدون هیچ سؤالی از راه **cloud-init** نصب می‌کند (کادر اسکریپتی که بیشتر ارائه‌دهنده‌های ابری موقع ساختن سرور با نام «user data» ارائه می‌دهند)، و نشان می‌دهد آدرس، رمز و توکن API را بعداً کجا پیدا کنید.

برای هر سؤالی که نصب‌کننده می‌پرسد یک پرچم یا متغیر محیطی هست، و `-y` هیچ سؤالی نمی‌پرسد: هر چیزی که داده نشود مقدار پیش‌فرضش را می‌گیرد.

## گام‌ها {#steps}

1. **user data را بنویسید.** موقع ساختن سرور، این را در کادر **User data** / **cloud-init** ارائه‌دهنده بچسبانید:

   ```yaml [cloud-config]
   #cloud-config
   runcmd:
     - >
       WUI_SSL_MODE=ip WUI_ADMIN_USER=ops
       bash -c "bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh) --port 2053 -y"
   ```

   این یک گواهی IP می‌گیرد، نام مدیر را `ops` می‌گذارد، پنل را روی پورت 2053 می‌برد و رمز را خودکار می‌سازد.

2. **سرور را بسازید** و چند دقیقه صبر کنید تا نصب تمام شود. برای گواهی، پورت 80 باید در فایروال ارائه‌دهنده باز باشد.

3. **نتیجه را بخوانید.** با SSH وارد شوید و اجرا کنید:

   ```bash
   . /etc/wui/install-result.env
   echo "$WUI_ACCESS_URL"   # https://203.0.113.9:2053/aBcDeFgHiJkLmNoPqR/
   echo "$WUI_USERNAME $WUI_PASSWORD"
   ```

4. **بررسی کنید بالاست**، با توکن API که نصب صادر کرده:

   ```bash
   curl -s -H "Authorization: Bearer $WUI_API_TOKEN" "${WUI_ACCESS_URL}api/system" | head -c 200
   ```

   پاسخ JSON یعنی پنل در حال اجراست. بعد `WUI_ACCESS_URL` را در مرورگر باز کنید و وارد شوید.

5. رمز را جای امنی نگه دارید و فایل را پاک کنید: `rm /etc/wui/install-result.env`.

## فایل نتیجه {#the-result-file}

`/etc/wui/install-result.env` فقط یک بار، به دست نصب، نوشته می‌شود (مجوز 600، فقط root)؛ به‌روزرسانی آن را همان‌طور که بود باقی می‌گذارد.

| متغیر | چیست |
|---|---|
| `WUI_USERNAME`، `WUI_PASSWORD` | مدیر. |
| `WUI_PANEL_PORT`، `WUI_WEB_BASE_PATH` | پورت و مسیر آدرس. |
| `WUI_ACCESS_URL` | آدرس کاملی که باید باز کنید. |
| `WUI_API_TOKEN` | یک توکن API با نام `installer`. |
| `WUI_SUB_PORT`، `WUI_SUB_URL` | سرویس سابسکریپشن. |
| `WUI_DB_TYPE` | `sqlite` یا `postgres`. |

## ورودی‌ها {#inputs}

| متغیر | پرچم | معنی |
|---|---|---|
| `WUI_SSL_MODE=ip` | `--ip-cert [addr]` | گواهی شش‌روزه برای آدرس سرور. |
| `WUI_DOMAIN` | `--domain` | گواهی برای این دامنه (رکورد `A` آن باید از قبل به این‌جا اشاره کند). |
| `WUI_SERVER_IP` | `--ip-cert addr` | آدرسی که باید گواهی بگیرد، اگر تشخیص خودکار آدرس اشتباهی را انتخاب کند. |
| `WUI_ADMIN_USER` | `--username` | نام مدیر (پیش‌فرض `admin`). |
| `WUI_ADMIN_PASSWORD` | `--password` | رمز مدیر (پیش‌فرض: خودکار ساخته می‌شود). |
| `WUI_ENABLE_FAIL2BAN=false` | | راه‌اندازی fail2ban را رد می‌کند. |
| | `--port`، `--sub-port` | پورت پنل و سابسکریپشن (پیش‌فرض: تصادفی). |
| | `--db postgres` | PostgreSQL به جای SQLite. |

::: warning
با `-y` و بدون دامنه یا `WUI_SSL_MODE=ip`، پنل با HTTP ساده ارائه می‌شود. همیشه یکی از این دو را بدهید، مگر اینکه یک پراکسی TLS را بر عهده داشته باشد.
:::

برای همه‌ی پرچم‌ها، [نصب ← بدون سؤال](/fa/guide/install#unattended-installs-flags-and-environment) را ببینید.
