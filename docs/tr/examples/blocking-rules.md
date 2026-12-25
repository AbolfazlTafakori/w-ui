---
description: "BitTorrent'i, özel aralıkları, reklam alan adlarını, portları veya bütün ülkeleri her müşteri için çekirdekte, ya da tek bir müşteri için bir kuralla engelleyin."
---

# Reklamları ve BitTorrent'i engelleme {#block-ads-and-bittorrent}

Bu rehber istenmeyen trafiği engeller: BitTorrent, özel ağlarınız, reklam alan adları, bir port veya bütün bir ülke. **Temel yönlendirme** sekmesindeki engeller her müşteriye uygulanır ve çekirdekte (nftables ile) zorlanır; düşürülen trafik kimsenin kotasından düşülmez. Kural ise yalnızca tek bir müşteriyi veya grubu engeller.

## Herkes için {#for-everyone}

1. **Yönlendirme → Temel yönlendirme**'ye gidin.
2. Gerekenleri ayarlayın:

   | Alan | Varsayılan | Ne yapar |
   |---|---|---|
   | **BitTorrent protokolünü engelle** | açık | BitTorrent istemcilerinin varsayılan olarak kullandığı portları sayımdan önce düşürür; düşen hiçbir şey faturalanmaz. Bu portlardan başka porta alınmış istemci yakalanmaz. |
   | **IP'leri engelle** | `geoip:private` | Adresler, aralıklar (`10.0.0.0/8`) veya bütün bir ülke için `geoip:xx`. Varsayılan değer müşterileri LAN'ınızdan ve sunucunun özel ağlarından uzak tutar. |
   | **Alan adlarını engelle** | boş | Düşürülecek adlar; bir reklam listesindeki alan adları doğrudan yapıştırılabilir. Panel bunları çözümler ve her 15 dakikada bir yeniler. Engellenen adreslerdir, bu yüzden kastettiğiniz her adı yazın (`example.com` yanında `www.example.com` da). |
   | **Portları engelle** | boş | Bir portu herkese kapatır. `25`, müşterilerin spam'inin adresiniz adına şikâyet edilmesini önler. |

3. **Kaydet**'e basın. Hemen uygulanır.

## Çalıştığını kontrol edin {#check-it-worked}

Çekirdeğin ne tuttuğuna bakın:

```bash
nft list chain inet wui_policy wui_block
```

Adresleriniz ve portlarınız içinde görünür. Bağlı bir cihazda engellenen alan adı artık açılmaz.

## Tek müşteri veya grup için {#for-one-customer-or-group}

1. **Yönlendirme → Yönlendirme kuralları → Kural ekle**.
2. Engellenecekleri **Kullanıcı** veya **Grup** alanına, hedefleri **Alan adı** veya **IP** alanına yazın; **Giden bağlantı etiketi** `blocked` olsun.
3. **Kaydet** ve kuralı aynı trafiği önce yakalayacak her kuralın üstüne sürükleyin.

**Yönlendirme → Rota test aracı** ile kontrol edin. Her alan için [Yönlendirme](/tr/panel/routing) sayfasına bakın.
