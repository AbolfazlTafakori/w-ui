---
description: "Giriş bilgilerinizi bulun, paneli açın; portu, yolu ve yöneticiyi değiştirin, iki adımlı doğrulamayı açın ve giriş formunu neyin koruduğunu öğrenin."
---

# İlk giriş {#first-login}

Kurulumdan sonra ilk işiniz, üzerine müşteri koymadan önce giriş yapıp **paneli güvenceye almaktır**. Bu sayfa adresi ve giriş bilgilerini nerede bulacağınızı, paneli nasıl açacağınızı, portu, URL yolunu ve yönetici hesabını nasıl değiştireceğinizi, iki adımlı doğrulamayı nasıl açacağınızı ve giriş formunu parola tahminine karşı neyin koruduğunu gösterir.

## Adresi ve giriş bilgilerini bulma {#find-the-address-and-credentials}

Panel adresinin üç parçası vardır:

```text
https://<address-or-domain>:<port>/<path>/
```

- **adres veya alan adı**: sunucunuzun IP adresi ya da sertifikanın verildiği alan adı;
- **port**: kurulum betiğinin seçtiği panel portu;
- **yol**: gizli URL yolu. Onun dışındaki hiçbir şey yanıt vermez, giriş sayfası bile.

Kurulum betiği hepsini yazdırdı ve yalnızca root'un okuyabildiği bir dosyaya yazdı:

```bash [/etc/wui/install-result.env  (mode 600)]
WUI_USERNAME=…
WUI_PASSWORD=…
WUI_PANEL_PORT=…
WUI_WEB_BASE_PATH=…
WUI_ACCESS_URL=…
WUI_API_TOKEN=…
WUI_SUB_PORT=…
WUI_SUB_URL=…
WUI_DB_TYPE=sqlite
```

Kaybettiyseniz şunlardan biri portu, yolu ve **Access URL**'i yeniden gösterir (parolayı göstermez):

```bash
w-ui              # menu → 11 (Show current settings)
w-ui settings     # the same, without the menu
```

Panelin sertifikası yoksa `w-ui settings` oracıkta IP adresi için bir tane almayı önerir.

::: warning Uyarı
Değiştirilecek bir varsayılan `admin` / `admin` yoktur, çünkü ikisi de üretilir. Kolaylık olsun diye kurulum betiğine `--username admin --password …` verdiyseniz şimdi değiştirin.
:::

## Giriş yapma {#sign-in}

1. **Access URL**'i tarayıcıda açın. Sondaki `/` yolu dahil aynen yazın.
2. Kullanıcı adı ve parolayı girin.
3. 6 günlük IP sertifikası veya alan adı sertifikasıyla tarayıcı kilit simgesi gösterir. Düz HTTP'de uyarır: devam etmeden önce HTTPS kullanın (`w-ui` → 20).

Yanlış kullanıcı adı veya parola **Kullanıcı adı veya parola hatalı.** yanıtını alır. İkisinden hangisinin yanlış olduğunu hiçbir şey söylemez.

## Portu ve yolu değiştirme {#change-the-port-and-the-path}

Alışılmışın dışında bir port ve uzun, rastgele bir **yol**, paneli tarayıcıların listelerinden uzak tutar. İkisi de baştan rastgeledir. Değiştirmek için:

| Değişiklik | Sunucudan | Panelde |
|--------|-----------------|--------------|
| Yol | `w-ui` → **8. Reset the URL path** 18 karakterlik yeni rastgele bir yol oluşturur ve paneli yeniden başlatır | **Ayarlar → Genel → URI yolu** |
| Port | `w-ui` → **10. Change the port**: 1–65535 arası yazın, sonra yeniden başlatın | **Ayarlar → Genel → Dinleme portu** |

İkisi de bir sonraki yeniden başlatmada geçerli olur. Önce yeni adresi not edin; sağlayıcınızın güvenlik duvarı varsa yeniden başlatmadan önce yeni portu orada açın.

### Yalnızca sahibe özel bir port {#a-port-for-the-owner-alone}

**Ayarlar → Genel → Sahibin ayrı portu** (veya kurulum betiğinin `--owner-port` seçeneği) size, sahibe, ikinci bir port verir. Yöneticiler ve bayiler o zaman panel portundan giriş yapar ve orada sahibe ait sayfalarınız yoktur. Boş veya `0`, herkes için tek port demektir. Bir sonraki başlatmada uygulanır.

## Yöneticiyi değiştirme {#change-the-administrator}

- **Sunucudan:** `w-ui` → **7. Reset username and password**. Onaylayın, sonra bir kullanıcı adı ve parola yazın; 10 karakterlik rastgele ad ve 18 karakterlik rastgele parola için Enter'a basın. Ardından *Do you want to disable currently configured two-factor authentication?* diye sorar: doğrulayıcınızı kaybettiyseniz `y` yanıtlayın. Yeni değerler bir kez yazdırılır.
- **Doğrudan:** `wui admin reset --username NAME` yeni üretilen bir parolayı bir kez yazdırır.
- **Panelde:** **Ayarlar → Kimlik doğrulama → Yönetici giriş bilgileri**.

Parolayı değiştirmek tüm oturumları kapatır.

## İki adımlı doğrulama {#two-factor-authentication}

İki adımlı doğrulama (2FA), paroladan sonra telefonunuzdan altı haneli bir kod ister; böylece çalınan parola tek başına yetmez.

1. Telefonunuza Google Authenticator, Aegis veya 1Password gibi bir doğrulayıcı uygulama kurun.
2. Panelde **Ayarlar → Kimlik doğrulama → İki adımlı doğrulama**'yı açıp **2FA'yı etkinleştir**'e basın.
3. QR kodu uygulamayla tarayın.
4. Onaylamak için uygulamadan bir kod yazın.

Bundan sonra giriş sayfası kodu **yalnızca parola doğruysa** ister; böylece form hangi hesaplarda iki adımlı doğrulamanın açık olduğunu asla belli etmez. Yanlış kod aynı **Kullanıcı adı veya parola hatalı.** yanıtını alır.

2FA'yı kapatmak bir kod veya parolanızı ister; böylece parolayı bildiğiniz sürece kaybolan telefon sizi dışarıda bırakmaz. İkisi de kaybolduysa `w-ui` → 7 hesabı sunucudan sıfırlar; iki adımlı doğrulama sorusuna `y` yanıtlayın.

## Giriş formunu ne korur {#what-protects-the-sign-in-form}

| Koruma | Ne yapar |
|------------|--------------|
| Hız sınırlama | Adres ve hesap başına beş serbest deneme, ardından her hatada ikiye katlanan 30 saniyelik bekleme, en fazla 15 dakika. Bir saat sessiz kalan kayıt unutulur. |
| Tek hata mesajı | Yanlış ad, parola veya kod aynı mesajı alır. |
| fail2ban | Kurulum betiği onu panelin günlüğünü izleyecek şekilde kurar; tekrar deneyenler engellenir. `w-ui` → **22. Connection limit** üzerinden yönetin. |
| Oturumlar | Varsayılan 12 saat (**Ayarlar → Genel → Oturum süresi**); parola değişince hepsi sona erer. |
| Yol | Onun dışındaki hiçbir şey yanıt vermez, giriş sayfası dahil. |

## Sıradaki {#next}

- [İlk tünel, ilk müşteri](/tr/guide/first-steps)
- [Güvenlik](/tr/operations/security)
