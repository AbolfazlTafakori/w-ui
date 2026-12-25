---
description: "Panelin önüne nginx veya Caddy koymak: ne zaman, bunun için nasıl kurulacağı, çalışan tam sunucu blokları, güvenilen proxy ayarı ve abonelik yolu."
---

# Reverse proxy {#reverse-proxy}

Bu sayfa panelin 443 portunu diğer sitelerinizle paylaşması için önüne nginx veya Caddy gibi bir web sunucusu koymayı gösterir. Ne zaman değdiğini, panelin bunun için nasıl kurulacağını, çalışan yapılandırmaları, değiştirmeniz gereken tek panel ayarını ve abonelik bağlantılarını doğru tutmayı anlatır.

**Reverse proxy**, ziyaretçilerin isteklerini alıp başka bir programa (burada panele) aktaran web sunucusudur. Panelin buna ihtiyacı **yoktur**: adres ve alan adı için aynı şekilde kendi portunda HTTPS sunar. Proxy'yi yalnızca başka siteler için zaten çalıştırıyorsanız kullanın.

## 1. Paneli bunun için kurun {#_1-install-the-panel-for-it}

Kurulumda **4. Skip SSL (advanced — behind reverse proxy / SSH tunnel only)**'yi seçin ve **Bind the panel to 127.0.0.1 only?** için **yes** yanıtlayın. Ya da sorusuz kurun:

```bash
bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh) --no-tls --local-only --port 2053 -y
```

`--no-tls` düz HTTP sunar (yalnızca proxy arkasında mantıklı), `--local-only` paneli 127.0.0.1'e bağlar, yani yalnızca bu sunucu ulaşır, `--port 2053` portu sabitler. Kontrol edin:

```bash
w-ui settings | grep -E '^(listen|scheme|basePath)'
```

`listen: 127.0.0.1:2053`, `scheme: http` ve tarayıcıda gerekecek URL yolunu (`basePath`) görmelisiniz.

## 2. Proxy'ye güvenin {#_2-trust-the-proxy}

**Ayarlar → Genel → Güvenilen proxy CIDR'leri**'ni açıp `127.0.0.1/32` girin, sonra **Kaydet**. Bunlar iletilen ana makine, proto ve istemci adresi başlıklarını ayarlamasına izin verilen adreslerdir. Onsuz giriş sınırlama ve "son görüldüğü yer" her ziyaretçiyi 127.0.0.1 görür ve tek saldırganın hataları herkesi sınırlardı.

## 3a. nginx {#_3a-nginx}

```nginx [/etc/nginx/sites-available/panel]
server {
    server_name panel.example.com;

    location / {
        proxy_pass         http://127.0.0.1:2053;
        proxy_http_version 1.1;
        proxy_set_header   Host              $host;
        proxy_set_header   X-Real-IP         $remote_addr;
        proxy_set_header   X-Forwarded-For   $proxy_add_x_forwarded_for;
        proxy_set_header   X-Forwarded-Proto $scheme;
        proxy_read_timeout 300s;
        proxy_buffering    off;
    }
    client_max_body_size 16m;

    listen 80;
}
```

Etkinleştirip sertifika alın:

```bash
ln -s /etc/nginx/sites-available/panel /etc/nginx/sites-enabled/
nginx -t && systemctl reload nginx
certbot --nginx -d panel.example.com
```

`certbot --nginx` `listen 443 ssl` yarısını ekler ve yeniler.

- `proxy_buffering off` ve uzun okuma zaman aşımı önemlidir: panel akışları açık tutar, tamponlayan proxy onları bekletir.
- `client_max_body_size` proxy üzerinden yüklemeleri sınırlar. Yüklemeyle yedek geri yüklemek onun arşiv kadar büyük olmasını ister (panel kendisi 8 GiB'a kadar alır); yükseltin ya da terminalden geri yükleyin.

Panel kendisi HTTPS sunuyorsa (varsayılan kurulum gibi) ona HTTPS olarak proxy'leyin:

```nginx
proxy_pass https://127.0.0.1:2053;
proxy_ssl_server_name on;
```

## 3b. Caddy {#_3b-caddy}

```caddyfile [/etc/caddy/Caddyfile]
panel.example.com {
    reverse_proxy 127.0.0.1:2053
}
```

```bash
systemctl reload caddy
```

Caddy sertifikayı kendisi verip yeniler ve iletme başlıklarını varsayılan olarak gönderir.

## 4. Kontrol edin {#_4-check-it}

Tarayıcıda `https://panel.example.com/<basePath>/` açıp giriş yapın. Sunucudan:

```bash
curl -sI https://panel.example.com/<basePath>/ | head -1
```

`200` çalışıyor demektir. Çıplak alan adında `404` beklenir: panelin URL yolu dışındaki her yol 404 yanıtlar. `502 Bad Gateway`, proxy'nin panele ulaşamadığı anlamına gelir: `systemctl status wui` ve `proxy_pass` içindeki portu kontrol edin.

## Abonelik yolu {#the-subscription-path}

Müşterilerin abonelik bağlantıları panelin genel adresini taşır. Proxy arkasında **Ayarlar → Abonelik → Ters proxy URI**'yi `https://panel.example.com/subscribe/` yapın ki bağlantılar proxy'yi göstersin ya da abonelik servisine kendi portunu verip onu da proxy'leyin. Abonelik bağlantıları bilerek panelin URL yolu dışındadır; gizli yol müşterilere asla verilmez.

## Panelin kendi portunu kapalı tutun {#keep-the-panel-s-own-port-closed}

Önde proxy varken dışarıdan hiçbir şey panele doğrudan ulaşmamalı. Yukarıdaki gibi 127.0.0.1'e bağlayın ve portunu güvenlik duvarında açmayın (`w-ui` → **23. Firewall**). Bkz. [Portlar ve güvenlik duvarı](/tr/operations/ports-firewall).
