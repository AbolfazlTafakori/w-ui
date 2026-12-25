---
description: "Telegram botu ve Bale'deki aynı bot: operatör müşterileri ve sunucuyu sohbetten yönetir, müşteriler kullanımlarını ve bağlantılarını ister, panel bildirim ve yedek gönderir."
---

# Telegram botu {#telegram-bot}

Bu sayfa Telegram botunu ve Bale'deki ikizini anlatır: ikisinin kurulumu, operatör olarak sizin her komutunuz ve düğmeniz, müşterilerin ona ne sorabileceği, gönderdiği bildirimler ve otomatik yedek.

**Bot**, bir mesajlaşma uygulamasında mesajlara yanıt veren otomatik hesaptır. @BotFather ile oluşturursunuz; size **token** verir: panelin o bot adına konuşmasını sağlayan uzun ve gizli bir dize. Token'ı gizli tutun; onu elinde tutan botu yönetir.

Bot iki kitleye hizmet eder: müşterilerle ve sunucuyla sohbetten ilgilenebilen **size** ve ondan kullanımlarını ve bağlantılarını isteyebilen **müşterilerinize**. Ayrıca panelin bildirimlerini, isterseniz yedeklerini de gönderir.

## Kurulum {#setting-it-up}

1. @BotFather ile bir bot oluşturup token'ını kopyalayın.
1. *Ayarlar → Telegram botu*'na gidin. **Telegram botunu etkinleştir**'i açın, token'ı **Telegram tokenı** alanına yapıştırın ve Telegram kullanıcı kimliğinizi **Yönetici sohbet kimliği** alanına yazın. Kimliğinizi bulmak için @userinfobot'a sorun ya da botunuz çalışınca ona `/id` gönderin. Birden çok yönetici için kimlikleri virgülle ayırın.
1. **Kaydet**'e basın. Bot yeniden başlatma olmadan 15 saniye içinde başlar. **Test mesajı gönder** size ulaştığını kanıtlar.

api.telegram.org engelliyse **Telegram API sunucusu** alanına onu aktaran bir sunucu girin ya da *Ayarlar → Genel → Panel giden bağlantısı* ile panelin kendi trafiğini çalışan bir atlama üzerinden gönderin.

::: tip Token saklanır, tekrar gösterilmez
Token'ı kaydettiğinizde alan onu artık göstermez: *Yapılandırıldı; mevcut tokenı korumak için boş bırakın.* yazar. Mevcut olanı korumak için boş bırakın ya da değiştirmek için yeni token yazın.
:::

::: warning Bot yanıt vermiyorsa
Üç şeyi kontrol edin: **Telegram botunu etkinleştir** açık mı, token doğru mu ve sayısal kimliğiniz **Yönetici sohbet kimliği** alanında mı (birden çok kimlik virgülle ayrılır). Botun size ulaştığını kanıtlamak için **Test mesajı gönder**'e basın; test Telegram'ın engellendiği yerde başarısız oluyorsa **Telegram API sunucusu** veya **Panel giden bağlantısı** ayarlayın. Bot kaydedilen değişikliği yeniden başlatma olmadan 15 saniye içinde alır.
:::

## Operatör için {#for-the-operator}

**Komutlar:**

| Komut | Ne yapar |
|---------|--------------|
| `/start`, `/help` | Menü ve botun yapabildikleri. |
| `/status` | Botun ayakta olup olmadığını söyler. |
| `/id` | Telegram kullanıcı kimliğiniz. |
| `/usage <name>` | Bir müşterinin kartı. |
| `/inbound <name>` | Bir arayüz: protokolü ve portu, üzerinde kaç müşteri olduğu ve kaçının çevrimiçi olduğu, yukarı ve aşağı trafiği. |
| `/restart` | Her tüneli yeniden açar. |
| `/clearall` | Onaydan sonra her müşterinin trafiğini sıfırlar. |

**Menü:** 📊 Sorted traffic report (sıralı trafik raporu) · 🖥 Server usage (sunucu kullanımı) · ♻️ Reset all traffic (tüm trafiği sıfırla, önce sorar) · 💾 DB backup (arşiv, dosya olarak) · 🚫 Sign-in failures (başarısız girişler) · 📥 Interfaces (arayüzler) · ⏳ Running out (bitmek üzere olanlar) · 📖 Commands (komutlar) · 🟢 Online (çevrimiçi) · 👥 All customers (tüm müşteriler) · ➕ Add customer (müşteri ekle) · 🔗 Subscription / 📄 Config files / 🔲 QR codes.

**➕ Add customer** bir ad sorar ve müşteriyi hemen, etkin her arayüzde, *Ayarlar* altındaki varsayılanlardan kota, süre ve kullanıcılarla oluşturur; sonra kartını gösterir.

**🔗 Subscription**, **📄 Config files** ve **🔲 QR codes** bir müşterinin adını sorup o müşterinin bağlantısını, dosyalarını veya QR kodlarını gönderir.

**Müşteri kartı** planını ve kullanımını düğmelerle gösterir: 🔄 Refresh · 📋 Device log · ♻️ Reset traffic · 📶 Traffic limit · 📅 Expiry · 📱 Users · 👤 Telegram id · 🔁 Enable / disable · ve bağlantıları. Sayılar yaygın değerlerden oluşan bir sıradan seçilir ya da ✏️ Custom ile yazılır: GB olarak trafik sınırı 0, 5, 10, 20, 30, 50, 100, 200, 500 veya 1000 (0 sınırsız); bugünden itibaren gün olarak süre 0, 7, 10, 14, 20, 30, 60, 90, 180 veya 365 (0 hiç dolmaz); kullanıcı sayısı 1, 2, 3, 4, 5, 6, 8 veya 10. Değişiklikler panelinkiyle aynı denetimlerden geçer.

## Müşteriler için {#for-customers}

Planında **Telegram kimliği** ayarlanmış bir müşteri (*Müşteriler → ✎ → Telegram kimliği*) botu kendisi kullanabilir. Menüsünde 📊 My usage (kullanımım), 📖 Commands, 🔗 Subscription, 📄 Config files ve 🔲 QR codes vardır. 📊 My usage kullanılanı ve kalanı ve planın ne zaman bittiğini gösterir. 🔗 Subscription, 📄 Config files ve 🔲 QR codes bağlantı ve dosyalarını gönderir. `/usage <name>`, My usage ile aynı işi yapar. Başka herkes kibar bir ret alır. Müşteri kimliğini `/id` ile öğrenebilir.

## Bildirimler {#notices}

*Ayarlar → Telegram botu → Bildirimler*, yönetici sohbetlerine hangi olayların ulaşacağını ve periyodik raporun ne sıklıkla gönderileceğini seçer. Olaylar kotası veya süresi bitmekte ya da bitmiş müşterileri; paylaşılan bir kimlik bilgisini; bir giden bağlantının veya düğümün kapanmasını veya geri gelmesini; panelin başlamasını veya bozulmasını; alınan bir yedeği; yüksek CPU veya belleği; ve girişleri kapsar. Tam liste [Ayarlar](/tr/panel/settings#notifications-1) sayfasındadır. Aynı bildirimler [e-posta](/tr/panel/settings#email) ile de gidebilir.

## Otomatik yedek {#automatic-backup}

*Ayarlar → Telegram botu → Yedek*'e gidin, **Otomatik yedek**'i açın ve **Ne zaman gönderilsin**'i seçin: her gün bir saatte, her hafta bir gün ve saatte, birkaç saatte bir veya bir crontab satırı. O anda bot yedek arşivini yönetici sohbetlerine dosya olarak, panel sürümü, sunucu adı, alındığı zaman ve boyutuyla gönderir. *Yedekleme ve geri yükleme*'nin ürettiği arşivin aynısıdır ve aynı şekilde, Genel bakış → **Yedekleme ve geri yükleme**'den geri yüklenir. Yedek parolası ayarlıysa arşiv onunla şifrelenir.

- Saatler *Ayarlar → Genel → Tarih ve saat* altında ayarlanan panel saat dilimindedir; ayarlı değilse sunucununki kullanılır.
- Zamanlama yeniden başlatma veya güncellemeden sağ çıkar: *6 saatte bir*, panel kaç kez yeniden başlarsa başlasın 6 saatte birdir. Panel kapalıyken zamanı gelen yedek, panel döner dönmez bir kez gönderilir.
- Açmak veya başka bir zaman seçmek sayımı o andan başlatır. Hemen bir şey gönderilmez.
- Alınamayan veya Telegram'ın bir bottan kabul ettiği 50 MB'tan büyük olan yedek her dakika yeniden denenmez. Sohbete nedeni bildirilir ve sonraki yedek bir sonraki zamanda gider.
- Her biri veritabanının tamamı olduğu için yedekler 10 dakikadan sık gönderilmez.
- Arşivler ayrıca sunucuda diğerleriyle birlikte, *Ayarlar → Yedekler → Sakla* sayısına kadar tutulur.

## Bale botu {#the-bale-bot}

Bale, bot API'si küçük farklarla Telegram'ınkiyle aynı olan İran mesajlaşma uygulamasıdır. Panel aynı botu orada, Telegram botunun yanında çalıştırır: yöneticiler için aynı menü, komutlar ve müşteri kartı, müşteriler için aynı yanıtlar, aynı bildirimler, periyodik rapor ve otomatik yedek. Birini ya da ikisini kullanın.

1. Bale'de @BotFather'ı açın, bir bot oluşturup token'ını kopyalayın.
1. *Ayarlar → Bale botu*'na gidin. **Bale botunu etkinleştir**'i açın, token'ı **Bale tokenı** alanına yapıştırın ve Bale kullanıcı kimliğinizi **Yönetici sohbet kimliği** alanına yazın. Kimliğinizi öğrenmek için botunuz çalışınca `/id` gönderin. Birden çok yönetici için kimlikleri virgülle ayırın.
1. **Kaydet**'e, sonra **Test mesajı gönder**'e basın. Bot yeniden başlatma olmadan 15 saniye içinde başlar.

Kendine özgü olanlar:

- **Ayarları.** Token'ı, yönetici sohbetleri, dili, hangi olayları bildirdiği, rapor zamanı ve otomatik yedeği Telegram'ınkinden ayrı, kendi sekmesinde ayarlanır. CPU, bellek ve giden bağlantı olaylarının eşikleri panelindir ve ortaktır.
- **Müşterileri.** Müşteri Bale botunu planındaki **Bale kimliği** (*Müşteriler → ✎ → Bale kimliği*) ile kullanır; Telegram kimliğinden ayrıdır. Botun 👤 düğmesi Bale kimliğini ayarlar.
- **Mesajları.** Bale'de HTML biçimlendirmesi yoktur; bot Bale'nin kendi Markdown'ını yazar, içerik aynıdır.
- **Otomatik yedeği** kendi zamanlamasıyla gider. 50 MB sınırı Telegram'ınkiyle aynıdır.

Bale'ye İran içinden aktarma olmadan ulaşılır; bu da onu Telegram'ın filtrelendiği yerde güvenilecek bot yapar.
