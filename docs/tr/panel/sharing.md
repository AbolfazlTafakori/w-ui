---
description: "Üç veya daha çok yerden aynı anda kullanılan müşteri dosyaları; bir yapılandırmanın başkasına verildiğinin işareti. Kararı siz verin diye raporlanır, kendi başına asla işlem yapılmaz."
---

# Paylaşım {#sharing}

Bu sayfa **Paylaşım**'ı anlatır: aynı anda birkaç yerden kullanılan müşteri dosyalarının raporu, her sekme ve sütunun gösterdiği, işaretlenen dosyada ne yapılacağı, tutulan geçmiş ve bir aktarıcı arkasında nasıl çalıştığı.

**Genel adres** (IP adresi), internetin bir cihazın bağlandığı yer olarak gördüğü adrestir: evinizdeki yönlendiricinin veya mobil operatörünüzün. Dosya **paylaşmak**, bir müşterinin yapılandırmasını, planı ödemeden kullanan başka insanlara vermek demektir.

Bu sayfa **on dakika içinde üç veya daha fazla genel adresten** kullanılan dosyaları listeler; bir yapılandırmanın başkalarına kopyalandığının işareti. Bir rapordur, buradaki hiçbir şey kimseyi koparmaz. Adreslere bakıp karar verin.

İki sekmesi vardır: **Şimdi** (şu anda doğru olan) ve **Geçmiş** (her yaşanan).

Neden üç? İki normaldir. Wi-Fi ile mobil veri arasında geçen telefon adresini kendiliğinden değiştirir ve bir mobil operatör ilgisiz müşterileri tek adresin arkasına koyabilir. On dakika içinde üç farklı yer nadiren masumdur.

Bu, dosyayı aynı anda tek cihazda tutup saniyeler içinde kendi başına işlem yapan canlı [kullanıcı sınırından](/tr/panel/clients#users-and-devices) ayrıdır. Bu sayfa daha uzun bir pencerede o sınırdan kaçanları, sizin takip etmeniz için yakalar.

::: info
Hysteria2, TUIC, AnyTLS ve ShadowTLS yalnızca bayt bildirir, kaynak adresi yoktur; bu yüzden cihazları denetlenmez. Bkz. [Proxy protokolleri](/tr/panel/proxies#metering-and-limits).
:::

## Özet kartı {#the-summary-card}

| Sayı | Ne olduğu |
|--------|------------|
| **İşaretlenen cihazlar** | Listedeki dosyalar. |
| **İlgili müşteriler** | O dosyaların ait olduğu müşteriler. |
| **Görülen adresler** | İşaretlenen dosyaların kullanıldığı tüm adresler. |

## Şimdi {#now}

**Yenile** raporu yeniden okur. **Ara** bir müşteri, dosya adı veya adresle eşleşir. Tablonun üstünde *İşlem yapmadan önce bunu okuyun*, bunun kanıt değil gösterge olduğunu tekrar eder.

| Sütun | Ne gösterir |
|--------|---------------|
| **Menü** | 👁 **Aç**: müşterinin kendi sayfası; dosyaları orada değiştirilebilir veya silinebilir. |
| **Müşteri** | Dosyanın sahibi. Sıralanabilir. |
| **Cihaz** | Dosyalarından hangisi. Sıralanabilir. |
| **Görüldüğü yerler** | Pencerede kullanıldığı her genel adres. Sayıya göre sıralanabilir. |
| **Başlangıç** | Bu paylaşım dizisinin ne zaman başladığı. Sıralanabilir. |

Şüpheli bir şey yoksa sayfa, incelenecek bir şey olmadığını ve on dakika içinde hiçbir kimlik bilgisinin üç veya daha fazla yerden görülmediğini söyler.

## İşaretlenen dosyada ne yapılır {#what-to-do-about-a-flagged-file}

Adım adım:

1. Müşteri sayfasına gitmek için satırdaki 👁 **Aç**'a basın.
1. **Görüldüğü yerler**'e bakın. Aynı anda üç farklı ülke veya operatörden adres güçlü bir işarettir; tek operatörden iki adres değildir.
1. Aşağıdaki adımlardan birini seçin.

- Müşteriye sorun. Seyahat eden veya iki ağda iki telefon kullanan biri açıklayabilir.
- O tek dosyayı müşteri sayfasında veya müşteri formundaki **Bir kullanıcının anahtarlarını değiştir** ile değiştirin. Yalnızca o dosya çalışmayı bırakır ve müşteri yenisini bağlantısından alır.
- Bağlantının kendisi aktarıldıysa müşteri satırındaki **Yeni anahtarlar ve bağlantı** her dosyayı ve bağlantıyı birden değiştirir.
- Müşterinin **Kullanıcılar** sayısını düşürün veya kapatın.

[Telegram botu](/tr/panel/telegram) ve [e-posta bildirimleri](/tr/panel/settings), bir dosya listeye ilk girdiğinde *Paylaşılan kimlik bilgisi* olayıyla bir mesaj gönderir: bir kez, orada kaldığı her dakika değil.

## Geçmiş {#history}

Bir dosya fazladan yerleri sustuktan on dakika sonra **Şimdi**'den çıkar ve **Geçmiş** onu tutar. Listede olmuş her dosya ve planındaki kullanıcıyı aştığı için [bekletilen](/tr/panel/clients#users-and-devices) her cihaz, listeden çıktıktan ve müşteri silindikten sonra da burada kalır; böylece bunu kimin yapmayı sürdürdüğünü görebilirsiniz.

| Sütun | Ne gösterir |
|--------|---------------|
| **Ne** | Listede olduğunda *Birden çok yer*, planını aşıp iki dakika kesildiğinde *Bekletildi*. *günlükten*, sunucu günlüğünden geri okunanı işaretler; aşağıya bakın. |
| **Müşteri** | Dosyanın sahibi; müşteri sonradan silindiyse *silindi* işaretli. Ad olduğu gibi kalır. |
| **Cihaz** | Dosyalarından hangisi. |
| **Görüldüğü yerler** | Sürerken kullanıldığı her adres. |
| **Ayrıntı** | Bekletmede: planın kullanıcıları ve bekleten sunucu. |
| **Ne zaman** | Ne zamandan ne zamana. Süren tek olay tek satırdır; yarım saatten sonra aynı dosya yeniden görülürse yeni satır. |

Özet kartı kayıt sayısını, içindeki müşterileri ve kaçının bekletme olduğunu gösterir. Kayıtlar 400 gün tutulur.

### Geçmiş tutulmadan önceki zaman {#the-time-before-history-was-kept}

Bundan önceki sürümler geçmiş tutmuyordu, ama bekletilen her cihazı ve her bağlanan cihazı ve nereden olduğunu günlüğe yazıyordu. Bu sürüm ilk başladığında o günlüğü geri okur: bekletmeleri günlüğe yazıldığı gibi ve on dakika içinde üç veya daha fazla yerden bağlanan dosyaları (bu sayfanın kendi kuralı). Yerleri hiç kopmadan sırayla değişen dosya yalnızca tek bağlantı yazmıştır; bu yüzden bu, sayfanın bulacağından azını bulur; ama bulduğunu gerçekten görmüştür. O satırlar *günlükten* diye işaretlidir.

Günlüğü okumak panel kullanıcısının sistem günlüğünü okuma iznine ihtiyaç duyar; varsayılan olarak yoktur. İzin yoksa **Geçmiş** bunu söyler ve izin veren komutu verir. Komutu çalıştırıp **Günlüğü yeniden oku**'ya basın. Yeniden okumak bir kaydı asla iki kez eklemez.

Eski günlüğü adım adım okuma:

1. **Geçmiş**'i açın. Panel günlüğü okuyamadıysa bunu söyler ve izin veren komutu aynen gösterir.
1. O komutu sunucuda çalıştırıp **Günlüğü yeniden oku**'ya basın.
1. Sayfa bulduğunu bildirir: *N records were read back …*, ya da günlükte hiçbir şey olmadığını, sistem günlüğü hiç olmayan yerde ise okunacak bir şey olmadığını.

::: tip Atlayabilirsiniz
Eski günlüğü okumak isteğe bağlıdır. Yalnızca bu sürümden önce olanı geriye doldurur; bundan sonraki her şey hiçbir ayar olmadan yaşandıkça kaydedilir.
:::

## Aktarıcı arkasında {#behind-a-relay}

Burada hiçbir şey trafiğin sunucuya nasıl ulaştığına bağlı değildir: doğrudan, başka makinedeki bir ileticiden, tünel uç noktasından, yük dengeleyiciden veya sunucunun kendisindeki bir aktarıcıdan. Aynı anda beş veya daha fazla farklı müşteri taşıyan adres aktarıcı sayılır ve aktarıcının her bağlantıya verdiği port bağlantılarını ayırmak için kullanılır; rapor yine ayrı cihazları görür. Tek yönlendirici arkasındaki ev halkı beş değil iki üç müşteridir ve eskisi gibi tek adres sayılır. Ayarlanacak bir şey yoktur.

## Yönetici için {#for-an-admin}

**Paylaşım** sayfası verilen yönetici yalnızca kendi müşterilerini ve bayilerinin müşterilerini görür ve her yeri ağa göre görür, adresin tamamını asla.

Adresler bir örüntü görülebilsin diye kullanım bittikten sonra 30 gün tutulur. Geçmiş 400 gün tutulur.
