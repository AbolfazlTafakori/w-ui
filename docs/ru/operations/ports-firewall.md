---
description: "Какие порты использует W-UI по протоколам, что панель и установщик открывают за вас и готовые правила ufw, nftables и облачного файрвола, открывающие только их."
---

# Порты и файрвол {#ports-and-firewall}

Здесь перечислены все порты W-UI и его туннелей, объяснено, что панель и установщик открывают сами, и даны готовые правила для ufw, nftables и файрвола облачного провайдера. Правило простое: открывайте только то, чем пользуетесь.

**Порт** — пронумерованная дверь на сервере; каждый сервис слушает на своём номере по TCP или UDP. **Файрвол** решает, в какие двери чужие могут стучать. Если порт туннеля закрыт, приложения клиентов уходят в тайм-аут без сообщения об ошибке, так что это первое, что проверяют, когда «ничего не подключается».

## Порты {#ports}

| Порт | Протокол | Назначение |
|------|----------|---------|
| `22` | TCP | SSH. Держите открытым, иначе запрётесь. |
| *порт панели* | TCP | Панель. Случайный при установке; `w-ui settings` печатает в строке `port:`. |
| `80` | TCP | Проверка ACME (Let's Encrypt) при выпуске и каждом продлении. |
| *порт подписки* | TCP | Только когда у сервиса подписки свой слушатель (`subPort:` в `w-ui settings`). |
| *на интерфейс* | UDP | Порт прослушивания каждого интерфейса WireGuard или AmneziaWG. |
| `443` или выбранный | TCP или UDP | OpenVPN, на интерфейс. |
| `443` или выбранный | TCP и UDP | OpenConnect: TLS по TCP и DTLS по UDP на том же номере. |
| `500`, `4500` | UDP | IKEv2 и IPsec под L2TP. |
| `1701` | UDP | L2TP внутри IPsec. |
| ESP (IP-протокол 50) | | IPsec для клиента не за NAT. За NAT идёт внутри UDP 4500. |
| `1723` | TCP | Управляющее соединение PPTP. |
| GRE (IP-протокол 47) | | Данные PPTP. Без него клиент PPTP подключается и ничего не переносит. |
| *порт veil* | UDP | Транспорт veil туннеля WireGuard. Открывает панель. |
| *порт anchor / mirror* | TCP | Транспорт anchor или mirror туннеля WireGuard (443 больше всего похож на веб-сервер). Открывает панель. |
| `443` на вашем веб-сервере | TCP | drift, relay, mold и bare достигают шлюза через ваш веб-сервер или CDN. Собственный порт шлюза слушает на 127.0.0.1 и остаётся закрытым, если фронт не на другой машине. |
| `443` или выбранный | TCP | Вход Xray, AnyTLS или ShadowTLS. mKCP использует UDP. |
| `443` или выбранный | UDP | Вход Hysteria2, TUIC или MASQUE. |
| `10085`, `18639` | TCP | Управляющие порты xray и sing-box, только на 127.0.0.1. Ничего не открывайте. |
| *собственный порт* | как у протокола | Туннель L2TP, PPTP или IKEv2 с собственным портом. Стандартный тоже нужен; см. [Интерфейсы](/ru/panel/interfaces#ports-of-their-own-l2tp-pptp-and-ikev2). |

Чтобы увидеть, что реально слушает на сервере:

```bash
ss -tulpn
```

## Что открывают за вас {#what-is-opened-for-you}

- **Панель.** При включённом ufw или firewalld панель сама пропускает порты своих туннелей, включая GRE и ESP: `wui-firewall.service` открывает нужное новому туннелю, закрывает открытое для исчезнувшего и никогда не закрывает ваше правило. Порты [прокси-входов](/ru/panel/proxies) пропускаются так же. Она также пропускает клиентов каждого VPN-туннеля: то, что они отправляют в интернет и что ufw по умолчанию отбрасывает, и их запросы к DNS панели на адресе туннеля.
- **Установщик.** В уже включённом файрволе открывает порт панели, порт подписки и порт 80, когда по нему продлевается сертификат. Панели, привязанной к 127.0.0.1, порт не открывается.
- **Вы.** SSH держать открытым вам, как и всё у облачного провайдера.

## ufw, из меню {#ufw-from-the-menu}

`w-ui` → **23. Firewall**:

| Пункт | Что делает |
|---|---|
| **1** Install Firewall | Ставит ufw, если нет. Если ещё не активен, разрешает SSH, HTTP, HTTPS, порт панели и все работающие порты WireGuard, AmneziaWG и OpenVPN, затем включает. |
| **2** Port List [numbered] | `ufw status numbered`. |
| **3** Open Ports | Открывает список вроде `80,443,2053` или диапазон `400-500` (диапазон открывает TCP и UDP). |
| **4** Delete Ports from List | Удаляет правила по номеру или порту. |
| **5** / **6** Enable / Disable Firewall | `ufw enable` / `ufw disable`. |
| **7** Firewall Status | `ufw status verbose`. |

## ufw, вручную {#ufw-by-hand}

Откройте строки для тех протоколов, что у вас работают (замените `41234` портом панели, а `51820` — каждым портом WireGuard):

```bash
ufw allow 22/tcp
ufw allow 41234/tcp          # порт панели
ufw allow 80/tcp             # продление сертификата
ufw allow 51820/udp          # каждый интерфейс WireGuard
ufw allow 443/tcp            # OpenVPN по TCP или OpenConnect
ufw allow 443/udp            # DTLS OpenConnect
ufw allow 500,4500/udp       # IKEv2 и L2TP/IPsec
ufw allow 1701/udp           # L2TP
ufw allow proto esp from any # IPsec без NAT
ufw allow 1723/tcp           # PPTP
ufw allow proto gre from any # данные PPTP
ufw route allow from 10.66.0.0/16             # each VPN tunnel's subnet: its internet
ufw allow from 10.66.0.0/16 to any port 53    # and its DNS
ufw --force enable
ufw status verbose
```

::: warning Внимание
Разрешите SSH до включения политики «запрещать по умолчанию» и проверьте вторым сеансом SSH до закрытия первого, чтобы не запереться.
:::

## nftables {#nftables}

```nft [/etc/nftables.conf]
table inet filter {
  chain input {
    type filter hook input priority 0; policy drop;
    ct state established,related accept
    iif lo accept
    tcp dport { 22, 80, 443, 1723, 41234 } accept
    udp dport { 443, 500, 1701, 4500, 51820 } accept
    meta l4proto { esp, gre } accept
    icmp type echo-request accept
  }
}
```

Загрузите и проверьте:

```bash
nft -c -f /etc/nftables.conf   # только проверка синтаксиса
nft -f /etc/nftables.conf
systemctl enable nftables
```

Панель держит свои таблицы (`inet wui`, `inet wui_policy`) рядом с вашими и не трогает `filter`.

## Облачные файрволы {#cloud-firewalls}

Hetzner, DigitalOcean, AWS и прочие фильтруют *до* того, как пакет дойдёт до сервера. Откройте там те же порты, а GRE и ESP — где провайдер их перечисляет. Установщик этого за вас сделать не может и говорит об этом.

## Проверка порта снаружи {#checking-a-port-from-outside}

С другой машины:

```bash
nc -vz 203.0.113.9 41234      # TCP: "succeeded" значит открыт
nc -vzu 203.0.113.9 51820     # UDP: отсутствие ответа нормально; "refused" значит закрыт
```

Для UDP-туннелей настоящий тест — подключение клиента и обновление времени его handshake в панели.

## Связанное {#related}

- [Безопасность](/ru/operations/security)
- [Обратный прокси](/ru/operations/reverse-proxy)
