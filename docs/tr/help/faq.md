---
description: "W-UI hakkında sık sorulan sorular: ne olduğu, maliyeti, neyde çalıştığı, protokoller, müşteriler ve sınırlar, bayiler, düğümler, güncellemeler, yedekler ve 3x-ui, Pasarguard ve Marzban ile karşılaştırması."
---

# SSS {#faq}

İnsanların en çok sorduğu sorulara kısa, sade yanıtlar, konuya göre gruplu. Her yanıt ayrıntılı sayfaya bağlanır. Sorunuz bozuk bir şey hakkındaysa [Sorun giderme](/tr/help/troubleshooting)'ye gidin.

## Temeller {#the-basics}

### W-UI nedir? {#what-is-w-ui}

Kendi Linux sunucunuzdan VPN erişimi satmak için bir web denetim paneli. Tüneller (müşterilerin kullandığı şifreli bağlantılar) ve müşteriler oluşturur, her müşteriye trafik kotası ve süre verir ve bir bağlantı teslim edersiniz. Bkz. [W-UI nedir](/tr/).

### W-UI ücretsiz ve açık kaynak mı? {#is-w-ui-free-and-open-source}

Evet, [AGPL-3.0](https://github.com/AbolfazlTafakori/w-ui/blob/main/LICENSE) altında. Kullanabilir, değiştirebilir ve üzerinden erişim satabilirsiniz. Değiştirilmiş bir sürümü başkalarına servis olarak çalıştırırsanız onlara kaynağını sunmanız gerekir.

### Linux bilmem gerekiyor mu? {#do-i-need-to-know-linux}

Yalnızca SSH ile bağlanıp bir komut yapıştıracak kadar. Kurulum tek komuttur; sonrasında tarayıcıda çalışırsınız. Sunucudaki `w-ui` menüsü gerisini numarayla yapar (yeniden başlatma, günlükler, sertifika, güvenlik duvarı).

### Neyde çalışır? {#what-does-it-run-on}

x86-64 (amd64) ve arm64'te Ubuntu 22.04, 24.04 ve 26.04, Debian 12 ve 13, AlmaLinux 9, Rocky Linux 9 ve Fedora 41. Her biri CI'da sıfırdan kurulur. Başlamak için küçük bir VPS yeter.

### Alan adı gerekiyor mu? {#do-i-need-a-domain}

Hayır. Alan adı olmadan kurulum betiği sunucunun kendi IP adresi için Let's Encrypt sertifikası alır ve otomatik yeniler. Alan adı dağıtması kolaydır ve başka sunucuya taşınmaya dayanır ama zorunlu değildir. Bkz. [Sertifikalar](/tr/guide/certificates).

### Hangi veritabanını kullanır? {#which-database-does-it-use}

Varsayılan SQLite: `/var/lib/wui` altında kurulum istemeyen tek dosya. PostgreSQL kurulumda sunulur ve sonradan `w-ui` → 25 ile ona geçilebilir. İkisi de aynı veriyi tutar.

### Panel hangi dilleri konuşur? {#which-languages-does-the-panel-speak}

İngilizce, Farsça, Çince, Rusça ve Türkçe. Her operatör kendisininkini seçer; müşterilerin abonelik sayfaları müşterinin dilinde konuşur. Telegram ve Bale botları, **Ayarlar**'da seçildiği gibi İngilizce veya Farsça konuşur.

## Protokoller ve uygulamalar {#protocols-and-apps}

### Hangi protokolleri sunar? {#which-protocols-does-it-serve}

WireGuard, AmneziaWG (filtrelemeye karşı gizlemeli WireGuard), OpenVPN, OpenConnect (Cisco AnyConnect protokolü), IKEv2, L2TP/IPsec ve PPTP, ve proxy protokolleri VLESS, VMess, Trojan, Shadowsocks, Hysteria2, TUIC, AnyTLS, ShadowTLS ve MASQUE. Çoğundan bir sunucuda her biri kendi portunda birkaç tünel çalıştırabilirsiniz; L2TP, PPTP ve IKEv2 sunucu başına birer tanedir. Bkz. [Arayüzler](/tr/panel/interfaces) ve [Proxy protokolleri](/tr/panel/proxies).

### Hangisini kullanmalıyım? {#which-one-should-i-use}

WireGuard engellenmediği yerde en hızlı ve basittir. Engellendiği yerde önce AmneziaWG, sonra OpenConnect veya TCP 443 üzerinde OpenVPN deneyin. IKEv2 ve L2TP/IPsec çoğu cihazda uygulama istemez. PPTP eskidir ve zayıf şifrelidir; yalnızca başka bir şeyi desteklemeyen cihazlar için kullanın.

### Gizli taşıma yöntemleri nedir? {#what-are-stealth-transports}

WireGuard tünelini başka bir şeye benzeyen trafiğin içinde taşımanın yedi yolu (veil, anchor, mirror, drift, relay, mold, bare), WireGuard'ı engelleyen ağlar için. W-UI uygulamasıyla çalışır; düz WireGuard dosyaları yanlarında çalışmaya devam eder. Bkz. [Gizli taşıma yöntemleri](/tr/reference/stealth).

### VLESS, VMess, Trojan veya REALITY sunar mı? {#does-it-serve-vless-vmess-trojan-or-reality}

Evet. Arayüz eklerken **Xray** seçin; bkz. [Proxy protokolleri](/tr/panel/proxies). 3x-ui veya Pasarguard paneli de [düğüm](/tr/panel/nodes) olarak eklenebilir ve girişleri burada görünür.

### Hangi istemci uygulamaları çalışır? {#which-client-apps-work}

- Android ve Windows için [W-UI uygulaması](https://github.com/AbolfazlTafakori/w-ui-app/releases/latest): abonelik bağlantısını bir kez ekleyin, her protokolü ve gizli taşıma yöntemini taşır.
- WireGuard uygulaması ve AmneziaWG tünelleri için AmneziaWG veya AmneziaVPN uygulaması.
- OpenVPN için OpenVPN Connect; OpenConnect için Cisco Secure Client veya bir OpenConnect istemcisi.
- IKEv2, L2TP/IPsec ve PPTP için Android, iPhone, Mac, Windows ve çoğu yönlendiricide yerleşik VPN.
- [Proxy protokolleri](/tr/panel/proxies#links-and-apps) için v2rayNG, v2rayN, Hiddify, NekoBox veya Streisand.

Bkz. [İstemci uygulamaları](/tr/guide/client-apps).

## Müşteriler ve sınırlar {#customers-and-limits}

### Nasıl müşteri eklerim? {#how-do-i-add-a-customer}

**Müşteriler**'de ekle düğmesine basın, bir ad verin, tünelleri işaretleyin, trafik kotasını ve günleri ayarlayıp kaydedin. Abonelik bağlantısını veya dosyaları teslim edin. **Toplu ekle** ön ek ve adetten bir seferde birçoğunu oluşturur. Bkz. [İlk tünel, ilk müşteri](/tr/guide/first-steps).

### Abonelik bağlantısı nedir? {#what-is-a-subscription-link}

Müşteri başına özel tek adres. Tarayıcıda kullanımı, kalan veriyi, süreyi ve cihazı için kurulum adımlarıyla her yapılandırmayı gösteren bir sayfa açar. Uygulamada her şeyi içe aktarır ve güncel tutar. Bkz. [Abonelik sayfası](/tr/panel/subscription).

### Veri sınırları ne kadar kesin? {#how-exact-are-the-data-limits}

Tek pakete kadar kesin. Kota çekirdekte bir `nftables` kota nesnesidir; onu aşan paket hat hızı ne olursa olsun orada düşürülür. Sayaç yoklayan paneller iki okuma arasında indirileni kadar aşar. Bkz. [Sınırlar nasıl uygulanır](/tr/reference/how-it-works).

### Müşterinin hakkı bitince ne olur? {#what-happens-when-a-customer-runs-out}

Durumu **Veri bitti** (veya süre dolunca **Süresi dolmuş**) olur ve cihazları tünellerden çıkarılır. Trafik veya süre eklerseniz saniyeler içinde döner; dosyaları ve bağlantısı aynı kalır.

### Plandaki "Kullanıcılar" ne demek? {#what-does-users-on-a-plan-mean}

Aynı anda kaç cihazın bağlı olabileceği, 0 (sınırsız) ile 50 arası. Sınırı aşan cihaz iki dakika bekletilir. Müşteri en fazla 64 cihaz dosyası tutabilir.

### Süre müşteri ilk bağlandığında başlayabilir mi? {#can-the-time-start-when-the-customer-first-connects}

Evet. **İlk bağlandığında başlat**'ı açın: plan müşteri ilk bağlanana kadar kullanılmadan bekler, sonra plan süresi boyunca işler. Pazartesi verilen dosya posta kutusunda beklerken ayını yakmaz.

### Kullanım her ay sıfırlanabilir mi? {#can-usage-reset-every-month}

Evet. Müşterinin sıfırlama döngüsü yok, günlük, haftalık veya aylık olabilir.

### Hızı sınırlayabilir miyim? {#can-i-limit-speed}

Evet, müşteri başına. Hız sınırları çekirdeğin HTB zamanlayıcısını ister; stok dağıtım çekirdeklerinde vardır.

### Müşteriler hesaplarını kendileri görebilir mi? {#can-customers-check-their-own-account}

Evet, abonelik sayfalarında ve kimlikleri planlarındaysa Telegram veya Bale botuyla. Bkz. [Telegram botu](/tr/panel/telegram).

## İş yürütme {#running-a-business}

### Başkaları panelimden satış yapabilir mi? {#can-other-people-sell-from-my-panel}

Evet. Bir sahip, istediğiniz kadar yönetici ve bayi vardır. Bayi sizin belirlediğiniz müşteri, trafik ve süre tavanı içinde satar ve yalnızca kendi müşterilerini görür. Yöneticiler tavan içinde kendi bayilerini oluşturabilir. Bkz. [Bayiler](/tr/panel/operators).

### Tek panel birkaç sunucuyu yönetebilir mi? {#can-one-panel-manage-several-servers}

Evet. Diğer W-UI sunucuları ile 3x-ui ve Pasarguard panelleri [düğüm](/tr/panel/nodes) olur. Müşteriyi bir kez oluşturup hangi sunucuları kullanabileceğini seçersiniz. Düğüm kullanım çarpanı taşıyabilir; pahalı sunucudan geçen gigabayt iki kat sayılır.

### Tek sunucu kaç müşteri taşır? {#how-many-customers-can-one-server-carry}

Sınır panel değil ağ hattı ve CPU'dur. Uygulama çekirdekte müşteri başına sabit maliyetlidir. Küçük bir VPS'te binlerce müşteri normaldir.

### Bildirim var mı? {#are-there-notifications}

Evet. Telegram ve Bale botları müşterinin azaldığını veya süresinin dolduğunu söyler ve otomatik yedek gönderebilir. **Ayarlar → E-posta** altında e-posta da vardır.

## Güncellemeler, yedekler ve güvenlik {#updates-backups-and-safety}

### Nasıl güncellerim? {#how-do-i-update}

Panel sunduğunda **Güncelle**'ye basın ya da sunucuda `w-ui update` çalıştırın. İkisi de son sürümü kurar ve her müşteri ve ayarı korur. Bkz. [Güncelleme ve kaldırma](/tr/guide/update).

### Güncelleme veya yeniden başlatma müşterileri koparır mı? {#does-updating-or-restarting-disconnect-customers}

Hayır. Tüneller çekirdekte yaşar ve panel sürecinden uzun ömürlüdür. Panel yalnızca yapılandırması gerçekten değişen tüneli yeniden başlatır. Güncellemeler, `systemctl restart wui` ve `w-ui` → 14 müşterileri bağlı tutar.

### Güncellemenin gerçek olduğunu nasıl bilirim? {#how-do-i-know-an-update-is-genuine}

Her sürüm ikilisi imzalıdır. Panel imzayı içine gömülü anahtara karşı denetler ve imzasız her şeyi reddeder. `w-ui update` sağlama toplamını, kurulu panel yapabiliyorsa imzayı denetler.

### Nasıl yedek alırım? {#how-do-i-back-up}

Genel bakış → **Yedekleme ve geri yükleme** → **Yedeği indir**, ya da `w-ui backup` → 1. Otomatik yedekler zamanlanıp Telegram'a gönderilebilir. Arşiv her anahtar ve parolayı tutar: parola dosyası gibi saklayın. Bkz. [Yedekleme ve geri yükleme](/tr/operations/backup-restore).

### Yeni sunucuya nasıl taşınırım? {#how-do-i-move-to-a-new-server}

Eski sunucuda yedek alın, yenisine W-UI kurun, arşivi orada geri yükleyin ve alan adınızı yeni adrese yönlendirin. Bkz. [Başka sunucuya taşıma](/tr/examples/move-server).

### Panelin kendisi güvenli mi? {#is-the-panel-itself-secure}

Sertleştirilmiş systemd birimi altında ayrıcalıksız `wui` kullanıcısı olarak çalışır, HTTPS sunar, gizli URL yolu kullanır, başarısız girişleri sınırlar ve iki adımlı girişi destekler. Bkz. [Güvenlik](/tr/operations/security).

## Başka panelden geçiş {#coming-from-another-panel}

### 3x-ui, Pasarguard veya Marzban'dan farkı ne? {#how-is-it-different-from-3x-ui-pasarguard-or-marzban}

Onlar Xray proxy'lerini yönetir; W-UI VPN tünellerini ve [proxy protokollerini](/tr/panel/proxies) birlikte, kullanıcılarının bildiği biçimde düzenlenmiş sayfalarla yönetir. VPN tünelinin sınırları yoklamayla değil çekirdekte uygulanır. W-UI ayrıca 3x-ui veya Pasarguard panelinin üstünde düğüm olarak durabilir. Bkz. [Başka bir panelden geliyorsanız](/tr/help/migration).

### Mevcut kullanıcılarımı getirebilir miyim? {#can-i-bring-my-existing-users}

3x-ui veya Pasarguard panelinden evet: düğüm olarak ekleyip **Kullanıcıları getir**'i kullanın; bağlantı ve kimlik bilgilerini korurlar. Marzban veya wireguard-ui'den içe aktarıcı yoktur; müşterileri yeniden oluşturursunuz. Bkz. [Başka bir panelden geliyorsanız](/tr/help/migration).

## Yardım ve destek {#help-and-support}

### Nereden yardım alırım? {#where-do-i-get-help}

Önce [Sorun giderme](/tr/help/troubleshooting) ve [Hatalar](/tr/reference/errors) sayfasıyla başlayın. Sonra `wui version`, dağıtım, protokol ve `journalctl -u wui` içinden ilgili satırlarla bir [GitHub issue](https://github.com/AbolfazlTafakori/w-ui/issues) açın.

### Katkıda bulunabilir miyim? {#can-i-contribute}

Evet: kod, çeviri ve belgeler. Bkz. [Katkıda bulunma](/tr/help/contributing).

### Projeyi nasıl destekleyebilirim? {#how-can-i-support-the-project}

W-UI ücretsizdir ve geleceği kullananlara bağlıdır. Bağış adresleri (BEP20 üzerinde USDT ve TRON) için [W-UI'yi destekleyin](/tr/help/donate) sayfasına bakın.
