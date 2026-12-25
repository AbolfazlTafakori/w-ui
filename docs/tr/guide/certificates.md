---
description: "Panel tek portunda HTTPS'i nasıl sunar: dört sertifika seçeneği, yenilemenin nasıl işlediği, w-ui sertifika menüleri, dosyaların yeri ve kendi proxy'nizin arkasında çalıştırma."
---

# Sertifikalar {#certificates}

Sertifika, tarayıcının paneli `https://` üzerinden açmasını sağlar; böylece parolanız ve oturumunuz yolda şifrelenir. Panel HTTPS'i kendisi, tek portunda sunar: kurulacak bir reverse proxy yoktur ve adres de alan adı da panele aynı şekilde ulaşır. Bu sayfa kurulumdaki dört seçeneği, yenilemenin nasıl işlediğini, sonradan `w-ui` menüsünden sertifika alma veya değiştirmeyi, dosyaların yerini, abonelik servisinin sertifikasını ve kendi proxy'nizin arkasında ne yapacağınızı anlatır.

**Let's Encrypt** ücretsiz bir sertifika otoritesidir. Bir ad veya adresi kontrol ettiğinizi, sunucunuza **80 portundan** bağlanarak kanıtlar ("HTTP-01 challenge"); bu yüzden sertifika verilirken veya yenilenirken 80 portu internetten erişilebilir olmalıdır.

## Kurulum sırasında {#at-install-time}

| Seçenek | Geçerlilik | Gereken | Uygun olduğu durum |
|--------|----------|-------|-------|
| **1. Let's Encrypt for Domain** | 90 gün, otomatik yenilenir | DNS `A` kaydı bu sunucuyu gösteren bir alan adı ve erişilebilir 80 portu | Adla paylaştığınız bir panel |
| **2. Let's Encrypt for IP Address** (varsayılan) | 6 gün, otomatik yenilenir | Erişilebilir 80 portu | Hiç alan adı olmayan her sunucu |
| **3. Custom SSL Certificate** | Dosyalarınız ne diyorsa | Tam zincirli sertifikanın ve anahtarının yolları | Zaten yönettiğiniz sertifikalar, certbot'tan veya bir joker sertifikadan |
| **4. Skip SSL** | | Panelin önünde bir proxy veya SSH tüneli | Yalnızca ileri düzey kurulumlar |

Her seçeneğin ne sorduğu [Kurulum → Sertifika](/tr/guide/install#the-certificate) bölümündedir. Birkaç ayrıntı:

- **Alan adı:** isteğe bağlı bir e-posta, Let's Encrypt'in süre dolumu bildirimlerini alır (`--email`). Anahtar ECDSA P-256'dır.
- **IP adresi:** kurulum betiği genel IPv4 adresini algılayıp onaylamanızı ister ve aynı sertifikaya bir IPv6 adresi ekleyebilir. Let's Encrypt'in kısa ömürlü profilini kullanır.
- **Özel:** panelin `wui` hesabı okuyabildiği sürece dosyalar oldukları yerde kalır, yani onları yenileyen şey çalışmaya devam eder. Okuyamıyorsa `/etc/wui/certs/panel.crt` ve `panel.key` konumuna kopyalanır; her yenilemeden sonra onları tekrar kopyalayıp paneli yeniden başlatmanız (ya da `wui`'ye asıl dosyalar için okuma izni vermeniz) gerekir.
- **80 portu doluysa:** elle kurulum, challenge dinleyicisi için başka bir port sorar ve dış 80 portunu ona yönlendirirsiniz. Otomatik kurulum ve terminalsiz her kurulum sertifikayı atlar ve 80 portunu onu tutan programa bırakır.

Sertifika alma başarısız olursa kurulum başarısız olmaz: panel düz HTTP ile açılır, kurulum betiği Let's Encrypt'in kendi hatasını yazdırır; nedenini düzeltip menüden tekrar denersiniz.

## Yenileme sizden bir şey istemez {#renewal-needs-nothing-from-you}

Sertifikayı iki mekanizma yeniler ve ikisinden biri tek başına yeterlidir:

- acme.sh'ın kendi cron girdisi;
- `wui-cert-renew.timer`, `acme.sh --cron` komutunu altı saatte bir (30 dakikaya kadar rastgele gecikmeyle) çalıştıran bir systemd zamanlayıcısı. Birçok küçük imaj cron servisi olmadan geldiği ve altı günlük bir sertifika günlük kontrolü bekleyemeyeceği için vardır.

```bash
systemctl list-timers wui-cert-renew.timer
```

Yenileme sertifika dosyalarını yerinde yeniden yazar. **Panel bunu kendisi fark eder:** dosyalar değiştiğinde çifti yeniden okur; hiçbir şey yeniden başlamaz ve hiçbir tünel kopmaz.

::: warning Uyarı
Yenileme her seferinde 80 portuna yeniden ihtiyaç duyar. Sağlayıcınızda TCP 80'i açık tutun. Kapalıysa yenileme sessizce başarısız olur ve panel süresi dolmuş bir sertifika sunmaya başlar.
:::

## Sonradan, menüden {#later-from-the-menu}

`w-ui` → **20. SSL certificate**:

| Öğe | Ne yapar |
|------|--------------|
| **1. Get SSL (Domain)** | Bir alan adı için Let's Encrypt sertifikası çıkarır ve panele ayarlar |
| **2. Revoke & Remove** | Sertifikaları listeler, adını verdiğinizi iptal eder, dosyalarını ve yenilemesini kaldırır; panel onu sunuyorsa panel HTTP'ye döner ve yeniden başlar |
| **3. Force Renew** | Adını verdiğinizi hemen yeniler |
| **4. Show Existing Domains** | Her sertifikayı yolları ve bitiş tarihiyle, varsa özel panel sertifikasını ve yenileme zamanlayıcısını listeler |
| **5. Set Cert paths for the panel** | Paneli `/etc/wui/certs` içindeki bir sertifikaya veya yazdığınız herhangi dosyalara (örneğin certbot'unkiler; `wui`'ye okuma izni verilir) yönlendirir |
| **6. Get SSL for IP Address (6-day cert, auto-renews)** | Sunucunun IP adresi için sertifika çıkarır. 80 portu açık olmalıdır. |

`w-ui` → **21. Cloudflare SSL certificate**, bir Cloudflare API token'ıyla DNS doğrulaması üzerinden joker dahil sertifika alır, dolayısıyla 80 portu gerekmez.

`w-ui settings`, panelde sertifika yoksa bir IP sertifikası da önerir; [güncelleme](/tr/guide/update) de öyle.

## Dosyaların yeri {#where-the-files-live}

| Sertifika | Dosyalar |
|-------------|-------|
| Alan adı | `/etc/wui/certs/<domain>/fullchain.pem` ve `privkey.pem` |
| IP adresi | `/etc/wui/certs/ip/fullchain.pem` ve `privkey.pem` |
| Özel, kopyalanmış | `/etc/wui/certs/panel.crt` ve `panel.key` |

Özel anahtar mod 600'dür ve sahibi `wui`'dir. acme.sh `/root/.acme.sh` içinde durur.

## Abonelik servisi {#the-subscription-service}

Kurulum betiği abonelik servisini panelin sertifikasıyla kendi portunda açar; böylece `https://your.host:52811/subscribe/TOKEN` gibi bir müşteri bağlantısı ilk dakikadan itibaren çalışır. **Ayarlar → Abonelik** ona farklı bir port veya sertifika verebilir; o zaman müşterilere giden bağlantı o portu ve şemayı taşır.

## Kendi proxy'nizin arkasında {#behind-your-own-proxy}

1. Kurulumda **Skip** seçip 127.0.0.1'e bağlayın, ya da `--no-tls --local-only` verin.
2. TLS'i nginx veya Caddy'de sonlandırıp `http://127.0.0.1:PORT/` adresine proxy'leyin.
3. Panelin müşteri adreslerini `X-Forwarded-For`'dan okuması için **Ayarlar → Genel → Güvenilen proxy CIDR'leri** altına proxy'nin adresini ekleyin.

## Sorun giderme {#troubleshooting}

| Sorun | Çözüm |
|---------|-----|
| `the certificate was not issued` | Sağlayıcınızda ve ufw/firewalld'da TCP 80'i açın; alan adı için `A` kaydının bu sunucunun adresini gösterdiğini kontrol edin. Sonra `w-ui` → 20. |
| Tarayıcı sertifikanın başka bir ad için olduğunu söylüyor | Sertifika alan adı içinken adresi açtınız (veya tersi). `w-ui settings` çıktısındaki **Access URL**'i kullanın. |
| Sertifikanın süresi doldu | Yenileme sırasında 80 portu kapalıydı. Açıp `w-ui` → 20 → 3 kullanın. |
| Özel sertifika yenilemeden sonra çalışmıyor | `/etc/wui/certs/panel.*` içine kopyalanmıştı; tekrar kopyalayın ya da paneli asıl dosyalara yönlendirmek için menü 20 → 5 → 2 kullanın. |
