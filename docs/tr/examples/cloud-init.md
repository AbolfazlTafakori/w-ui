---
description: "Terminal açmadan cloud-init, bir hazırlama betiği veya bir filo aracıyla kurun ve sonucu bir dosyadan okuyun."
---

# cloud-init ile gözetimsiz kurulum {#unattended-install-with-cloud-init}

Bu rehber W-UI'yi hiç soru sormadan **cloud-init** ile (çoğu bulut sağlayıcının sunucu oluştururken "user data" olarak sunduğu betik kutusu) kurar ve adresi, parolayı ve API token'ını sonradan nerede bulacağınızı gösterir.

Kurulum betiğinin sorduğu her sorunun bir bayrağı veya ortam değişkeni vardır ve `-y` hiçbir şey sormaz: verilmeyen değer varsayılanını alır.

## Adımlar {#steps}

1. **User data'yı yazın.** Sunucuyu oluştururken sağlayıcının **User data** / **cloud-init** kutusuna yapıştırın:

   ```yaml [cloud-config]
   #cloud-config
   runcmd:
     - >
       WUI_SSL_MODE=ip WUI_ADMIN_USER=ops
       bash -c "bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh) --port 2053 -y"
   ```

   Bu, bir IP sertifikası alır, yöneticinin adını `ops` yapar, paneli 2053 portuna koyar ve parolayı üretir.

2. **Sunucuyu oluşturun** ve kurulumun bitmesi için birkaç dakika bekleyin. Sertifika için sağlayıcının güvenlik duvarında 80 portu açık olmalıdır.

3. **Sonucu okuyun.** SSH ile girip çalıştırın:

   ```bash
   . /etc/wui/install-result.env
   echo "$WUI_ACCESS_URL"   # https://203.0.113.9:2053/aBcDeFgHiJkLmNoPqR/
   echo "$WUI_USERNAME $WUI_PASSWORD"
   ```

4. Kurulumun verdiği API token'ıyla **çalıştığını doğrulayın**:

   ```bash
   curl -s -H "Authorization: Bearer $WUI_API_TOKEN" "${WUI_ACCESS_URL}api/system" | head -c 200
   ```

   JSON yanıtı panelin çalıştığı anlamına gelir. Sonra `WUI_ACCESS_URL` adresini tarayıcıda açıp giriş yapın.

5. Parolayı güvenli bir yere kaydedip dosyayı silin: `rm /etc/wui/install-result.env`.

## Sonuç dosyası {#the-result-file}

`/etc/wui/install-result.env` kurulum tarafından bir kez yazılır (mod 600, yalnızca root); güncelleme onu olduğu gibi bırakır.

| Değişken | Ne |
|---|---|
| `WUI_USERNAME`, `WUI_PASSWORD` | Yönetici. |
| `WUI_PANEL_PORT`, `WUI_WEB_BASE_PATH` | Port ve URL yolu. |
| `WUI_ACCESS_URL` | Açılacak tam adres. |
| `WUI_API_TOKEN` | `installer` adlı bir API token'ı. |
| `WUI_SUB_PORT`, `WUI_SUB_URL` | Abonelik servisi. |
| `WUI_DB_TYPE` | `sqlite` veya `postgres`. |

## Girdiler {#inputs}

| Değişken | Bayrak | Anlamı |
|---|---|---|
| `WUI_SSL_MODE=ip` | `--ip-cert [addr]` | Sunucunun adresi için altı günlük sertifika. |
| `WUI_DOMAIN` | `--domain` | Bu alan adı için sertifika (`A` kaydı zaten burayı göstermeli). |
| `WUI_SERVER_IP` | `--ip-cert addr` | Algılama yanlış adresi seçecekse, sertifika alınacak adres. |
| `WUI_ADMIN_USER` | `--username` | Yönetici adı (varsayılan `admin`). |
| `WUI_ADMIN_PASSWORD` | `--password` | Yönetici parolası (varsayılan: üretilir). |
| `WUI_ENABLE_FAIL2BAN=false` | | fail2ban kurulumunu atlar. |
| | `--port`, `--sub-port` | Panel ve abonelik portları (varsayılan: rastgele). |
| | `--db postgres` | SQLite yerine PostgreSQL. |

::: warning Uyarı
`-y` ile ne alan adı ne de `WUI_SSL_MODE=ip` verirseniz panel düz HTTP sunar. TLS'i bir proxy üstlenmiyorsa her zaman birini verin.
:::

Tüm bayraklar için [Kurulum → Gözetimsiz](/tr/guide/install#unattended-installs-flags-and-environment) bölümüne bakın.
