---
description: "Yeni panel bilerek boştur. Üç adım bir müşteriyi bağlar: arayüz oluşturun, müşteri oluşturun ve yapılandırmasını verin."
---

# İlk tünel, ilk müşteri {#first-tunnel-first-customer}

Yeni panel bilerek boştur: arayüz yok, müşteri yok, tek yönetici. Bu sayfa ilk müşteriyi bağlayan üç adımdan geçirir: bir **arayüz** (sunucunuzdaki tünel) oluşturun, bir **müşteri** (müşteri ve planı) oluşturun ve müşteriye yapılandırmasını verin. Durumların ne anlama geldiği ve OpenVPN müşterilerinin farkıyla biter.

Önce iki sözcük:

- **Arayüz**, sunucunuzdaki tek bir tüneldir: bir portta dinleyen, bağlanan cihazlara bir aralıktan özel adresler dağıtan bir protokol (örneğin WireGuard).
- **Müşteri** bir müşteri ve planıdır: ne kadar veri, ne kadar süre, kaç cihaz, hangi arayüzler.

## 1. Arayüz oluşturun {#_1-create-an-interface}

1. **Arayüzler**'i açıp **Arayüz ekle**'ye basın.
2. **Sunucu** ve **Protokol**'ü seçin. İlk tünel için en basiti WireGuard'dır.
3. **Uç nokta**'yı kontrol edin: müşterilerin cihazlarının bağlandığı adres. Genellikle sunucunuzun genel IP'si veya alan adı.
4. Gerisini varsayılanlarda bırakıp kaydedin.

| Alan | Ne olduğu |
|-------|------------|
| Sunucu | Bu sunucu veya düğümlerinizden biri. 3x-ui veya Pasarguard düğümünde form bunun yerine o panelin kendi girişlerini yapar. |
| Protokol | WireGuard, OpenVPN, OpenConnect, IKEv2, L2TP/IPsec, PPTP, Xray veya Sing-box (bkz. [Proxy protokolleri](/tr/panel/proxies)). Sunucuda kurulu olanlar sunulur. |
| Arayüz | Tünelin adı; aynı zamanda ağ aygıtının adı (`wg0`) |
| Uç nokta | Müşteri dosyalarına yazılan ana makine adı veya IP |
| Port | WireGuard için UDP. OpenVPN bunun yerine TCP kullanabilir ve 443'te pek az şeyin geçtiği yerden geçer. Bu portu sağlayıcınızın güvenlik duvarında açın. |
| Alt ağ | Müşteri cihazlarının özel adres aralığı. `10.66.0.0/16` yaklaşık 65.000 adres verir; ilki ağ geçidi olur. |
| MTU | Tünelin gönderdiği en büyük paket. `1420` çoğu ağa uyar; bazı siteler yüklenip bazıları takılıyorsa düşürün. |
| DNS | Panelin kendi çözümleyicisi açık değilse (varsayılan açıktır) müşterilere verilir |
| Çıkış arayüzü | Sunucunuzun genel ağ kartı, genellikle `eth0`: müşteri trafiğinin internete çıktığı yer |
| Mod | WireGuard için: Standart veya düz olanı engelleyen ağlar için gizlemeli WireGuard olan AmneziaWG |

Anahtarlar sizin için üretilir ve özel anahtar panelden kopyalayabileceğiniz hiçbir şeyde görünmez. OpenVPN için sertifika otoritesi, sunucu sertifikası ve `tls-crypt` anahtarı üretilip arayüzle saklanır; veritabanı yedeği tam yedektir. Her alan ve her protokolün kendi ayarları: [Arayüzler](/tr/panel/interfaces).

## 2. Müşteri oluşturun {#_2-create-a-client}

1. **Müşteriler**'i açıp **Müşteri ekle**'ye basın.
2. Bir **Ad** yazın ya da tipik bir planı doldurmak için **Hazır ayarlar**'dan birine basın.
3. **Bu müşterinin kullanabileceği sunucular** altında az önce yaptığınız arayüzü işaretleyin.
4. Kaydedin.

| Alan | Ne olduğu |
|-------|------------|
| Ad | Aradığınız şey; müşterinin dosyaları onunla adlandırılır |
| Trafik kotası | Boş veya `0` sınırsız. Çekirdek uygular. |
| Kullanıcılar | Planın kaç kişilik olduğu: her biri için bir dosya, her biri aynı anda tek cihazda |
| Geçerlilik | Şimdiden ne kadar. Ya da ilk bağlantıdan sayılan gün sayısıyla **Beklemede**'yi açın. |
| Hız sınırı | Mbit/s indirme hızı; `0` sınırsız |
| Yenilenme | Asla, günlük, haftalık veya aylık: trafik her dönem geri gelir |
| Telegram kimliği | Müşterinin bota kendi planını sormasını sağlar |
| Bu müşterinin kullanabileceği sunucular | Bulunduğu arayüzler, bir veya birkaç |

**daha fazla → Toplu ekle** bir ad ön eki ve adetten tek seferde en fazla 200 müşteri yapar. Her alan: [Müşteriler](/tr/panel/clients).

## 3. Müşteriye yapılandırmasını verin {#_3-give-the-customer-their-configuration}

Müşterinin satırında:

- **QR kodu:** kullanıcı, arayüz ve ana makine başına bir tane. Müşteri onu o tünelin uygulamasıyla (WireGuard veya AmneziaWG gibi) okutur.
- **Müşteri bilgileri:** her dosya ve bağlantı, kopyalamak veya indirmek için.
- **Abonelik bağlantısı:** müşterinin sakladığı tek adres. Tarayıcıda açılınca, her dosyayı QR kodu ve cihazı için kurulum adımlarıyla, müşterinin dilinde listeleyen bir sayfadır. Abonelik okuyan uygulamalar kendiliğinden yeniden çeker; sonradan yaptığınız değişiklik yeni dosya olmadan ulaşır.

Hangi cihazda hangi uygulama: [İstemci uygulamaları](/tr/guide/client-apps).

## Çalıştığını kontrol edin {#check-that-it-works}

1. Yapılandırmayı bir telefona aktarıp bağlanın.
2. Panelde müşteri satırı onu çevrimiçi gösterir ve trafiği saymaya başlar.
3. Uygulama bağlanıyor ama hiçbir site açılmıyorsa [Sorun giderme → Müşteri bağlanamıyor](/tr/help/troubleshooting#a-customer-cannot-connect)'a bakın. En yaygın neden tünel portunun sağlayıcının güvenlik duvarında kapalı olmasıdır.

## Durumlar ne anlama gelir {#what-the-statuses-mean}

| Durum | Anlamı |
|--------|---------|
| **Etkin** | Çalışıyor |
| **Devre dışı** | Siz kapattınız |
| **Veri bitti** | Trafik kotasının tamamı kullanıldı |
| **Süresi dolmuş** | Bitiş tarihi geçti |
| **Beklemede** | Saati başlatacak ilk bağlantı bekleniyor |

Etkin veya beklemede olmayan müşterinin dosyaları çekirdekten çıkarılır, trafiği durur. Daha çok veri, süre, sıfırlama veya yenileme onu yeniden başlatma ve yeni dosya olmadan hemen geri getirir.

## OpenVPN müşterilerinin farkı {#how-openvpn-customers-differ}

WireGuard müşterinin dosyasını anahtarından tanır. OpenVPN müşterileri bunun yerine kullanıcı adı ve parola alır ve **müşteri başına sertifika yoktur**: müşteri yapmak, verilip sonra iptal edilecek sertifika değil bir oturum ekler. Üç sonuç çıkar:

- **Bir oturum bilgisi bir kişiye hizmet eder.** İkinci bağlantı birincisini bitirir.
- **Adresler sabit kalır,** böylece çekirdek yeniden bağlanmalarda doğru kişiyi saymaya devam eder.
- **Birini kesmek anlıktır.** Oturum bilgisi kaldırılır *ve* canlı oturum sonlandırılır.

Müşteri eklemek veya kaldırmak sunucuyu asla yeniden başlatmaz ve paneli yeniden başlatmak veya güncellemek kimseyi koparmaz.
