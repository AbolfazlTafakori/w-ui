---
description: "Ставим nginx или Caddy перед панелью: когда это нужно, как под это установить, точные рабочие server-блоки, настройка доверенного прокси и путь подписки."
---

# Обратный прокси {#reverse-proxy}

Здесь показано, как поставить веб-сервер вроде nginx или Caddy перед панелью, чтобы она делила порт 443 с другими вашими сайтами: когда это стоит делать, как установить панель под это, рабочие конфигурации, единственная настройка панели, которую надо поменять, и как сохранить ссылки подписки верными.

**Обратный прокси** — веб-сервер, принимающий запросы посетителей и передающий их другой программе, здесь панели. Панели он **не** нужен: она сама отдаёт HTTPS на своём порту и по адресу, и по домену. Используйте прокси, только если он у вас уже есть для других сайтов.

## 1. Установите панель под это {#_1-install-the-panel-for-it}

При установке выберите **4. Skip SSL (advanced — behind reverse proxy / SSH tunnel only)** и ответьте **yes** на **Bind the panel to 127.0.0.1 only?**. Или установите без вопросов:

```bash
bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh) --no-tls --local-only --port 2053 -y
```

`--no-tls` отдаёт обычный HTTP (разумно только за прокси), `--local-only` привязывает панель к 127.0.0.1, так что достать её может только этот сервер, а `--port 2053` фиксирует порт. Проверьте:

```bash
w-ui settings | grep -E '^(listen|scheme|basePath)'
```

Должно быть `listen: 127.0.0.1:2053`, `scheme: http` и путь URL (`basePath`), который понадобится в браузере.

## 2. Доверьте прокси {#_2-trust-the-proxy}

Откройте **Настройки → Общие → CIDR доверенных прокси**, впишите `127.0.0.1/32` и нажмите **Сохранить**. Это адреса, которым разрешено задавать заголовки forwarded host, proto и адреса клиента. Без этого ограничение входа и «откуда был» видят всех посетителей как 127.0.0.1, и неудачи одного злоумышленника ограничили бы всех.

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

Включите и получите сертификат:

```bash
ln -s /etc/nginx/sites-available/panel /etc/nginx/sites-enabled/
nginx -t && systemctl reload nginx
certbot --nginx -d panel.example.com
```

`certbot --nginx` добавляет половину `listen 443 ssl` и продлевает её.

- `proxy_buffering off` и долгий тайм-аут чтения важны: панель держит потоки открытыми, а буферизующий прокси их задерживает.
- `client_max_body_size` ограничивает загрузки через прокси. Восстановлению копии загрузкой нужен размер не меньше архива (сама панель берёт до 8 ГиБ); поднимите или восстанавливайте из терминала.

Если панель сама отдаёт HTTPS, как при установке по умолчанию, проксируйте на неё по HTTPS:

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

Caddy сам выпускает и продлевает сертификат и по умолчанию шлёт forwarded-заголовки.

## 4. Проверьте {#_4-check-it}

Откройте `https://panel.example.com/<basePath>/` в браузере и войдите. С сервера:

```bash
curl -sI https://panel.example.com/<basePath>/ | head -1
```

`200` значит работает. `404` на голом домене ожидаем: всё вне пути URL панели отвечает 404. `502 Bad Gateway` значит прокси не достаёт панель: проверьте `systemctl status wui` и порт в `proxy_pass`.

## Путь подписки {#the-subscription-path}

Ссылки подписки клиентов несут публичный адрес панели. За прокси задайте **Настройки → Подписка → URI обратного прокси** равным `https://panel.example.com/subscribe/`, чтобы ссылки указывали на прокси, или дайте сервису подписки свой порт и проксируйте и его. Ссылки подписки намеренно вне пути URL панели, чтобы секретный путь никогда не попадал клиентам.

## Держите собственный порт панели закрытым {#keep-the-panel-s-own-port-closed}

С прокси впереди ничто снаружи не должно доставать панель напрямую. Привяжите её к 127.0.0.1, как выше, и не открывайте порт в файрволе (`w-ui` → **23. Firewall**). См. [Порты и файрвол](/ru/operations/ports-firewall).
