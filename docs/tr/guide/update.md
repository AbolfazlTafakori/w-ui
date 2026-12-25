---
description: "W-UI'yi veri kaybetmeden ve WireGuard müşterilerini koparmadan yerinde güncelleyin, geliştirme derlemesini deneyin, önceki sürüme dönün, güvenle kaldırın ve yedeklerin nerede durduğunu öğrenin."
---

# Güncelleme ve kaldırma {#updating-and-uninstalling}

Bu sayfa W-UI'yi daha yeni sürüme taşımayı, güncellemenin neyi koruyup neyi denetlediğini, sürekli geliştirme derlemesini denemeyi, önceki sürüme dönmeyi ve paneli müşterilerinizin verisini yanlışlıkla kaybetmeden kaldırmayı anlatır.

## Güncelleme {#update}

Dört yol vardır ve hepsi aynı şeyi yapar:

| Yol | Nasıl |
|-----|-----|
| Menü | `w-ui` çalıştırıp **2. Update**'i seçin, sonra onaylayın |
| Tek komut | `w-ui update` |
| Menüsüz | `bash <(curl -fsSL https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/update.sh)` |
| Panelden | Panelin **Güncelle** düğmesi (panel sürümü indirip denetler; `wui-update.path` root olarak kurar) |

### Güncellemenin yaptığı {#what-an-update-does}

1. Mimariniz için derlemesi olan son sürümü bulur ve `installed:` ile `available:` gösterir.
2. İndirip sürümün `SHA256SUMS`'ına karşı denetler. Uyuşmazlık güncellemeyi durdurur.
3. Sürümün **imzasını** kurulu panelinize gömülü anahtarla denetler. Bu projenin imzalamadığı derleme reddedilir: `signature check failed: the download is not a build this project signed`. İmza denetleyemeyen eski panel bunu söyler ve sağlama toplamına güvenir.
4. `/usr/local/bin/wui` ile `w-ui` komutunu değiştirir, yardımcı birimleri yeniler, L2TP/IPsec ve proxy çekirdeklerinin kurulu olduğundan emin olur (kullanılana kadar kapalı), [proxy girişlerinin](/tr/panel/proxies#on-the-server) ajan birimlerini kurar ve paneli yeniden başlatır.
5. Panelin ayarlarını ve bir **Access URL** yazdırır.

### Koruduğu {#what-it-keeps}

**Hiçbir şey sormaz.** Port, URL yolu, sertifika, veritabanı, yönetici, ayarlarınız, müşteriler ve anahtarlar kalır. `/etc/wui/install-result.env` kurulumun yazdığı gibi kalır ve yeni API tokenı yapılmaz.

WireGuard müşterileri yeniden başlatma boyunca bağlı kalır: tünelleri çekirdek nesneleridir ve panel yalnızca yapılandırması gerçekten değişen arayüzü yeniden başlatır.

İki şey eksikse düzeltilir, çünkü panel onlarsız olmamalıdır:

- **Sertifika yok:** kırmızı bir **NO SSL CERTIFICATE DETECTED** kutusu çıkar ve betikle aynı sertifika sorusu sorulur (bkz. [Sertifikalar](/tr/guide/certificates)). Terminal yoksa sonra `w-ui` → 20 kullanmanızı söyler.
- **Eksik veya 4 karakterden kısa URL yolu:** yeni rastgele biri ayarlanıp yazdırılır (`a new one is set: /…/`). Not edin.

## Geliştirme derlemesi {#the-dev-build}

`w-ui update-dev` veya menü öğesi **3. Update to the dev channel (latest commit)**, yayımlanmadan önce bir düzeltmeyi denemek için son commit'in sürekli `dev-latest` derlemesini kurar. Veriniz korunur. Menüsüz aynısı:

```bash
WUI_UPDATE_TAG=dev-latest bash <(curl -fsSL https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/update.sh)
```

Normal güncellemeyle kararlı sürüme dönün.

## Yalnızca menüyü güncelleme {#updating-only-the-menu}

Menü öğesi **4. Update this menu**, `w-ui` betiğini kurulu sürümünüz için yayımlananla (yoksa `main`) değiştirir. Sonra `w-ui`'yi yeniden çalıştırın.

## Önceki sürüme dönme {#going-back-to-an-earlier-version}

1. `w-ui legacy` veya menü öğesi **5. Install an older version** çalıştırın.
2. `Enter the panel version (like 1.4.0):` sorusuna sürümü `v` ile veya olmadan yazın.

Ya da doğrudan: `bash <(curl -fsSL …/update.sh) v1.2.0`.

3.0 öncesi sürüme dönmek önce 3.0'ın panelin yanında çalıştırdıklarını indirir: taşıdığı L2TP, IKEv2, PPTP veya OpenConnect tünelleriyle L2TP ajanını ve güvenlik duvarı yardımcısını. Eski sürümde ikisi de yoktur. WireGuard ve OpenVPN müşterileri etkilenmez.

## Kaldırma {#uninstall}

::: danger
Kaldırma paneli **ve çalıştırdığı her tüneli** siler. Müşteriler bağlantısını yitirir.
:::

İki yol vardır ve sildikleri farklıdır:

| Komut | Kaldırır | Korur |
|---------|---------|-------|
| `w-ui uninstall` veya menü **6. Uninstall** (önce sorar, varsayılan hayır) | Servisi, sertifika yenileme zamanlayıcısını, ikiliyi, `/etc/wui` ve `/var/lib/wui` | `/var/backups/wui` |
| Betik `--uninstall` | Servisi ve yardımcı birimlerini, proxy ajan ve motor birimleri dahil, ikiliyi ve `w-ui` komutunu | `/var/lib/wui` içindeki veritabanını ve `/var/backups/wui` |
| Betik `--purge` | `--uninstall`'ın kaldırdığı her şeyi, artı `/var/lib/wui`, `/etc/wui` ve `wui` kullanıcısı | `/var/backups/wui` |

Veri silinirken önce veritabanının ve her anahtarın bir kopyası `/root/wui-last-copy-<date>-<time>.tar.gz` (mod 600) olarak yazılır. Yanlış sunucuda yazılan kaldırma geri alınabilir bir hatadır: yeniden kurup o arşivi geri yükleyin ([Yedekleme ve geri yükleme](/tr/operations/backup-restore)).

WireGuard, OpenVPN, strongSwan, xl2tpd ve nftables kurulu kalır, çünkü sunucudaki başka şeyler onları kullanıyor olabilir.

Sonradan yeniden kurmak için:

```bash
bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh)
```

## Yedekler {#backups}

Panel kendi yedeklerini, paneli kaldırmak onları silmesin diye bilerek veri dizininin dışında, `/var/backups/wui` içine alır. Ne sıklıkla ve kaç tane olacağını genel bakıştan ayarlayın: **Yedekleme ve geri yükleme → Tüm yedekler →**, sonra *Şu sıklıkla yedek al* ve *Sakla*. **Ayarlar → Telegram botu → Yedek** yedekleri kendi zamanlamasıyla Telegram'a gönderir.

Kabuktan `w-ui backup` yedek alır veya geri yükler. Arşiv tutarlı bir anlık görüntüdür: veritabanı yazılırken asla dosya olarak okunmaz. Bkz. [Yedekleme ve geri yükleme](/tr/operations/backup-restore).

## Güncelleme başarısız olursa {#if-an-update-fails}

| Mesaj | Ne yapılır |
|---------|-----------|
| `W-UI is not installed on this machine; run install.sh instead` | [Kurulum betiğini](/tr/guide/install) kullanın |
| `no release … with a build for <arch> was found` | Yazdığınız sürümü veya sunucudan GitHub erişimini kontrol edin |
| `could not fetch the installer library from GitHub` | Sunucu GitHub'a ulaşamıyor; ağını veya DNS'ini kontrol edin |
| `Could not download … from GitHub. Nothing was changed; check the server's connection and try again.` | `w-ui update` betiği indiremedi. Hiçbir şey çalışmadı; tekrar deneyin |
| `The update did not finish; the reason is above.` | Güncelleme başarısız ve komut hatayla bitti. Üstünde yazılan nedeni giderin |
| `the panel did not come back — see: journalctl -u wui -n 50 --no-pager` | Günlüğü okuyun; `w-ui legacy` ile eski sürümünüze dönmek güvenlidir |
