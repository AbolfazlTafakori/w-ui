---
description: "3x-ui, Pasarguard, Marzban veya wireguard-ui'den W-UI'ye geçiş: her kavramın burada ne dendiği, neyin otomatik taşındığı ve neyin taşınmadığı ve her biri için adım adım talimatlar."
---

# Başka bir panelden geliyorsanız {#coming-from-another-panel}

Bu sayfa zaten 3x-ui, Pasarguard, Marzban, wireguard-ui veya başka bir W-UI çalıştıranlar içindir. Bildiğiniz sözcükleri burada kullanılanlarla eşler, neyin otomatik getirilebileceğini ve neyin getirilemeyeceğini dürüstçe söyler ve her panel için adımları verir. Kısacası: **3x-ui** veya **Pasarguard** panelinin kullanıcıları bağlantıları değişmeden getirilebilir; **başka bir W-UI**'nin kullanıcıları yedek veya düğüm devri ile taşınır; **Marzban** ve **wireguard-ui** için içe aktarıcı yoktur, müşterileri yeniden oluşturursunuz.

## Sözcüklerin karşılıkları {#the-words-mapped}

| 3x-ui | Pasarguard, Marzban | wireguard-ui | W-UI |
|---|---|---|---|
| Inbound | Inbound (çekirdek ayarı) | Sunucunun tek WireGuard arayüzü | **Arayüz**: tek protokolde, tek portta tek tünel |
| Client (e-posta) | User | Client | **Müşteri**: cihaz başına bir dosyası olan müşteri |
| Client kimliği veya parolası | Kullanıcının proxies'i | Client anahtar çifti | Cihazın anahtarı (WireGuard, AmneziaWG) veya kullanıcı adı ve parolası (diğer protokoller) |
| Toplam GB, Expiry, IP limit | Data limit, Expire | — | Trafik kotası, süre, **Kullanıcılar** (aynı anda cihaz) |
| Abonelik URL'si | Abonelik URL'si | — | Müşteri sayfalı abonelik bağlantısı |
| Outbounds, Routing, Balancers | Core settings | — | Giden bağlantılar, Yönlendirme, Dengeleyiciler |
| Xray ayarları | Core settings | Global settings | **Ayarlar → Motor** |
| Numaralı menü | CLI | — | 0'dan 28'e `w-ui` menüsü |
| Nodes | Nodes | — | Düğümler: diğer W-UI, 3x-ui veya Pasarguard panelleri |
| Admins | Admins | Users | Sahip, yöneticiler ve [bayiler](/tr/panel/operators) |

## Farklı olanlar {#what-is-different}

- **Protokoller.** W-UI VPN tünellerini (WireGuard, AmneziaWG, OpenVPN, OpenConnect, IKEv2, L2TP/IPsec, PPTP) kendisi çalıştırır ve aralarında REALITY'li VLESS olan [proxy protokolleri](/tr/panel/proxies) sunar. Xray panelinizi de koruyup [düğüm](/tr/panel/nodes) olarak ekleyebilirsiniz.
- **Çekirdekte uygulama.** Veri sınırı bir sayacın iki okuması arasında geçen kadar değil, tek bir paket kadar aşılır.
- **Kapalı kalan varsayılan giden bağlantı.** Tüm trafiğin çıktığı atlama kapalıyken trafik sunucunun kendi adresinden sızdırılmak yerine düşürülebilir.
- Sunucunun IP adresine sertifikayla **alan adsız HTTPS**.

## 3x-ui'den {#from-3x-ui}

3x-ui paneliniz olduğu yerde kalır ve W-UI'nin düğümü olur. Kullanıcıları kimlik bilgilerini, bağlantılarını ve zaten dağıttığınız aboneliği korur; onlar için hiçbir şey değişmez. O andan itibaren kotaları, kullanımları ve süreleri W-UI tarafından tutulur ve onlara W-UI tünelleri de satabilirsiniz.

**Desteklenen:** 3x-ui 2.0 ve sonrası.

### 3x-ui'den gerekenler {#what-you-need-from-3x-ui}

| 3x-ui sürümü | W-UI'ye ne verilir |
|---|---|
| 3.0 öncesi | Panelin kullanıcı adı ve parolası. |
| 3.0 ile 3.2 | Bir API tokenı, ayrıca giden bağlantı için (ve 3.0'da bağlantılar için) kullanıcı adı ve parola. |
| 3.3 ve sonrası | 3x-ui panelinde **Settings → API tokens** altında yapılmış bir API tokenı. |

Oturumda iki adımlı doğrulama açık olmamalıdır.

### Adımlar {#steps}

1. W-UI'yi kendi sunucusuna kurun. 3x-ui sunucusuna kurmayın: [Kurulum](/tr/guide/install).
2. W-UI'de **Düğümler**'i açıp **Düğüm ekle**'ye basın.
3. **Tür**: **3x-ui paneli (2.0 ve üstü)**'nü seçin.
4. **Adres**: gizli yoluyla 3x-ui panelinin erişim URL'si, 3x-ui'nin yazdırdığı gibi: `https://IP:port/path`.
5. **Erişim tokenı**'nı ve sürümünüz gerektiriyorsa **Kullanıcı adı** ile **Parola**'yı doldurun (tabloya bakın).
6. **Sertifika denetimi**: 3x-ui panelinin gerçek sertifikası varsa **Normal doğrula**. Kendinden imzalıysa güvendiğiniz bir ağdan **Yalnızca tek bir sertifikayı kabul et**'i kullanıp parmak izini çekmek için **Oku**'ya basın.
7. Kaydedin. Yirmi saniye içinde 3x-ui girişleri W-UI'de tünel olarak görünür; 20 saniyede bir okunurlar.
8. Düğümün satırında **Kullanıcıları getir**'e basın. Liste her kullanıcıyı kotası, kullanımı, süresi ve girişleriyle gösterir; zaten getirilmiş olanlar **burada zaten müşteri** işaretlidir.
9. İstediklerinizi işaretleyin (veya hepsini bırakın) ve **{n} tane getir**'e basın.

Her kullanıcıya ne olur:

- Sahip olduğu her girişte bir dosyayla W-UI'de müşteri olur.
- Kotası, kullanımı ve süresi onunla gelir. 3x-ui'deki kendi sınırları temizlenir; 3x-ui onları W-UI'nin artık tutmadığı sayılarla asla bitirmez.
- 3x-ui'de kapatılan kullanıcı W-UI'de de kapalı kalır.
- Sonradan 3x-ui'de oluşturulan kullanıcılar kendiliğinden devralınmaz; **Kullanıcıları getir**'e yeniden basın.

::: warning Tek dosyada iki cihaz
Bazı 3x-ui sürümleri her adresin ne zaman görüldüğünü bildirmez. O zaman panel **Bu 3x-ui her adresin ne zaman görüldüğünü söylemiyor; burada tek dosyadaki iki cihazı yalnızca 3x-ui'nin kendi IP sınırı durdurur ve bunun için o sunucuda fail2ban çalışmalıdır.** der.
:::

## Pasarguard'dan {#from-pasarguard}

3x-ui ile aynı: Pasarguard paneli düğüm olur ve kullanıcıları bağlantılarını korur.

**Desteklenen:** kendi düğümü bağlı Pasarguard 1.0 ve sonrası.

| Pasarguard sürümü | W-UI'ye ne verilir |
|---|---|
| 5.2 öncesi | İki adımlı doğrulaması olmayan bir yöneticinin kullanıcı adı ve parolası. |
| 5.2 ve sonrası | Pasarguard panelinde **API keys** altında yapılmış bir API anahtarı. |

### Adımlar {#steps-1}

1. W-UI'de **Düğümler** → **Düğüm ekle**.
2. **Tür**: **Pasarguard paneli (1.0 ve üstü)**.
3. **Adres**: `https://IP-or-domain:port`.
4. API anahtarı ya da kullanıcı adı ve parola.
5. Kaydedin, çekirdeklerinin girişlerinin tünel olarak görünmesini bekleyin, sonra satırında **Kullanıcıları getir** ve **{n} tane getir**'e basın.

Pasarguard girişindeki dosyalarınızın her biri, W-UI'nin o giriş için tuttuğu bir grupta, orada bir kullanıcıdır.

## Marzban'dan {#from-marzban}

Marzban için içe aktarıcı yoktur ve Marzban düğüm olarak eklenemez. W-UI aynı Xray protokollerini kendisi çalıştırır (bkz. [Proxy protokolleri](/tr/panel/proxies)), ama kullanıcıların mevcut kimlik bilgileri getirilmez.

1. W-UI'yi bir sunucuya kurun.
2. Satmak istediğiniz tünelleri oluşturun: [İlk tünel, ilk müşteri](/tr/guide/first-steps).
3. Müşterileri oluşturun. Çok sayıda için ön ek ve adet alan **Müşteriler** → **Toplu ekle**'yi kullanın; kota ve günleri hepsi için birden ayarlayın. Geçmeden süreleri işlemesin istiyorsanız **İlk bağlandığında başlat**'ı açın.
4. Her müşteriye yeni abonelik bağlantısını verin. Marzban bağlantısı taşınmaz.

Mevcut bağlantıların çalışmaya devam etmesi gerekiyorsa (Marzban'ın ardılı) Pasarguard'a geçip onu düğüm olarak ekleyin.

## wireguard-ui'den {#from-wireguard-ui}

wireguard-ui için içe aktarıcı yoktur ve W-UI başka bir programın WireGuard arayüzünü devralmaz.

1. wireguard-ui sunucusunun portunu ve alt ağını not edin. W-UI'yi **yeni** bir sunucuya kurun ya da önce wireguard-ui'yi durdurup devre dışı bırakın: tek WireGuard arayüzünü veya güvenlik duvarını yöneten iki program birbiriyle çatışır.
2. W-UI'de bir WireGuard arayüzü oluşturun. Aynı sunucuyu kullanıyorsanız farklı arayüz adı ve port seçin ya da önce wireguard-ui'nin arayüzünü kaldırın (`ip link del wg0`).
3. Müşterileri oluşturun (çok sayıda için **Toplu ekle**) ve yeni dosyaları veya abonelik bağlantılarını dağıtın. Her müşteri yeni anahtar alır; eski dosyaları çalışmaz olur.

::: tip Zaten kullanımda olan tünel aralığı
W-UI `… overlaps … on …, a network already on this server` derse eski arayüz hâlâ ayaktadır. Kaldırın ya da başka aralık seçin.
:::

## Başka bir W-UI'den {#from-another-w-ui}

Ne istediğinize bağlı üç yol vardır.

| İstediğiniz | Kullanın | Anahtarlar |
|---|---|---|
| Her şeyiyle bütün sunucuyu taşımak | Yeni sunucuda geri yüklenen bir [yedek](/tr/operations/backup-restore) | Korunur |
| Var olan bir W-UI'yi buradan yönetmek, müşterilerini devralmak | Onu düğüm olarak ekleyin (**Tür**: **W-UI paneli**), sonra **Kullanıcıları getir** | Korunur |
| Yalnızca müşteri listesini kopyalamak | **Müşterileri dışa aktar** ile yapılan dosyadan **Müşteriler** → **Müşterileri içe aktar** | Yeni |

**Yedek.** Eski sunucuda Genel bakış → **Yedekleme ve geri yükleme** → **Yedeği indir**. Yenisinde **Dosya seç** ve **Geri yükle**. Sonrasında arşivin yöneticisiyle giriş yaparsınız. Bkz. [Başka sunucuya taşıma](/tr/examples/move-server).

**Düğüm.** Düğümün kendi tünelleri ve müşterileri bu panelde aynen yapılır: aynı anahtarlar, portlar, adresler ve parolalar; kimsenin yeni dosyaya ihtiyacı olmaz. Abonelik bağlantıları bu panelin olur. Tünel üzerindeki her müşteriyle taşınır; bir müşteri seçmek onunla tüneli paylaşan herkesi getirir.

**Müşterileri içe aktar.** Liste anahtar değil plan taşır. Yaptığı her müşteri **Nereye eklensin** altında seçtiğiniz arayüzde yeni dosya alır. Zaten var olan ad için **Atla: buradaki müşteri olduğu gibi kalır**, **Yanına aktar, ada bir numara ekleyerek** veya **O müşterinin planını değiştir, dosyalarını koru**'yu seçin.

## Taşıdıktan sonra {#after-moving}

- Her tünelin **Uç nokta**'sını kontrol edin: bu sunucunun adresi veya alan adı olmalı.
- Her tünelin portunu güvenlik duvarında açın: [Portlar ve güvenlik duvarı](/tr/operations/ports-firewall).
- Değiştiği yerde müşterilere yeni bağlantılarını gönderin.
- İlk yedeği alın.
