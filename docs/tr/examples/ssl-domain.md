---
description: "Bir alan adını sunucuya yönlendirin ve kurulum betiğinden veya menüden, otomatik yenilemeli ücretsiz bir Let's Encrypt sertifikası alın."
---

# Alan adı için sertifika {#a-certificate-for-a-domain}

Bu rehber panele `panel.example.com` gibi bir alan adı için güvenilir bir HTTPS sertifikası verir; tarayıcı kilit simgesi gösterir ve uyarı vermez. Yaklaşık beş dakika sürer.

**Sertifika**, sunucunun gerçekten `panel.example.com` olduğunu tarayıcıya kanıtlar. **Let's Encrypt** bunları ücretsiz verir; bunun için 80 portundan sunucunuza bağlanır ve adın orayı gösterdiğini denetler (**HTTP-01 challenge**). Sertifika 90 gün geçerlidir ve otomatik yenilenir.

## Gerekenler {#what-you-need}

- Kontrolünüzde bir alan adı ve DNS ayarlarına erişim.
- İnternetten erişilebilen 80 portu; bulut sağlayıcınızın güvenlik duvarında da.

## Adımlar {#steps}

1. **Adı sunucuya yönlendirin.** DNS sağlayıcınızda bir `A` kaydı ekleyin: ad `panel`, değer `203.0.113.9` (sunucunuzun IPv4'ü). Cloudflare kullanıyorsanız proxy'li değil **DNS only** (gri bulut) yapın.

2. **Çözümlenmesini bekleyin.** Sunucuda:

   ```bash
   dig +short panel.example.com
   ```

   Sunucunuzun adresini yazdırana kadar tekrarlayın. Saniyelerden bir saate kadar sürebilir.

3. Güvenlik duvarı açıksa **80 portunu açın**:

   ```bash
   ufw allow 80/tcp
   ```

4. **Sertifikayı çıkarın.** Kurulumda **1. Let's Encrypt for Domain**'i seçip adı girin. Kurulu bir panelde çalıştırın:

   ```bash
   w-ui
   ```

   **20. SSL certificate**, sonra **1. Get SSL (Domain)** seçin ve yanıtlayın:

   | Soru | Yanıt |
   |---|---|
   | Please enter your domain name | `panel.example.com` |
   | Please choose which port to use | `80` için Enter |
   | Would you like to modify --reloadcmd for ACME? | `n` (`w-ui restart` korunur) |
   | Would you like to set this certificate for the panel? | `y` |

   Menü sertifikayı acme.sh ile çıkarır, `/etc/wui/certs/panel.example.com/` altına kurar, panel için ayarlar ve paneli yeniden başlatır.

5. **Paneli açın**: `https://panel.example.com:41234/<your URL path>/`. Kilit simgesi uyarısız görünmelidir.

## Çalıştığını kontrol edin {#check-it-worked}

```bash
curl -sI https://panel.example.com:41234/ | head -1
w-ui settings | grep -E '^(cert|key|scheme):'
```

`curl`, sertifika hatası olmadan bir `HTTP/… 404` satırı yazdırır (çıplak yol bilerek gizlidir) ve `w-ui settings` `scheme: https` ile sertifika yollarını gösterir.

## Yenileme {#renewal}

acme.sh kendi cron girdisiyle ve altı saatte bir kontrol eden `wui-cert-renew.timer` ile kendiliğinden yeniler. Her yenilemeden sonra `w-ui restart` çalıştırır. Hemen yenilemek için: `w-ui` → **20** → **3. Force Renew**. Elinizdeki sertifikaları görmek için: **20** → **4. Show Existing Domains**.

## Başarısız olursa {#if-it-fails}

- **Issuing certificate failed**: 80 portu bir yerde kapalı (sunucu güvenlik duvarı, bulut güvenlik duvarı) ya da `A` kaydı henüz burayı göstermiyor. İkisini de kontrol edip tekrar deneyin.
- **Port 80 in use**: başka bir web sunucusu onu tutuyor. Sertifika alırken durdurun ya da port gerektirmeyen [Cloudflare üzerinden joker sertifika](/tr/examples/wildcard-cloudflare) tarifini kullanın.

Çıplak IP adresi hâlâ aynı porta ulaşır, yalnızca sertifika uyarısıyla. IP'yi de kapsamak için bkz. [IP için sertifika](/tr/examples/ssl-ip).
