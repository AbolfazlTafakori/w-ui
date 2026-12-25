---
description: "Kapsamı sınırlı bir Cloudflare API token'ıyla DNS-01 doğrulaması üzerinden example.com ve *.example.com için tek sertifika; 80 portu gerekmez."
---

# Cloudflare üzerinden joker (wildcard) sertifika {#a-wildcard-certificate-through-cloudflare}

Bu rehber, DNS'i Cloudflare'de olan bir alan adı için `example.com` ve altındaki her adı (`*.example.com`) kapsayan tek bir sertifika alır. Açık port gerekmez: Let's Encrypt bunun yerine bir DNS kaydını denetler (**DNS-01 challenge**); acme.sh bu kaydı Cloudflare API'si üzerinden oluşturur ve siler.

**Joker sertifika** tek düzeyli her adı kapsar: `panel.example.com`, `sub.example.com` vb. **API token'ı**, bir programın Cloudflare hesabınızda sınırlı işlemler yapmasını sağlayan anahtardır.

## Adımlar {#steps}

1. **Kapsamı sınırlı bir token oluşturun.** Cloudflare'de: **My Profile → API Tokens → Create Token**, **Edit zone DNS** şablonunu kullanın ve **Zone Resources** altında yalnızca `example.com`'u seçin. Oluşturup token'ı kopyalayın; bir kez gösterilir.

2. **Menüyü çalıştırın:**

   ```bash
   w-ui
   ```

   **21. Cloudflare SSL certificate** seçin ve yanıtlayın:

   | Soru | Yanıt |
   |---|---|
   | Input your domain here | `example.com` (`*.` olmadan) |
   | Are you using a Cloudflare API Token or Global API Key? (t/g) | `t` |
   | Input your token here | token |
   | Would you like to modify --reloadcmd for ACME? | `n` |
   | Would you like to set this certificate for the panel? | `y` |

   acme.sh Let's Encrypt'ten `example.com` ve `*.example.com` için sertifika ister, çifti `/etc/wui/certs/example.com/` altına kurar, otomatik yenilemeyi açar ve panel için ayarlar.

3. **Bir adı sunucuya yönlendirin.** Cloudflare DNS'inde `panel` → `203.0.113.9` gibi bir `A` kaydı ekleyin, **DNS only** (gri bulut).

## Çalıştığını kontrol edin {#check-it-worked}

```bash
w-ui settings | grep -E '^(cert|key):'
curl -sI https://panel.example.com:41234/ | head -1
```

Sertifika yolu `/etc/wui/certs/example.com/` altındadır ve `curl` sertifika hatası olmadan bağlanır.

Bölgedeki her ad artık panel, abonelik servisi veya Ana makineler sayfasındaki bir ana makine için kullanılabilir. Yenileme otomatiktir ve yine token'ı kullanır, bu yüzden onu Cloudflare'de silmeyin.

::: tip İpucu
Bunun yerine **Global API Key** (`g`) kullanırsanız menü hesabın e-postasını da sorar. Kapsamı sınırlı token daha güvenlidir: yalnızca tek bir bölgenin DNS'ini düzenleyebilir.
:::
