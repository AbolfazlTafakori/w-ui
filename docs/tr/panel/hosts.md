---
description: "Müşteri yapılandırmalarının gösterdiği adresler. Ana makine yoksa her yapılandırma arayüzün uç noktasını arar; varsa müşteri, ana makine başına bir yapılandırma alır: CDN önü, ikinci adres veya alan adı ve IP gibi."
---

# Ana makineler {#hosts}

Ana makine (host), müşterilerin bağlandığı bir adrestir. Ana makine yokken her yapılandırma arayüzün kendi **Uç nokta** değerini (o tünelin genel adresi ve portu) arar. Ana makineler varken bir müşteri birkaç adrese (CDN önü, ikinci bir IP veya aynı sunucunun alan adı ve IP'si gibi) dağılır ve **ana makine başına** bir yapılandırma, bir QR kodu ve bir abonelik girdisi alır. Bir adres engellendiğinde müşteri, sizden yeni bir dosya almadan diğerine geçer.

Bu sayfa ana makinenin ne olduğunu, tabloyu ve denetimini, formun her alanını, her tür müşterinin ne aldığını ve birkaç değer ayarlandığında hangi adres ve portun kazandığını anlatır.

### Adım adım ana makine ekleme {#add-a-host-step-by-step}

1. Önce en az bir arayüz oluşturun; bir arayüz olana kadar **Ana makine ekle** gri kalır.
2. **Ana makine ekle**'ye basın. `cdn` gibi bir **Etiket** verin ve uygulanacağı **Arayüzler**'i işaretleyin.
3. **Adres** alanına müşterilerin arayabileceği her adresi yazın, örneğin `cdn.example.com` ve `203.0.113.7`. Arayüzün kendi uç noktasını kullanmak için boş bırakın.
4. Arayüzün portunu korumak için **Port**'u `0` bırakın.
5. Kaydedin, sonra satırda ⚡ **Şimdi denetle**'ye basın.
6. Müşteriler yeni adresi bir sonraki abonelik yenilemesinde alır.

Ana makineler WireGuard ve AmneziaWG arayüzlerine, OpenVPN'de ise ek `remote` satırları olarak uygulanır; bkz. [Müşteri ne alır](#what-a-customer-gets). OpenConnect, IKEv2, L2TP/IPsec ve PPTP her zaman arayüzün kendi uç noktasını kullanır.

Bu sayfadaki bir girdi, birkaç adres ve birkaç arayüz üzerindeki tek bir addır. Arayüz başına adres başına bir ana makine olarak saklanır; tek bir girdi olarak gösterilir ve düzenlenir.

## Özet kartı {#the-summary-card}

**Toplam**, **Etkin** ve **Devre dışı**: kaç ana makine girdisi olduğu.

## Araç çubuğu {#the-toolbar}

**Ana makine ekle** formu açar; bir arayüz olana kadar gridir. Girdiler işaretliyken araç çubuğu sayılarını × ile gösterir ve hepsi için **Etkinleştir**, **Devre dışı bırak** ve **Sil** sunar.

## Tablo {#the-table}

| Sütun | Ne gösterir |
|--------|---------------|
| ☐ | Seçmek için işaretleyin. |
| **İşlemler** | ↑ ve ↓ girdiyi yukarı veya aşağı taşır; sıra, müşteri yapılandırmalarının listelendiği sıradır. ⚡ **Şimdi denetle** girdinin her adresini bir müşteri cihazının yapacağı gibi dener ve sonucu gösterir. ✎ düzenler; 🗑 onaydan sonra siler. |
| **Etkinleştir** | Bir anahtar. Devre dışı ana makine saklanır ama verilmez. |
| **Etiket** | Ad, altında açıklamasıyla. Müşterinin bu ana makine için aldığı yapılandırmanın da adıdır, örneğin `Roya-cdn.conf`. |
| **Uç nokta** | Adresler ve port. Adres verilmemişse **Devralır**; arayüzün kendisininki kullanılır. |
| **Arayüzler** | Bu ana makinenin uygulandığı arayüzler. |
| **Ulaşılabilir** | Son denetimin bulduğuna göre **Ulaşılabilir** veya **Ulaşılamıyor**. Nedenini görmek için ulaşılamayanın üzerine gelin. Yeni ana makine denetlenene kadar Ulaşılabilir görünür. |
| **Etiketler** | Girdi için kendi etiketleriniz. |

### Şimdi denetle neyi kanıtlar {#what-check-now-proves}

Her adrese ana makinenin portundan TCP ile bağlanır. TCP üzerinden OpenVPN için bu, tünelin yanıt verdiğini gösterir. WireGuard adresi UDP'dir ve bağlantı denemesine yanıt vermez; bu yüzden WireGuard için yalnızca adın çözümlendiğini ve adrese ulaşılabildiğini kanıtlar: sonuç *the address answers; a WireGuard tunnel cannot be proved from here* diye yazar. L2TP/IPsec benzer bir not taşır.

## Form {#the-form}

**Temel:**

| Alan | Ne olduğu | Sınırlar |
|-------|------------|--------|
| **Etiket** * | Ana makinenin adı. Müşterinin onun için aldığı yapılandırma bu adı taşır. | 1 ile 256 karakter arası. |
| **Açıklama** | Etiketin altında gösterilen not. | En fazla 64 karakter. |
| **Arayüzler** * | Bu ana makinenin uygulandığı arayüzler. | En az bir. |
| **Adres** | Bir veya daha fazla adres, örneğin `cdn.example.com`, `203.0.113.7` veya `cdn2.example.com:443`. Her biri müşterinin listesinde ayrı girdi olur. Arayüzün kendi adresi için boş bırakın. | Ana makine adı veya IP, isteğe bağlı `:port` ile. Boşluk veya `/ ? #` yok. |
| **Port** | Müşterilerin aradığı port. | 0 ile 65535. `0` arayüzün portunu kullanır. Adreste yazılan port buna üstün gelir. |
| **Etiketler** | Yalnızca sizin gördüğünüz etiketler. | Virgül veya boşluk yok. |
| **Etkinleştir** | Kapalıysa girdi saklanır ama verilmez. | |

**Gelişmiş:**

| Alan | Ne olduğu |
|-------|------------|
| **Biçimlerden hariç tut** | Bu ana makinenin dışında bırakıldığı biçimler: **conf**, aboneliğin düz metni; **base64**, kodlanmış hali; **zip**, dosya arşivi; **page**, tarayıcıdaki abonelik sayfası. |
| **Ana makineyi karıştır** | Abonelik her okunduğunda adresleri rastgele sırayla verir, böylece müşteriler onlara yayılır. Listedeki herhangi bir ana makine bunu isterse bütün liste karıştırılır. |

## Müşteri ne alır {#what-a-customer-gets}

- **WireGuard ve AmneziaWG:** etkin her ana makine adresi için bir yapılandırma, tablonun sırasıyla ya da ana makinelerden biri isterse karıştırılmış. Bir ana makine olunca arayüzün kendi uç noktası artık kendiliğinden verilmez; listede tutmak için boş adresli bir ana makine ekleyin. Etkin ana makine yoksa müşteri arayüzün uç noktası için bir yapılandırma alır.
- **OpenVPN:** `remote` satırları önce arayüzün uç noktası, sonra sırayla her etkin ana makine (yinelenenler atılmış) olan tek bir profil. OpenVPN uygulaması biri yanıt verene kadar sırayla dener. **Biçimlerden hariç tut** ve **Ana makineyi karıştır** uygulanmaz.
- **OpenConnect, IKEv2, L2TP/IPsec ve PPTP:** yalnızca arayüzün uç noktası.

Müşterinin abonelik bağlantısı, yeni, değişen veya kaldırılan ana makineyi bir sonraki yenilemesinde alır.

## Öncelik {#precedence}

Ana makinenin adresi kazanır; boş adres arayüzün uç noktasını devralır. Portta önce adreste yazılan port, sonra ana makinenin **Port** değeri kazanır; `0` arayüzün portunu devralır. Karıştırma istenmedikçe etkin ana makineler gösterilen sırayla (en düşük konum önce) verilir.

## Ne ters gidebilir {#what-can-go-wrong}

- **Ana makine ekle gri.** Henüz arayüz yok. Önce bir tane oluşturun.
- **Ana makine Ulaşılamıyor görünüyor.** Nedeni için durumun üzerine gelin; WireGuard'da ulaşılabilir bir adres yine de tüneli kanıtlayamaz, bu beklenen bir durumdur. Adresin çözümlendiğini ve portun açık olduğunu kontrol edin.
- **Müşterinin aldığı yapılandırmanın adı yanlış.** Adı **Etiket**'ten gelir; ana makineyi yeniden adlandırın.
- **Müşteri hâlâ hem düz arayüz uç noktasını hem de bir ana makineyi görüyor.** Bu yalnızca bir ana makinenin adresi boşsa tasarım gereğidir; aksi halde etkin bir ana makine oluştuğunda yalın uç nokta düşer.
