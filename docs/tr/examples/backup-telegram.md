---
description: "Her zamanlanmış yedek şifrelenmiş olarak Telegram'ınıza gelsin; ölen bir sunucu kayıp değil, yalnızca bir aksaklık olsun."
---

# Telegram'a yedek alma {#backups-to-telegram}

Bu rehber, panelin Telegram botunun size zamanlanmış olarak yedek göndermesini sağlar; böylece her müşterinin ve anahtarın bir kopyası her zaman sunucunun dışında durur. Sunucu ölürse sohbetten geri yüklersiniz.

**Telegram botu**, bir programın yönettiği hesaptır. Telegram'ın **@BotFather** botuyla oluşturursunuz; size botun **token**'ını (botun parolası) verir. **Sohbet kimliğiniz** (chat id), kendi Telegram hesabınızı tanımlayan sayıdır.

## Adımlar {#steps}

1. **Bot oluşturun.** Telegram'da **@BotFather**'ı açın, `/newbot` gönderin, bir ad ve `bot` ile biten bir kullanıcı adı seçin. Verdiği token'ı kopyalayın (`123456789:AA…` biçimindedir).
2. **Sohbet kimliğinizi bulun.** **@userinfobot**'a herhangi bir mesaj gönderin; kimliğinizi (bir sayı) yanıtlar.
3. **Botunuzu başlatın.** Yeni botunuzu Telegram'da açıp **Start**'a basın; böylece size mesaj atma izni olur.
4. **Panele bağlayın.** **Ayarlar → Telegram botu**: **Telegram botunu etkinleştir**'i açın, token'ı yapıştırın, kimliğinizi **Yönetici sohbet kimliği** alanına girin ve **Kaydet**. Bot on beş saniye içinde başlar; **Test mesajı gönder**'e basıp geldiğini kontrol edin.
5. **Arşivleri şifreleyin.** **Ayarlar → Yedekler → Yedek parolası**: en az 10 karakter, sonra **Kaydet**. Parolayı başka bir yere de yazın.
6. **Yedeği zamanlayın.** **Ayarlar → Telegram botu → Yedek**: **Otomatik yedek**'i açın ve **Ne zaman gönderilsin**'i ayarlayın (birkaç saatte bir, her gün belirli bir saatte veya her hafta belirli bir günde; panelin saat diliminde). Çoğu durumda sakin bir saatte günlük uygundur. **Kaydet**.

## Çalıştığını kontrol edin {#check-it-worked}

Bot menüsünde **💾 DB backup**'a basın: arşiv hemen sohbete gelir; şifreliyse adı `….tar.gz.enc` olur. Panel kapalıyken zamanı gelen yedek, panel açılır açılmaz gönderilir.

## Sohbetten geri yükleme {#restoring-from-the-chat}

Arşivi Telegram'dan indirin, sonra [Yedekleme ve geri yükleme](/tr/operations/backup-restore#restoring) sayfasını izleyin: **Genel bakış → Yedekleme ve geri yükleme → Dosya seç**, ya da sunucuda `w-ui backup` → **2. Restore from a backup**. Yeni bir sunucuda önce aynı yedek parolasını ayarlayın.

::: warning Uyarı
Arşiv her müşterinin kimlik bilgilerini içerir. Sohbeti yalnızca kendinize saklayın ve yedek parolasını ayarlayın: ayarlayana kadar panelin güvenlik uyarıları ve sohbetteki her arşivin açıklaması, arşivlerin şifreli olmadığını söyler.
:::

Ayrıntılar: [Telegram botu](/tr/panel/telegram#automatic-backup).
