---
description: "Sunucunuzun adresini engelleyen hedefler için birkaç tıklamayla Cloudflare WARP giden bağlantısı; varsayılan olarak veya yalnızca seçtiğiniz siteler için."
---

# Cloudflare WARP giden bağlantısı {#a-cloudflare-warp-outbound}

Bu rehber Cloudflare WARP'ı giden bağlantı olarak ekler; müşteri trafiği (tamamı veya yalnızca seçtiğiniz siteler) sunucunuzun yerine bir Cloudflare adresiyle çıkar. Bir site barındırma sağlayıcınızın adreslerini engelliyorsa işe yarar.

**WARP**, Cloudflare'in WireGuard tabanlı ücretsiz servisidir. Panel sizin için Cloudflare'de bir WARP cihazı kaydeder ve onu WireGuard giden bağlantısına dönüştürür.

## Adımlar {#steps}

1. **Giden bağlantılar**'a gidin, **daha fazla**'yı açıp **WARP**'ı seçin.
2. **WARP hesabı oluştur**'a basın. Panel Cloudflare'de bir cihaz kaydeder ve hesap bilgilerini gösterir.
3. İsteğe bağlı: WARP+ anahtarınız varsa (26 karakter), **WARP / WARP+ lisans anahtarı** alanına girin.
4. **Giden bağlantı ekle**'ye basın. WARP için bir WireGuard giden bağlantısı listede belirir.
5. **HTTP** ile **denetleyin**: çıkış ülkesi Cloudflare'inki olur.

## Kullanımı {#use-it}

Birini seçin:

- **Her şey için:** satır menüsü → **En üste taşı**, sonra **Kaydet**. Artık tüm müşteri trafiği WARP üzerinden çıkar.
- **Yalnızca seçilen siteler için:** **Yönlendirme → Yönlendirme kuralları → Kural ekle**, adları **Alan adı** alanına yazın (örneğin `example.com`), **Giden bağlantı etiketi**'ni WARP giden bağlantısı yapın ve **Kaydet**. Geri kalan her şey kendi rotasını korur.

## Çalıştığını kontrol edin {#check-it-worked}

**Yönlendirme → Rota test aracı**'nda seçtiğiniz alan adlarından biri WARP giden bağlantısını vermelidir. Bağlı bir cihazdan o site artık açılmalıdır.

**IP'yi değiştir**, mevcut adres de engellendiğinde Cloudflare'den başka bir adres ister.

::: warning Uyarı
WARP'ın ücretsiz katmanı bir sunucu için değil bir kişi içindir. Yoğun kullanım için kendi ücretli atlamanızı çalıştırın ([Tüm trafik temiz bir sunucu üzerinden](/tr/examples/hop-all-traffic)).
:::
