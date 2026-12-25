---
description: "Tek planı birkaç sunucuda satın. Düğüm nedir, ikinci sunucu nasıl hazırlanır, nasıl eklenir, müşteriler her sunucu için nasıl yapılandırma alır ve bir düğüm sustuğunda ne yapılır."
---

# Düğümler: birden fazla sunucu {#nodes-more-than-one-server}

**Düğüm** (node), adresiyle bu panele eklenen başka bir sunucudur. İkinci bir W-UI, bir 3x-ui paneli veya bir Pasarguard paneli olabilir. Eklendikten sonra her şeyi buradan yönetirsiniz: düğümün *üzerinde* tünel oluşturur, müşterileri üzerine koyarsınız ve her müşterinin tek aboneliği her sunucu için bir yapılandırma taşır. Tek plan, tek kota, birkaç sunucu: biri engellenince diğerleri çalışmaya devam eder.

Bu sayfa düğümün ne olduğunu, bir W-UI, 3x-ui veya Pasarguard panelinin nasıl düğüm olarak ekleneceğini, müşterilerin ve bağlantı sınırlarının sunucular arasında nasıl çalıştığını, bir panelin var olan kullanıcılarının nasıl getirileceğini, paneller arası bağlantının nasıl güvenceye alındığını ve düğümün nasıl güncellenip kaldırılacağını anlatır.

Aşağıda geçen birkaç sözcük: **token**, bir programın parola olmadan başkasının [API](/tr/reference/api)'sini kullanmasını sağlayan uzun bir sırdır; **sertifika**, bir sunucunun HTTPS üzerinde söylediği kişi olduğunu kanıtlayan şeydir; **abonelik bağlantısı**, müşterinin uygulamasının izin verilen her yapılandırmayı almak için okuduğu tek adrestir.

Kurulacak ayrı bir ajan yoktur. W-UI düğümü tam bir W-UI panelidir ve bu panel onunla sizin kullandığınız aynı API üzerinden, o panelin verdiği bir tokenla konuşur. Bu panel kaybolursa düğüm yine birinin giriş yapabileceği bir paneldir.

## Nasıl bir araya gelir {#how-it-fits-together}

```
            you sign in here
                  │
     ┌────────────▼────────────┐          ┌─────────────────────────┐
     │   panel  (server A)     │  API     │   node   (server B)     │
     │   customers, plans,     ├─────────►│   runs the tunnels you  │
     │   tunnels on A and B    │  every   │   created for it        │
     │   usage from both       │◄─────────┤   reports usage         │
     └─────────────────────────┘  20 s    └─────────────────────────┘
              ▲                                      ▲
              │  one subscription link               │
              └─────────── customer ─────────────────┘
                    gets a config for A and one for B
```

Panel her 20 saniyede bir düğüme ne çalıştırması gerektiğini (tünelleri, hesapları ve sınırları) gönderir ve her hesabın ne kullandığını geri okur. Hiçbiri tek seferlik komut değildir: düğüm bir saat erişilemezse sonraki tur tüm resmi yeniden gönderir ve düğümün sayaçları bu sırada saymayı sürdürdüğü için kullanım kaybolmaz.

## Başlamadan önce {#before-you-start}

Gerekenler:

- Her biri genel IP adresli **iki sunucu**. A sunucusu zaten sahip olduğunuz panel; B sunucusu düğüm olacak.
- **B sunucusunda açık portlar**: seçeceğiniz panel portu (TCP) ve orada oluşturacağınız tünellerin portları.
- **A'dan B'ye bir yol:** A sunucusu B'nin panel portuna internet veya özel bir hat üzerinden ulaşabilmeli.

## 1. adım: düğüme W-UI kurun {#step-1-install-w-ui-on-the-node}

B sunucusuna A'ya kurduğunuz gibi kurun:

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh)
```

Soruları her zamanki gibi yanıtlayın. Düğüm için iki şey önemlidir:

- **Sertifika alın.** Varsayılan olan, sunucunun kendi IP adresi için Let's Encrypt yeterlidir; alan adı sertifikası da aynı işi görür. Bu panel düğümle her konuştuğunda o sertifikayı denetler ve yoldaki birinin tokenı okumasını engelleyen budur.
- Sonunda yazdırılan **Access URL**'i (port ve yol dahil) **not edin**. Düğümün adresi odur.

Düğümün kendi panelinde bir şey oluşturmanız gerekmez. Boş bırakın; bu panel doldurur.

## 2. adım: düğümde bir token verin {#step-2-issue-a-token-on-the-node}

Token, bu panelin düğümü yönetebileceğini kanıtlama biçimidir. Düğümde iki yoldan biriyle yapın:

- **B sunucusunda terminalden:**

  ```bash
  wui token issue --name "panel A"
  ```

- **Düğümün kendi panelinden:** Access URL'inde giriş yapın, **Düğümler → Token ver**'e gidin, bir ad verip kopyalayın. Tokenlar ayrıca **Ayarlar → Kimlik doğrulama → API tokenı** altında listelenir, devre dışı bırakılır ve iptal edilir.

Token **bir kez** gösterilir. Şimdi kopyalayın: yalnızca özet olarak saklanır ve tekrar gösterilemez. Kaybederseniz yenisini verip eskisini düğümde Ayarlar → Kimlik doğrulama → API tokenı altında iptal edin.

## 3. adım: düğümü buraya ekleyin {#step-3-add-the-node-here}

A sunucusunun panelinde **Düğümler → Düğüm ekle**'ye gidin. Formun üç bölümü vardır: Sunucu, Erişim ve güven, Maliyet ve kota.

| Alan | Ne girilir |
|---|---|
| **Tür** | Bunun gibi bir düğüm için **W-UI paneli**. Diğer iki tür için bkz. [Düğüm olarak 3x-ui paneli](#a-3x-ui-panel-as-a-node) ve [Düğüm olarak Pasarguard paneli](#a-pasarguard-panel-as-a-node). |
| **Ad** | İstediğiniz herhangi bir şey, örneğin `Frankfurt` veya `node-2`. Tünel listesinde ve müşteri yapılandırmalarının adlarında görünür. |
| **Adres** | Tarayıcıda açacağınız biçimde düğümün Access URL'i, örneğin `https://203.0.113.9:41873/Xk3pQ9vL2mT8/`, portu ve gizli yoluyla. Yol olmadan düğüm *not found* yanıtlar ve panel değil görünür. |
| **Bu sunucunun ağı içindeki bir adrese izin ver** | Varsayılan kapalı. Düğüme her istek panele tam erişimli bir token taşır; bu yüzden yanlışlıkla yazılıp bu sunucunun kendi ağını gösteren adres reddedilir. Yalnızca düğüm gerçekten denetlediğiniz özel bir ağdaysa açın. |
| **Erişim tokenı** | 2. adımdaki token. |
| **Sertifika denetimi** | Düğümün gerçek bir sertifikası varsa (IP adresi veya alan adı için Let's Encrypt, kurulum betiğinin varsayılanı) **Normal doğrula**'da bırakın. Diğerleri için [üç mod](#certificate-check)'a bakın. |
| **TLS adı (SNI)** | İsteğe bağlı. Adres bir IP olduğunda TLS el sıkışmasında istenecek ad. Düğümün sertifikası alan adı içinse veya bazı filtreli ağların yaptığı gibi sunucular arası ağ adsız TLS bağlantılarını sıfırlıyorsa ayarlayın. |
| **Kullanım çarpanı** | `1`; bu sunucunun müşteriye daha pahalı veya ucuz gelmesi gerekmiyorsa; [aşağıya](#usage-multiplier) bakın. |
| **Aktarım kotası (GB)** | Yalnızca barındırıcı düğümün aylık trafiğini sınırlıyorsa; [aşağıya](#transfer-allowance) bakın. |

Kaydedin. Birkaç saniye içinde satır düğümün sürümü, çalışma süresi, CPU, RAM ve gecikmesiyle **Çevrimiçi** gösterir. **Şimdi denetle** istek üzerine yoklar.

**Çevrimdışı** gösteriyorsa durum türünü söyler: *refused* (port kapalı veya yanlış), *no answer* (güvenlik duvarı veya yanlış IP), *wrong credentials* (hatalı token) veya *answered but is not a panel* (yanlış adres, o portta başka bir şey). Denetimler [Düğüm susunca](#when-a-node-goes-quiet) bölümündedir.

## Düğümler sayfası {#the-nodes-page}

Üstteki şerit kaç **Düğüm** olduğunu, kaçının **Çevrimiçi** ve **Çevrimdışı** olduğunu ve **Ortalama gecikme**'yi gösterir. **Düğüm ekle**'nin yanında [karşılıklı TLS](#proving-who-the-panel-is-mutual-tls-optional) için **Bu panelin yetkisi** ve *bu* panel düğüm olarak yönetilecekse **Token ver** vardır.

| Sütun | Ne gösterir |
|--------|---------------|
| **İşlemler** | ⚡ **Şimdi denetle** düğümü hemen yoklar; ⤓ **Bu düğümden kendini güncellemesini iste** (bkz. [Düğüm güncelleme](#updating-a-node)); W-UI, 3x-ui veya Pasarguard düğümü için **Kullanıcıları getir**; ✎ düzenler; 🗑 kaldırır. |
| **Etkin** | Bir anahtar. Kapatılan düğüm eşitlenmez ve üzerine yeni tünel konamaz. |
| **Ad** | Düğümün adı, türü ve sertifikasının nasıl denetlendiğiyle. Bu sunucunun kendi satırı bu panel olarak işaretlenir. |
| **Adres** | Nereden ulaşıldığı. |
| **Durum** | Nedeniyle **Çevrimiçi** veya **Çevrimdışı**, ve aktarım kotası tükenince **kota tükendi**. Bu sunucu **Çalışıyor** yazar. |
| **CPU** · **RAM** · **Sürüm** · **Çalışma süresi** | Düğümün bildirdiği gibi. |
| **Aktarım** | Bu dönemde taşıdığı, kota ayarlıysa ona karşı. |
| **Gecikme** · **Son görülme** | Son denetimin gidiş-dönüşü ve düğümün en son ne zaman yanıtladığı. |

Telefonda tablo düğüm başına bir karta dönüşür; okumaları görmek için birine dokunun, ⋮ aynı işlemleri tutar.

## 4. adım: düğümde tünel oluşturun {#step-4-create-a-tunnel-on-the-node}

**Arayüzler → Arayüz ekle**'ye gidin ve **Sunucu** alanında *bu sunucu* yerine düğümü seçin. Gerisi buradaki tünel gibidir: protokol, port, alt ağ ve düğümün genel IP adresi veya onu gösteren ad olan uç nokta.

Panel tüneli bir sonraki turda düğüme gönderir ve düğüm kaldırır. Satır tünelin hangi sunucuda olduğunu gösterir. Üzerindeki her müşteri yapılandırmasını yitireceği için tünel sonradan başka sunucuya taşınamaz; önce sunucuyu seçin.

W-UI düğümü birkaç WireGuard, AmneziaWG ve OpenVPN tüneli ile OpenConnect, IKEv2, L2TP/IPsec ve PPTP'den birer tane taşıyabilir; bu dördü düğümde W-UI 3.0 veya üstü ister. Ana makineler ve ana makine grupları düğümün tünellerinde bu sunucunun tünellerindeki gibi çalışır.

## 5. adım: üzerine müşteri koyun {#step-5-put-customers-on-it}

**Müşteriler → Müşteri ekle**'ye gidin ve **Bu müşterinin kullanabileceği sunucular** altında müşterinin kullanabileceği her tüneli işaretleyin: bu sunucuda, düğümde veya ikisinde. Kota, bitiş tarihi ve kullanıcı sayısı müşterinindir, hepsinde ortaktır.

Müşterinin tuttuğu her dosya ulaşabileceği her tünelde kendi hesabını alır ve abonelik bağlantısı uygulamaya her biri için bir yapılandırma verir. Her sunucudaki kullanım tek kotada toplanır ve biterse müşteri her yerde kesilir.

Var olan müşterileri bir tünele bağlamak veya bir grubu taşımak gibi toplu işlemler sunucular arasında aynı şekilde çalışır.

### Sunucular arasında aynı anda bağlantılar {#connections-at-once-across-servers}

Planın aynı anda izin verdiği bağlantı olan **Kullanıcılar** sunucunun değil müşterinindir. Panel her üç saniyede her düğümden hangi oturumların canlı olduğunu sorar (tüm durum değil oturum başına birkaç bayt), kendi çekirdeğinin gördüğüne ekler ve müşterinin her yerdeki bağlantılarını sayar; bu sunucuda WireGuard dosyası ile düğümde OpenVPN oturumu ikidir. Planın izin verdiğinden fazlası bağlanınca en yenisi iki dakika bekletilir. Bu sunucuda doğrudan olur. Düğümde panel düğüme hemen (`/api/node/hold`) ve her turda yeniden söyler; düğüm oturumu bitirir ve cihazı o zamana kadar dışarıda tutar. Panel günlüğü `connection limit reached; device held off … on="node 2"`, düğümünki `device held off by the panel` yazar.

Bir düğüme ulaşılamazsa son raporu 30 saniye inanılır, sonra sayılmaz; yani ulaşılamayan düğümdeki cihaz onun üzerinden bekletilemez. Düğüm tarafında, panelinden 45 saniyedir haber alamayınca gördüğü kadarıyla müşterileri sınıra kendisi tutar; sunucular arası ağ kesintisi sınırı atlatma yolu olmaz. İki tarafta da bu sürüm veya yenisi gerekir.

## Düğüm olarak 3x-ui paneli {#a-3x-ui-panel-as-a-node}

3x-ui sürüm 2.0 veya üstünü çalıştıran sunucu, üzerine W-UI kurmadan düğüm olabilir. 3.0 öncesinde kullanıcı adı ve parolayla; 3.0 ile 3.2 arasında API tokenı (giden bağlantı ve 3.0'da bağlantılar için kullanıcı adı ve parolayla birlikte); 3.3 ve sonrasında yalnızca API tokenıyla ulaşılır.

1. 3x-ui panelinde (sürüm 3 veya üstü) **Settings → API tokens** altında bir API tokenı yapın.
2. Burada **Düğüm ekle**'yi kullanın, türü **3x-ui panel** seçin ve gizli yollu erişim URL'ini (`https://IP:port/path`, 3x-ui'nin yazdırdığı gibi) ile tokenı ya da kullanıcı adı ve parolayı verin.
3. Yirmi saniye içinde her giriş Arayüzler sayfasında düğümün sekmesi altında protokolü, portu ve taşımasıyla görünür. Herhangi bir tünel gibi üzerine müşteri koyun.

O zaman olanlar:

- **Her dosya 3x-ui panelinde bir istemcidir**, `wui-` ve bir numara adlıdır. O panelin kendi operatörünün yaptığı istemcilere asla dokunulmaz.
- **Kullanım 3x-ui sayaçlarından yirmi saniyede bir okunur** ve düğümün kullanım çarpanıyla müşterinin tek toplamına eklenir.
- **Kota ve süre bu panelindir.** Oradaki istemcinin kendi sınırı yoktur; müşteri burada biter veya süresi dolarsa orada kapatılır, doldurulunca yeniden açılır.
- **Dosya başına bir kullanıcı** oradaki istemcinin IP sınırıdır (1), 3x-ui uygular. Cihaz sınırı olmayan müşterinin orada da yoktur.
- **Bağlantılar 3x-ui'nin istemci için yaptıklarıdır**, adresi, anahtarları ve taşımasıyla, ve müşterinin tek aboneliğine girer. Giriş orada değişince bağlantılar bir tur içinde izler.
- **Girişler 3x-ui panelinde düzenlenir**, burada değil. Orada kaldırılan giriş yok olarak gösterilir ve abonelikten çıkar; üzerinde müşteri kalmayınca tüneli de gider.
- xray'de kullanıcı başına hız olmadığından 3x-ui düğümünde **hız sınırları uygulanmaz**.

## Düğüm olarak Pasarguard paneli {#a-pasarguard-panel-as-a-node}

Kendi düğümü bağlı olan Pasarguard paneli, sürüm 1.0 veya üstü, aynı şekilde düğüm olabilir: yönetici kullanıcı adı ve parolasıyla, 5.2'den itibaren API anahtarıyla.

1. Pasarguard panelinde **API keys** altında bir API anahtarı yapın ya da yönetici kullanıcı adı ve parolasını kullanın.
2. Burada **Düğüm ekle**'yi kullanın, türü **Pasarguard panel** seçin ve adresini (`https://IP-or-domain:port`) ile anahtarı ya da kullanıcı adı ve parolayı verin.
3. Yirmi saniye içinde her giriş Arayüzler sayfasında düğümün sekmesi altında görünür.

O zaman olanlar 3x-ui'deki gibidir, Pasarguard'ın kendi yoluyla:

- **Her dosya orada bir kullanıcıdır**, `wui_` ve bir numara adlı, bu panelin yalnızca o giriş için tuttuğu bir grupta (`wui <inbound>`). O panelin kendi operatörünün yaptığı kullanıcılara asla dokunulmaz.
- **Kimlik bilgileri Pasarguard'ındır** ve bağlantılar kullanıcı için aboneliğinin verdikleridir.
- **Kullanım kullanıcılarının kullandığı trafiktir**, yirmi saniyede bir okunur. Kota ve süre bu panelindir; müşteri burada tükenince kullanıcı orada devre dışı bırakılır.
- **Pasarguard'ın kendi IP sınırı yoktur**, bu yüzden böyle bir düğümde dosya başına bir kullanıcı uygulanmaz.
- **Shadowsocks-2022 girişinin kalıcı bir kullanıcısı vardır**, `wuikeep_` ve bir numara; anahtarı kimseye verilmez. Böyle bir girişi kullanıcısız başlatan Pasarguard düğümü sonradan ona kullanıcı almaz ve o düğümdeki her kullanıcının eşitlemesi (operatörünün kendisininkiler dahil) başarısız olur. O kullanıcıyı yerinde bırakın.

Düğümde yapılan adlar bu kurulumun altı harflik etiketini taşır (3x-ui'de `wui-<tag>-<n>`, Pasarguard'da `wui_<tag>_<n>`); böylece tek düğümdeki iki W-UI paneli birbirinin kullanıcılarını asla silmez.

## Bir panelin kendi kullanıcılarını getirme {#bringing-in-a-panel-s-own-users}

3x-ui veya Pasarguard panelinin düğüm olmadan önce genellikle kullanıcıları vardır. Eklendikten hemen sonra ve sonradan satırındaki **Kullanıcıları getir** ile her zaman, kullanıcıları trafiği, süresi ve girişleriyle listelenir. Hepsini ya da işaretlediklerinizi getirin. Düğümün girişleri sekmesi altında görünüyor olmalı; ekledikten sonra yirmi saniyeye kadar sürer.

- **Kullanıcı için hiçbir şey değişmez.** Kimlik bilgileri, bağlantıları ve sahibinin verdiği abonelik olduğu gibi kalıp kesintisiz çalışır. Buradaki müşteri aboneliği satıldığı her şeyin yanında aynı bağlantıları taşır.
- **Kotası, kullanımı, süresi ve IP sınırı onunla gelir** ve o andan itibaren bu panelindir. O paneldeki kendi sınırları temizlenir; o panel, bunun artık tutmadığı sayılarla onu asla bitirmez; burada tükenince orada kapatılır, yenilenince açılır.
- **Orada elle kapatılan kullanıcı kapalı kalır**, burada da. **Burada kaldırılan müşteri orada** olduğu gibi **bırakılır**.
- **3x-ui**'de tek abonelik kimliğini paylaşan istemciler tek müşteridir. **Pasarguard**'da kullanıcı bir müşteridir; grupları sahibinin kalır ve bağlantıları içlerindeki her girişi taşır.
- Sonradan orada yapılan kullanıcılar kendiliğinden devralınmaz: aynı düğmeden getirin. W-UI panelinin yaptığı kullanıcılar asla sunulmaz.

### Bir W-UI düğümünden {#from-a-w-ui-node}

Düğüm olan W-UI panelinin genellikle kendi tünelleri ve müşterileri vardır. Satırındaki **Kullanıcıları getir** o müşterileri trafiği, süresi ve tünelleriyle listeler ve bu panelin müşterileri olarak getirir.

- **Müşterinin elindeki hiçbir şey değişmez.** Tüneller ve müşteriler burada o paneldekiyle tam aynı yapılır: aynı anahtarlar, portlar, adresler ve parolalar. Kimse kopmaz ve kimsenin yeni yapılandırmaya ihtiyacı olmaz.
- **Tünel üzerindeki her müşteriyle taşınır.** Bir müşteriyi işaretlerseniz onunla tüneli paylaşan herkes de gelir; içe aktarmadan sonraki liste onları adlandırır. Orada bir Xray girişinde dosyası olan müşteri, o dosya onlarla taşınamadığı için olduğu yerde kalır.
- **Kotaları, kullanımları, süreleri, cihaz sınırları, grupları ve Telegram ile Bale kimlikleri onlarla gelir** ve o andan itibaren bu panelindir. Gelen kullanım ikinci kez sayılmaz.
- **Abonelik bağlantıları o andan itibaren bu panelindir.** O panelin verdiği bağlantı artık onların değildir; müşterilere bağlantıyı buradan gönderin. Buradaki bir müşteride zaten yoksa abonelik kimliği de gelir.
- O panelde aynı tüneller ve müşteriler kalır, artık bu panel için çalışır ve orada düzenlemeye kapalıdır; yönetici panelin düğümüne koyduğu her tünel gibi.
- **İki panel de bu sürüm veya üstünde olmalı.** Eski düğüm güncellenene kadar müşterilerini devredemeyeceğini yanıtlar.
- Düğüm reddederse veya ortada yanıt vermezse yarım bir şey kalmaz: burada yapılan kaldırılır ve düğüm müşterilerini korur. Tekrar deneyin.

## 3x-ui veya Pasarguard düğümünde giriş oluşturma {#making-an-inbound-on-a-3x-ui-or-pasarguard-node}

Arayüzler sayfasında **Arayüz ekle**'yi kullanıp önce sunucuyu seçin. Protokol listesi o panelin sürümünde sunduğunu tutar:

| Panel | Protokoller |
|---|---|
| 3x-ui | VLESS, VMess, Trojan, Shadowsocks, HTTP (2.0); WireGuard, SOCKS, dokodemo-door (2.5); o ikisinin yerine mixed ve tunnel (2.8); Hysteria2 (2.9); MTProto (3.4); TUIC, AmneziaWG (3.8); MASQUE (3.10) |
| Pasarguard | VLESS, VMess, Trojan, Shadowsocks, Hysteria2, WireGuard, mixed, SOCKS, HTTP, tunnel, dokodemo-door |

Form o panelin kendi formunun sorduğunu sorar: her protokolün ayarları, taşıma (TCP, WebSocket, gRPC, HTTPUpgrade, XHTTP, mKCP), sertifika dosyası veya metninden TLS, Reality, geri dönüşler ve koklama; 3x-ui'de ayrıca girişin kendi kotası, süresi ve trafik sıfırlaması, Pasarguard'da bağlantılarının yazıldığı ana makine. Reality, WireGuard, Shadowsocks 2022 ve MTProto anahtarları burada üretilir.

O panelin xray'i yeni girişle çalışır dönmezse giriş geri çıkarılır ve neden gösterilir; operatörünün kendi kullanıcıları asla durmaz. SOCKS, HTTP, mixed ve tunnel girişleri yapılır ama kullanıcı başına hesapları olmadığı için müşteri almaz.

## Sertifika denetimi {#certificate-check}

Token bu panelin o düğümdeki her müşterinin anahtarını okumasını sağlar; bu yüzden adreste *kimin yanıtladığı* önemlidir. Üç mod vardır:

| Mod | Ne zaman |
|---|---|
| **Normal doğrula** | Düğümün bir tarayıcının kabul edeceği sertifikası var: IP adresi veya alan adı için Let's Encrypt. Kurulum betiğinin varsayılanı ve doğru seçim. |
| **Yalnızca tek bir sertifikayı kabul et** | Düğümün kendinden imzalı veya özel sertifikası var. Adresin şu an sunduğu parmak izini çekmek için **Oku**'ya tıklayıp düğümle karşılaştırın: B sunucusunda `openssl x509 -in /etc/wui/certs/<name>/fullchain.pem -noout -fingerprint -sha256`. Bu panel o zaman yalnızca o sertifikayı kabul eder, kim imzalamış olursa olsun. |
| **Hiç denetleme** | Yalnızca kimsenin ulaşamadığı özel bir hatta. İki sunucu arasındaki herkes tokenı dahil her şeyi okuyup değiştirebilir. |

### Panelin kim olduğunu kanıtlama (karşılıklı TLS, isteğe bağlı) {#proving-who-the-panel-is-mutual-tls-optional}

Varsayılan olarak düğüm tokenı bilen her çağıranı kabul eder. Token günlükten veya yedekten sızsa bile **yalnızca bu paneli** kabul etmesi için:

1. A sunucusunda **Düğümler → Bu panelin yetkisi → Göster**'e gidip kopyalayın.
2. B sunucusunun kendi panelinde **Ayarlar → Kimlik doğrulama → Bu paneli yönetmesine izin verilen panel**'e yapıştırıp kaydedin.
3. A sunucusunda düğümü düzenleyip **Doğrula ve bu panelin kimliğini kanıtla**'yı seçin.

O andan itibaren düğüm bu panelin istemci sertifikası olmayan her isteği reddeder (`this node only accepts a managing panel that presents a client certificate`). Düğümdeki alanı temizlemek bunu kapatır.

## Kullanım çarpanı {#usage-multiplier}

Bu düğümden geçen bir gigabaytın müşteriye maliyeti. `1` olduğu gibi sayar. `2` iki katını yazar: bant genişliği size daha pahalıya gelen veya müşterilerin daha az kullanmasını istediğiniz sunucu için. `0.5` yarısını sayar. Düğümün bildirdiğini müşterinin kotasından düşmeden önce çarpar; 10 GB'lık plan `2` çarpanlı düğümde 5 GB trafikle biter. Müşterinin kullanım tablosundaki her cihaz satırı aynı şekilde çarpılır; satırlar bayta kadar kullanıma eşit toplanır.

## Aktarım kotası {#transfer-allowance}

Barındırıcı B sunucusunun aylık trafiğini sınırlıyorsa sınırı ve sıfırlandığı ayın gününü, **Sıfırlama günü**'nü burada ayarlayın: 1 ile 28, elle sıfırlamak için `0`. Düğüm o kadarını taşıyınca panel sıfırlamaya kadar her müşteriyi ondan çıkarır ve satır **kota tükendi** yazar. Başka sunucusu olan müşteriler orada çalışmaya devam eder.

## Düğüm güncelleme {#updating-a-node}

Paneli güncellerken düğümleri de güncelleyin. Panelinden eski düğüm bilmediği alanları yok sayarak yine eşitlenir, ama sunucular arası bağlantı sınırı, silinen tünellerin geri çekilmesi ve 3.0'da yeni protokoller iki tarafta aynı sürümü ister.

Düğümün satırında ⤓ **Bu düğümden kendini güncellemesini iste**'yi kullanıp onaylayın. Panel düğümden kendini güncellemesini *ister*; düğüm sürümü GitHub'dan çeker ve imzasını kendi ikilisine gömülü anahtarla denetler. Bu panelden hiçbir şey gitmez; ele geçirilmiş panel düğümlere kod itemez. Ya da B sunucusunda `w-ui update` çalıştırın.

::: warning v2.0.0 ile v2.6.0 arasındaki düğümler
Bu sürümlerden birindeki düğüm yönetici panelinin tokenını reddeder. Ulaşılamaz görünür, burada eklenen müşteriler ona asla ulaşmaz, trafiği sayılmaz ve güncelleme düğmesi de ona ulaşamaz. Düğüm sunucusunun kendisinde bir kez `w-ui update` çalıştırın. v2.6.1'den itibaren düğüm yine buradan yönetilir ve güncellenir.
:::

## Düğüm kaldırma {#removing-a-node}

**Düğümler** sayfasından 🗑 ile kaldırın. Müşterili düğüm onlarla birlikte tek adımda, [tünel silme](/tr/panel/interfaces#deleting-an-interface) ile aynı kurallarla, tüm tünelleri üzerinden kaldırılır. **Sunucuyu kaldır** penceresi kaç tüneli olduğunu listeler ve der ki:

- **Başka yerde de sunucusu olan müşteriler** onu korur, yalnızca bu tünelleri yitirir.
- **Yalnızca bu sunucuda olan müşteriler** adlandırılır ve siz seçersiniz: onları başka sunucudaki bir tünele **Şuraya taşı** ya da düğümün adını yazarak silin. Bu düğümün iki tünelindeki müşteri yalnızca onda sayılır, çünkü ikisi de gider. Taşındıkları tünel kaldırılan düğümde veya 3x-ui ya da Pasarguard düğümünün girişi olamaz.
- Tünellerinin anahtarları yok edilir ve sunucu bu panelden çıkar; geri alınamaz. W-UI düğümüne bu panelin verdiği her tüneli indirmesi söylenir; kimse yönetmeden orada bir şey hizmet vermesin.
- Bu panelden tüneli olmayan düğüm yalnızca listeden çıkar; kendine ait çalıştırdığı olduğu gibi kalır.

Adımlar:

1. Düğümün satırında 🗑'ye basın.
2. Kimin sunucusunu koruduğunu, kimin yalnızca bu düğümde olduğunu okuyun.
3. **Şuraya taşı** ve bir tünel seçin ya da silme seçeneğini seçip düğümün adını yazın.
4. **Sunucuyu kaldır**'a basın.

Tokenı düğümde Ayarlar → Kimlik doğrulama → API tokenı altında iptal edene kadar geçerli kalır.

3x-ui veya Pasarguard düğümünün girişleri o panelindir: düğümü kaldırmak kullanıcılarını buradan onlardan çıkarır, girişlerin kendisi o panelde kalır.

## Düğüm susunca {#when-a-node-goes-quiet}

Satır nasıl bir sessizlik olduğunu söyler. Şu sırayla denetleyin:

1. **A sunucusu ulaşabiliyor mu?** A'da `curl -sk https://NODE-IP:PORT/api/meta` çalıştırın; JSON almalısınız. Zaman aşımı ağ veya B'de güvenlik duvarı demektir (`ufw status` veya barındırıcının güvenlik duvarı paneli). *Connection refused* yanlış port ya da düğüm paneli kapalı demektir (B'de `w-ui status`).
2. **Wrong credentials.** Token iptal edilmiş veya yanlış yazılmış. B'de yenisini verip düğümü burada düzenleyin.
3. **Sertifika reddedildi.** *Yalnızca tek bir sertifikayı kabul et* modunda düğümün sertifikası yenilenen kendinden imzalı sertifika veya yeni kurulumla değişti: parmak izini yeniden okuyun. *Normal doğrula* modunda IP sertifikası yenilenemedi: B'de `w-ui` → 20'yi açın.
4. **Answered but is not a panel.** O adreste başka bir şey yanıtlıyor; Access URL'deki portu kontrol edin.
5. **Çevrimiçi ama tüneller B'de görünmüyor.** Bir tur sırasında A'da `journalctl -u wui -f` çalıştırın: `node …` satırları nedeni verir. B'de tünel boş port ve AmneziaWG için modül ister; mesajlar buradaki tüneldekiyle aynıdır ve [Hatalar](/tr/reference/errors)'da listelenir.

Düğüm ulaşılamazken panel her kaydı tutar; yalnızca o sunucudaki müşteriler fark eder. Bu sırada kullandıkları her şey dönünce sayılır.

## Düğümün kendi paneli {#the-node-s-own-panel}

B sunucusu tam bir panel olarak kalır. Ona giriş yapabilir, orada `w-ui` çalıştırabilir, yedeğini alabilir ve bu panelin koyduğu tünel ve hesapları görebilirsiniz; yönetilen olarak işaretlidirler ve orada değil buradan düzenlenirler. Zamanlanmış yedekleri kendisinindir ve A'yı geri yüklemek B'yi geri yüklemez.

## Yedekler ve düğümler {#backups-and-nodes}

Bu panelin yedeği düğümlerine koyduğu her şeyi tutar: tünelleri, anahtarları ve müşterileri kendi kayıtlarıdır; düğümlerin adresleri ve tokenları da veritabanındadır. Almak hiçbir düğüme bir şey sormaz. Bir [yedek parolası](/tr/operations/backup-restore#encryption) ayarlayın: arşiv listelediği her düğümü açar.

Eski bir yedeği geri yüklemek düğümleri bir sonraki turda arşivdeki hale getirir: yedekten sonra yapılan tünel veya cihaz düğümünden kaldırılır. O sırada erişilemeyen düğüm yanıt verince düzeltilir. Geri yüklemeden sonra yapılan müşteriler arşivin bıraktığı yerden, alınan cihazların numaralarından numaralanır; 3x-ui veya Pasarguard düğümünde hâlâ onlardan birinin altında bulunan istemci yeni cihaza asla verilmez: kimlik bilgileri ve trafiğiyle kaldırılıp cihazın kendisininki yerine yapılır (son istemcisi olduğu 3x-ui 2 girişinde yerinde cihazın yapılır ve saydığı trafik yazılmaz).

3x-ui veya Pasarguard panelinin kendisinde, bu panel üzerinden olmadan yapılan bu panelin yedeğinde yoktur: o paneli ayrıca yedekleyin.
