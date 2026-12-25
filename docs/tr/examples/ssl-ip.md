---
description: "Alan adı olmadan sunucunun kendi adresinde HTTPS: altı saatte bir yenileme için kontrol edilen Let's Encrypt altı günlük sertifikası."
---

# IP için sertifika, alan adı olmadan {#a-certificate-for-the-ip-no-domain}

Bu rehber panele sunucunun çıplak IP adresi için güvenilir bir HTTPS sertifikası verir; hiç alan adı gerekmez. Kurulum betiğinin varsayılanıdır.

Let's Encrypt IP adresleri için sertifikayı **short-lived** (kısa ömürlü) profiliyle verir: yaklaşık altı gün geçerlidir ve otomatik yenilenmesi beklenir. W-UI bu yenilemeyi sizin için kurar.

## Gerekenler {#what-you-need}

- Sunucuda genel bir IPv4 adresi (IPv6 eklenebilir).
- İnternetten erişilebilen 80 portu; bulut sağlayıcının güvenlik duvarında da. Her yenileme onu kullanır.

## Kurulumda {#at-install}

Sertifika sorusunda Enter'a basın: **2. Let's Encrypt for IP Address** varsayılandır. Gözetimsiz kurulumda `--ip-cert` (veya `--ip-cert 203.0.113.9`) verin.

## Kurulu bir panelde {#on-an-installed-panel}

1. Güvenlik duvarı açıksa 80 portunu açın: `ufw allow 80/tcp`.
2. `w-ui` çalıştırın, **20. SSL certificate**, sonra **6. Get SSL for IP Address (6-day cert, auto-renews)** seçin.
3. Soruları yanıtlayın:

   | Soru | Yanıt |
   |---|---|
   | (algılanan adres) | `Server IP detected: …` olarak gösterilir; sizinki olduğunu kontrol edin. |
   | Do you have an IPv6 address to include? | IPv6 adresiniz, atlamak için Enter. |
   | Port to use for ACME HTTP-01 listener | `80` için Enter. |

   80 portu kullanımdaysa menü başka bir port sorar. Let's Encrypt yine 80'e bağlanır, bu yüzden dış 80 portunu verdiğiniz porta yönlendirmeniz gerekir.

4. Sertifika çıkarılır, kurulur ve panel yeniden başlar. Menü `Validity: ~6 days (auto-renews via acme.sh, checked every 6 hours)` ile biter.

## Çalıştığını kontrol edin {#check-it-worked}

```bash
systemctl list-timers wui-cert-renew.timer
openssl s_client -connect 203.0.113.9:41234 </dev/null 2>/dev/null | openssl x509 -noout -dates
```

İlki bir sonraki çalışmayı, altı saat içinde, gösterir. İkincisi birbirinden yaklaşık altı gün aralıklı `notBefore` ve `notAfter` değerlerini yazdırır. Sonra tarayıcıda `https://203.0.113.9:41234/<your URL path>/` adresini açın: uyarı olmamalı.

## Yenileme {#renewal}

`wui-cert-renew.timer` acme.sh'ı altı saatte bir çalıştırır; acme.sh sertifika altı günlük olunca yeniler. Panel dosyalar değiştiğinde onları yeniden okur, hiçbir şey yeniden başlamaz.

::: warning Uyarı
80 portu erişilebilir kalmalıdır. Kapalıysa yenileme başarısız olur ve sertifika birkaç gün içinde dolar. İki haftadan az kaldığında Ayarlar'ın üstündeki güvenlik uyarıları bunu söyler.
:::
