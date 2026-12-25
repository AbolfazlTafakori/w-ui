---
description: "Что говорит итоговая сводка установщика построчно, файл install-result, что ещё настроено и что делать, если пароль потерян."
---

# После установки {#after-the-install}

Установщик заканчивает всем нужным на одном экране. Эта страница объясняет каждую строку сводки, файл с теми же значениями для скриптов, что ещё настроил установщик и как восстановить потерянный пароль. Скопируйте сводку в надёжное место до закрытия терминала: сгенерированный пароль показывается только здесь.

## Сводка {#the-summary}

Она из трёх частей. Сначала обзор:

```
────────────────────────────────────────────────────────────
  W-UI is installed

  Panel      https://203.0.113.9:41234/aBcDeFgHiJkLmNoPqR/
  Subs       https://203.0.113.9:52811/subscribe/<token>
  Username   kQz8mR2pLw
  Password   Hn4vT9xB2cWq7sYe

  This password was generated and is shown once. Write it down.

  Installed
    WireGuard    v1.0.20210914
    AmneziaWG    v1.0.20241018
    OpenVPN      2.6.12
    L2TP/IPsec   installed, off until used
    IKEv2        installed, off until used
    PPTP         installed, off until used
    OpenConnect  installed, off until used
    xray         26.3.27
    nftables     v1.0.9
    forwarding   on
    listening    0.0.0.0:41234
    URL path     /aBcDeFgHiJkLmNoPqR/ — nothing else on this address answers
    certificate  Let's Encrypt for 203.0.113.9, 6 days, renews itself every 6 hours

  Commands
    w-ui                        the management menu
    systemctl status wui        service state
    journalctl -u wui -f        live log
    systemctl restart wui       restart
    bash <installer> --uninstall   remove (keeps the database)

  Next open the panel, add an interface, then add clients.
────────────────────────────────────────────────────────────
```

(Версии — примеры.) В списке **Installed** версия или «installed» зелёные, **not installed** жёлтое (вы пропустили или не удалось установить; панель поставит с первым туннелем этого вида), а **missing** или **off** красные и требуют внимания.

Затем рамка с учётными данными:

```
  ═══════════════════════════════════════════
       Panel Installation Complete!
  ═══════════════════════════════════════════
  Username:    kQz8mR2pLw
  Password:    Hn4vT9xB2cWq7sYe
  Port:        41234
  Sub Port:    52811
  WebBasePath: aBcDeFgHiJkLmNoPqR
  Database:    SQLite (/var/lib/wui/wui.db)
  Access URL:  https://203.0.113.9:41234/aBcDeFgHiJkLmNoPqR/
  API Token:   wui_Qm3…
  ═══════════════════════════════════════════
  ⚠ IMPORTANT: Save these credentials securely!
  ⚠ SSL Certificate: Enabled and configured
  Install result written to /etc/wui/install-result.env (mode 600).
```

Без сертификата последнее предупреждение читается `SSL Certificate: Skipped — panel is HTTP-only. Use a reverse proxy or SSH tunnel.`

Последней — рамка подкоманд `w-ui` (ниже).

## Что значит каждая строка {#what-each-line-is}

| Строка | Что это | Где изменить позже |
|------|-----------|--------------------------|
| Username / Password | Учётная запись администратора | `w-ui` → 7 или **Настройки → Аутентификация** |
| Port | Единственный порт, на котором отвечает панель, по адресу и домену | `w-ui` → 10 |
| Owner Port | Только с `--owner-port`: порт самого владельца | **Настройки → Общие** |
| Sub Port | Порт сервиса подписки, в ссылках клиентов | **Настройки → Подписка** |
| WebBasePath | Секретный путь; вне его ничего не отвечает | `w-ui` → 8 |
| Database | SQLite и файл или PostgreSQL (`wui` на 127.0.0.1, данные в `/etc/wui/db.env`) | `w-ui` → 25 |
| Access URL | Адрес для открытия в браузере | |
| API Token | Bearer-токен с именем `installer` для автоматизации | **Настройки → Аутентификация → API-токен** или `wui token issue` |

Если учётную запись не удалось создать заранее, панель создаёт её при первом запуске и печатает пароль в журнал; сводка тогда показывает его или велит выполнить `journalctl -u wui | grep -A6 "First run"`.

## `/etc/wui/install-result.env` {#etc-wui-install-result-env}

Те же значения в виде, читаемом скриптом, доступны только root (режим 600). Скрипт cloud-init или баннер входа может взять их отсюда:

```bash
WUI_USERNAME=kQz8mR2pLw
WUI_PASSWORD=Hn4vT9xB2cWq7sYe
WUI_PANEL_PORT=41234
WUI_WEB_BASE_PATH=aBcDeFgHiJkLmNoPqR
WUI_ACCESS_URL=https://203.0.113.9:41234/aBcDeFgHiJkLmNoPqR/
WUI_API_TOKEN=wui_Qm3…
WUI_SUB_PORT=52811
WUI_SUB_URL=https://203.0.113.9:52811/subscribe/
WUI_DB_TYPE=sqlite
```

Этот файл пишет только установка. Обновление, как бы вы его ни запускали, оставляет его как есть и не выпускает новый токен. Установщик читает из него `WUI_SUB_PORT` при следующем запуске, так что сохраните его или копию, если удаляете из него пароль.

::: warning Внимание
В файле пароль открытым текстом. Когда значения окажутся в более надёжном месте, удалите строку `WUI_PASSWORD` или файл.
:::

## Что ещё настроил установщик {#what-else-the-installer-set-up}

- **fail2ban** с jail, следящим за журналом входа панели. Управление: `w-ui` → 22; задайте `WUI_ENABLE_FAIL2BAN=false` при установке, чтобы пропустить.
- **Продление сертификата** — записью cron у acme.sh и `wui-cert-renew.timer` каждые шесть часов. Панель сама подхватывает продлённый сертификат, ничего не перезапуская. См. [Сертификаты](/ru/guide/certificates).
- **Сервис подписки**, включённый на Sub Port с сертификатом панели.
- **Правила файрвола** в ufw или firewalld, если активен, для порта панели, порта подписки и TCP 80. Если у провайдера свой файрвол (security group), откройте там те же порты.
- **Агенты прокси** `wui-xray-agent.path`, `wui-singbox-agent.path` и `wui-masque.path`, ничего не запускающие, пока нет [прокси-входа](/ru/panel/proxies).
- **Команда `w-ui`.** Установщик заканчивает печатью её основных подкоманд:

```
  ╭───────────────────────────────────────────────────────╮
  │  The w-ui command                                     │
  │                                                       │
  │  w-ui             - Admin Management Script           │
  │  w-ui start       - Start                             │
  │  w-ui stop        - Stop                              │
  │  w-ui restart     - Restart                           │
  │  w-ui status      - Current Status                    │
  │  w-ui settings    - Current Settings                  │
  │  w-ui enable      - Enable Autostart on OS Startup    │
  │  w-ui disable     - Disable Autostart on OS Startup   │
  │  w-ui log         - Check logs                        │
  │  w-ui banlog      - Check Fail2ban ban logs           │
  │  w-ui update      - Update                            │
  │  w-ui legacy      - Legacy version                    │
  │  w-ui install     - Install                           │
  │  w-ui uninstall   - Uninstall                         │
  ╰───────────────────────────────────────────────────────╯
```

Полный список, с `restart-tunnels`, `update-dev`, `backup`, `postgres` и прочими, — в [справочнике команды w-ui](/ru/reference/w-ui).

## Проверьте, что работает {#check-that-it-is-running}

```bash
systemctl status wui      # должно быть active (running)
journalctl -u wui -f      # живой журнал; Ctrl+C для выхода
```

Если браузер не достаёт панель, обычная причина — файрвол провайдера, не пропускающий порт панели. Откройте его там.

## Потеряли пароль? {#lost-the-password}

Откройте меню и выберите **7. Reset username and password**:

```bash
w-ui
```

Или сбросьте напрямую; команда один раз печатает новый сгенерированный пароль:

```bash
wui admin reset --username admin
```

## Далее {#next}

[Первый вход](/ru/guide/first-login), затем [Первый туннель, первый клиент](/ru/guide/first-steps).
