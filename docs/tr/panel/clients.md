---
description: "Müşteriler. Bir müşteri tek bir plandır: bir veya daha çok arayüzde bir kota, bir süre ve bir kullanıcı sayısı; her kullanıcının aynı anda tek cihazda çalışan kendi dosyası vardır."
---

# Müşteriler {#clients}

Müşteri (client), bir müşteriniz ve satın aldığı plandır: ne kadar trafik, ne kadar süre, kaç kullanıcı, hangi arayüzlerde. Planın her kullanıcısı, müşterinin bulunduğu her arayüzde kendi anahtarı ve adresiyle kendi dosyasını alır ve her dosya aynı anda tek cihazda çalışır.

Bu sayfa **Müşteriler**'deki her şeyi anlatır: özet ve süzgeçler, tablonun her sütunu, tek ve çok müşteri üzerindeki her işlem, müşteri formunun sekme sekme her alanı, müşterileri başka operatöre aktarma, müşterinin cihaz ızgaralı kendi sayfası ve planların nasıl bittiği, yenilendiği ve cihazlarını nasıl sınırladığı.

Sayfa 3 saniyede bir kendini yeniler; form, QR penceresi veya onay açıkken durur.

::: tip Bu sayfadaki terimler
- **Plan**, müşterinin satın aldığıdır: trafik kotası, süre ve kullanıcı sayısı.
- **Kullanıcı**, plandaki bir kişidir. Her kullanıcı kendi **dosyasını** alır: bir uygulamanın (WireGuard, OpenVPN vb.) bağlanmak için içe aktardığı yapılandırma.
- **Abonelik bağlantısı**, müşteri başına tek web adresidir. Tarayıcıda açıldığında kullanımını ve dosyalarını gösterir; bir uygulamaya eklendiğinde dosyaları kendiliğinden güncel tutar. Bkz. [Abonelik sayfası](/tr/panel/subscription).
- **Arayüz** (formda *sunucu* olarak gösterilir), bu sunucuda veya bir düğümdeki tek bir tünel dinleyicisidir; bkz. [Arayüzler](/tr/panel/interfaces).
:::

## İlk müşteriniz, adım adım {#your-first-customer-step-by-step}

1. En az bir arayüz olduğundan emin olun. Olana kadar **Müşteri ekle** gridir.
1. **Müşteri ekle**'ye basın. Form **Temel bilgiler**'de açılır.
1. Bir **Ad** yazın ya da rastgele biri için ↻'ye basın.
1. **30GB · 30d · 1** gibi bir hazır ayar seçin ya da **Trafik kotası**, **Kullanıcılar** ve **Geçerlilik**'i kendiniz doldurun.
1. **Bu müşterinin kullanabileceği sunucular** altında bağlanabileceği arayüzleri seçin.
1. Formun altındaki kaydet düğmesine basın.
1. Yeni satırda **QR kodu**'na basın ve müşteriye abonelik bağlantısını gönderin ya da uygulamasıyla QR kodunu okutun.

::: tip Varsayılanlar
Yeni müşterinin formu *Ayarlar* altındaki varsayılanlardan başlar: trafik kotası, süre, kullanıcılar, hız sınırı ve yenileme. Bir kez ayarlayın, her yeni müşteri olağan planınızdan başlasın. Var olan müşteriyi düzenlemek bunları asla uygulamaz.
:::

## Bayi için: Hesabınız {#for-a-reseller-your-account}

Bir [bayi](/tr/panel/operators), her şeyin üstünde ne satın aldığını ve ne kaldığını gösteren bir şerit görür:

| Öğe | Ne gösterir |
|------|---------------|
| **Kullanıcılar** | Sınıra karşı satılan kullanıcılar; her müşteri planındaki kullanıcı sayısı kadar sayılır. Sınıra ulaşınca turuncu. |
| **Kalan trafik** | Bayinin kendi kotasından kalan; müşterileri bunu aralarında harcar. %80'den turuncu, bitince kırmızı. |
| **Kalan süre** | Bayinin dönemi bitene kadar gün. Son hafta turuncu, bitince kırmızı. |

Bayi kapatıldığında, dönemi bittiğinde veya kotası tükendiğinde şeridin altındaki bir satır bunu ve nedenini söyler. Müşterileri düzeltilene kadar duraklatılır ve bu sürede hiçbir şey eklenip değiştirilemez.

## Özet kartı {#the-summary-card}

Altı sayı, her biri renkli noktayla, telefonda satır başına iki:

| Sayı | Sayar |
|--------|--------|
| **Müşteriler** | Her müşteri. |
| **Çevrimiçi** | Şu anda trafiği akan müşteriler (bkz. [Çevrimiçi](#online)). |
| **Bitti** | Verisi biten ve tarihi geçen müşteriler. |
| **Tükeniyor** | Kotasının %80'ini veya fazlasını kullanmış etkin müşteriler: yenileme satma zamanı. |
| **Devre dışı** | Elle kapatılan müşteriler. |
| **Etkin** | Planı işleyen müşteriler. |

Henüz arayüz yoksa sarı bir bildirim bunu bir tane oluşturma bağlantısıyla söyler ve bir tane olana kadar **Müşteri ekle** gri kalır. Kendisine hiç arayüz verilmemiş bayiye sahipten istemesi söylenir.

## Araç çubuğu {#the-toolbar}

| Denetim | Ne yapar |
|---------|--------------|
| **Müşteri ekle** | [Müşteri formunu](#the-client-form) açar. Müşteri işaretlenince yerine kaç tanesinin seçildiği gelir, × seçimi temizler. |
| **daha fazla** | [Daha fazla menüsü](#the-more-menu). Öğeleri müşteri seçili olup olmadığına bağlıdır. |
| **Sil** | Yalnızca müşteri seçiliyken gösterilir: onaydan sonra siler. Beş veya daha fazlasını silmek kaç tane olduğunu yazmanızı ister. |

### Süzgeç çubuğu {#the-filter-bar}

| Denetim | Ne yapar |
|---------|--------------|
| **Ara** | Yazdıkça ad ve notla eşleşir. |
| **Filtrele** | [Süzgeç panelini](#the-filter-panel) açar. Bir rozet kaç tür süzgecin açık olduğunu gösterir, her biri çubuğun altında etiket olarak görünür; etiketteki × yalnızca o süzgeci kaldırır. |
| **Sırala** | Önce en eski (varsayılan; yenileri eklenince müşteri yerini korur), Önce en yeni, Son güncellenen, Son çevrimiçi, Ada göre A→Z, Z→A, En çok trafik, En çok kalan, En yakında biten. |
| **Tümünü temizle** | Liste daraltılmışken gösterilir: aramayı, her süzgeci ve grup süzgecini birden temizler. |
| *toplamdan gösterilen* | Süzgeçlerin kaç müşteriyle eşleştiği, tümü içinden. |

Tablodaki grup etiketine tıklamak listeyi o gruba süzer.

### Sayfalar arası seçim {#selecting-across-pages}

Tablo başlığındaki kutuyu işaretlemek bu sayfadaki müşterileri seçer. Daha fazlası varsa bir satır **N müşterinin tümünü seç** veya süzgeç açıkken **eşleşen N müşterinin tümünü seç** sunar; bu her sayfadaki hepsini seçer. Sonradan aramayı veya süzgeci değiştirmek seçimi temizler; böylece bir işlem artık göremediğiniz müşterilere ulaşmaz.

## Süzgeç paneli {#the-filter-panel}

**Filtrele** bir yan panel açar. Her bölüm listeyi diğerleriyle birlikte daraltır; bir bölüm içinde birkaç seçim *herhangi biri* demektir.

| Bölüm | Daralttığı |
|------|-----------|
| **Durum** | Etkin, Tükeniyor, Veri bitti, Süresi dolmuş, Devre dışı, Çevrimiçi; istediğiniz kadarını işaretleyin. |
| **Protokol** | Seçilen protokollerdeki müşteriler, VPN veya proxy; istediğiniz kadarı. |
| **Arayüzler** | Seçilen arayüzlerden herhangi birindeki müşteriler. |
| **Gruplar** | Seçilen gruplardan herhangi birindeki müşteriler. |
| **Bitiş** | Bir bitiş tarihi aralığı; iki uç da açık bırakılabilir. |
| **Trafik** | Kullanılan trafik aralığı (GB). |
| **Yenilenme** | Tümü, yenilenen veya yenilenmeyen. |
| **Not** | Tümü, notu olan veya olmayan. |

Paneldeki **Tümünü temizle** temizler, **Tamam** kapatır.

## Tablo {#the-table}

| Sütun | Ne gösterir |
|--------|---------------|
| ☐ | Seçmek için işaretleyin. |
| **İşlemler** | QR kodu · Müşteri bilgileri · **Yeni anahtarlar ve bağlantı** · Trafiği sıfırla · Düzenle · Sil; her biri [aşağıda](#row-actions). |
| **Etkin** | Müşteriyi açıp kapatan anahtar. Plan bitmişken (veri bitti veya süresi doldu) değiştirilemez, çünkü panel kapattı ve geri getiren daha çok trafik veya süredir; satan bayi duraklatılmışken de değiştirilemez. |
| **Çevrimiçi** | Müşterinin durumu: **Çevrimiçi** (yeşil, noktalı), **Çevrimdışı**, **Devre dışı**, **Beklemede** (ilk bağlantısını bekleyen plan), **Tükeniyor** (%80 veya fazlası kullanılmış), **Veri bitti**, **Süresi dolmuş** veya **Durduruldu** (bayisi kapatılmış veya tükenmiş; nedeni ve bayi dönünce ne olacağı için üzerine gelin). Diğer durumların son çevrimiçi zamanı için üzerine gelin. |
| **Müşteri** | [Müşteri sayfasına](#the-customer-page) bağlantı olan ad; sonra şu an kullanımdaki / izinli bağlantı sayısı, aşılırsa kırmızı; sonra not. |
| **Gruplar** | Herhangi bir grup varken gösterilir. İlk grup etiket olarak, gerisi için *+N*, üzerine gelince adları. Süzmek için etikete tıklayın. |
| **Bağlı arayüzler** | Müşterinin bulunduğu ilk arayüz (OpenVPN turuncu, L2TP/IPsec mor, diğerleri altın), sonra diğerleri için *+N*, üzerine gelince adları. |
| **Trafik** | Kullanılan, bir çubuk ve kota (yoksa ∞). Yükleme ↑ ve indirme ↓ için üzerine gelin. Çubuk yeşil, %80'den turuncu, kota bitince kırmızı, kapalıyken gri, sınırsız planda mor. |
| **Hız** | Müşterinin şu anda aktardığı, saniyede ↑ yukarı / ↓ aşağı, çekirdeğin kendi sayaçlarından son birkaç saniyenin ortalaması. Bir şey aktarmazken "—". Düğümdeki müşteri o düğümün yaklaşık 20 saniyede bir gelen son raporunu gösterir. |
| **Kalan** | Kalan trafik: yeşil, %80'den turuncu, hiç kalmayınca kırmızı, sınırsız planda ∞. |
| **Süre** | Kalan süre: yeşil, son 3 günde turuncu, geçince kırmızı, bitiş tarihi yoksa ∞; tam tarih için üzerine gelin. İlk bağlantıyı bekleyen plan süresini mavi gösterir, örneğin **30d**. |

Tablonun altında toplam, sayfalar ve on müşteriden sonra sayfa boyutu vardır: sayfa başına 10, 25, 50, 100 veya 200; *Ayarlar → Sayfalama boyutu*'ndan başlar.

### Telefonda {#on-a-phone}

Tablo bir kart listesine dönüşür. Her kartta işaret kutusu, renkli durum noktası, ad (müşteri sayfasına bağlantı), uygunsa **Bitti** veya **Tükeniyor**, Müşteri bilgileri için ⓘ, anahtar ve QR kodu, Yeni anahtarlar ve bağlantı, Trafiği sıfırla, Düzenle ve Sil için ⋮ vardır. Altında not, trafik çubuğu ve aktarırken hızlar.

### Çevrimiçi {#online}

Dosyalarından biri herhangi bir sunucuda son 75 saniye içinde trafik taşımışsa müşteri çevrimiçidir. Panel 2 saniyede bir bakar; bağlanan cihaz birkaç saniyede görünür. Keepalive açık WireGuard uygulaması 25 saniyede bir şey gönderir; boşta ama bağlı telefon çevrimiçi kalır; 75 saniyedir hiçbir şey göndermeyen çevrimdışıdır.

## Satır işlemleri {#row-actions}

| İşlem | Ne yapar |
|--------|--------------|
| **QR kodu** | Önce abonelik bağlantısı, sonra arayüz başına bir sekme olan pencere. Arayüz içinde QR kodunu görmek için kullanıcıyı (az sayıda iken düğme, dörtten fazlasında liste olarak) seçin; kullanıcı adıyla giren tünelde oturum bilgisini de. Her kod kopyalanabilir veya resim olarak kaydedilebilir. ShadowTLS veya MASQUE dosyasının kodu yoktur: kopyalayın ya da indirin; bkz. [Bağlantılar ve uygulamalar](/tr/panel/proxies#links-and-apps). |
| **Müşteri bilgileri** | Müşteri hakkında her şey tek pencerede: durum, anahtar, trafik, kalan, süre, gruplar, not, Telegram kimliği, abonelik kimliği, kullanıcılar, bağlı arayüzler, son çevrimiçi, oluşturulma ve güncellenme, abonelik bağlantısı, birkaç kişilik planda tünelleri, kullanımı ve **Yeni bağlantı** düğmesiyle [her kullanıcının kendi bağlantısı](/tr/panel/subscription#each-user-s-own-link) ve her tünel için her kullanıcının dosyası (kopyala, indir veya QR olarak göster). **IP günlüğü** her dosyayı tünel içindeki adresiyle listeler. |
| **Yeni anahtarlar ve bağlantı** | Onaydan sonra müşteriye her dosya için taze kimlik bilgileri (yeni WireGuard anahtar çifti ve ön paylaşımlı anahtar, her oturum için yeni parola) ve yeni abonelik bağlantısı verir. Kopyalanan, iletilen veya satılan her şey saniyeler içinde çalışmaz olur ve müşteri yeni bağlantıyı ister. Adresler, dosya ve kullanıcı adları, plan ve kullanım korunur. |
| **Trafiği sıfırla** | Müşterinin kullanılan trafiğini sıfırlar. Trafiği bittiği için kesilen hemen döner. |
| **Düzenle** | Bu müşteri için formu açar. |
| **Sil** | Onaydan sonra müşteriyi siler. Tuttuğu her dosya hemen çalışmaz olur, adresleri havuza döner ve kullanımı gider. Geri alınamaz. |

## Daha fazla menüsü {#the-more-menu}

**Hiçbir şey seçili değilken:**

| Öğe | Ne yapar |
|------|--------------|
| **Toplu ekle** | Aynı anda birçok müşteri oluşturur; bkz. [Toplu ekle](#add-bulk). |
| **Müşterileri dışa aktar** | Her müşteriyi JSON dosyası olarak indirir, `wui-clients-DATE.json`: adlar, notlar, gruplar, kotalar, kullanım, bitiş tarihleri, kullanıcılar, hız sınırları, yenileme ve durum. Anahtar taşımaz; kime ne satıldığını kaydeder. |
| **Müşterileri içe aktar** | Dışa aktarımın kaydettiği dosya için **Dosya seç** kullanın ya da yapıştırın (dosyanın tamamı veya yalnızca müşteri listesi); yeniden oluşturulur. Hangi arayüze gideceklerini ve zaten var olan adla ne yapılacağını seçin: atla (varsayılan; buradaki müşteri olduğu gibi kalır), yanına numarayla içe aktar ya da dosyalarını koruyarak o müşterinin planını değiştir. Sonuç kaç tanesinin oluşturulduğunu, değiştirildiğini, atlandığını ve başarısız olduğunu ve başarısızlar için nedenini söyler. Yapılan her müşteri yeni anahtar alır; eski sunucunun dosyaları burada çalışmaz; müşterilere yeni bağlantılarını verin. Kullanım taşınmaz. |
| **Tüm müşteri trafiğini sıfırla** | Onaydan sonra her müşterinin kullanılan trafiğini sıfırlar. |
| **Süre ekle veya çıkar** / **Trafik ekle veya çıkar** | Seçimle çalıştıkları için gridir. Önce müşteri işaretleyin. |
| **Tükenenleri sil** | Verisi biten veya tarihi geçen her müşteriyi, kaç tane olduğunu söyleyen bir onaydan sonra siler. |
| **Bağlı olmayan müşterileri sil** | Hiçbir arayüzde olmayan her müşteriyi siler. |

**Müşteri seçiliyken:**

| Öğe | Ne yapar |
|------|--------------|
| **Kullanıcılara sunucu ekle** | Seçtiğiniz arayüzleri seçili her müşteriye ekler. Her biri yeni arayüzlerde kullanıcı başına dosya alır ve bağlantısı bunları alır. Yapılamayan (örneğin o arayüzde adres kalmadığı için) nedeniyle adlandırılır. |
| **Kullanıcılardan sunucu kaldır** | Seçtiğiniz arayüzleri seçili her müşteriden kaldırır. Hiç arayüzü kalmayacak müşteri reddedilip adlandırılır. |
| **Gruba ekle** | Seçili her müşteriyi bir gruba koyar: birini seçin veya yeni ad yazın. |
| **Gruptan çıkar** | Seçili her müşteriyi tüm gruplardan çıkarır. |
| **Etkinleştir** / **Devre dışı bırak** | Seçili her müşteriyi açar veya kapatır. Biten plan bir tur içinde yeniden kesilir: anahtar değil daha çok trafik veya süre gerekir. |
| **Süre ekle veya çıkar** | Bkz. [Süre ve trafik ekleme veya çıkarma](#adding-or-removing-time-and-traffic). |
| **Trafik ekle veya çıkar** | Aynısı, trafik için. |
| **Trafik sınırını ve sıfırlama döngüsünü ayarla** | Seçili her müşteriye birimiyle tek kota ve tek yenileme döngüsü koyar. Boş bırakılan alan değişmez. |
| **Trafiği sıfırla** | Onaydan sonra seçili her müşterinin kullanılan trafiğini sıfırlar. Verisi biten herkes yeniden açılır. |
| **Yeni anahtarlar ve bağlantı** | Seçili her müşteriye sırayla yeni anahtar ve bağlantı. Beş veya fazlası kaç tane olduğunu yazmanızı ister. Başarısız olan adlandırılır, gerisi yine yapılır. |
| **Abonelik bağlantıları** | Seçili her müşterinin abonelik bağlantısı, satır başına bir tane, kopyalamak için. Bağlantısı okunamayan adıyla ve tire ile listelenir. |
| **Operatöre aktar** | Seçili her müşteriyi başka bir yönetici veya bayiye devreder; bkz. [Müşterileri başka operatöre aktarma](#handing-customers-to-another-operator). |

## Süre ve trafik ekleme veya çıkarma {#adding-or-removing-time-and-traffic}

**daha fazla → Süre ekle veya çıkar** ve **daha fazla → Trafik ekle veya çıkar** seçili her müşteriyi aynı anda değiştirir. Hiçbir şey seçili değilse hiçbir şey olmaz.

Pencerede **Ekle / Geri al** ve üç alan vardır: süre için **ay, gün, saat** (ay 30 gün, gün 24 saat) ve trafik için panelin boyutları gösterdiği gibi 1024'lük **TB, GB, MB**. Yazdıkça panel tam bu seçimde ne olacağını hesaplayıp uygulamadan önce gösterir: kaçı değişir, kaçı yeniden açılır, kaçı durur, kaçı olduğu gibi kalır ve nedeni. Beş veya daha fazlasından geri almak kaç tane olduğunu yazmanızı ister.

| Müşteri | Süre | Trafik |
|---|---|---|
| Bitiş tarihi / trafik sınırı yok | Olduğu gibi kalır | Olduğu gibi kalır |
| İşleyen | Kendi bitiş tarihi kayar | Kotası kayar; kullandığı kalır |
| Tarihle bitmiş | Kendi bitiş tarihi kayar: 5 gün önce bitip 2 verilirse hâlâ bitik; bir gün önce bitip 2 verilirse bir gün daha | Kota kayar; yine tarihle bitik |
| Trafiği bitmiş | Tarih kayar; hâlâ trafiksiz | Yeni kota kullandığının üstündeyse yeniden açılır |
| Kapatılmış | Alır, kapalı kalır | Alır, kapalı kalır |
| İlk bağlantıda başlar, henüz bağlanmamış | **Henüz bağlanmamış müşteriler de** işaretli değilse olduğu gibi kalır; işaretliyse plan saatine kadar uzar ve yine ilk bağlantıda başlar | Kota kayar |
| Geri alınan | Planı bitirebilir | Müşterinin kullandığında durur, asla altına inmez, sınırsıza da düşmez |

Bayinin seçimi yalnızca kendi müşterilerine ulaşır.

## Müşteri formu {#the-client-form}

**Müşteri ekle** ve ✎ aynı formu açar, başlığı **Müşteri ekle** veya **Müşteriyi düzenle**'dir. Üç sekmesi vardır, **Temel bilgiler**, **Kimlik bilgileri** ve **Bağlantılar**, sahip ve yönetici için dördüncü: **Aktarım**. Sunucunun reddettiği değer alanının altında gösterilir ve form o alanın sekmesine geçer. Etiketin yanındaki **?** üzerine gelince açıklar.

Form bir şey göndermeden önce birkaç şeyi kendisi denetler:

| Mesaj | Neden |
|---|---|
| *Müşteriye bir ad verin.* | **Ad** boş. |
| *En az bir sunucu seçin.* | Hiç arayüz seçilmemiş. |
| *Beklemedeki bir plan için gün sayısı gerekir.* | **Beklemede** açık ama süre boş veya 0. |
| *8 ile 64 karakter: harf, rakam, - ve _.* | **Abonelik kimliği** bozuk. |

Kullanıcı tavanı olan operatör için kaydet düğmesinin yanında bir satır kaydetmenin ne tutacağını basmadan önce söyler: **Aynı anda (koltuk)** ile *Bu, kullanıcılarınızdan N tanesini alır.*, veya **Harcanan birim** ile *Bu N birim harcar.*; bkz. [Bayiler](/tr/panel/operators#how-users-count).

### Temel bilgiler {#basics}

Yeni müşteride **Hazır ayarlar** planı tek tıkla doldurur: 30 GB · 30 gün · 1 kullanıcı, 50 GB · 30 gün · 2 kullanıcı, 100 GB · 30 gün · 3 kullanıcı veya 200 GB · 60 gün · 3 kullanıcı.

| Alan | Ne olduğu | Sınırlar |
|-------|------------|--------|
| **Ad** * | Müşterinin adı; ↻ rastgele çeker. Dosyaları onunla adlandırılır. | Formda en fazla 64 karakter, satır sonu yok. Adların benzersiz olması gerekmez ama içe aktarma ada göredir. |
| **Trafik kotası** | Planın tamamı için, her arayüzde toplam trafik, MB, GB veya TB. | Boş veya 0 sınırsız; düzenlemede de: temizlemek sınırı kaldırır. |
| **Kullanıcılar** | Planın kaç kişilik olduğu. Her biri kendi dosyasını alır, her dosya aynı anda tek cihazda çalışır. Yükseltmek eksik dosyaları hemen verir; düşürmek en yeniyi kaldırır, en eski çalışmaya devam eder. | 0 ile 50. Boş veya 0, cihaz sınırı olmayan tek dosya. Kullanıcı sınırlı [bayi](/tr/panel/operators) 1 veya fazlasını vermeli. |
| **Geçerlilik** | Planın şimdiden itibaren süresi: saat, gün veya ay. Düzenlemede kutu kalan süreyi gösterir ve sekmenin altındaki ipucu *Şimdiden itibaren sayılır; kaydetmek geri sayımı yeniden başlatır.* yazar. | Boş veya 0 hiç bitmez; düzenlemede de. Bir değer kaydetmek geri sayımı şimdiden yeniden başlatır. |
| **Beklemede** (*İlk bağlandığında başlat*) | Plan müşteri ilk bağlanana kadar bekler, sonra süresi kadar işler. Üstteki alan **Bitiş günü** olur: başladıktan sonra kaç gün süreceği. | Bekleyen planın süresi olmalı. |
| **Hız sınırı** | Müşterinin indirme hızına Mbit/s tavan. Yükleme sınırlanmaz. | 0 sınırsız. |
| **Yenilenme** | Asla, Günlük, Haftalık veya Aylık. Yenilenen plan her dönem trafiğini geri alır; bkz. [Yenilenen planlar](#renewing-plans). | |
| **Telegram kimliği** | Müşterinin sayısal Telegram kullanıcı kimliği. [Bot](/tr/panel/telegram) açıkken bağlantılarını ve kullanımını ondan isteyebilir. | 0 yok demek. |
| **Bale kimliği** | Bale için aynısı: [Bale botu](/tr/panel/telegram#the-bale-bot) için sayısal Bale kullanıcı kimliği. | 0 yok demek. |
| **Not** | Onlar hakkında hatırlanacak herhangi bir şey; aranabilir. | Formda en fazla 256 karakter. |
| **Gruplar** | Müşterileri ayırmak için etiketler: bayi, bölge, plan. Var olanı seçin veya yeni ad yazın. | Müşteri birkaçında olabilir. |
| **Bu müşterinin kullanabileceği sunucular** * | Müşterinin bulunduğu arayüzler, **Tümünü seç** ve **Tümünü temizle** ile. Altında seçilenlerde kaç adres kaldığı. | En az bir. Bayi yalnızca kendisine verilen arayüzleri görür. |
| **Etkin** | Kapalı, müşteriyi kapalı oluşturur veya kapalı tutar. | |

### Kimlik bilgileri {#credentials}

| Alan | Ne olduğu | Sınırlar |
|-------|------------|--------|
| **Bir kullanıcının anahtarlarını değiştir** | Yalnızca düzenlemede. Kullanıcı başına bir satır, müşterinin tuttuğu her dosya türü için bir düğmeyle: **WireGuard** ve müşteri o arayüzdeyse **OpenVPN**, **L2TP** veya **PPTP**. O tek kullanıcıya o tek dosya türü için hemen yeni kimlik bilgisi verir; diğer dosyaları, diğer kullanıcılar ve bağlantı dokunulmaz. Eski dosyanın tuttuğu saniyeler içinde çalışmaz olur. | |
| **Oturum açma** | Müşteri kullanıcı adı ve parolayla giren bir tüneldeyse gösterilir: OpenVPN, L2TP/IPsec, IKEv2, OpenConnect veya PPTP. Başlığı türleri adlandırır, örneğin **OpenVPN giriş bilgileri** veya **OpenVPN / IKEv2 giriş bilgileri**. Kullanıcı başına bir satır (User 1, User 2, …), her birinde kullanıcı adı, parola ve ikisini de üretmek için ↻. Boş alanlar üretilir. Düzenlemede satırlar güncel kullanıcı adlarıyla başlar; boş parola güncelini korur. Aynı oturum bilgisi müşterinin bulunduğu her böyle tünelde çalışır, protokol izin veriyorsa o kullanıcının dosyasında taşınır ve abonelik sayfasında gösterilir; L2TP, PPTP, IKEv2 ve OpenConnect için kopyala düğmesi alana kadar maskelidir. | Kullanıcı adı 3 ile 48 karakter, harf, rakam ve `- _ . @`, arayüz başına benzersiz; iki kullanıcı aynısını paylaşamaz. Parola 6 ile 64 karakter, boşluk yok; L2TP için tırnak, `#` veya ters eğik çizgi de yok. |
| **Abonelik kimliği** | Müşterinin abonelik bağlantısının gizli kısmı. Müşterinin zaten sahip olduğu bağlantıyı korumak için birini yazın ya da yenisi için ↻. Değiştirmek eski bağlantıyı durdurur. | 8 ile 64 karakter: harf, rakam, `-` ve `_`; benzersiz. |
| **Cihazlar** | Yalnızca düzenlemede: müşterinin tuttuğu dosyalar. Ek dosyalar müşteri sayfasında eklenip silinir. | |

Kullanıcı adıyla giren tünel yoksa sekme, WireGuard cihazlarının panelin her cihaz için yaptığı anahtarlarla oturum açtığını ve ayarlanacak bir şey olmadığını söyler.

### Bağlantılar {#links}

Var olan müşteri için: kopyalamak veya yeni sekmede açmak üzere abonelik bağlantısı. Yeni müşterinin bağlantısı oluşturulunca görünür (*Müşteri oluşturulduktan sonra bağlantılar burada görünür.*). Abonelikler *Ayarlar*'da kapalıysa sekme *Abonelikler Ayarlar altında kapatılmış.* der. Dosyaların kendisi **Müşteri bilgileri**'ndedir, satırdaki ⓘ düğmesi.

### Aktarım {#transfer}

Sahibe ve yöneticiye gösterilir. **Ait olduğu**, bu müşterinin hangi operatörün altında sayılacağını seçer, **Geçmiş kullanımı da say** ile. Formu başka operatörle kaydetmek müşteriyi aynı değişiklikte devreder, ya hep ya hiç. Devrin ne yaptığı [aşağıda](#handing-customers-to-another-operator) anlatılır.

## Müşterileri başka operatöre aktarma {#handing-customers-to-another-operator}

**Operatör**, satmak için panele giriş yapan herkestir: sahip, bir yönetici veya bir bayi (bkz. [Bayiler](/tr/panel/operators)). Müşteri başka bir yöneticiye veya bayiye devredilebilir: tek tek müşteri formunun **Aktarım** sekmesinden ya da bir seçim birden **daha fazla → Operatöre aktar** ile.

**Kim yapabilir:** sahip, herhangi bir müşteriyi herhangi bir yönetici veya bayiye ya da kendisine; yönetici yalnızca kendi ağacında, kendisi ile oluşturduğu bayiler arasında. Bayi hiçbir şey devretmez.

- **Alıcı** aranabilir listeden seçilir. Her operatör rol etiketi taşır, *Panel yöneticisi* veya *Reseller*; ada veya role göre arayabilirsiniz.
- **Önizleme** bir şey olmadan ne olacağını söyler: kaç müşteri taşınır, alıcıdan kaç kullanıcı alınır ve kaç sunucu eklenip çıkarılır. Müşteri almak alıcıya bir satıştır; kullanıcıları alınır ve [satış kuralları](/tr/panel/operators#sales-rules) uygulanır; kullanıcı yoksa taşıma reddedilir.
- **Geçmiş kullanımı da say:** kapalıyken alıcının trafiğine yalnızca müşterilerin bundan sonra kullandığı sayılır. Açıkken taşıma öncesi kullandığı da sayılır.
- **Sunucular:** müşteriler alıcının sunucularına konur, örtüşen korunur, eksik olan eklenir, alıcının satmadığından çıkarılır. Sahibe veya her sunucuyu satan yöneticiye devredilirse sahip olduklarını korurlar.
- **Gruplar:** verenin gruplarından çıkarlar; veren onları artık hiçbir yerde görmez.

Bağlantıları, anahtarları, parolaları, planları ve geçmişleri dokunulmaz; taşıma kimseyi koparmaz.

### Adım adım müşteri taşıma {#move-customers-step-by-step}

1. Müşteriler sayfasında müşterileri işaretleyin.
1. **daha fazla → Operatöre aktar**'ı açın.
1. **Ait olduğu** alanında alıcıyı ada veya role göre arayın.
1. Önizlemeyi okuyun: *N müşteri aktarılır*, *takes N users from …*, *servers: A added, R removed*.
1. **Geçmiş kullanımı da say**'a karar verip **Aktar**'a basın.

Alıcının yeterli boş kullanıcısı yoksa taşıma kaç tane gerektiğiyle reddedilir ve hiçbir şey değişmez.

## Müşteri sayfası {#the-customer-page}

Kendi sayfasını açmak için müşterinin adına tıklayın. Durumunu, trafiğini, kotasını, kullanıcılarını, yenilemesini ve bitiş tarihini **Etkinleştir/Devre dışı bırak**, **Trafiği sıfırla** ve **Sil** ile gösterir, sonra **Cihazlar**'ı ızgara halinde: her kullanıcı için satır, her sunucu için sütun.

- Satır kullanıcının şu anda çevrimiçi olup olmadığını veya en son ne zaman görüldüğünü söyler. Çevrimiçi, müşteri listesinin karar verdiği gibi her protokol ve düğümde panelin canlı oturumlarından okunur.
- Her hücre o kullanıcının o sunucudaki dosyasıdır: şu an bağlı mı, adresi, QR kodu ve indirmesi. Tire, kullanıcının orada dosyası olmadığını gösterir.
- **Ekle**, müşterinin bulunduğu her arayüzde *Phone* veya *laptop* gibi verdiğiniz adla fazladan dosya verir. Müşteri en fazla 64 dosya tutabilir.
- Satır sonundaki sil düğmesi o kullanıcıyı her sunucudan birden kaldırır. Dosyaları çalışmaz olur, adresleri havuza döner, müşterinin diğer kullanıcıları korunur.
- **Tümünü indir** her dosyayı tek zip'te kaydeder.

## Toplu ekle {#add-bulk}

**daha fazla → Toplu ekle** tek seferde en fazla 200 müşteri oluşturur; her biri kendi anahtarları, dosyaları ve abonelik bağlantısıyla, hepsi aynı planla.

| Alan | Ne olduğu |
|-------|------------|
| **Adet** | 1 ile 200. |
| **Adlandırma yöntemi** | **Rastgele**: her birine rastgele bir ad. **Ön ek + numara**: ön ekiniz ve **Başlangıç numarası**'ndan artan numara (`shop1 … shop50`). **Ön ek + rastgele + son ek**: ön ekiniz, rastgele ad ve son ekiniz. Yazdıkça ilk ve son adın örneği gösterilir. Ön ek ve son ek birlikte en fazla 48 karakter. |
| Plan | Trafik kotası, Kullanıcılar, Geçerlilik veya Beklemede, Hız sınırı, Yenilenme, Gruplar, arayüzler ve Etkin; müşteri formundaki gibi ve her müşteri için aynı. |

Biri oluşturulamazsa ondan önce yapılanlar korunur ve mesaj kaç tane olduğunu söyler.

## Adım adım müşteri yenileme {#renewing-a-customer-step-by-step}

1. Müşteriyi bulun: Genel bakış'taki **Süresi dolmuş** veya **Veri bitti** karosuna tıklayın ya da **Filtrele → Durum** kullanın.
1. ✎'ye basıp **Geçerlilik**'e yeni bir süre veya daha büyük bir **Trafik kotası** verin. Ya da aynı kotayı geri vermek için **Trafiği sıfırla**'ya basın.
1. Kaydedin. Süre veya trafik yüzünden kesilmiş müşteri bir tur içinde döner; dosyaları ve bağlantısı değişmediği için bir şey göndermeniz gerekmez.

Çok sayıda için işaretleyip **daha fazla → Süre ekle veya çıkar** veya **Trafik ekle veya çıkar** kullanın.

## Durumlar {#statuses}

| Durum | Anlamı |
|--------|---------|
| **Etkin** | Plan işliyor. |
| **Devre dışı** | Elle kapatılmış. |
| **Veri bitti** | Kota kullanıldı. Panel bir tur içinde müşteriyi kapatır; daha çok trafik, sıfırlama veya yenileme hemen geri getirir. |
| **Süresi dolmuş** | Bitiş tarihi geçti. Panel bir tur içinde kapatır; daha çok süre hemen geri getirir. |

Etkin dışındaki her şeyin dosyaları her sunucudan çıkarılır; hiçbir şey silinmez.

Müşterinin dışından gelen iki durum daha vardır: ilk bağlantıyı bekleyen plan **Beklemede** ve satan bayi kapatılmış, dönemi geçmiş veya trafiği bitmişken **Durduruldu**. Durdurulmuş müşteri, kendi anahtarı açıksa bayisi döndüğünde kendiliğinden döner; bkz. [Bayiler](/tr/panel/operators#switching-one-off).

::: warning Silme geri alınamaz
Müşteriyi silmek dosyalarını, adreslerini ve kullanımını hemen kaldırır. Birini geçici durdurmak için bunun yerine kapatın: açtığınızda dosyaları ve bağlantısı aynen geri gelir.
:::

## Yenilenen planlar {#renewing-plans}

**Yenilenme**'si Günlük, Haftalık veya Aylık olan plan her dönemin başında trafiğini geri alır: müşterinin kullandığı sıfırlanır, trafiği bittiği için kesilen hemen açılır. Kota, bitiş tarihi ve anahtar dokunulmaz; aylık yenilenip üç ayda biten plan iki kez yenilenip biter. Kapatılmış müşterinin kullanımı da yenilenir ve kapalı kalır.

Dönemler son yenilemeden veya trafiğin son sıfırlanmasından sayılır. İlkinden önce, planın başladığından (bekleyen plan için ilk bağlantısından) veya oluşturulduğundan sayılır. Yenileme planın kendi gününü korur: ayın 10'unda satılan plan, o gün panel kapalı olsa bile 10'unda yenilenir ve yenileme o günün bir dakikası içinde uygulanır.

## İlk kullanımda başlatma {#start-on-first-use}

Plan sabit tarih yerine "ilk bağlantıdan itibaren 30 gün" olarak satılabilir. **Beklemede**'yi açıp **Bitiş günü** verin. Müşteri bağlanana kadar durum **Beklemede** yazar ve süre günleri mavi gösterir. İlk bağlantıda geri sayım başlar ve bitiş tarihi belirir.

## Kullanıcılar ve cihazlar {#users-and-devices}

Plan bir **kullanıcı** sayısı içindir, varsayılan bir. Her kullanıcı müşterinin bulunduğu her arayüzde kendi dosyasını alır (tek kişilik planda `Roya.conf`, daha fazlasında `Roya-user-1.conf`, `Roya-user-2.conf`…) ve her dosya **aynı anda tek cihazda** çalışır. İki kullanıcılık plan, bir kotayı ve bitiş tarihini paylaşan iki tek kişilik plandır.

Sınır her sunucuda canlı uygulanır. Panel 2 saniyede bir hangi dosyaların trafik taşıdığına ve nereden geldiğine bakar. Aynı anda iki yerden kullanılan, adresi ileri geri değişen dosya tek cihazını aşmıştır; plandaki kullanıcıdan fazla canlı dosya planı aşmıştır. Her iki durumda en yenisi **iki dakika bekletilir**: WireGuard cihazı kaldırılır ve bekletme bitince kendiliğinden döner; oturum açan tüneldeki oturum sonlandırılır. Wi-Fi'den mobil veriye geçen telefon adresini bir kez değiştirir ve bekletilmez. Her cihazın tek adresten geldiği bir aktarıcı arkasında, aktarıcının her bağlantıya verdiği port ayırır. Günlük `connection limit reached; device held off` yazar; müşteri, dosya ve ne zamana kadar olduğuyla.

## Cihaz dosyaları {#device-files}

Dosya müşteri adıyla adlandırılır: bir dosyası olan için `Hossein.conf` veya `Hossein.ovpn`, birkaç dosya tutanda `Hossein-laptop.conf`; ad hangi yazıyla yazıldıysa. WireGuard uygulaması tünel adını dosyadan alır ve 15 karaktere izin verir; bu yüzden `.conf` adı sığacak şekilde kısaltılır.

## Oturum bilgileri {#sign-ins}

OpenVPN, L2TP/IPsec, IKEv2, OpenConnect ve PPTP anahtar yerine kullanıcı adı ve parolayla oturum açar ve planın her kullanıcısı kendisi olarak girer. API oturum bilgilerini planın kullanıcı sırasıyla `openvpnUsers: [{username, password}, …]` olarak alır; eski `openvpnUsername` / `openvpnPassword` çifti yine 1. kullanıcıyı ayarlar.

## Yeni anahtarlar ve tek başına bağlantı {#new-keys-and-the-link-on-its-own}

Satırdaki **Yeni anahtarlar ve bağlantı** her şeyi değiştirir: her dosyayı ve abonelik bağlantısını. Tek kullanıcının dosyasını tek başına değiştirmek için müşteri formunun Kimlik bilgileri sekmesindeki **Bir kullanıcının anahtarlarını değiştir**'i kullanın. Yalnızca dosyaların nereden çekildiğini değiştirmek için **Abonelik kimliği**'ni değiştirin: eski bağlantı durur, ama sızmış bir dosya anahtarları değiştirilene kadar çalışmayı sürdürür.

API'den: `POST /api/clients/{id}/rotate-keys`, yalnızca adlandırılan dosyaları değiştirmek için `accountIds` ile. Değişen parola o parolayla açılmış oturumu da sonlandırır; değişiklik sonraki yeniden bağlanmada değil şimdi etkili olur.
