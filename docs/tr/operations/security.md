---
description: "Panelin kendini korumak için yaptıkları, sırlarının nerede tutulduğu ve üstüne geçmeniz gereken kısa kontrol listesi: güvenlik duvarı, iki adımlı doğrulama, makine dışında şifreli yedekler."
---

# Güvenlik {#security}

Bu sayfa W-UI'nin kendini ve müşterilerinizi korumak için zaten yaptıklarını, sırlarının nerede durup nasıl korunduğunu ve kendinizin atması gereken adımları anlatır. Yalnızca bir bölüm okuyacaksanız [kontrol listesini](#what-you-should-do) okuyun.

## Panelin sizin için yaptıkları {#what-the-panel-does-for-you}

- **Varsayılan olarak HTTPS.** Kurulum betiği alan adınız veya sunucunun kendi adresi için sertifika alır ve gözetimsiz yeniler.
- **Bulunacak bir şey yok.** Rastgele port ve rastgele URL yolu. Dışındaki her yol, giriş sayfası dahil, 404 yanıtlar.
- **Tahmin edilecek bir şey yok.** Üretilen yönetici parolası; `admin` / `admin` yoktur.
- Adres ve hesap başına **giriş sınırlama** ve art arda hatalardan sonra adresi engelleyen fail2ban jail'i (`w-ui` → **22. Connection limit**). Yalnızca panel girişini izler; müşteri tünelleri ve SSH'niz dokunulmaz. `WUI_ENABLE_FAIL2BAN=false` olmadıkça betik kurar.
- **İki adımlı doğrulama** (TOTP: Google Authenticator gibi bir uygulamadan altı haneli kod); yalnızca parola doğruysa sorulur, hangi hesapların kullandığını asla belli etmez.
- **Katı bir Content-Security-Policy**, istek başına nonce ile; enjekte edilen betikler çalışmaz.
- **Oturum bilgileri müşteri sayfasının dışında.** L2TP, PPTP, IKEv2 ve OpenConnect oturum bilgileri maskeli gösterilir ve her biri tıklamayla, yalnızca sayfanın çektiği, sayılan ve günlüğe yazılan şekilde kopyalanır. Bağlantının ham metni, indirmesi ve arşivi de maskeyi taşır. Neyi durdurduğu ve hiçbir sayfanın yapamadığı için bkz. [Abonelik sayfası](/tr/panel/subscription#sign-ins-are-masked).
- **Ayrıcalıksız servis hesabı.** Panel `ProtectSystem=strict` altında tek yazılabilir dizinle, yalnızca `CAP_NET_ADMIN` ve `CAP_NET_BIND_SERVICE` ile `wui` olarak çalışır.
- **Sırlar yerinde kalır.** Parolalar bcrypt özetidir. API tokenları özet olarak saklanır ve bir kez gösterilir. Arayüz ve cihaz özel anahtarları panelin gösterim için ürettiği hiçbir şeyde görünmez, yalnızca müşterinin kendi dosyasındadır.
- **TLS 1.2 altı** sunulmaz.
- **Sertifika bitmeden bir uyarı.** Ayarlar'ın üstündeki güvenlik uyarıları panelin veya abonelik servisinin sertifikasına iki haftadan az kaldığında söyler, geçince daha yüksek sesle söyler. Yenileme yine acme.sh'ın işidir; bu, süre dolumunu müşteriden duymamanızı sağlar.
- **Proxy motorları root servis olarak çalışır.** xray, sing-box ve MASQUE sunucusu, panelin yazdığını kullanmadan önce denetleyen root ajanlarca başlatılır. Xray ham geçersiz kılma xray yapılandırmasına yazıldığı gibi girer.
- **İmzalı sürümler.** Projenin açık anahtarıyla derlenen panel imzası uyuşmayan güncellemeyi reddeder.

## Sırlar nerede {#where-the-secrets-are}

Her müşterinin anahtarları, her yöneticinin parola özeti ve ikinci faktörü ve düğüm olarak kullanılan panellerin kimlik bilgileri veritabanındadır. Onları koruyanlar:

- **Sunucuda** veritabanı `/var/lib/wui/wui.db`'dir, yalnızca panelin kullanıcısı okuyabilir: o kullanıcının sahip olduğu `0750` dizinde `0600`. 3.0'dan beri panel başlarken dosyayı özel yapar, çünkü eski sürümler herkese okunur bırakıyordu.
- **Yedekte** arşiv, yedek parolası ayarlıysa onunla şifrelenir ([Yedekleme ve geri yükleme](/tr/operations/backup-restore#encryption)). Oturumların imzalandığı anahtar asla yedekte olmaz; yedek panele giriş için kullanılamaz.
- **Sütun sütun değil.** İkinci faktörü ve düğüm kimlik bilgilerini veritabanı içinde yedekte tutulmayan anahtarla şifrelemek, başka sunucuda geri yüklemeden sonra okunamaz yapar ve sahip kendi paneline giremezdi. Dosya izinleri ve yedeğin şifrelenmesi o sırları bu arıza olmadan korur.
- **Kurulum sonucu.** `/etc/wui/install-result.env` (mod 600, yalnızca root) ilk yönetici parolasını ve bir API tokenını tutar.

## Sizin yapmanız gerekenler {#what-you-should-do}

Kurulumdan sonra bir kez üzerinden geçin:

1. **Güvenlik duvarı.** Yalnızca SSH, panel portu, tünel portları ve yenileme için 80'e izin verin. Bkz. [Portlar ve güvenlik duvarı](/tr/operations/ports-firewall).
2. **İki adımlı doğrulama.** Her yönetici için **Ayarlar → Kimlik doğrulama** altında açın. Parola, saldırgan ile her müşterinin yapılandırması arasındaki diğer tek şeydir.
3. **Üretilen parolayı değiştirin**, bir yerde paylaşıldı veya yapıştırıldıysa, ya da `w-ui` → **7. Reset username and password** ile sıfırlayın.
4. **Yedek parolası.** **Ayarlar → Yedekler** altında ayarlayın ve başka yere yazın.
5. **Makine dışında yedek.** Telegram'a gönderin ([Telegram'a yedek alma](/tr/examples/backup-telegram)) ya da `/var/backups/wui`'yi başka yere kopyalayın.
6. **Kurulum sonucu.** `/etc/wui/install-result.env`'i bir kez okuyun, gerekeni parola yöneticisine koyun, sonra silin: `rm /etc/wui/install-result.env`.
7. **SSH.** SSH için parola yerine anahtar kullanın.

## Güvenlik açığı bildirme {#reporting-a-vulnerability}

[SECURITY.md](https://github.com/AbolfazlTafakori/w-ui/blob/main/SECURITY.md)'ye bakın. Güvenlik sorunu için lütfen herkese açık issue açmayın.
