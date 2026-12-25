---
description: "Operatörlerin en sık yaptığı işler için adım adım tarifler; her biri çalışan bir sonuç ve bunu kontrol etme yolu ile biter."
---

# Örnekler {#examples}

Her örnek baştan sona bir rehberdir: yeni bir panelden çalışan bir sonuca kadar izleyebileceğiniz numaralı adımlar, olduğu gibi kopyalayabileceğiniz komutlar ve çalıştığını nasıl kontrol edeceğinizi gösteren son bir adım. W-UI'nin kurulu olduğunu ([Kurulum](/tr/guide/install)) ve sunucuda root olarak terminal açabildiğinizi varsayarlar.

Metin boyunca `203.0.113.9` sunucunuzun adresini, `panel.example.com` alan adınızı ve `41234` panel portunuzu temsil eder; kendinizinkilerle değiştirin (`w-ui settings` portu yazdırır).

## Sertifikalar {#certificates}

- [Alan adı için sertifika](/tr/examples/ssl-domain): kurulum betiğinden veya menüden `panel.example.com` için Let's Encrypt.
- [IP için sertifika, alan adı olmadan](/tr/examples/ssl-ip): çıplak adreste, kendini yenileyen altı günlük sertifikayla HTTPS.
- [Cloudflare üzerinden joker (wildcard) sertifika](/tr/examples/wildcard-cloudflare): 80 portu olmadan `*.example.com` için tek sertifika.

## Müşteri trafiğini yönlendirme {#routing-customers-traffic}

- [Tüm trafik temiz bir sunucu üzerinden](/tr/examples/hop-all-traffic): müşteriler buraya bağlanır, trafikleri başka bir sunucudan çıkar.
- [Yerel trafik doğrudan, gerisi atlama üzerinden](/tr/examples/split-routing): kendi ülkenizin siteleri dolambaca girmez.
- [Cloudflare WARP giden bağlantısı](/tr/examples/warp): birkaç tıklamayla Cloudflare'den ücretsiz bir çıkış adresi.
- [Reklamları ve BitTorrent'i engelleme](/tr/examples/blocking-rules): istenmeyen trafiği herkes için veya tek müşteri için düşürün.

## Sunucuyu işletme {#running-the-server}

- [Telegram'a yedek alma](/tr/examples/backup-telegram): her yedek sohbetinize gelir.
- [cloud-init ile gözetimsiz kurulum](/tr/examples/cloud-init): terminal olmadan kurun ve sonucu bir dosyadan okuyun.
- [Paneli başka sunucuya taşıma](/tr/examples/move-server): yeni donanımda aynı panel, müşteriler ve anahtarlar.
