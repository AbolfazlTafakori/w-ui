---
description: "Tek bir yapılandırmayı bile yeniden dağıtmadan paneli, müşterilerini ve anahtarlarını başka bir sunucuya taşıyın."
---

# Paneli başka sunucuya taşıma {#move-the-panel-to-another-server}

Bu rehber bir paneli, her müşterisi, anahtarı ve hesabıyla birlikte yeni bir sunucuya taşır. Arayüzlerin anahtarları ve portları veritabanında tutulduğu için geri yüklenen panel her müşteri için aynı paneldir: kimsenin yeni yapılandırma dosyasına ihtiyacı olmaz, en fazla yeni bir adres gerekir.

## Adımlar {#steps}

1. **Eski sunucuyu yedekleyin.** **Genel bakış → Yedekleme ve geri yükleme → Yedeği indir**, ya da sunucuda `w-ui backup` → **1. Create a backup**. Dosyayı bilgisayarınıza kopyalayın:

   ```bash
   scp root@OLD_IP:/var/backups/wui/wui-backup-* .
   ```

   Arşiv şifreliyse (`.enc`) yedek parolasını hazır bulundurun.

2. **Yeni sunucuya W-UI'yi** her zamanki gibi **kurun** ([Kurulum](/tr/guide/install)). Portu, URL yolu ve sertifikası kendisine aittir: geri yükleme panele erişim biçimini asla değiştirmez, dolayısıyla eski sunucununkilerle eşleşmeleri gerekmez.

3. **Yedek parolasını ayarlayın** (yalnızca şifreli arşivler): yeni panelde **Ayarlar → Yedekler → Yedek parolası**, eskisiyle aynı.

4. **Geri yükleyin.** Yeni panelde **Genel bakış → Yedekleme ve geri yükleme**'de **Bu sunucunun adreslerini koru**'yu istediğiniz gibi bırakın (6. adım), **Dosya seç**'e basın, arşivi seçin ve **Geri yükle**'yi onaylayın. Ya da dosyayı kopyalayıp `w-ui backup` → **2. Restore from a backup** çalıştırın. Panel arşivi denetler, mevcut durumu kaydeder, geri yüklenen veriyle yeniden başlar ve döndüğünde sayfa yeniden yüklenir.

5. **Eski sunucunun yöneticisiyle giriş yapın**: hesaplar arşivden gelir.

6. **Adresler.** **Bu sunucunun adreslerini koru** varsayılan olarak açıktır: her tünel bu sunucunun zaten sahip olduğu uç noktayı korur. Henüz tüneli olmayan yepyeni bir sunucuda arşivdeki uç noktalar kalır. Sonra:
   - müşteri yapılandırmaları bir **alan adı** taşıyorsa DNS kaydını yeni adrese yönlendirin;
   - **eski IP**'yi taşıyorsa her arayüzün **Uç nokta** alanını (ve Ana makineler sayfasındaki her ana makineyi) yeni adrese göre düzenleyin. Müşteriler abonelik bağlantıları üzerinden yeniden çeker.

7. **Sertifika.** Yeni sunucu kendi sertifikasını korur. Müşteriler aboneliğe bir alan adı üzerinden erişiyorsa burada o alan adı için sertifika çıkarın ([Alan adı için sertifika](/tr/examples/ssl-domain)); IP için [IP için sertifika](/tr/examples/ssl-ip) sayfasına bakın.

8. Yeni sunucunun ve sağlayıcının güvenlik duvarında **tünel portlarını açın** ([Portlar ve güvenlik duvarı](/tr/operations/ports-firewall)).

## Çalıştığını kontrol edin {#check-it-worked}

- Müşteriler sayfası aynı müşterileri ve kullanımı gösterir.
- Yeni sunucuda `wg show` aynı eşlerin açık anahtarlarını listeler.
- Bir müşteri cihazı bağlanır (DNS değişikliğinden veya aboneliği yeniledikten sonra) ve el sıkışması panelde görünür.

::: warning Uyarı
Arşivi elle açmayın. Yolları veri dizinine görelidir; `tar … -C /` veritabanını panelin hiç bakmadığı bir yere koyar ve geri yüklemenin yaptığı denetimleri ve temizliği atlar.
:::

Geçiş sırasında eski sunucu açık kalabilir. İkisi de aynı veriden aynı sınırları uygular ve herhangi birine bağlanan müşteri o sunucuda sayılır. Müşteriler taşındıktan sonra kapatın.
