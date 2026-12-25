---
description: "Gizli taşıma yöntemleri: veil, rastgele bayta benzeyen UDP paketlerinde WireGuard; drift, bir web sunucusu veya CDN arkasında WebSocket olarak WireGuard; relay, WebSocket'siz bir CDN için aynısının HTTP istekleri hali; anchor, aynısı ama ağ geçidi web sunucusunun kendisi; bare, TLS'in kendisinin kesildiği yerde düz HTTP üzerinde aynısı; anahtarlar, paketler, sunucunun kuralları ve bir istemcinin yapması gerekenler."
---

# Gizli taşıma yöntemleri {#stealth-transports}

Bu sayfa W-UI'nin yedi gizli taşıma yönteminin tam belirtimidir: her birinin ağda nasıl göründüğü, panelin onu nasıl kurduğu, anahtarlar ve paket biçimleri, sunucunun her datagram veya istekle ne yaptığı ve onu konuşmak için bir istemcinin ne yapması gerektiği. Yalnızca buradan uyumlu bir istemci geliştirilebilsin diye yazılmıştır.

## Sade sözlerle {#in-plain-words}

Bazı ağlar VPN'leri tanıyarak engeller. Örneğin WireGuard'ın sabit boyutlu ve sabit ilk baytlı bir el sıkışması vardır; sansürcünün cihazı onu fark edip düşürebilir. **Taşıma yöntemi** (transport), tünelin trafiğinin ağda yol alırken içine girdiği sargıdır. **Gizli taşıma yöntemi** WireGuard'ı, trafik başka bir şeye veya hiçbir şeye benzeyecek biçimde sarar; içteki WireGuard değişmez ve kendi şifrelemesini korur. **CDN** (içerik dağıtım ağı, örneğin Cloudflare), web sitelerinin önünde duran geniş bir web sunucusu ağıdır; onun üzerinden gönderilen trafik bir siteye sıradan ziyaretler gibi görünür.

| Taşıma yöntemi | Neye benzer | Ne zaman kullanın |
|---|---|---|
| **veil** | Sabit boyutu veya ritmi olmayan, rastgele baytlardan UDP paketleri. | UDP çalışıyor ama WireGuard'ın kendisi engelli. |
| **drift** | Bir web sunucusu veya CDN arkasında WebSocket. | Yalnızca web trafiği geçiyor ve WebSocket taşıyan bir CDN var. |
| **relay** | Bir CDN üzerinden, WebSocket'siz, sıradan HTTP istekleri. | CDN WebSocket taşımıyor. |
| **mold** | relay, her isteğin biçimini sizin seçtiğiniz haliyle. | Sabit bir istek biçiminin kendisi tanınıyor. |
| **anchor** | Kendi portunda bir web sitesi, TLS'i ağ geçidi sonlandırır; ziyaretçiler kendi sitenizi görür. | Önde CDN veya web sunucusu yok; alan adı gerekmez. |
| **bare** | Düz HTTP üzerinde WebSocket, kendi web sunucunuz üzerinden. | Bağlantıyı kestiren TLS'in kendisi. En zayıfı: son çare. |
| **mirror** | Gerçek bir web sitesinin ödünç alınmış TLS'i: yoklayanlar o siteyi görür. | Sunucunun tam olarak bilinen bir siteye benzemesini istiyorsunuz. |

Her taşıma yönteminin aşağıda kendi bölümü vardır. Her bölüm panelde ne ayarladığınızla (**Panelde**) başlar, sonra istemcinin aldığı profili, sonra protokolün tamamını verir.

# Gizli taşıma yöntemi: veil {#stealth-transport-veil}

veil, bir WireGuard tünelini, ağın adlandırabileceği hiçbir şeyi olmayan paketlerle UDP üzerinde taşır: sabit bayt yok, sabit boyut yok, sabit ritim yok. Sunucu bir cihazın sırrını bilmeyen kimseye yanıt vermez; dolayısıyla yoklayan hiçbir şey öğrenemez, bir şeyin dinlediğini bile.

WireGuard'ın kendisi değiştirilmez. El sıkışması, anahtarları ve yeniden oynatma koruması olduğu gibi kalır; sargı güven değil yalnızca gizleme ekler. Sunucuda ağ geçidi her datagramı açar ve cihaz ve kaynak başına kendine ait bir soketten tünelin kendi WireGuard'ına verir; böylece WireGuard her cihazı kendi uç noktasında görür ve düz UDP'deki gibi dolaştırır.

Bu sayfa belirtimdir. Biçim `internal/stealth` içinde, sunucu ve başvuru istemcisi `internal/stealthgw` içinde, panel tarafı reconciler içindedir. `internal/stealth/testdata/udp.json` bir test vektörüdür ve `scripts/stealth/udp_vectors.py` onu kendi uygulamasıyla bu sayfaya karşı denetler.

## Panelde {#on-the-panel}

Standart bir WireGuard tüneli, formunda **Taşıma** yöntemini seçer; tıpkı OpenVPN tünelinin UDP veya TCP seçmesi gibi: **UDP** olduğu gibi WireGuard'dır, **veil** ise tünelin portunda olduğu gibi WireGuard ve yanında, kendi UDP portunda veil'dir. API'de bunlar `transport` (`udp` veya `veil`) ve `transportPort`'tur. Port o sunucudaki başka hiçbir tünelin portu olamaz ve tünelinki gibi güvenlik duvarından geçirilir. AmneziaWG tünellerinde yalnızca UDP vardır: datagramları WireGuard'ınki değildir. Diğerleri, her biri aşağıda kendi bölümünde, **drift** (bir web sunucusu veya CDN arkasında WebSocket), **relay** (WebSocket'siz bir CDN için aynısının HTTP istekleri hali), **anchor** (web sunucusunun kendisi olan ağ geçidi) ve **bare** (düz HTTP üzerinde WebSocket) yöntemleridir.

Tünelin kendisi değişmez. Eşleri, portu ve verilen her `.conf` olduğu gibi kalır; panel yalnızca yanında bir ağ geçidi başlatır, her turda tünelin taşıdığı cihazları ona verir ve tünel artık istemeyince durdurur. Kotası dışında kalan veya kapatılan ve tünelden çıkarılan cihaz, eşiyle birlikte ağ geçidi oturumlarını da yitirir. Çevrimiçi göstergesi ve paylaşım raporu cihazı ağ geçidinin değil kendi adresinde görür.

Her WireGuard cihazının, anahtarlarıyla birlikte üretilen ve onlar döndürüldüğünde değiştirilen bir taşıma sırrı vardır; veil'den önce yapılan cihazlar bir sonraki turda alır. Uzak düğüme ayar ve sırlar tünelle birlikte verilir.

### Profil {#the-profile}

W-UI'nin kendi uygulaması, müşterinin aboneliğini `?format=wui` ile okur:

```json
{
  "version": 1,
  "title": "the subscription's title",
  "serverTime": 1700000000,
  "tunnels": [
    {
      "name": "wg0",
      "device": "phone",
      "wireguard": "[Interface]\nPrivateKey = ...",
      "transports": [
        {"type": "veil", "endpoints": ["vpn.example.com:2096"], "secret": "base64", "mtu": 1420}
      ]
    }
  ]
}
```

`wireguard` stok bir uygulamanın aldığı dosyadır ve `[Peer]` açık anahtarı çapa `A`'dır. `endpoints`, müşterinin bağlandığı tüm adreslerdir, en iyisi önce, veil portunda. `serverTime`, profil yapıldığındaki panel saatidir; istemci sapmasını saklasın diye. Uygulama tanımadığı bir `version`'ı reddeder.

## Gösterim {#notation}

`|` bayt dizelerini birleştirir. HKDF ve HMAC SHA-256 üzerindedir. `Seal(k, n, a, p)`, anahtarı `k`, nonce'u `n`, ilişkili verisi `a` ve düz metni `p` olan ChaCha20-Poly1305'tir; 16 bayt ekler. `L`, ASCII dizesi `w-ui stealth v1 `'dir (on altı bayt, sonuncusu boşluk). `be64` büyük-endian 64 bitlik tamsayıdır.

## Anahtarlar {#keys}

Her cihazın bir **taşıma sırrı** `S` vardır: panelin cihaz yapılırken ürettiği ve yalnızca o cihaza verdiği 32 rastgele bayt. Cihazın WireGuard anahtarından türetilmez: o anahtar cihazın tünele kim olduğunu kanıtlar, sır ise yalnızca paketlerinin sargıyı geçmesini sağlar; birinin sızması diğeri hakkında hiçbir şey söylemez.

Her anahtar, her profilin zaten taşıdığı, tünelin **çapası** `A`'ya (tünelin WireGuard açık anahtarı) bağlıdır.

```
prk     = HKDF-Extract(salt = L | "device", ikm = S)
k_tag   = HKDF-Expand(prk, "tag" | 0x00 | A, 32)
k_udp   = HKDF-Expand(prk, "udp" | 0x00 | A, 32)
k_mask  = HKDF(salt = L | "mask", ikm = A, info = "", 32)

epoch(t)    = floor(unix seconds of t / 120)
epoch_tag(e) = HMAC(k_tag, "epoch" | be64(e))[0..16]
```

`k_mask` herkese açıktır: tünel için profili olan herkes hesaplayabilir. Yalnızca teldeki etiketin her pakette farklı olması için vardır.

## Parça {#the-chunk}

Her gizli taşıma yönteminin taşıdığı şey bir parçadır (chunk): her biri uzunluğunun ardından gelen WireGuard datagramları, sonra sıfır dolgusu.

```
[len u16 big-endian][datagram] ... [0x00 ...]
```

Datagram 32 ile 1600 bayttır; dolayısıyla sıfır uzunluk asla bir datagram başlatamaz: ilk sıfır uzunluk dolgunun başladığı yerdir ve ondan sonraki her bayt sıfır olmalıdır. Parçanın düz metni en fazla 16 000 bayttır. Bunlardan herhangi birini bozan parça bütünüyle reddedilir. veil'de bir açılışta parça tam olarak bir datagram, veri paketinde bir veya sıfır tutar; iki datagramlı parça reddedilir.

### Dolgu {#padding}

Gönderen, her oturumun her yönü için 0..63 arasından bir kez bir taban `base` çeker. Bir parça, yönünün ilk 16 veri paketi arasındaysa veya bir WireGuard el sıkışma mesajı (tür 1, 2 veya 3) taşıyorsa **geniş**, `U(base..wide)` doldurulur; aksi halde **normal**, `U(min(base, normal)..normal)` doldurulur. `wide` 512..1023 ve `normal` 64..255'tir; varsayılanda ikisi de en büyük değerdedir. `U` düzgün ve uçlar dahildir. Dolgu paket yerine sığacak şekilde azaltılır; bu yüzden tam boyutlu iç paket dolgu taşımaz.

## Paketler {#packets}

```
opening = masked_tag (16) | salt (32) | Seal(k_open, 0^12, masked_tag | salt,
                                             0x01 | 0x00 0x00 0x00 | be64(timestamp) | chunk)
data    = nonce (12, random) | Seal(k, nonce, "", chunk)

masked_tag = epoch_tag(epoch(timestamp)) XOR HMAC(k_mask, salt)[0..16]

prk_s  = HKDF-Extract(salt = salt, ikm = k_udp)
k_open = HKDF-Expand(prk_s, L | "udp open", 32)
k_up   = HKDF-Expand(prk_s, L | "udp up", 32)     client to server
k_down = HKDF-Expand(prk_s, L | "udp down", 32)   server to client
```

Tuz her açılışta yenidir; dolayısıyla `k_open` tek bir mesaj mühürler ve sabit sıfır nonce'u bir kez kullanılır. Zaman damgası istemcinin Unix saniyesi cinsinden saatidir ve etiketin dönemi aynı değerden alınır.

| Boyut | Bayt |
|---|---|
| En kısa veri paketi | 28 |
| En kısa açılış | 76 |
| İstemcinin gönderdiği en kısa açılış (`FIRST_ANSWER`) | 122 |
| En büyük paket | tünelin MTU'su + 62 |

Açılış, 16'dan sayılmayan kendi çekilişiyle geniş doldurulur ve asla 122 bayttan az olmaz: sunucunun ilk yanıtı yanıtladığı açılıştan büyük değildir, böylece kimse ona gönderilenden fazlasını gönderttiremez; veri paketindeki 92 baytlık el sıkışma yanıtı 122'dir.

Bir anahtar en fazla 2³¹ paket mühürler. İstemci 2³⁰ gönderilen veya alınanda yeni oturum açar; sunucu anahtarı 2³¹'e ulaşan oturumu sonlandırır.

## Sunucu bir datagramla ne yapar {#what-the-server-does-with-a-datagram}

Bu sunucu için paket olmayan her şey sessizlik alır: hiçbir şey gönderilmez ve bir sayaç nedenini söyler.

1. 28 bayttan kısaysa: düşür.
1. Kaynak adres ve portun oturumları varsa datagramı her birinin veri paketi olarak dene: canlı olan, bekleyen olan ve son 10 saniyede daha yenisinin yerine geçtiği biri. Açılan işlenir (aşağıda), hepsi bu.
1. `HMAC(k_mask, salt)` ile etiketin maskesini kaldır ve her cihazın önceki, geçerli ve sonraki dönem etiketlerini tutan, dönem değişince yeniden kurulan etiket tablosunda ara. Bulunamazsa: düşür. Yabancının datagramı bir HMAC ve bir arama maliyetindedir.
1. Açılışı cihazın `k_open`'ı ile aç, sürüm baytını, üç sıfır baytı ve parçayı denetle. Herhangi bir hata: düşür.
1. Yeniden oynatma kuralı (aşağıda). Ret: düşür.
1. Datagram, tam da bu cihazın bir el sıkışma başlatması (bkz. "Oturumda WireGuard") veya bir keepalive olmalıdır. Başka bir şey: düşür.
1. Sınırlarda yer olmalı: kaynak adres ve port başına en fazla 4 cihaz, cihaz başına 2 bekleyen oturum, cihaz başına 8 kaynak adres, ağ geçidi başına 4096 oturum ve aşağıdaki ödenekler. Yer yoksa: düşür.
1. Tuzu kaydet, bu kaynak ve cihaz için (aynı çiftin bekleyen oturumunun yerine) bekleyen bir oturum oluştur ve datagramı tünele ver.

Yeniden oynatma kuralını geçip sonrasında düşürülen açılışın tuzu da, cihazının bunun için ödeneği sürdükçe, kaydedilir: kaydedilmezse sonradan onu gören için hâlâ geçerli olurdu; sınırsız kaydedilirse tek cihaz herkesin önbelleğini doldurabilirdi.

Veri paketi numara taşımaz; kaydedilmiş biri yeniden açılır. Bu zararsızdır: içinde bir WireGuard datagramı vardır ve WireGuard tekrarı reddeder. Kopya asla etkinlik sayılmaz (aşağıda).

### Oturumlar {#sessions}

Bir oturum, üzerinde WireGuard konuşana kadar **bekleyen**dir ve bekleyen oturumda hiçbir şey gönderilmez. Tünel bir uç noktayla yalnızca ondan sahici bir şey geldikten sonra konuşur; bu yüzden bir oturumun soketindeki ilk sözü oturumu **canlı** yapar. Tünelin, ağ geçidinin taşıdığı bir el sıkışma yanıtında cihaza verdiği bir indeks altındaki taşıma mesajı da oturumu hemen canlı yapar, çünkü WireGuard keepalive'a hiçbir şey demez.

Oturum canlı olunca bir paket gönderir: tünelin söylediğini, o açılış boyutuna sığmıyorsa yalnızca dolguyu. Yerini aldığı canlı oturum 10 saniye daha okunur; ondan öncesi sona erer.

| Zamanlayıcı | |
|---|---|
| WireGuard'ın sözü olmayan bekleyen oturum | 10 sn sonra sona erer |
| Yeri alınan oturum | 10 sn okunur |
| Etkinliği olmayan canlı oturum | 180 sn sonra sona erer |
| Keepalive'ın yankısı | U(0..3 sn) sonra |
| Tünelden tek başına gelen keepalive | U(0..3 sn) bekletilir |

**Etkinlik**, tünelin oturumdaki sözü, cihazın bir başlatması veya oturumun kendi indeksi altında gördüğünden yüksek sayaçlı bir taşıma mesajıdır: yeniden gönderilen kayıtlı paket eski sayaç taşır ve hiçbir şeyi canlı tutmaz.

Sunucu, yalnızca taze bir WireGuard keepalive'ı tutan parçaya, o sürede başka bir şey göndermediyse, yankı gecikmesinden sonra yalnızca dolgulu tek bir paketle yanıt verir; oturum başına en fazla dördü bekler. WireGuard keepalive'a yanıt vermez ve hiçbir şey duymayan istemci canlı oturumla ölüsünü ayırt edemez.

### Oturumda WireGuard {#wireguard-on-a-session}

Oturum, açılışını sırrı mühürleyen cihaza aittir ve WireGuard trafiği o cihazınki olmalıdır; yoksa bir müşterinin sırrı bir başkasının tünelini taşırdı. Sunucuya ulaşan, açılıştaki veya veri paketindeki her el sıkışma başlatması, tünelin özel anahtarıyla WireGuard el sıkışmasında yanıtlayanın ilk iki adımından geçirilir: MAC1'i doğru olmalı, şifreli statik anahtarı oturumun cihazı olmalı ve şifreli zaman damgası o cihazla statik-statik sır altında açılmalıdır; bunu yalnızca cihazın özel anahtarı verir. Geçmeyen düşürülür. Oturum bir defada en fazla 3, sonra saniyede 1 başlatma alır.

El sıkışma yanıtları (92 bayt), çerez yanıtları (64) ve taşıma mesajları (32 veya daha fazla) tünele geçer; o da onları her zamanki gibi doğrular. Diğer her şey düşürülür.

### Yeniden oynatma kuralı {#the-replay-rule}

Açılışın zaman damgası sunucu saatinin iki yöne 60 saniyesi içinde, tabanın üstünde, sınırda veya altında olmalı ve tuzu önbellekte bulunmamalıdır. Önbellek, pencerenin hâlâ kabul ettiği tuzları tutar, en fazla 262 144; doluyken, girdiler çıkana kadar her açılış reddedilir.

**Sınır** bir dosyada tutulur ve sunucu onun üstünde zaman damgası almaz. Saat sınıra 10 saniye yaklaştığında, saatin 20 saniye üstünde bir sınır yazılır. Saati ileri giden bir istemciden gelen ve sınırın üstündeki açılış düşürülür, tuzu kaydedilir ve zaman damgasının 20 saniye üstünde bir sınır yazılır; asla saatin pencere artı bir adım fazlasını aşmaz; istemcinin sonraki açılışı onu yükseltilmiş bulur. Bir sınır ancak yazımı diske eşitlenip eski dosyanın üzerine yeniden adlandırılınca yürürlüktedir.

Başlatmadan sonra **taban** dosyadaki sınırdır ve onda veya altında hiçbir şey alınmaz. Son çalışmanın aldığı her şeyin zaman damgası sınırından yüksek değildi; bu yüzden yeniden başlatma, çökme veya öldürme onu bir daha aldıramaz ve önbelleğin hiçbir şeyinin hayatta kalması gerekmez. Kullanılabilir dosya yoksa taban saat artı penceredir. Bedeli yeniden başlatmadan sonra kısa bir duraklamadır: dürüst istemci saat tabanı geçene kadar bekler.

```
"WUIRPLY1" | be64(limit) | SHA-256 of the 16 bytes before
```

### Ödenekler {#allowances}

Her biri bir jeton kovasıdır (patlama ve saniyelik hız); yalnızca yeniden oynatma kuralının geçirdiği, bir cihazın mühürlediği açılışlar harcar.

| Ödenek | Patlama | Saniyede |
|---|---|---|
| Bir cihazın açtığı oturumlar | 16 | 1 |
| Bir cihazın ödeneğini aşıp gönderdiği, tuzu harcanan açılışlar | 32 | 2 |
| Tek adresten açılan oturumlar | 32 | 4 |
| Tek oturumda başlatmalar | 3 | 1 |

## İstemci ne yapar {#what-a-client-does}

- Oturumu bir WireGuard el sıkışma başlatmasıyla, tünel zaten açıksa bir keepalive ile açar. Asla kullanıcı verisiyle değil.
- Yanıtsız açılış 1, 2 ve 4 saniye sonra, her seferinde taze tuzlu yeni bir açılış olarak, yeniden gönderilir; çünkü sunucu bir tuzu bir kez alır. Sonuncusundan sonra deneme kaybedilmiştir.
- Yenisinden bir şey duyana kadar eski ve yeni oturumunu dinler, sonra yalnızca yenisinden gönderir.
- 2³⁰ paket gönderildiğinde veya alındığında ve gönderdiği bir oturum 10 saniye hiçbir şey söylemediğinde yeni oturum açar.
- Zaman damgası, biliyorsa, saati artı sunucudan sapmadır. Bir dakikadan fazla yanlış saat, diğer her şey gibi sessizce reddedilir.

`internal/stealthgw` içindeki başvuru istemcisi bunu yerel bir porta gönderen stok bir WireGuard için yapar.

# Gizli taşıma yöntemi: drift {#stealth-transport-drift}

drift, bir WireGuard tünelini operatörün kendi web sunucusu veya bir CDN arkasında WebSocket olarak taşır. Ön sunucu TLS'i sonlandırır; ağa göre cihaz bir siteyi ziyaret etmektedir. Arkasındaki ağ geçidi düz HTTP alır ve bir cihazın sırrını kanıtlayamayan kimseye yanıt vermez. Hiçbir şey kanıtlamayan istek olduğu gibi operatörün kendi sitesine, yem siteye (decoy) gider: ağ geçidi bir yabancı için asla kendi yanıtını üretmez; dolayısıyla yoklayan yalnızca siteyi görür.

Anahtarlar, parça ve dolgusu yukarıdaki veil'inkidir. Biçim `internal/stealth` içinde (`proof.go`, `stream.go`, `websocket.go`), sunucu ve başvuru istemcisi `internal/stealthgw` içinde (`stream.go`, `streamclient.go`) bulunur. `internal/stealth/testdata/ws.json` bir test vektörüdür ve `scripts/stealth/ws_vectors.py` HPKE dahil kendi uygulamasıyla onu bu sayfaya karşı denetler.

## Panelde {#on-the-panel-1}

Standart bir WireGuard tünelinin **Taşıma** yöntemi olarak **drift**'i seçin. veil'de olduğu gibi düz WireGuard tünelin portunda kalır.

| Alan | API | |
|---|---|---|
| drift portu | `transportPort` | Ön sunucunun taşıma yolunu düz HTTP olarak gönderdiği TCP portu. |
| Ön ana makine | `transportWs.host` | Cihazların bağlandığı ve TLS'in adlandırdığı ad: web sunucusunun veya CDN'in alan adı. Zorunlu. |
| Ön port | `transportWs.frontPort` | Ön sunucunun HTTPS portu; boşsa 443. |
| Yol | `transportWs.path` | Ön sunucunun ağ geçidine gönderdiği yol: harf, rakam ve `/ - . _ ~` içeren 12 ile 256 karakter. Boş bırakılırsa 20 karakterlik bir tane çekilir ve ayarlar boşken yeniden kaydedilince korunur. |
| Yem site | `transportWs.origin` | Operatörün sitesi, yolsuz `http://` veya `https://`. Cihazın olmayan her istek olduğu gibi oraya gider. Boşsa böyle bir istek 404 ile yanıtlanır ve ön sunucu onu kendisininki gibi giydirir. |
| Güvenilen ön sunucular | `transportWs.proxies` | Bu makineye ek olarak taşımayı gönderip ziyaretçiyi adlandırabilecek adresler veya aralıklar, virgül veya boşlukla: CDN'in aralıkları. |
| Ziyaretçi başlığı | `transportWs.clientHeader` | Ön sunucunun ziyaretçiyi adlandırdığı başlık; boşsa `X-Forwarded-For`. |

Güvenilen ön sunucu listelenmemişse ağ geçidi aynı makinedeki bir web sunucusu için yalnızca 127.0.0.1'de dinler ve portu güvenlik duvarında kapalı kalır. Listelenmişse her adreste dinler ve portu açılır; güvenilen ön sunucu veya geri döngü olmayan bir adresten gelen istek, ne taşırsa taşısın yabancınındır. Ziyaretçi, ziyaretçi başlığındaki güvenilen ön sunucu olmayan son adrestir; çevrimiçi göstergesi ve paylaşım raporu cihazı orada görür.

Taşımanın, drift seçildiğinde üretilen kendi anahtar çifti vardır. Panel her 30 günde bir sonrakini üretir ve öncekini saklar, ağ geçidi onu hâlâ alır; böylece profilini en az bu sıklıkta çeken uygulama bilmediği bir anahtarla karşılaşmaz. Özel anahtarlar API üzerinden panelden asla çıkmaz; uzak düğüme tünelle birlikte verilir, çünkü ağ geçidinin onlara ihtiyacı vardır.

Aynı makinede önde nginx, taşıma 28081 portunda ve site olduğu yerde:

```nginx
location /41yg3dsw2u5h97g50uvl {
    proxy_pass http://127.0.0.1:28081;
    proxy_http_version 1.1;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_read_timeout 300s;
}
```

Diğer her location sitenin kalır. Yem site, sitenin kendi adresine ayarlıyken yola kanıtsız gelen istek, bilinmeyen her yol gibi site tarafından yanıtlanır. CDN arkasında CDN, WebSocket ve sorgu dizesini taşımalıdır. İstemci bir oturumun 40 saniyeden uzun susmasına asla izin vermez; bu, bir ön sunucunun sessiz bağlantıya tanıdığı bir dakikanın epey içindedir.

### Profil {#the-profile-1}

```json
{"type": "drift", "endpoints": ["cdn.example.com:443"], "url": "wss://cdn.example.com/41yg3dsw2u5h97g50uvl",
 "key": "base64", "secret": "base64", "mtu": 1420}
```

`url`, TLS'in ve isteğin verdiği ad ile yoldur; `endpoints` uygulamanın bağlandığı yerdir ve uygulama TLS için `url`'deki adı korurken bunun yerine CDN'in bir adresine bağlanabilir. `key` taşımanın güncel açık anahtarıdır. Sır ve çapa veil'inkidir.

## Kanıt {#the-proof}

Oturum tek bir istekle açılır: hedefi yol ve bir token (`<path>?<token>`) olan, WebSocket yükseltmeli bir GET (RFC 6455, sürüm 13). Token, taşımanın anahtarına, base kipinde, DHKEM(X25519, HKDF-SHA256), HKDF-SHA256 ve ChaCha20-Poly1305 ile bir HPKE mesajıdır (RFC 9180):

```
token  = base64url without padding (enc (32) | HPKE-Seal(key, info, aad = "", hello))
info   = L | "proof" | 0x00 | "drift" | 0x00 | A
hello  = 0x01 | 0x00 0x00 0x00 | be64(timestamp) | tag (16) | binder (32) | zero padding (0..96)
binder = HMAC(k_bind, Export(L | "binder", 32) | hello[0..28])

tag      = HMAC(k_tag, "device")[0..16]
k_bind   = HKDF-Expand(prk, "bind" | 0x00 | A, 32)
k_stream = HKDF-Expand(prk, "stream" | 0x00 | A, 32)
```

Token 108 ile 204 bayt, 144 ile 272 karakterdir. Hello'yu yalnızca taşıma anahtarının sahibi okur; bu yüzden cihaz etiketi telde asla görünmez. Sırrı kanıtlayan binder'dır: sırla anahtarlanmış ve bu HPKE bağlamının dışa aktarımına bağlanmıştır, böylece başkasının yaptığı bir tokena kopyalanan etiket kanıt olmaz. Taşımanın adı ve çapa `info` içindedir; bir taşıma veya tünel için token başkasında açılmaz. Yol bağlı değildir, çünkü ön sunucu onu yeniden yazabilir.

Oturumun anahtarları hem kanıtın geçici anahtarını hem de cihazın sırrını gerektirir:

```
prk    = HKDF-Extract(salt = Export(L | "stream", 32), ikm = k_stream)
k_up   = HKDF-Expand(prk, L | "stream up", 32)     client to server
k_down = HKDF-Expand(prk, L | "stream down", 32)   server to client
```

## Oturum {#the-session}

Her ikili WebSocket mesajı tek bir çerçevede mühürlü bir parçadır; istemci çerçevelerini maskeler, sunucu maskelemez. Parça, yönünün anahtarıyla, `0x00000000 | le64(n)` nonce'u altında (`n`, parçanın yönündeki 0'dan başlayan numarası) ve ilişkili veri olmadan mühürlenir. Parça, bekleyen ve sığan kadar datagram tutar, hiç tutmayabilir de: tek başına dolgu, bir tarafın hiçbir şey söylemeden yanıt verme yoludur. Dolgu veil'inkidir; bir yönün ilk 16 parçası ve el sıkışma mesajı taşıyan parça için geniş.

Metin mesajı, parçalanmış mesaj, 16 016 bayttan uzun olanı, ayrılmış biti olan çerçeve, tarafı için yanlış maskelenmiş çerçeve veya açılmayan parça oturumu sonlandırır. Ping'ler yanıtlanır, pong'lar yok sayılır. Oturum nasıl sona ererse ersin sunucu nedensiz bir 1000 kapatması gönderir, istemcinin kapatmasını en fazla 5 saniye bekler ve bağlantıyı bırakır; böylece neden dışarıdan okunamaz.

Kanıtın yanıtı `101 Switching Protocols` ile `Upgrade`, `Connection`, `Sec-WebSocket-Accept`, `Date` ve taşıma anahtarının verdiği adla bir çerezdir; değeri her seferinde taze çekilen 16 ile 96 karakterdir, böylece iki yanıt aynı uzunlukta olmaz.

## Sunucu bir istekle ne yapar {#what-the-server-does-with-a-request}

Kanıt olmayan her şey olduğu gibi yem siteye gider ve bir sayaç nedenini söyler.

1. Güvenilen ön sunucu veya geri döngü olmayan bir adresten: yem site.
1. Sabit zamanda karşılaştırılan taşıma yolundan başka bir yol ya da WebSocket yükseltmesi yok: yem site.
1. Tokenı ağ geçidinin tuttuğu her taşıma anahtarıyla, güncel ve önceki, öncekilerden biri açsın açmasın aç; sürüm baytını, üç sıfır baytı ve dolguyu denetle. Herhangi bir hata: yem site.
1. Cihazı etiketinden bul ve binder'ı denetle. Hiçbir cihazda olmayan etiket bir yer tutucuya karşı denetlenir; bilinen ve bilinmeyen etiket aynı maliyettedir. Hata: yem site.
1. `enc` üzerinde veil'in yeniden oynatma kuralı, kendi dosyasında. Yazılı sınırın üstündeki kanıt yükseltme ister ve en fazla 2 saniye bekler, çünkü reddedilen bir akış istemciye bir bağlantıya mal olur.
1. Sınırlar: cihaz başına en fazla 8 oturum, cihaz başına 2 bekleyen, ağ geçidi başına 4096 ve cihazla ziyaretçi adresi için veil'in ödenekleri. Yer yoksa: yem site; cihazın bunun için ödeneği sürdükçe kanıt kaydedilir.
1. Kanıt tek bir kilit altında bir kez alınır: aynı kanıtı taşıyan iki bağlantıdan yalnızca biri buradan geçer.
1. Yükseltmeyi yanıtla, tünele oturuma özel bir soket aç ve oturumu taşı.

### Oturumlar {#sessions-1}

Oturum, soketinde WireGuard konuşana veya ağ geçidinin taşıdığı bir yanıtta tünelin cihaza verdiği indeks altında bir taşıma mesajı gelene kadar **bekleyen**dir ve bekleyen oturumda hiçbir şey gönderilmez. Canlı olunca tünelin söylediğini veya yalnızca dolgulu bir parça gönderir.

Oturumun ilk parçası tam da bu cihazın bir el sıkışma başlatmasını veya keepalive'ını tutmalıdır; asla kullanıcı verisi değil. Başka bir şey oturumu sonlandırır. Her başlatma veil'deki gibi oturumun cihazına, statik anahtarına ve zaman damgasına karşı denetlenir; bir defada en fazla 3, sonra saniyede 1. El sıkışma yanıtları 92 bayt, çerez yanıtları 64, taşıma mesajları 32 veya daha fazla olmalıdır; başka türden datagram oturumu sonlandırır.

Akış yeniden oynatılamaz: parçaları yalnızca bu oturuma ait anahtar altında, sırayla açılır. Bu yüzden veil'in veri paketlerinin aksine açılan her parça etkinliktir.

| Zamanlayıcı | |
|---|---|
| WireGuard'ın sözü olmayan bekleyen oturum | 10 sn sonra sona erer |
| Etkinliği olmayan canlı oturum | 300 sn sonra sona erer |
| Yalnızca dolgu veya keepalive parçasının yankısı | U(0..3 sn) sonra, en fazla dördü bekler |
| Tünelden tek başına gelen keepalive | U(0..3 sn) bekletilir |
| Kapatma | istemcinin kapatması için 5 sn |

## İstemci ne yapar {#what-a-client-does-1}

- Oturumu bir WireGuard el sıkışma başlatmasıyla, tünel açıksa keepalive ile açar. Asla kullanıcı verisiyle değil: oturumu yokken gelen düşürülür.
- Başarısız bağlantı 250 ms sonra yeniden denenir; bekleme 8 saniyeye kadar ikiye katlanır.
- U(20..40 sn) hiçbir şey göndermeyince yalnızca dolgulu bir parça gönderir; gönderip 20 saniye hiçbir şey duymadığında oturumu ölü sayar: tek yönlü akışta WireGuard'ın kendi keepalive'ı on saniye sonra gelir ve ağ geçidi onu bir an daha tutar.
- Zaman damgası, biliyorsa, saati artı sunucudan sapmadır.

`internal/stealthgw` içindeki başvuru istemcisi bunu yerel bir porta gönderen stok bir WireGuard için, `ws://` veya `wss://` üzerinden, aradığı adres verdiği addan ayrı olarak yapar.

# Gizli taşıma yöntemi: relay {#stealth-transport-relay}

relay, WebSocket taşımayan bir CDN için drift'tir. Aynı ön sunucunun arkasında tünelin datagramları, taşıma yoluna giden sıradan POST isteklerinin gövdelerinde ve yanıtlarının gövdelerinde yol alır: cihaz bir seferde bir istekle sorar, ağ geçidi kendisini bekleyen ne varsa onunla yanıtlar. Ağa ve CDN'e göre bu, kendi sitesinden veri çeken bir sayfadır. Hiçbir şey kanıtlamayan istek, drift'teki gibi gövdesi dahil olduğu gibi yem siteye gider.

Anahtarlar, parça, dolgusu ve kanıt yukarıdaki drift'inkidir, relay'in kendi adıyla. Biçim `internal/stealth/poll.go` içinde, sunucu ve başvuru istemcisi `internal/stealthgw` içindedir (`poll.go`, `pollclient.go`). `internal/stealth/testdata/poll.json` bir test vektörüdür ve `scripts/stealth/ws_vectors.py` onu kendi uygulamasıyla bu sayfaya karşı denetler.

## Panelde {#on-the-panel-2}

Standart bir WireGuard tünelinin **Taşıma** yöntemi olarak **relay**'i seçin. Alanları drift'inkilerdir: relay portu, ön sunucunun ana makinesi ve portu, yol, yem site, güvenilen ön sunucular ve ziyaretçi başlıkları; kurallar ve varsayılanlar aynı. Güvenilen ön sunucu yoksa ağ geçidi yalnızca 127.0.0.1'de dinler ve portu güvenlik duvarında kapalı kalır. Taşımanın anahtar çifti kendisinindir; relay seçildiğinde üretilir ve 30 günde bir döndürülür, öncekisi hâlâ alınır. relay'e veya relay'den geçen tünel yol ya da anahtar taşımaz ve bir bare ön sunucu relay ön sunucusunun adını veya yolunu asla paylaşmaz.

Aynı makinede önde nginx, taşıma 28082 portunda:

```nginx
location /41yg3dsw2u5h97g50uvl {
    proxy_pass http://127.0.0.1:28082;
    proxy_http_version 1.1;
    proxy_set_header Connection "";
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_request_buffering off;
    proxy_buffering off;
    proxy_read_timeout 30s;
}
```

Gövde her yönde en fazla 64 KiB'dır, nginx'in varsayılan `client_max_body_size` değerinin içinde. CDN arkasında CDN, POST gövdelerini ve sorgu dizesini geçirmeli, yolu önbelleğe almamalı ve gövdeyi değiştirmemelidir; çoğu POST'a bunların hiçbirini yapmaz. Tamponlamayı kapatmak yalnızca beklemeyi kısaltır: tamponlayan ön sunucu da çalışır.

### Profil {#the-profile-2}

```json
{"type": "relay", "endpoints": ["cdn.example.com:443"], "url": "https://cdn.example.com/41yg3dsw2u5h97g50uvl",
 "key": "base64", "secret": "base64", "mtu": 1420}
```

drift'inki gibi, `https://` ile.

## İstekler {#the-requests}

Oturumun ilk isteği kanıttır: `POST <path>?<token>`; token drift'inkidir, `info` içinde `relay` ile. Oturumunun anahtarlarının yanında bir değeri daha vardır:

```
id = HKDF-Expand(prk, L | "stream id", 16)
```

Sonraki her istek oturumu kimliğiyle ve kendi numarasıyla adlandırır:

```
POST <path>?<base64url(id)>.<n>
```

Kimlik, 16 baytı adlandıran tek metinde, dolgusuz 22 karakterlik base64url'dir; `n` baştaki sıfırsız ondalık, 1 ile 4 294 967 295 arasıdır: kanıttan sonraki ilk istek için 1, ağ geçidinin aldığı her istek için bir fazlası. Kimlik anahtar değildir: onu bilmek hiçbir şey açmaz.

Kanıt dahil her isteğin bir gövdesi, 18 ile 65 536 arasında tam olarak bir `Content-Length`'i vardır ve `Transfer-Encoding`'i yoktur. Ağ geçidinin her yanıtı `200`, `Content-Type: application/octet-stream`, bir `Content-Length` ve bir gövdedir. Gövde, her iki yönde de, her biri uzunluğunun ardından gelen oturumun mühürlü parçalarıdır ve asla boş değildir:

```
body = [be16(len) | sealed chunk] ...      1 or more, 18 to 65 536 bytes in all
```

Parça drift'inkidir: yönünün anahtarı ve `0x00000000 | le64(n)` nonce'u altında mühürlenir; `n` her yönde gövdeden gövdeye 0'dan devam eder. Gönderecek bir şeyi olmayan taraf yalnızca dolgulu tek bir parça gönderir. Dolgu drift'inkidir.

Gövde ya bütünüyle alınır ya hiç. İçindeki bir şey kullanılmadan önce her parça sıradaki numaralarda açılmalıdır ve numaralar yalnızca gövde alındığında ilerler. Herhangi bir parçası açılmayan gövde hiçbir şeyi değiştirmez. Her parçası açılan ama biri ayrıştırılamayan gövde yalnızca karşı tarafın kendisinin olabilir ve oturumu sonlandırır.

## Sunucu bir istekle ne yapar {#what-the-server-does-with-a-request-1}

Cihazın olmayan her şey, gövdesi dahil, olduğu gibi yem siteye gider ve bir sayaç nedenini söyler.

1. Güvenilen ön sunucu veya geri döngü olmayan bir adres, sabit zamanda karşılaştırılan taşıma yolundan başka bir yol, POST olmayan istek veya yukarıdakinden farklı çerçevelenmiş gövde: yem site.
1. `<id>.<n>` olarak okunan sorgu: kimlik bu ağ geçidinin bir oturumu olmalı, oturumun uçuşta isteği olmamalı ve `n` son alınan isteğin bir fazlası veya yine aynı sayı olmalıdır. Aksi halde yem site, oturuma dokunulmaz. Tek kimlik altında bir defada en fazla 4 gövde okunur.
1. Diğer her sorgu kanıttır; drift'teki 3 ile 7. adımlar gibi değerlendirilir, cihaz başına en fazla 2 relay oturumu. Alınan kanıt, ardından ne gelirse gelsin, bekleyen oturum açar.
1. Gövde 10 saniye içinde bütün gelmelidir. Geç kalan yem siteye gider, ona ne gelirse o verilir.
1. Son alınan isteğin bayt bayt aynı gövdeli tekrarı, ağ geçidinin sakladığı yanıtı alır: ön sunucu bir isteği iki kez gönderebilir. Başka gövdeli tekrar yem sitenindir.
1. Gövdeyi oturumun sıradaki numaralarında aç. Açılmayan gövde: yem site, oturum olduğu gibi kalır; böylece kimliği öğrenen kişi altına istediğini gönderebilir ve hiçbir şeyi değiştiremez. Açılıp ayrıştırılamayan parça tutan gövde oturumu sonlandırır ve istek yem siteye gider.
1. Kanıtın isteğinde ilk datagram, drift'teki gibi, oturumun cihazının bir el sıkışma başlatması veya keepalive'ı olmalıdır. Her datagram drift'teki gibi denetlenip tünele verilir.
1. Yanıtla. Kanıtın isteği, bekleyen oturumda hiçbir şey gönderilmediği için oturum canlı olana kadar tutulur; hiç canlı olmayan oturum 10 saniye sonra sona erer ve isteği yem siteye gider. Diğer her istek, cihaz için bir şey bekler beklemez veya 250 ms tutulduktan sonra yalnızca dolgulu parçayla yanıtlanır. Yanıt bekleyen ve sığan her şeyi tutar; sığmayan sonraki yanıtın başında gider. Tekrar için yazılmadan önce saklanır.

60 saniye üzerinde istek alınmayan oturum sona erer. Yankı yoktur: istemcinin yoklamaları etkinliktir, yanıtları yaşam belirtisidir. Tünelden tek başına gelen keepalive drift'teki gibi U(0..3 sn) bekletilir.

## İstemci ne yapar {#what-a-client-does-2}

- Uçuşta tek istek. Gönderecek bir şeyi olup uçuşta istek yoksa hemen gönderir. Gönderecek bir şeyi yoksa 100 ms'den başlayan, iki yönde de hiçbir şey taşımayan her alışverişten sonra yarısı kadar büyüyerek 5 saniyeye çıkan, bir şey taşıyan alışverişten sonra yeniden başlayan ve 0.75 ile 1.25 arasından çekilen bir sayıyla yayılan bir beklemeden sonra yoklar; asla bir dakikadan fazla değil.
- Oturumu kanıtın gövdesindeki bir WireGuard el sıkışma başlatmasıyla veya keepalive ile açar ve kanıtı bir kez gönderir: ön sunucunun tekrarı harcanmış kanıttır. Açılan gövdeli bir `200` dışındaki her şey denemeyi bitirir; başarısız olan 250 ms sonra yeniden denenir, bekleme 8 saniyeye kadar ikiye katlanır.
- Yanıtı tamamlanmadan bağlantısı biten sonraki istek aynı baytlarla yeni bağlantıda, en fazla 3 kez yeniden gönderilir. 10 saniye içinde yanıt yoksa veya yanıt açılan gövdeli bir `200` değilse oturum bitmiştir.
- Yanıt `Connection: close` demedikçe veya ön sunucu iki yanıt arasında istenmeyen bir şey göndermedikçe bağlantı bir istekten diğerine korunur.
- `n` 4 294 967 295'i geçmeden yeni oturum açar.
- İsteği aynı sitenin bir sayfasından tarayıcı fetch'idir: `Content-Type: application/octet-stream` ve o fetch'in `Origin`, `Referer` ve `Sec-Fetch-*` alanları. Uygulama kendi platformunun tarayıcısının alanlarını, o tarayıcının sırasıyla gönderir. `Content-Encoding`'li yanıt reddedilir.

`internal/stealthgw` içindeki başvuru istemcisi bunu yerel bir porta gönderen stok bir WireGuard için, `https://` (test için `http://`) üzerinden, aradığı adres verdiği addan ayrı olarak yapar.

# Gizli taşıma yöntemi: anchor {#stealth-transport-anchor}

anchor ön sunucusu olmayan drift'tir: ağ geçidi kendi portunda web sunucusudur ve TLS'i kendisi sonlandırır. Cihazı ziyaretçiden ayıracak önde kimse olmadığından yalnızca gelen baytlara bakarak karar verir ve cihaz olmayan herkes operatörün kendi sitesine devredilir: gönderdikleri her bayt gönderdikleri gibi, o andan itibaren de ağ geçidinin hiçbir şey okumadığı veya üretmediği iki yönlü aktarım. Cihazlar ağ geçidinin sertifikasına pin'iyle güvenir; alan adı veya otorite gerekmez.

Kanıt, oturum ve parça, `anchor` adıyla, yukarıdaki drift'inkidir; yalnızca kanıttan önce olanlar farklıdır. İstek satırı `internal/stealth/request.go` içinde okunur, sertifika `internal/stealth/certificate.go` içinde yapılır, sunucu ve istemcinin TLS'i `internal/stealthgw` içindedir (`tls.go`, `tlsclient.go`). `internal/stealth/testdata/tls.json` bir test vektörüdür, drift'inkiyle birlikte `scripts/stealth/ws_vectors.py` denetler.

## Panelde {#on-the-panel-3}

Standart bir WireGuard tünelinin **Taşıma** yöntemi olarak **anchor**'ı seçin. veil'de olduğu gibi düz WireGuard tünelin portunda kalır.

| Alan | API | |
|---|---|---|
| anchor portu | `transportPort` | Cihazların bağlandığı, her adreste güvenlik duvarında açılan TCP portu. 443 en çok web sunucusuna benzer. |
| Sunucu adı veya adresi | `transportWs.host` | Cihazların bağlandığı yer: bu sunucuyu gösteren bir alan adı veya adresi. Zorunlu. Alan adı aynı zamanda sertifikanın adlandırdığı ve cihazların sunucu adı olarak gönderdiği şeydir; adres verildiğinde hiçbir şey göndermezler. |
| Yol | `transportWs.path` | drift'inki gibi: boşsa çekilir ve ayarlar boşken yeniden kaydedilince korunur. |
| Yem site | `transportWs.origin` | Operatörün sitesi, yolsuz `http://`. Zorunlu: ağ geçidi her yabancıyı kendi TLS'inden sonra olduğu gibi ona devreder, yani ona düz HTTP konuşur. |
| Panelin sertifikasını kullan | `transportWs.usePanelCert` | Panelin sunucusundaki bir tünelde, ad için süresi içindeyse panelin kendi verilmiş sertifikasını sunar. |
| Yem siteye PROXY protokolü | `transportWs.proxyProtocol` | Yem siteye her bağlantıyı, bunu bekleyecek şekilde ayarlanmış site için, ziyaretçiyi adlandıran PROXY protocol v2 başlığıyla açar. |

Taşımanın anahtarı drift'inkidir: anchor seçildiğinde üretilir, sonraki her 30 günde bir üretilir ve öncekisi hâlâ alınır, API asla göstermez, uzak düğüme tünelle verilir. Başka bir taşımadan anchor'a geçen tünel yol veya anahtar taşımaz; başka yöne geçen de.

### Sertifika {#the-certificate}

Tünelin kimsenin vermediği kendi sertifikası vardır. Panel anchor seçildiğinde bir kez ECDSA P-256 anahtarı üretir ve tünelde anchor olduğu sürece saklar: cihazlar sertifikaya yalnızca o anahtarın pin'iyle güvenir; yeni anahtar yeni pin demektir ve her uygulamanın tünele ulaşmadan önce profilini yeniden alması gerekir. Sertifika sonuna 20 gün kaldığında, bugünden bir günden fazla ileride başladığını söylediğinde veya tünelinkinden başka bir ad taşıdığında aynı anahtarla yeniden yapılır; hiçbirini cihaz fark etmez.

İçinde W-UI diyen hiçbir şey yoktur. Tünelin alan adını, adres için ise özel bir ağ ana makinelerinin biçiminde bir kez çekilen (`kemo-tiz.lan`, `rufa42.corp`) ve yenilemelerde korunan bir adı taşır. Seri numarası 16 rastgele bayttır, 80 gün artı en fazla 20 gün yaşar ve yapılmasından önceki haftanın rastgele bir anında başlar; böylece iki sunucunun sertifikaları örtüşmez. Bir sunucu sertifikasının genellikle taşıdığı uzantıları taşır: dijital imza anahtar kullanımı, sunucu kimlik doğrulaması genişletilmiş kullanımı, CA değil, alternatif ad olarak ad ve bir anahtar tanımlayıcısı.

**Panelin sertifikasını kullan** açıkken, tünel panelin sunucusundaysa ve sertifika tünelin adı için süresi içindeyse onun yerine panelin kendi sertifikası sunulur; bir düğümün tüneli onu asla almaz, çünkü anahtarının düğüme gitmesi gerekirdi. Cihazlar o zaman onu bir tarayıcı gibi denetler. Adı kapsamayı bıraktığında tünelin kendisininki yeniden sunulur ve profiller bunu söyler. Reconciler turu ikisini de güncel tutar ve çalışan ağ geçidi yeni sertifikayı bir sonraki bağlantısından itibaren kullanır; yenileme için hiçbir oturum sona ermez. Sertifikaların anahtarları API üzerinden panelden asla çıkmaz; uzak düğüme tünelin kendisininki tünelle birlikte verilir.

### Profil {#the-profile-3}

```json
{"type": "anchor", "endpoints": ["edge.example.com:443"], "url": "wss://edge.example.com/41yg3dsw2u5h97g50uvl",
 "pins": ["base64"], "selfSigned": true, "key": "base64", "secret": "base64", "mtu": 1420}
```

`url`, TLS'in ve isteğin verdiği ad ile yoldur, port 443 değilse portla; içindeki adres ad olarak gönderilmez. `pins`, sunulan sertifikanın SubjectPublicKeyInfo'sunun standart base64 SHA-256'sıdır. `selfSigned` ile sunucuya yalnızca pin'iyle güvenilir; o olmadan, panel sertifikası için, `pins` boştur ve sertifika tarayıcının denetlediği gibi denetlenir. `key` taşımanın güncel açık anahtarıdır.

## Sunucu bir bağlantıyla ne yapar {#what-the-server-does-with-a-connection}

1. **TLS**, kabulden itibaren 10 saniye içinde. TLS 1.2 yalnızca ECDHE ve bir AEAD ile sunulur; ALPN yalnızca `http/1.1`'dir. Başarısız veya fazla yavaş el sıkışma sistemin kapattığı gibi kapatılır.
1. **Yem site, hemen.** Bir bayt bile okunmadan yem siteye bağlantı hemen açılır; böylece yem sitenin zamanlayıcıları, ona doğrudan ulaşan ziyaretçi için başlayacağı andan işler; PROXY protokolü açıksa ziyaretçiyi ve ulaştığı portu adlandıran v2 başlığıyla açılır.
1. **İstek satırı**, geldikçe. `GET /<target> HTTP/1.1` CR LF olabildiği sürece aday kalır; hedef, RFC 3986'nın bir yol ve sorgunun kaçışsız taşımasına izin verdiği karakterlerdendir. Böyle bir satıra ait olamayacak ilk bayt, sonu gelmeyen 4096 baytlık satır, tam satır olmadan 10 saniye, karşı tarafın kapatması veya yem sitenin önce bir şey söylemesi ya da kapatması, karşıdakinin yabancı olduğuna karar verir. Hiçbirinde sır kullanılmaz; karar herkese aynı maliyettedir.
1. **Tam bir satır** yalnızca yolu (sabit zamanda karşılaştırılan) taşımanınkiyse, sorgusu tutan bir kanıtsa (drift'in 3 ile 7. adımları, `anchor` adıyla) ve her istemcinin ısrar ettiği TLS 1.3 konuşulduysa bir cihazındır. Token yol ve TLS sürümü ne olursa olsun açılır; böylece satırın maliyeti hangisinin yanlış olduğunu söylemez. Yem site bu sırada ne yapmış olursa olsun tam satır tartılır.
1. **Cihazın başlığı** toplam 16 KiB ve 10 saniyeye kadar okunur ve yem site bağlantısı kullanılmadan kapatılır. Yalnızca `Upgrade: websocket`, `Connection: Upgrade`, `Sec-WebSocket-Version: 13` ve `Sec-WebSocket-Key`'e bakılır; bunlar olmayan başlık yanıtsız kapatılır (TLS kapatması, sonra bağlantı) ve kanıtı harcanmış olur. Yanıt drift'inkidir; yem sitenin kendi yanıtlarının taşıdığı başlık alanlarıyla (`Server`), bunlar yem siteden ziyaretçi gibi ana sayfası istenerek her saat (başarısızken her dakika) öğrenilir. Oturum sonra drift'inki gibi sürer.
1. **Yabancının baytları**, o ana kadar okunan her biri, değiştirilmeden yem siteye gider ve o andan itibaren ağ geçidi iki yönü aktarır ve hiçbir şey okumaz. Yarım kapatma geldiği gibi geçer, yem siteden sıfırlama ziyaretçiyi sıfırlar ve yem site kapatınca ağ geçidi, web sunucusu gibi, ziyaretçinin son baytlarının üzerinde en fazla 5 saniye oyalanır ki ziyaretçi yanıtı okumadan sıfırlanmasın. Ağ geçidi yabancıya asla kendi baytını yazmaz: durum yok, hata sayfası yok. Yem siteye ulaşılamadığında yabancı hiçbir şeyle kapatılır, bu ağ geçidini gösterir ve günlük dakikada bir bunu söyler.

| Sınır | |
|---|---|
| Henüz karar verilmemiş bağlantılar | 512; tek adresten 64. Herhangi biri aşılırsa o adresin veya tümünün en eskisi hemen yabancı olarak karara bağlanır: yabancı yalnızca bir yabancıyı yerinden eder. |
| Aynı anda aktarılan yabancılar | 1024. Üzerinde, bir dakikadır boştaysa en uzun boşta kalan, değilse en eski gider. |
| Her yer doluyken | Biri boşalana kadar bağlantı kabul edilmez; yoğun bir sunucudaki gibi sistemin kuyruğunda bekler. |

## Yol üzerindeki biri ne görebilir {#what-someone-on-the-path-can-see}

- Ağ geçidinin portunda bir TLS el sıkışması ve içindeki, yem sitenin değil ağ geçidinin olan sertifika. İkisini karşılaştıran bir yoklamada anchor belli olur. drift gibi bir ön sunucu arkasında belli olmaz.
- Yem sitenin kendi yanıtından bir atlama geç gelen aktarılmış yanıt.
- Bir cihaz bağlantısının neye benzediği cihazın TLS'idir. Başvuru istemcisi Go'nunkidir, tarayıcınınki değildir; W-UI'nin kendi uygulaması tarayıcı gibi konuşacaktır.

## İstemci ne yapar {#what-a-client-does-3}

- Sunucunun sertifikasını, sunucunun istediği değil profilin söylediği denetime tabi tutar: `selfSigned` ile yaprağın anahtarı pin'lerden biri olmalı ve TLS 1.3 konuşulmalıdır; zincir, ad ve tarihlere bakılmaz. TLS 1.3 sunucuya el sıkışmayı o anahtarla imzalatır ve imza yine de denetlenir; anahtarını tutmadan sabitlenmiş sertifikayı gösteren sunucu başarısız olur. `selfSigned` olmadan zincir, URL'nin adı için, cihazın kendi saatinde, cihazın güvendiği bir köke ulaşmalıdır; pin'ler de varsa anahtar onlardan biri olmalı ve TLS 1.3 konuşulmalıdır; pin ikinci bir koşuldur, asla birincinin dolanma yolu değil.
- TLS 1.2 alındığı yerde ECDHE ve bir AEAD ile bitmelidir. Başarısız olan hiçbir şey daha azıyla yeniden denenmez.
- Gerisi drift'in istemcisidir: kanıt, oturum, yeniden denemeleri ve zamanlayıcıları.

# Gizli taşıma yöntemi: bare {#stealth-transport-bare}

bare, bağlantıyı kestirenin TLS'in kendisi olduğu ağ için drift'tir: cihaz operatörün kendi web sunucusuna düz HTTP konuşur, sunucu da ağ geçidine isteği tam olarak drift'in ön sunucusu gibi verir. Oturumun hiçbir şeyi daha zayıf değildir. Kanıtı, anahtarları, mühürlü parçaları, dolgusu ve WireGuard denetimleri drift'inkidir ve yabancı yine yalnızca operatörün sitesini görür. Daha zayıf olan ağın gördüğüdür: TLS olmadan cihazla ön sunucu arasındaki her şey yoldaki kişi tarafından okunup yazılabilir ve rastgele metinli çerezli bir isteğin WebSocket'e yükseltildiğini okuyabilirler. Taşıma yöntemlerinin en zayıfıdır. Uygulama onu en son, yalnızca örtülü hiçbir şeyin geçmediği yerde ve kullanıcısı kabul ettikten sonra kullanır.

Biçim drift'inkidir, `internal/stealth` içinde, çerez `cookie.go`'da; sunucu `internal/stealthgw/plain.go`, başvuru istemcisi drift'inkidir. `internal/stealth/testdata/plain.json` bir test vektörüdür ve `scripts/stealth/ws_vectors.py` onu çerez kuralı dahil kendi uygulamasıyla bu sayfaya karşı denetler.

## Panelde {#on-the-panel-4}

Standart bir WireGuard tünelinin **Taşıma** yöntemi olarak **bare**'i seçin. Diğerlerinde olduğu gibi düz WireGuard tünelin portunda kalır.

| Alan | API | |
|---|---|---|
| bare portu | `transportPort` | Web sunucusunun taşıma yolunu gönderdiği TCP portu. |
| Ön ana makine | `transportWs.host` | Cihazların düz HTTP ile bağlandığı ad. Zorunlu ve asla bir drift taşımasının kullandığı ad değil (aşağıda). |
| Ön port | `transportWs.frontPort` | Ön sunucunun HTTP portu; boşsa 80. |
| Yol | `transportWs.path` | drift'inki gibi: 12 ile 256 karakter, boşsa çekilir ve asla bir drift taşımasının yolu değil (aşağıda). |
| Yem site | `transportWs.origin` | Operatörün sitesi, yolsuz `http://` veya `https://`. **Zorunlu**: yabancının yanıtı ağı açıkta geçer; bu yüzden sitenin kendisininki olmalıdır, asla ağ geçidinin yaptığı biri değil. |
| Güvenilen ön sunucular | `transportWs.proxies` | drift'inki gibi. |
| Ziyaretçi başlığı | `transportWs.clientHeader` | drift'inki gibi. |
| Çerez adı | `transportWs.cookie` | Cihaz tokenının yol aldığı çerez: `A-Z a-z 0-9 - _` içeren 1 ile 32 karakter. Boş bırakılırsa bir sitenin oturum çerezinin adı gibi, harfle başlayan 8 ile 16 karakterlik bir tane çekilir ve ayarlar boşken yeniden kaydedilince ve anahtar döndüğünde korunur. |

Dinleme kuralları drift'inkidir: başka yerde ön sunucu yoksa yalnızca 127.0.0.1'de ve güvenlik duvarında kapalı, varsa her adreste ve açık.

Taşımanın, bare seçildiğinde üretilen kendi anahtar çifti vardır ve örtülü taşımanınkinin 30 gün sürdüğü yerde **7 günde** bir döndürülür, öncekisi hâlâ alınır: bare'in açtığı her kanıt ağı açıkta geçmiştir ve sızan bir anahtar altında kaydedilmiş hello'ları açardı. Bir taşımadan diğerine geçen tünel yeni anahtar, yol ve çerez çeker ve geri gönderilse bile eski taşımanın yolunu asla devralmaz: bare'in açıkta gösterdiği hiçbir şey örtülü bir taşımaya geçmez, tersi de. Özel anahtarlar API üzerinden panelden asla çıkmaz; uzak düğüme tünelle verilir. Çerez adı sır değildir, form onu gösterir.

bare ön sunucunun adı ve yolu açıkta okunur; bu yüzden panel, ana makinesi veya yolu herhangi bir sunucunun herhangi bir tünelindeki örtülü taşımanınki (anchor, drift veya relay) olan bare'i ve bir bare'inkini taşıyan örtülü birini reddeder: paylaşılan biri örtülü taşımayı açıktakine bağlardı. İki bare taşıması, kendi yollarında olmak üzere bir ön sunucuyu paylaşabilir.

Aynı makinenin 80 portunda nginx, taşıma 28082 portunda ve site olduğu yerde:

```nginx
server {
    listen 80;
    server_name plain.example.com;

    location = /gu7qym3a1quw18halvk7 {
        proxy_pass http://127.0.0.1:28082;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_read_timeout 300s;
    }

    location / {
        proxy_pass http://127.0.0.1:8080;  # the site, which is also the decoy
    }
}
```

nginx `Cookie` alanını geldiği gibi geçirir; ağ geçidine gereken budur. Erişim günlüğü biçimine `$http_cookie` eklemeyin: token bir kez geçerlidir, ama saklamak için bir neden yok.

### Profil {#the-profile-4}

```json
{"type": "bare", "endpoints": ["plain.example.com:80"], "url": "ws://plain.example.com/gu7qym3a1quw18halvk7",
 "cookie": "psgouzg_t", "key": "base64", "secret": "base64", "mtu": 1420}
```

`url` her zaman `ws://`'dir, port 80 değilse portla. `cookie` tokenın altında yol aldığı addır. `key` taşımanın güncel açık anahtarıdır, bare'in kendisininkidir. Sır ve çapa veil'inkidir.

## Kanıt {#the-proof-1}

bare'in kanıtı drift'inkidir, kendi adıyla yapılır:

```
info = L | "proof" | 0x00 | "bare" | 0x00 | A
```

böylece düz bir yolda görülen token hiçbir örtülü taşımada açılmaz, onların hiçbiri de, tek anahtar altında bile, burada açılmaz. Hello, binder ve oturum anahtarları drift'inkidir.

Token hedefte değildir. Oturum yalnızca yol için, WebSocket yükseltmeli ve tokenı bir çerezde taşıyan bir GET ile açılır:

```
GET /gu7qym3a1quw18halvk7 HTTP/1.1
Host: plain.example.com
...
Cookie: psgouzg_t=<token>
Sec-WebSocket-Key: ...
```

Çerez, bir isteğin yalnızca tek okunuşu olsun diye katı okunur:

- İsteğin tam olarak bir `Cookie` alanı vardır.
- Alan, `; ` (noktalı virgül ve bir boşluk) ile birleştirilmiş `name=value` çiftleridir, iki uçta hiçbiri yoktur; her ad bir HTTP token'ıdır (RFC 9110).
- Taşımanın çerezi aralarında, yazıldığı adıyla, tam olarak bir kez bulunur.
- Değeri, token'ın olduğu gibi, `A-Z a-z 0-9 - _` içeren 1 veya daha fazla karakterdir: tırnak yok, boşluk yok, `=` yok.

Bunun dışındaki her şey yabancının isteğidir. Hedefinde herhangi bir sorgu (boş bir `?` dahil) olan istek de yabancınındır.

## Oturum {#the-session-1}

Oturum bayt bayt drift'inkidir: ikili mesaj başına bir mühürlü parça, aynı nonce, aynı dolgu, aynı reddedilen çerçeveler, aynı kapatma. Kanıtın yanıtı `101 Switching Protocols` ile `Upgrade`, `Connection`, `Sec-WebSocket-Accept` ve `Date`'tir, fazlası değil: düz yolda istemcinin asla geri göndermediği bir çerez okunacak bir şey daha olduğu için çerez yok ve istek ne önerirse önersin uzantı yok.

## Sunucu bir istekle ne yapar {#what-the-server-does-with-a-request-2}

İki farkla drift'in adımları:

1. Güvenilen ön sunucu veya geri döngü olmayan bir adresten: yem site.
1. Sabit zamanda karşılaştırılan taşıma yolundan başka bir yol, WebSocket yükseltmesi yok, sorgu var veya yukarıdaki kurala göre okunan çerez yok: yem site.
1. Çerezdeki tokenı, drift sorgudakini açtığı gibi, ağ geçidinin tuttuğu her taşıma anahtarıyla aç.
1. Gerisi drift'inkidir: cihaz etiketi ve binder'ıyla, `enc` üzerinde kendi dosyasında yeniden oynatma kuralı, sınırlar, tek kilit altında bir kez alınan kanıt ve yanıt.

## Yol üzerindeki biri ne yapabilir {#what-someone-on-the-path-can-do}

Cihazla ön sunucu arasındaki her baytı okur ve değiştirebilir. Bunun ona verdikleri:

- **Cihazın kim olduğu: hiçbir şey.** Etiket HPKE mesajının içindedir ve yalnızca taşıma anahtarı açar. Çerez, her seferinde taze çekilen uzunlukta rastgele metindir.
- **Token: kullanılabilir bir şey yok.** Token bir kez alınır. Cihazın kendi isteğinden önce gönderilirse yanıtlanır, ama oturum anahtarları tokenınki kadar cihazın sırrını da gerektirdiğinden gönderdiği ilk parça açılamaz ve oturum 1000 kapatmasıyla sona erer. İkinci gelen cihazın isteği yabancınınkidir ve cihaz yeni tokenla tekrar dener.
- **Çerçeve: kimseye bir şey ulaşmaz.** Değiştirilen, eklenen veya kesilen çerçeve açılmaz veya reddedilir ve oturum sona erer; hiçbir şeyi WireGuard'a ulaşmaz, o da kendi tarafında kendisinin mühürlemediği her şeyi reddeder.
- **Yoklama: site.** Kanıt olmayan her şey yem site tarafından yanıtlanır ve ağ geçidi yabancıya kendi baytını yazmaz.
- **Sızan bir taşıma anahtarı** altında kaydedilmiş hello'ları açar ve hangi kayıtlı oturumların tek cihaza ait olduğunu söyler; ama cihazın sırrını gerektiren anahtarlarını veya WireGuard'ın olan tüneli vermez. Anahtar 7 günde bir döner, önceki de 7 gün sonra gider.

Gördükleri şey WebSocket konuşulduğu, dolgunun bıraktığı haliyle çerçevelerin boyutları ve zamanları ile ön sunucunun adıdır.

## İstemci ne yapar {#what-a-client-does-4}

drift'in kuralları ve:

- bare'i profildeki diğer her taşımanın altında sıralar ve onu yalnızca kullanıcısı ağın görebildiği bir taşımayı kabul ettikten sonra kullanır.
- İsteği, `http://` üzerinden sunulan bir sayfadan tarayıcı yükseltmesidir; alanlar tarayıcı sırasıyla, token yalnızca çerezdedir; başvuru istemcisi masaüstü Chrome'unkini gönderir.
- Düz yolda yanıta hiçbir şey kefil olmaz, bu yüzden 101 oturum değildir: uzantı alan yanıt veya `k_down` altında açılmayan ilk çerçeve başarısızlıktır ve oturum ancak parçalarından biri açılınca ağ geçidinindir.
- Bir tokenı asla iki kez göndermez.

`internal/stealthgw` içindeki başvuru istemcisi bunu `Transport` `bare` ayarlıyken `ws://` üzerinden yapar.

# Gizli taşıma yöntemi: mold {#stealth-transport-mold}

mold, relay'e benzemek zorunda olmayan relay'dir. Operatör bir isteğin **biçimini** seçer, taşımanın her isteğinin aldığı tek şekil: hangi yöntemi kullandığı, tünel verisinin isteğin neresinde yol aldığı (gövde, sorgu, yol veya bir başlık alanı) ve ağ geçidinin her isteği bekleyen veriyle mi yanıtladığı (**poll**) yoksa hepsini tek uzun akışa mı yazdığı (**sse**, Server-Sent Events). Biçimin altındaki her şey (anahtarlar, parça, dolgusu ve kanıt) relay'inkidir, mold'un kendi adıyla; hiçbir şey kanıtlamayan istek drift ve relay'deki gibi olduğu gibi yem siteye gider.

Biçim `internal/stealth/shape.go` içinde, istekler ve yanıtlar `shaped.go` içinde, akış `sse.go` içinde, sunucu ve başvuru istemcisi `internal/stealthgw` içindedir.

## Panelde {#on-the-panel-5}

Standart bir WireGuard tünelinin **Taşıma** yöntemi olarak **mold**'u seçin. Alanları relay'inkilerdir (mold portu, ön sunucunun ana makinesi ve portu, yol, yem site, güvenilen ön sunucular ve başlıkları) ve bir **İstek biçimi**:

| Biçim | Yöntem | Veri nerede | Aşağı yön |
|---|---|---|---|
| `get-poll` | GET | sorgu | her istek bekleyenle yanıtlanır |
| `put-poll` | PUT | gövde | her istek bekleyenle yanıtlanır |
| `get-stream` | GET | sorgu | tek uzun `text/event-stream` yanıtı |
| `post-stream` | POST | gövde | tek uzun `text/event-stream` yanıtı |

Güvenilen ön sunucu yoksa ağ geçidi yalnızca 127.0.0.1'de dinler ve portu güvenlik duvarında kapalı kalır. nginx bloğu relay'inkidir; akış biçimi için `proxy_buffering off` ve bir akışın en uzun sürdüğü bir saatin üzerinde `proxy_read_timeout` tutun.

### Biçim {#the-shape}

Bir kuralı bozan biçim bütünüyle reddedilir: hiçbir şey onarılmaz ve eksik üye tahmin edilmez.

- **Yöntem:** 3 ile 16 büyük harf; ön sunucunun özel davrandığı CONNECT, TRACE, HEAD veya OPTIONS asla. Yalnızca POST, PUT, PATCH ve özel yöntemler gövde taşır.
- **Yer:** `body`, `query`, `path` (metin `/` ile 8 ile 64'lük parçalara bölünür) veya `header`. Başlık adı 1 ile 32 harf, rakam veya `-`'dir ve istemcinin her zaman yazdığı ya da ön sunucunun yeniden yazdığı bir ad asla olamaz (`Host`, `Cookie`, `User-Agent`, `Content-Type`, `X-Forwarded-For` ve benzerleri veya herhangi bir `Sec-` ya da `Proxy-` adı).
- **Sınır:** bir isteğin en fazla taşıdığı: 1024 ile 65536 bayt gövde (varsayılan 65536), 1024 ile 8000 istek hedefi (4000) veya 1024 ile 4096 başlık değeri (3000).
- **Uçuşta:** bir oturumun aynı anda okunan istek sayısı: poll için her zaman 1; akış yanında 1 ile 4, varsayılan 2.
- **Toplama:** bir tarafın datagramları tek isteğe (varsayılan 10 ile 60 ms) veya tek olaya (0 ile 20 ms) toplamak için bekleme süresi, en fazla 250 ms.
- **Akış ömrü:** akış başına 30 ile 3600 saniye arasından çekilir, varsayılan 120 ile 900; bir akış tutunamadığında istemci yoklamaya geri dönebilir (varsayılan açık). Bu üç akış üyesi poll biçiminde reddedilir.

Sorgu, yol veya başlıktaki veri dolgusuz base64url'dir; gövdede ham baytlar. Her parçanın numarası yol aldığı isteğe bağlıdır (`n × 4096 + i`); böylece yeniden oynatılan istek ağ geçidinin geçtiği bir numara altında parça sokamaz ve ön sunucunun aynı isteği yeniden denemesi numaraları kaydırmaz. Akışta her parça bir olaydır (`data: <base64>`), aralarda kalp atışları; oturumun diğer her isteği hemen yalnızca dolgulu tek bir parçayla yanıtlanır.

### Profil {#the-profile-5}

```json
{"type": "mold", "endpoints": ["cdn.example.com:443"], "url": "https://cdn.example.com/41yg3dsw2u5h97g50uvl",
 "key": "base64", "secret": "base64", "mtu": 1420,
 "shape": {"up": {"method": "POST", "place": "body", "limit": 65536, "inflight": 2, "gather": [10, 60]},
           "down": {"mode": "sse", "gather": [0, 20], "life": [120, 900], "fallback": true}}}
```

relay'inki gibi, biçim tam yazılmış olarak.

# Gizli taşıma yöntemi: mirror {#stealth-transport-mirror}

mirror gerçek bir siteyi ödünç alır. Ağ geçidi kendi TCP portunda sunucudur. Cihaz, ödünç sitenin adını isteyen ve kanıtını hello'nun random ve eski oturum kimliğine harcadığı 64 bayta gizleyen, gerçek görünümlü bir TLS 1.3 ClientHello ile açar. Hiçbir şey kanıtlamayan bağlantı (sıradan ziyaretçi veya yoklama) ödünç siteye bayt bayt aktarılır; yani sitenin kendi sertifikasını ve sayfasını alır, ağ geçidinden hiçbir şey değil. Bir cihazın sırrını kanıtlayan bağlantı, ağ geçidinin elle yazılmış kendi TLS 1.3 el sıkışmasıyla yanıtlanır; anahtarını yalnızca iki ucun hesaplayabildiği geçici bir sertifika kullanılır ve kayıtları sitenin biçimine benzetilir.

Kanıt `internal/stealth/faketls.go` içinde, el sıkışma `fakeflight.go` ve `tls13.go` içinde, oturum çerçeveleri `fakesession.go` içinde, ağ geçidi `internal/stealthgw` içindedir.

## Panelde {#on-the-panel-6}

Standart bir WireGuard tünelinin **Taşıma** yöntemi olarak **mirror**'ı seçin, sonra:

- **mirror portu:** ağ geçidinin sunucu olduğu, güvenlik duvarında açılan TCP portu. Cihazlar ona tünelin ana makinelerinden ulaşır.
- **Ödünç site:** gerçek bir sitenin `host:port` değeri, örneğin `www.wikipedia.org:443`. Cihazın hello'su onun adını ister ve cihaz olmayan herkes ona aktarılır. Müşterilerinizin ağından ulaşılması olağan ve orada engellenmemiş yoğun bir site seçin.

Kendi alan adınız, sertifikanız veya web sunucunuz gerekmez.

## Kanıt {#the-proof-2}

```
carrier    = ChaCha20-Poly1305(k_seal, plaintext, nonce 0, aad = label | hello with the carrier zeroed)
plaintext  = 0x01 | 0 0 0 | timestamp(8) | hour tag(16) | binder(16) | 0 0 0 0      (48 bytes)
binder     = HMAC-SHA-256(k_bind, b | plaintext[0:28])[0:16],  b = Expand(prk_f, "faketls binder" | X)
k_seal     = Expand(prk_f, "faketls seal" | X | T_pub | inbound_pub)
prk_f      = HKDF-Extract(salt "w-ui stealth v1 faketls", ikm = X25519(x, T))
node seed  = Expand(prk_f, "faketls node" | X | carrier),  the throwaway leaf's key
```

X, hello'nun X25519 payı (veya X25519MLKEM768 melezinin X25519 kısmı), x arkasındaki geçici anahtar ve T taşımanın anahtarıdır. 64 baytlık taşıyıcı hello'nun random'ı (32) ve eski oturum kimliğidir (32). Saat etiketi cihazı bir saat boyunca adlandırır; dolayısıyla kanıt yalnızca o saat için geçerlidir. Kanıt olmayan bir hello ağ geçidine, kanıt olanla aynı işe mal olur.

### Profil {#the-profile-6}

```json
{"type": "mirror", "endpoints": ["203.0.113.5:8443"], "site": "www.wikipedia.org",
 "key": "base64", "secret": "base64", "mtu": 1420}
```

`endpoints` ağ geçidine ulaşılan yerlerdir; `site` hello'nun istediği addır. Panelin henüz anahtarı olmayan bir düğümdeki tünel, anahtar gelene kadar profillerin dışında bırakılır.
