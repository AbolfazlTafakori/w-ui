---
description: "W-UI برای هر پروتکل از کدام پورت‌ها استفاده می‌کند، پنل و نصب‌کننده چه چیزهایی را خودشان باز می‌کنند، و قانون‌های آماده‌ی ufw، nftables و فایروال ابری برای باز کردن فقط همان‌ها."
---

# پورت‌ها و فایروال {#ports-and-firewall}

این صفحه همه‌ی پورت‌هایی را که W-UI و تونل‌هایش استفاده می‌کنند فهرست می‌کند، توضیح می‌دهد پنل و نصب‌کننده خودشان چه چیزهایی را باز می‌کنند، و قانون‌های آماده برای ufw، nftables و فایروال ارائه‌دهنده‌ی ابری شما می‌دهد. قاعده ساده است: فقط چیزی را باز کنید که استفاده می‌کنید.

**پورت** یک درِ شماره‌دار روی سرور است؛ هر سرویس روی شماره‌ی خودش، با TCP یا UDP، گوش می‌دهد. **فایروال** تعیین می‌کند غریبه‌ها اجازه دارند در کدام درها را بزنند. اگر پورت یک تونل بسته باشد، برنامه‌ی مشتری‌ها بدون هیچ پیام خطایی به timeout می‌خورد؛ پس وقتی «هیچ چیز وصل نمی‌شود»، این اولین چیزی است که باید بررسی کنید.

## پورت‌ها {#ports}

| پورت | پروتکل | کاربرد |
|------|--------|--------|
| `22` | TCP | SSH. باز نگهش دارید، وگرنه دسترسی خودتان قطع می‌شود. |
| *پورت پنل* | TCP | پنل. موقع نصب تصادفی انتخاب می‌شود؛ `w-ui settings` آن را در خط `port:` نشان می‌دهد. |
| `80` | TCP | چالش ACME (Let's Encrypt)، موقع صدور گواهی و در هر تمدید. |
| *پورت سابسکریپشن* | TCP | فقط وقتی سرویس سابسکریپشن شنونده‌ی جداگانه دارد (`subPort:` در `w-ui settings`). |
| *برای هر اینترفیس* | UDP | پورت شنود هر اینترفیس WireGuard یا AmneziaWG. |
| `443` یا پورت انتخابی | TCP یا UDP | OpenVPN، برای هر اینترفیس. |
| `443` یا پورت انتخابی | TCP و UDP | OpenConnect: TLS روی TCP، و DTLS روی UDP با همان شماره. |
| `500`، `4500` | UDP | IKEv2، و IPsec زیر L2TP. |
| `1701` | UDP | L2TP، داخل IPsec. |
| ESP (پروتکل IP شماره‌ی 50) | | IPsec برای کلاینتی که پشت NAT نیست. پشت NAT، داخل UDP 4500 جابه‌جا می‌شود. |
| `1723` | TCP | اتصال کنترلی PPTP. |
| GRE (پروتکل IP شماره‌ی 47) | | داده‌های PPTP. بدون آن، کلاینت PPTP وصل می‌شود ولی هیچ ترافیکی رد نمی‌شود. |
| *پورت veil* | UDP | ترنسپورت veil یک تونل WireGuard. پنل بازش می‌کند. |
| *پورت anchor یا mirror* | TCP | ترنسپورت anchor یا mirror یک تونل WireGuard (443 بیشتر از همه شبیه وب‌سرور است). پنل بازش می‌کند. |
| `443` روی وب‌سرور شما | TCP | drift، relay، mold و bare از راه وب‌سرور یا CDN شما به گیت‌وی‌شان می‌رسند. پورت خود گیت‌وی روی 127.0.0.1 گوش می‌دهد و بسته می‌ماند، مگر اینکه جلودار روی ماشین دیگری باشد. |
| `443`، یا هر چه انتخاب شود | TCP | اینباند Xray، AnyTLS یا ShadowTLS. mKCP از UDP استفاده می‌کند. |
| `443`، یا هر چه انتخاب شود | UDP | اینباند Hysteria2، TUIC یا MASQUE. |
| `10085`، `18639` | TCP | پورت‌های کنترل xray و sing-box، فقط روی 127.0.0.1. چیزی باز نکنید. |
| *پورت جداگانه* | مطابق پروتکل | تونل L2TP، PPTP یا IKEv2 که پورت جداگانه گرفته. پورت استاندارد هم همچنان لازم است؛ [اینترفیس‌ها](/fa/panel/interfaces#ports-of-their-own-l2tp-pptp-and-ikev2) را ببینید. |

برای دیدن اینکه واقعاً چه چیزی روی سرور گوش می‌دهد:

```bash
ss -tulpn
```

## چه چیزهایی برایتان باز می‌شود {#what-is-opened-for-you}

- **پنل.** وقتی ufw یا firewalld روشن است، پنل خودش پورت‌های تونل‌هایش را باز می‌کند، از جمله GRE و ESP: سرویس `wui-firewall.service` آنچه را تونل تازه لازم دارد باز می‌کند و آنچه را برای تونلی که دیگر نیست باز کرده بود می‌بندد، و هیچ‌وقت قانونی را که خودتان گذاشته‌اید نمی‌بندد. پورت‌های [اینباندهای پراکسی](/fa/panel/proxies) هم به همین شکل باز می‌شوند. به مشتری‌های هر تونل VPN هم راه می‌دهد: ترافیکی که به اینترنت می‌فرستند و ufw به‌طور پیش‌فرض دورش می‌ریزد، و پرس‌وجوهایشان از DNS پنل روی آدرس تونل.
- **نصب‌کننده.** در فایروالی که از قبل روشن است، پورت پنل، پورت سابسکریپشن، و پورت 80 را وقتی گواهی از طریق آن تمدید می‌شود باز می‌کند. برای پنلی که روی 127.0.0.1 بسته شده هیچ پورتی باز نمی‌شود.
- **شما.** باز نگه داشتن SSH با خودتان است، و همین‌طور هر چیزی در ارائه‌دهنده‌ی ابری‌تان.

## ufw، از منو {#ufw-from-the-menu}

`w-ui` ← **23. Firewall**:

| گزینه | چه می‌کند |
|---|---|
| **1** Install Firewall | اگر ufw نصب نیست، نصبش می‌کند. اگر هنوز فعال نیست، به SSH، HTTP، HTTPS، پورت پنل و پورت همه‌ی اینترفیس‌های WireGuard، AmneziaWG و OpenVPN در حال اجرا اجازه می‌دهد و بعد فعالش می‌کند. |
| **2** Port List [numbered] | `ufw status numbered`. |
| **3** Open Ports | فهرستی مثل `80,443,2053` یا بازه‌ای مثل `400-500` را باز می‌کند (بازه هم TCP و هم UDP را باز می‌کند). |
| **4** Delete Ports from List | قانون‌ها را با شماره‌ی قانون یا با پورت حذف می‌کند. |
| **5** / **6** Enable / Disable Firewall | `ufw enable` / `ufw disable`. |
| **7** Firewall Status | `ufw status verbose`. |

## ufw، دستی {#ufw-by-hand}

خط‌های مربوط به پروتکل‌هایی را که اجرا می‌کنید باز کنید (`41234` را با پورت پنل و `51820` را با پورت هر اینترفیس WireGuard عوض کنید):

```bash
ufw allow 22/tcp
ufw allow 41234/tcp          # پورت پنل
ufw allow 80/tcp             # تمدید گواهی
ufw allow 51820/udp          # هر اینترفیس WireGuard
ufw allow 443/tcp            # OpenVPN روی TCP، یا OpenConnect
ufw allow 443/udp            # DTLS در OpenConnect
ufw allow 500,4500/udp       # IKEv2 و L2TP/IPsec
ufw allow 1701/udp           # L2TP
ufw allow proto esp from any # IPsec بدون NAT
ufw allow 1723/tcp           # PPTP
ufw allow proto gre from any # داده‌های PPTP
ufw route allow from 10.66.0.0/16             # each VPN tunnel's subnet: its internet
ufw allow from 10.66.0.0/16 to any port 53    # and its DNS
ufw --force enable
ufw status verbose
```

::: warning
پیش از فعال کردن سیاست default-deny به SSH اجازه بدهید، و پیش از بستن نشست اول SSH، از یک نشست دوم آزمایش کنید تا دسترسی خودتان قطع نشود.
:::

## nftables {#nftables}

```nft [/etc/nftables.conf]
table inet filter {
  chain input {
    type filter hook input priority 0; policy drop;
    ct state established,related accept
    iif lo accept
    tcp dport { 22, 80, 443, 1723, 41234 } accept
    udp dport { 443, 500, 1701, 4500, 51820 } accept
    meta l4proto { esp, gre } accept
    icmp type echo-request accept
  }
}
```

بارگذاری و بررسی:

```bash
nft -c -f /etc/nftables.conf   # فقط بررسی نحو
nft -f /etc/nftables.conf
systemctl enable nftables
```

پنل جدول‌های خودش (`inet wui` و `inet wui_policy`) را کنار جدول‌های شما نگه می‌دارد و هیچ‌وقت به `filter` دست نمی‌زند.

## فایروال‌های ابری {#cloud-firewalls}

Hetzner، DigitalOcean، AWS و بقیه *پیش از* رسیدن بسته به سرور فیلتر می‌کنند. همان پورت‌ها را آنجا هم باز کنید، و GRE و ESP را هم، اگر ارائه‌دهنده آنها را در فهرستش دارد. نصب‌کننده نمی‌تواند این کار را برایتان انجام دهد و همین را هم می‌گوید.

## بررسی پورت از بیرون {#checking-a-port-from-outside}

از یک ماشین دیگر:

```bash
nc -vz 203.0.113.9 41234      # TCP: "succeeded" یعنی باز است
nc -vzu 203.0.113.9 51820     # UDP: نبودِ پاسخ عادی است؛ "refused" یعنی بسته است
```

برای تونل‌های UDP، آزمایش واقعی این است که یک کلاینت وصل شود و زمان handshake آن در پنل به‌روز شود.

## مطالب مرتبط {#related}

- [امنیت](/fa/operations/security)
- [پراکسی معکوس](/fa/operations/reverse-proxy)
