---
description: "Yerel hedefler doğrudan bu sunucudan, geri kalan her şey atlama üzerinden: filtreli ülkedeki çoğu operatörün istediği kural."
---

# Yerel trafik doğrudan, gerisi atlama üzerinden {#local-traffic-direct-the-rest-through-the-hop}

Bu rehber tek bir yönlendirme kuralı ekler; böylece kendi ülkenizdeki siteler doğrudan bu sunucudan çıkarken geri kalan her şey atlama üzerinden gitmeye devam eder. Giden bağlantıların en üstünde bir atlama varken ([Tüm trafik temiz bir sunucu üzerinden](/tr/examples/hop-all-traffic)) yerel siteler de dolambaca girer: bu daha yavaştır ve bazı yerel siteler yabancı adresleri reddeder.

**Yönlendirme kuralı**, "bu hedeflere (veya bu müşterilerden) giden trafik şu giden bağlantıdan çıksın" der. `geoip:ir`, "İran'da kayıtlı her adres" demektir; kendi ülkenizin iki harfli kodunu kullanın.

## Adımlar {#steps}

1. **Yönlendirme → Yönlendirme kuralları**'na gidip **Kural ekle**'ye basın.
2. Doldurun:

   | Alan | Değer |
   |-------|-------|
   | **IP** | `geoip:ir` (ülkenizin kodu) |
   | **Giden bağlantı etiketi** | `direct` |

3. **Kaydet**'e basın. Hemen uygulanır.
4. **Sıra önemlidir.** Kurallar yukarıdan aşağı denenir ve ilk eşleşen kazanır. Yeni kuralı, aynı trafiği önce yakalayacak her kuralın üstüne sürükleyin.

## Çalıştığını kontrol edin {#check-it-worked}

**Yönlendirme → Rota test aracı**'nı açıp iki adres deneyin:

- yerel bir sitenin adresi: sonuç `direct` olmalı;
- `1.1.1.1` gibi yabancı bir adres: sonuç atlama olmalı.

Bağlı bir cihazda yerel bir "IP adresim ne" sitesi bu sunucunun adresini, yabancı bir site atlamanınkini göstermelidir.

## Adreslerin yanı sıra alan adları {#domains-as-well-as-addresses}

Adresleri değişen bir site (örneğin CDN arkasındaki yerel bir banka) için adlarını kuralın **Alan adı** alanına virgülle ayrılmış liste olarak yazın. Panel bunları çözümler ve adresleri güncel tutar.

::: tip İpucu
Ülke listeleri geo dosyalarından gelir. Yenilemek için: `w-ui` → **27. Update geo files**.
:::
