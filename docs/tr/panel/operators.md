---
description: "Paneli başkalarına satmak. Bayi kendi kullanıcı adı ve parolasıyla girer ve yalnızca kendi oluşturduğu müşterileri, izin verdiğiniz sunucularda, müşteri, trafik ve süre tavanı içinde görür."
---

# Bayiler {#resellers}

Bu sayfa paneli başkalarına satmayı anlatır: üç rol (sahip, yönetici, bayi), bir yönetici veya bayiyi alan alan ekleme ve düzenleme, kullanıcılarının nasıl sayıldığı, satış kuralları, **Kapasite ve bakiye** sayfası, biri kapatıldığında veya tükendiğinde ne olduğu, birçoğu üzerinde aynı anda işlem yapma ve birini kaldırma.

**Bayiler** sahip ve o sayfa verilen yönetici için ana menüdedir. **Yöneticiler** yalnızca sahibindir.

::: tip Bu sayfadaki terimler
- **Sahip**, panelin ilk yöneticisidir, kurulumda yapılan.
- **Operatör**, satmak için giriş yapan herkestir: sahip, yönetici veya bayi.
- **Tavan**, bir operatörün toplamda satabileceğidir: kaç kullanıcı, müşterileri arasında ne kadar trafik ve ne zamana kadar.
- **Kullanıcı**, müşterinin planındaki bir kişidir; üç kullanıcılık plan tavana karşı üç kullanıcı sayılır.
:::

Kapasitesi müşterisinden fazla olan panel başkalarına satılır ve bunun yolu bayidir. Sattığınız kişi buraya kendi kullanıcı adı ve parolasıyla girer, kendi müşterilerini yönetir ve alttaki makineye hiç ulaşmaz.

## Üç rol {#the-three-roles}

Sahip → Yönetici → Bayi.

| | Sahip | Yönetici | Bayi |
|---|---|---|---|
| Arayüzler, düğümler, ana makineler, giden bağlantılar, yönlendirme, motor, ayarlar, yedekler | ✅ | | |
| Yöneticiler sayfası | ✅ | | |
| Bayiler | hepsi | sayfa verildiyse kendi oluşturdukları | |
| Müşteriler ve Gruplar | hepsi | kendisininkiler ve bayilerininki, ya da *Tüm müşterileri gör* ile hepsi | yalnızca kendisininkiler |
| Sattıkları sunucular | hepsi | onlar için seçilenler, ya da *Tüm sunucuları sat* ile hepsi | onlar için seçilenler |
| Müşteri, trafik ve süre tavanı | | ✅ | ✅ |

Tam olarak bir sahip vardır. Silinemez, kapatılamaz veya devredilemez ve iki sayfada da listelenmez.

**Yönetici** ikinci bir çift eldir: satar ve kendi bayilerini oluşturabilir. Bayilerinin müşterileri ve trafiği yöneticinin kendi tavanına sayılır ve yöneticiyi kapatmak bayilerini de onunla kapatır. **Bayi**, başkasına satan bir müşterinizdir. Yöneticiler yalnızca sahibin **Yöneticiler** sayfasında; bayiler **Bayiler**'de yönetilir; yönetici de ona kendisininkilerle sınırlı olarak ulaşır.

## Sayfa {#the-page}

Sayfanın üstü kaç bayiniz olduğunu; kaçının etkin, yakında biten veya durmuş olduğunu; aralarında kaç müşteri tuttuklarını; ve o müşterilerin ne kadar trafik kullandığını gösterir.

Her bayi için, müşteri listesiyle aynı renklerde bir satır vardır: yer varken yeşil, azalırken turuncu, tükenince kırmızı, sınırsız için mor.

- **Kullanıcılar:** sınırlarına karşı kaç kullanıcı sattıkları.
- **Trafik** ve **Kalan trafik:** müşterilerinin kullandığı ve kotadan kalan.
- **Kalan süre:** dönemlerinin bitimine gün, başlamamışsa *beklemede*.
- **Sunucular:** satabildikleri.

Listenin üstünde Müşteriler sayfasının denetimleri vardır. Kullanıcı adı, not veya gruba göre arayın; duruma (etkin, beklemede, yakında biten, durmuş) ve sunucuya göre süzün; ada, en çok kullanıcıya, en çok kullanılan trafiğe, önce bitene veya en yeniye göre sıralayın. Özet karoları da süzer: kimin yenilenmesi gerektiğini görmek için *Yakında bitiyor*'a basın. Görünüm adreste tutulur; yenileme veya paylaşılan bağlantı onunla açılır.

Telefonda her bayi aynı sayılarla bir karttır.

## Bayi ekleme {#adding-a-reseller}

Pencerenin üç sekmesi vardır. **Hesap** kim olduklarını ve tavanlarını; **Erişim** ne kadar uzağa ulaştıklarını tutar: sattıkları sunucular ve yönetici için aşağıdaki anahtarlar ve sayfalar; **Satış kuralları** [aşağıda](#sales-rules) anlatılan, tek satışın ne verebileceğini tutar. **Hesap** sekmesi müşteri penceresi gibi düzenlenmiştir.

- **Kullanıcı adı ve parola** sizin için üretilir, her birinin yanındaki düğme yenisini üretir. Kopyala düğmesi panelin adresini, kullanıcı adını ve parolayı birlikte panoya koyar, göndermeye hazır.
- **Kullanıcılar:** toplamda kaç kullanıcı satabilecekleri. Müşteri planındaki kullanıcı sayısı kadar sayılır; 100 sınırı yüz tek kullanıcılık müşteri, yirmi beş dört kullanıcılık müşteri veya 100'e ulaşan herhangi bir karışımdır. Müşterinin kullanıcısını yükseltmek de sınıra sayılır, düşürmek tuttuğunu boşaltır. Sınırlı bayi müşteriye sınırsız kullanıcı satamaz. Boş sınırsızdır.
- **Trafik:** müşterilerinin *aralarında* taşıyabileceği. Vaat edilenle değil gerçekten kullanılanla ölçülür; kimsenin bağlanmadığı on sınırsız plan hiçbir şey tutmaz. Boş sınırsızdır.
- **Bitiş:** hesabın çalıştığı son gün, panelin ayarlı olduğu takvimden seçilir: Miladi, ya da Ayarlar → Genel → Takvim türü altında Celali. *+1 ay*, *+3 ay* ve *+1 yıl* zaten ayarlı tarihten sayar; uzatma tek tıktır.
- **Beklemede:** süre bugün değil ilk giriş yaptıklarında başlayan gün sayısıdır. Cuma satılıp pazartesi ilk giriş yapılsa her günü alırlar.
- **Grup:** müşterilerinin kendi müşteri listenizde dosyalandığı yer; kimin olduklarını görün diye. Varsayılan `reseller:<username>`; başka bir ad için yazın veya var olan bir grubunuzu seçin. Bayi onu asla görmez. İki bayi birini paylaşamaz, çünkü liste onları ayıramazdı.
- **Sunucular:** müşteri koyabilecekleri tüneller. Kendi müşteri formları tam bunları sunar, fazlası veya eksiği yok. Hiçbir şey seçmezseniz hiç satamazlar. Düğümün API'deki `ownerId`'si ile bir bayiye ayrılan düğüm başkasının müşterisini taşımaz.

Hazır ayarlar tipik bir bayi planını tek tıkla doldurur: 30 gün · 500 GB · 20 kullanıcı, 30 gün · 1 TB · 50 kullanıcı veya 90 gün · 3 TB · 100 kullanıcı. Her biri **Beklemede**'yi de açar; süre ilk girişlerinde başlar.

Alanların kendi kuralları:

| Alan | Kural |
|---|---|
| **Kullanıcı adı** | Yalnızca 3 ile 64 harf, rakam ve `- _ .`. |
| **Parola** | En az 8 karakter. Düzenlemede boş güncelini korur; yeni parola onları her yerden çıkarır. |
| **Süre** (**Beklemede** ile) | 1 ile 3650 gün. |
| **Bitiş** | Boş, hesabın hiç bitmemesi demektir. Yeni bayiye bugünden bir ay önerilir. |
| **Etkin** | Kapalı, tuttukları her müşteriyi hemen durdurur; bkz. [Birini kapatma](#switching-one-off). |
| **Not** | Kendiniz için serbest metin. |

Sahip ayrıca hesabı *Bayi* veya *Panel yöneticisi* yapmak için **Rol**'ü görür. Kendi hesaplarını oluşturan yönetici her zaman bayi oluşturur.

### Kullanıcılar nasıl sayılır {#how-users-count}

Sahip, yönetici ve doğrudan sahibin altındaki bayi için **Kullanıcılar nasıl sayılır**'ı seçer:

| Mod | Anlamı |
|---|---|
| **Aynı anda (koltuk)** (varsayılan) | Aynı anda hizmet verilen kullanıcı tavanı. Biten veya kaldırılan müşteri kullanıcılarını boşaltır; canlı olanı yenilemek bir şey tutmaz. |
| **Harcanan birim** | Her satış ve yenileme kullanıcı başına bir birim harcar. Harcanan birim, müşteriye ne olursa olsun, geri gelmez. |

Yöneticinin altındaki bayi yöneticisinin saydığı gibi sayar. Yönetici bayiye kullanıcı verince yöneticinin kendi boş kullanıcılarından çıkar ve form bunu söyler: *Bu, kendi kapasitenizden N alır.*

### API tokenları {#api-tokens}

Yönetici için sahip ayrıca **API tokenları**'nı ayarlar: yöneticinin kendisi ve bayileri için kaç [API tokenı](/tr/reference/api) verebileceği. Verilen her token birini harcar; iptal hiçbir şey geri vermez. Bayinin tokenlarını yöneticisi verir.

### Adım adım bayi ekleme {#add-a-reseller-step-by-step}

1. **Bayiler**'i açıp **Bayi ekle**'ye basın.
1. Üretilen **Kullanıcı adı** ve **Parola**'yı koruyun ya da kendinizinkileri yazın.
1. Hazır ayar seçin ya da **Kullanıcılar**, **Trafik** ve **Bitiş**'i (veya **Süre** ile **Beklemede**'yi) ayarlayın.
1. **Erişim**'de satabilecekleri **Sunucular**'ı seçin. Hiçbiri yoksa hiç satamazlar ve form uyarır: *Sunucu seçilmedi: hiçbir şey satamayacaklar.*
1. İsteğe bağlı olarak **Satış kuralları** ayarlayın.
1. **Oluştur**'a, sonra **Giriş bilgilerini kopyala**'ya basıp bayiye gönderin.

**Yönetici** için **Erişim** sekmesinde ayrıca:

- **Tüm müşterileri gör:** kapalıyken yalnızca kendi müşterilerini ve oluşturduğu bayilerinkini görür, başka yöneticininkini asla. Açıkken paneldeki her müşteri.
- **Tüm sunucuları sat:** kapalıyken bayi gibi yalnızca yukarıda seçilen sunucuları satar ve arka uç diğerini reddeder. Açıkken her sunucu.
- **Sayfalar:** *Müşteriler*, *Gruplar*, *Bayiler*, *Paylaşım* ve *Etkinlik*'ten hangisini açabilecekleri. Yeni yönetici Müşteriler, Gruplar ve Bayiler işaretli başlar. İşaretsiz sayfa gizlenir ve arka uç reddeder. *Paylaşım* kendi müşterilerinin birkaç yerden görülen cihazlarını ağa göre gösterir, adresin tamamını asla; *Etkinlik* kendilerinin ve bayilerinin neyi değiştirdiğini (işlem ve sonucu) gösterir, gönderileni asla. Ayarlar, yönlendirme, motor ve Yöneticiler sayfası asla yöneticinin değildir.

Grubu sonradan değiştirmek var olan tüm müşterilerini yeni ada taşır.

## Satış kuralları {#sales-rules}

**Satış kuralları** sekmesi tek satışın müşteriye ne verebileceğini sınırlar. Boş bırakılan kutu kural değildir.

- **Satış başına en uzun süre:** yaptıkları veya yeniledikleri her müşteri en fazla bu kadar gün alır ve bitiş tarihi olmalıdır. 0 ile 3650 gün.
- **Satış başına en fazla trafik:** yaptıkları veya trafik verdikleri her müşteri en fazla bu kadar alır ve trafik sınırı olmalıdır.
- Yöneticinin altındaki bayi hem kendi hem yöneticinin kurallarına, hangisi sıkıysa ona tabidir.
- **Yeni bağlantı veya parola kullanıcı harcar:** yalnızca kullanıcıları *Aynı anda (koltuk)* yerine *Harcanan birim* ise önemlidir. O zaman çalışan müşteriye yeni kimlik bilgisi, yeni bağlantı, anahtar veya parola ya da silinip yeniden eklenen dosya vermek yeni satıştır ve değiştirdiği kullanıcıları harcar. Onları bundan muaf tutmak için kapatın; bayi için üstündeki yönetici de muaf olmalıdır. Planı bitmiş müşteri ücretsiz el değiştirir, çünkü onu geri getiren yenileme öder.

Bu kurallar yalnızca yönetici veya bayinin istediğine uygulanır. Sahibin yaptığına ve panelin kendi yaptığına uygulanmaz.

## Kapasite ve bakiye {#capacity-balance}

**Kapasite ve bakiye** tavanlı her yönetici ve bayinin menüsündedir. Kartları gösterir:

- **Kullanıcılar:** **Aynı anda (koltuk)** ile kullanımda *M kullanıcıdan N*, **Harcanan birim** ile *N birim kaldı*, ve kaçının bayilerine verildiği.
- **API tokenları:** verilen *M tokendan N*.

### Kapasite geçmişi {#capacity-history}

Yapılan, uzatılan, bitirilen, kaldırılan veya taşınan her müşteri, değişiklikle aynı adımda tek bir deftere kullanıcı öder veya geri verir; hiçbir yol ödemeden müşteri yapamaz veya canlandıramaz ve aynı anda iki istek tavanı aşamaz. Kartların altında **Geçmiş** her girdiyi, en yeni önce, **Tümü**, **Kullanıcılar** veya **Tokenlar** ile süzülmüş, 100'er ve daha fazlası için **Daha eski** ile listeler. Her satırda zaman, hesap, **Ne** olduğu, **Birim** (gelen için +, giden için −), hangi müşteri veya token **İçin** ve kimin yaptığı, ya da kendi yaptığı için **Panel** vardır.

Nedenler: *Müşteri oluşturuldu*, *Yenilendi*, *Kullanıcı eklendi*, *Kullanıcı azaltıldı*, *Müşteri silindi*, *Bitti*, *Yeniden açıldı*, *Yeni kimlik bilgileri*, *Müşteri alındı*, *Müşteri aktarıldı*, *Üstten eklendi*, *Üstten alındı*, *Bayiye verildi*, *Üstten alındı*, *Bayiden geri*, *Üst tarafından geri alındı*, *Token verildi*, *Mod değişti* ve *Yükseltmede aktarıldı*.

Kullanıcı yokluğundan satış reddedilince panel kaç tane gerektiğini söyler: koltukta *Bunun için aynı anda N kullanıcı gerekiyor; T kullanıcınızdan F tanesi boş. Bir müşteriyi silin, bitmesini bekleyin ya da daha fazla isteyin.*, birimde *Bunun için N birim gerekiyor, sizde L kaldı. Üstünüzden daha fazlasını isteyin.*

Bir operatörün tavanını kullandığının altına düşürmek kimseyi kesmez; yeterince boşalana kadar yeni bir şey alınmaz.

## Bayinin gördüğü {#what-the-reseller-sees}

Müşteriler sayfası **Hesabınız** ile açılır: sınıra karşı kullanıcılar, kalan trafik ve kalan süre. Dönemi bitmiş veya kotası tükenmişse bunu ve nedenini söyler.

Bir sunucuyu geri aldığınızda üzerindeki müşteriler çalışmaya devam eder; bayi onları yeniden adlandırabilir, uzatabilir veya çıkarabilir. Oraya yeni birini koyamaz.

## Birini kapatma {#switching-one-off}

### Kural {#the-rule}

Müşteriye yalnızca **iki anahtar** da izin verince hizmet verilir: **kendisininki** ve **bayisinin durumu**.

- Bayiyi kapatmak her müşterisini hemen kapatır.
- Yeniden açmak her müşteriyi **kendi** anahtarının dediğine döndürür.
- Bunların hiçbiri müşterilere bir şey yazmaz. İkinci noktayı doğru tutan budur. Duraklatma her müşteriyi kapatsaydı, bayiyi yeniden açmak daha önce kimin kapalı olduğunu bilemez ve bilerek durdurduklarınız geri gelirdi.

| Müşterinin kendi anahtarı | Bayi iyi durumda | Bayi duraklatılmış | Bayi döndükten sonra |
|---|---|---|---|
| Açık | hizmet alır | **kapalı** | hizmet alır |
| Kapalı, duraklatmadan önce kapatılmış | kapalı | kapalı | **kapalı** |
| Duraklatma *sırasında* kapatılmış | | kapalı | **kapalı** |
| Duraklatma *sırasında* açılmış | | **kapalı** | hizmet alır |
| Süresi dolmuş veya trafiksiz | kapalı | kapalı | kapalı |

Kendi müşterileriniz ve diğer bayilerinki hiç etkilenmez.

### Bayiyi ne duraklatır {#what-pauses-a-reseller}

Bu sırayla denetlenen üç şey:

1. Sizin **kapatmanız**.
1. **Dönem bitti:** tarih geçti. *Beklemede* dönem başlamamıştır, dolayısıyla bitmemiştir.
1. **Trafik tükendi:** müşterileri aralarında tüm kotayı kullandı.

Bayi ancak üçünden **hiçbiri** geçerli değilken döner. Dönemi de bitmiş bayiyi açmak, tarih uzatılana kadar müşterilerini kapalı tutar.

### Ne olur, ne zaman {#what-happens-and-when}

Değişikliği kaydettiğiniz anda:

- müşterilerinin trafiğini **çekirdek düşürür**;
- cihazları **tünellerden çıkarılır**, WireGuard eşleri ve oturumlar;
- **bağlı OpenVPN, L2TP/IPsec ve PPTP oturumları sonlandırılır**;
- Müşteriler sayfasında her müşterileri **Durduruldu** yazar, anahtar kapalı görünür ve çevrilemez. Etiketin ipucu nedenini ve müşterinin kendi anahtarının açık olup olmadığını, yani bayiyle birlikte dönüp dönmeyeceğini söyler;
- abonelik sayfaları nedenini söylemeden **etkin değil** der.

Tarih geçince veya trafik bitince aynısı kendiliğinden olur. Panel bayilerin durumunu bir an okuyamazsa (örneğin veritabanı takılması) duraklatılmışları geri açmak yerine son yanıtı korur.

### Bayi bu sırada ne yapabilir {#what-the-reseller-can-do-meanwhile}

| | Giriş yapabilir | Müşterilerini görebilir | Bir şey değiştirebilir |
|---|---|---|---|
| Kapatılmış | **hayır**: *your account has been switched off* denir ve açık oturumlardan çıkarılır | | |
| Dönem bitmiş veya trafik tükenmiş | evet, nedeni görüp ödemek için | evet | **hayır**: her değişiklik nedeniyle reddedilir |

"Her değişiklik", yenilendiklerinde kullanılmak üzere değer biriktirecekleri de kapsar: yeni müşteri, uzatma, kota yükseltme, trafik sıfırlama, toplu ve grup işlemleri, içe aktarma, yeni cihaz ve müşterileri sunucular arasında taşıma.

## Aynı anda birçoğu {#many-at-once}

Her bayinin kutusunu veya süzgeçlerin gösterdiği her şey için başlıktakini işaretleyin. Araç çubuğu *n seçili* yazar, **daha fazla** ve **Sil** ile:

| İşlem | Ne yapar |
|---|---|
| Aç, Kapat | Kapatma önce sorar ve kaç müşterinin kapanacağını söyler. Tek birini kapatmak gibi bayileri oturumdan çıkarır. |
| Süreyi uzat | Her işleyen döneme gün ekler. Bitmiş dönem bugünden yeniden başlar; beklemedeki döneme günler beklemeye eklenir; bitiş tarihi olmayan bayi öyle kalır. |
| Kotasını yeniden başlat | Her bayinin trafiği yeniden sıfırdan sayar. Müşterilerinin kendi kullanımı dokunulmaz. |
| Trafik kotasını ayarla, Kullanıcı sınırını ayarla | Hepsine aynı değer. Boş sınırsız. |
| Sunucu ekle, Sunucuları kaldır | Her birinin zaten sahip olduğuna eklenir veya çıkarılır. Kaldırılan sunucudaki müşteriler çalışmaya devam eder. |
| Sil | Tek bayideki gibi müşterilerini altınızda mı tutacağınızı yoksa onları da silip silmeyeceğinizi sorar. |

Seçimdeki her bayi tek başına değiştirilirkenki aynı denetimlerden geçer. Değiştirilemeyen gerisini durdurmaz: yanıt kaçının değiştiğini söyler ve değişmeyenleri nedeniyle adlandırır. Sahibin kendi hesabı asla seçimin parçası değildir ve panel yöneticisinin uzatılacak veya ayarlanacak tavanı yoktur. Yalnızca süzgeçlerin gösterdiği seçilebilir ve listeyi daraltmak gizlediğini düşürür.

## Birini başka yöneticinin altına taşıma {#moving-one-under-another-admin}

Sahip bir bayiyi, tuttuğu her müşteriyle, başka yöneticinin altına, yöneticiden doğrudan sahibin altına veya tersine taşıyabilir. Bayinin satırındaki iki oka basın, nereye gideceğini seçin ve pencerenin ne yapacağını söylediğini okuyup **Aktar**'a basın. Satır her bayinin altında olduğu yöneticiyi adlandırır.

- **Müşteriler:** tuttukları hiçbir şey değişmez. Bağlantılar, parolalar, sunucular ve planlar kalır, kimse kopmaz. O andan sonra yeni yönetici görür ve yönetir; eskisi artık değil.
- **Kullanıcılar:** bayiye verilen sayı yeni yöneticiden alınır, eskisine döner. Tüketilen kullanıcılarda yalnızca harcanmamışlar döner. Yeni yöneticiden farklı sayılan bayi o andan sonra onun yoluyla sayılır.
- **Trafik:** taşımadan sonra kullanılan yeni yöneticiye sayılır. **Geçmiş kullanımı da say** bayinin şimdiye kadar kullandığını ekler. Eski yönetici kendisine zaten sayılanı tutar.
- **Sunucular:** bayi kendisininkileri korur, yeni yöneticide olmayanları bile. Pencere kaç tane olduğunu söyler.

Yeni yönetici duraklatılmışsa, boş kullanıcısı yoksa veya bayide yokken onda kullanıcı tavanı varsa taşıma reddedilir ve hiçbir şey değişmez. Bayinin parolası ve API tokenları olduğu gibi kalır: eski yönetici onları biliyorsa parolayı değiştirip tokenları iptal edin.

## Birini kaldırma {#removing-one}

Müşterilerine ne olacağı sorulur, çünkü iki yanıtı da yanlış vermek pahalıdır:

- **Benim altımda tut:** planlar canlı kalır ve insanların elindeki her yapılandırma çalışmaya devam eder. Yalnızca onları kimin yönettiği değişir.
- **Onları da sil:** bayinin sattığı durur ve müşterilerin adresleri havuzlara döner.

İki durumda da müşterileri bayinin grubundan çıkar. Grubun kendisi yalnızca altında başka bir şey dosyalanmamışsa gider; kendi müşterilerinizle paylaştığınız grup kalır. Onlara ayrılan düğüm silinmek yerine ortak havuza döner.

## Bunu ayakta tutan ne {#what-holds-this-up}

Ayrım menüde değildir. Her uç nokta kendisi denetler. Bayinin müşteri okuma ve yazmaları, sorgu başına yazılmış bir koşul yerine bir kez kaydedilen bir kuralla veritabanı tarafından kendisininkilerle sınırlanır; henüz kimsenin düşünmediği bir yol da sınırlanır.

Cihaza müşterisi üzerinden ulaşılır. Silmek veya yapılandırmasını okumak önce müşterisinin bayinin görebildiği biri olup olmadığını sorar, değilse *not found* yanıtlar. Var olmayan kimlik de aynı yanıtı alır; kimlikleri saymak hiçbir şey öğretmez.
