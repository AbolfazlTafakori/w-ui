---
description: "یک گواهی برای example.com و ‎*.example.com از طریق چالش DNS-01 با یک توکن API محدودشده‌ی Cloudflare، بدون نیاز به پورت 80."
---

# گواهی wildcard از طریق Cloudflare {#a-wildcard-certificate-through-cloudflare}

این راهنما یک گواهی می‌گیرد که `example.com` و هر نامی زیر آن (`*.example.com`) را پوشش می‌دهد، برای دامنه‌ای که DNSش در Cloudflare است. به هیچ پورت بازی نیاز ندارد: Let's Encrypt به جای آن یک رکورد DNS را بررسی می‌کند (**چالش DNS-01**) که acme.sh آن را از راه API کلادفلر می‌سازد و پاک می‌کند.

**گواهی wildcard** هر نام تک‌سطحی را پوشش می‌دهد: `panel.example.com`، `sub.example.com` و مانند آنها. **توکن API** کلیدی است که به یک برنامه اجازه می‌دهد مجموعه‌ی محدودی از کارها را در حساب Cloudflare شما انجام دهد.

## گام‌ها {#steps}

1. **یک توکن محدودشده بسازید.** در Cloudflare: **My Profile → API Tokens → Create Token**، از قالب **Edit zone DNS** استفاده کنید و زیر **Zone Resources** فقط `example.com` را انتخاب کنید. آن را بسازید و توکن را کپی کنید؛ فقط یک بار نشان داده می‌شود.

2. **منو را اجرا کنید:**

   ```bash
   w-ui
   ```

   **21. Cloudflare SSL certificate** را انتخاب کنید و جواب بدهید:

   | سؤال | جواب |
   |---|---|
   | Input your domain here | `example.com` (بدون `*.`) |
   | Are you using a Cloudflare API Token or Global API Key? (t/g) | `t` |
   | Input your token here | توکن |
   | Would you like to modify --reloadcmd for ACME? | `n` |
   | Would you like to set this certificate for the panel? | `y` |

   acme.sh از Let's Encrypt گواهی `example.com` و `*.example.com` را می‌خواهد، جفت گواهی و کلید را در `/etc/wui/certs/example.com/` نصب می‌کند، تمدید خودکار را روشن می‌کند و آن را برای پنل تنظیم می‌کند.

3. **یک نام را به سرور اشاره دهید.** در DNS کلادفلر یک رکورد `A` مثل `panel` ← `203.0.113.9` بسازید، روی **DNS only** (ابر خاکستری).

## بررسی کنید کار کرده {#check-it-worked}

```bash
w-ui settings | grep -E '^(cert|key):'
curl -sI https://panel.example.com:41234/ | head -1
```

مسیر گواهی زیر `/etc/wui/certs/example.com/` است و `curl` بدون خطای گواهی وصل می‌شود.

حالا هر نامی زیر این zone برای پنل، سرویس سابسکریپشن، یا یک میزبان در صفحه‌ی میزبان‌ها کار می‌کند. تمدید خودکار است و از همین توکن استفاده می‌کند، پس آن را در Cloudflare پاک نکنید.

::: tip
اگر به جای توکن از **Global API Key** (`g`) استفاده کنید، منو ایمیل حساب را هم می‌پرسد. توکن محدودشده امن‌تر است: فقط می‌تواند DNS یک zone را ویرایش کند.
:::
