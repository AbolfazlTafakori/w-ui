---
description: "Меню управления w-ui: каждый пункт и подпункт, что он делает и спрашивает, и все подкоманды, запускаемые без меню."
---

# Меню `w-ui` {#the-w-ui-menu}

Эта страница описывает `w-ui` — меню управления, устанавливаемое с панелью: каждый пронумерованный пункт и пункты подменю, что делает каждый и что спрашивает, и подкоманды, выполняющие одну задачу без меню.

## Что это {#what-it-is}

`w-ui` — shell-скрипт `/usr/local/bin/w-ui` для дел, делаемых на самом сервере, а не в браузере: обновление, сброс забытого пароля, получение сертификата, открытие файрвола, чтение журналов. Запускайте от root по SSH:

```bash
w-ui
```

Он показывает нумерованное меню; введите номер и Enter. `w-ui <subcommand>` делает одно дело и возвращается — этим пользуются скрипты. Меню классическое, номер в номер; то, что там ядро, здесь туннели.

```text
  W-UI  ·  WireGuard · OpenVPN · OpenConnect · IKEv2 · L2TP · PPTP   v3.4.4

  ╭──────────────────────────────────────────────────────╮
  │   0  Exit                                            │
  ├──────────────────────────────────────────────────────┤
  │ Install and update                                   │
  │   1  Install                                         │
  │   2  Update                                          │
  │   3  Update to the dev channel (latest commit)       │
  │   4  Update this menu                                │
  │   5  Install an older version                        │
  │   6  Uninstall                                       │
  ├──────────────────────────────────────────────────────┤
  │ Access                                               │
  │   7  Reset username and password                     │
  │   8  Reset the URL path                              │
  │   9  Reset settings                                  │
  │  10  Change the port                                 │
  │  11  Show current settings                           │
  ├──────────────────────────────────────────────────────┤
  │ Service                                              │
  │  12  Start                                           │
  │  13  Stop                                            │
  │  14  Restart                                         │
  │  15  Restart tunnels                                 │
  │  16  Status                                          │
  │  17  Logs                                            │
  │  18  Enable start on boot                            │
  │  19  Disable start on boot                           │
  ├──────────────────────────────────────────────────────┤
  │ Server                                               │
  │  20  SSL certificate                                 │
  │  21  Cloudflare SSL certificate                      │
  │  22  Connection limit                                │
  │  23  Firewall                                        │
  │  24  SSH port forwarding                             │
  │  25  PostgreSQL                                      │
  │  26  Enable BBR                                      │
  │  27  Update geo files                                │
  │  28  Speedtest by Ookla                              │
  ├──────────────────────────────────────────────────────┤
  │ Panel                  ● Running                     │
  │ Start on boot          Yes                           │
  │ WireGuard wg0          udp/443  ● Running            │
  │ OpenVPN OpenVpn        tcp/2053  ● Running           │
  ╰──────────────────────────────────────────────────────╯
```

Под рамкой: работает ли панель, запускается ли при загрузке, и по строке на туннель с протоколом, портом и состоянием.

## Что делает каждый {#what-each-one-does}

| # | Делает | Спрашивает |
|---|------|------|
| 1 | запускает установщик | — |
| 2 | скачивает последний релиз, проверяет, заменяет бинарник и этот скрипт и перезапускает. Ничего не спрашивает; порт, путь, сертификат, база и администратор остаются. Панели без сертификата его предлагают | подтверждение |
| 3 | то же из скользящей сборки `dev-latest` последнего коммита | подтверждение |
| 4 | заменяет скрипт на опубликованный для установленной версии | подтверждение |
| 5 | ставит названную прежнюю версию | версию |
| 6 | удаляет панель, данные и юнит, **скопировав данные в `/root/wui-last-copy-…`** | подтверждение, по умолчанию нет |
| 7 | новые имя и пароль (генерируются, если не введены), и снимать ли двухфакторную | оба, 2FA, затем перезапускать ли |
| 8 | новый случайный путь URL | подтверждение |
| 9 | все настройки панели к значениям окружения; администратор и клиенты остаются | подтверждение, по умолчанию нет |
| 10 | порт, применяемый при следующем перезапуске | порт |
| 11 | listen, порт, путь, сертификат, база и **Access URL** и предложение получить сертификат на IP, если его нет | — |
| 12–14 | запустить / остановить / перезапустить сервис | — |
| 15 | все туннели заново из конфигурации; панель не останавливается | — |
| 16 | `systemctl status wui` | — |
| 17 | следить за отладочным журналом или очистить все журналы journal | что |
| 18–19 | включить / выключить запуск при загрузке | — |
| 20 | получить сертификат на домен или IP, отозвать, принудительно продлить, перечислить, задать свои пути | см. [Сертификаты](/ru/guide/certificates) |
| 21 | wildcard-сертификат через DNS API Cloudflare | домен, токен |
| 22 | fail2ban для формы входа: установить, срок бана, разбанить всех, журнал банов, забанить / разбанить одного, живой журнал, статус, перезапуск, удаление | что |
| 23 | ufw: установить, список, открыть, удалить, включить, выключить, статус | что |
| 24 | привязать панель к 127.0.0.1 и напечатать команду `ssh -L` для доступа | что |
| 25 | PostgreSQL: установить сервер и базу панели, перенести данные SQLite → PostgreSQL или обратно, статус, запуск, остановка, перезапуск, автозапуск, журнал и Backup & Restore | что |
| 26 | включить / выключить BBR | что |
| 27 | обновить списки стран, используемые правилами маршрутизации, или скачать один | что |
| 28 | установить и запустить speedtest от Ookla | — |

## Подменю {#the-sub-menus}

Каждое подменю заканчивается **0 Back to Main Menu**.

### 17 Logs {#_17-logs}

| # | Пункт | Делает |
|---|---|---|
| 1 | Debug Log | Следит за журналом панели на уровне debug (`journalctl -u wui -f -p debug`) до Ctrl+C. |
| 2 | Clear All logs | Ротирует journal systemd и удаляет все старые записи всех сервисов, не только панели. |

### 20 SSL certificate {#_20-ssl-certificate}

| # | Пункт | Делает |
|---|---|---|
| 1 | Get SSL (Domain) | Выпускает сертификат Let's Encrypt на домен через acme.sh, на порту 80, если не выбрать другой, и предлагает назначить панели. |
| 2 | Revoke & Remove | Отзывает выбранный из списка сертификат и удаляет. |
| 3 | Force Renew | Продлевает выбранный сейчас. |
| 4 | Show Existing Domains | Перечисляет сертификаты, имена каждого и таймер продления `wui-cert-renew.timer`. |
| 5 | Set Cert paths for the panel | Направляет панель на сертификат: сделанный acme.sh для панели или введённые пути (certbot, `/etc/letsencrypt/...`). |
| 6 | Get SSL for IP Address (6-day cert, auto-renews) | Короткий сертификат на IP сервера, с IPv6-адресом, если задать. |

См. [Сертификаты](/ru/guide/certificates).

### 21 Cloudflare SSL certificate {#_21-cloudflare-ssl-certificate}

Выпускает сертификат, включая wildcard, через DNS Cloudflare. Спрашивает домен, затем API-токен Cloudflare (рекомендуется, с правом Zone:DNS:Edit) или Global API Key с email учётной записи. Предлагает изменить `--reloadcmd` у acme.sh и назначить сертификат панели. Продление автоматическое.

### 22 Connection limit (fail2ban) {#_22-connection-limit-fail2ban}

| # | Пункт | Делает |
|---|---|---|
| 1 | Install Fail2ban and configure IP Limit | Ставит fail2ban и jail, банящий адреса, подбирающие вход. |
| 2 | Change Ban Duration | Спрашивает минуты (по умолчанию 30). |
| 3 | Unban Everyone | Снимает все баны. |
| 4 | Ban Logs | Журнал банов в `/var/log/wui/`. |
| 5 | Ban an IP Address | Спрашивает адрес. |
| 6 | Unban an IP Address | Спрашивает адрес. |
| 7 | Real-Time Logs | Следит за журналом fail2ban. |
| 8 | Service Status | Статус сервиса fail2ban. |
| 9 | Service Restart | Перезапускает fail2ban. |
| 10 | Uninstall Fail2ban and IP Limit | Предлагает **Only remove IP Limit configurations** или **Uninstall Fail2ban and IP Limit**. |

### 23 Firewall (ufw) {#_23-firewall-ufw}

| # | Пункт | Делает |
|---|---|---|
| 1 | Install Firewall | Ставит ufw и разрешает SSH, HTTP, HTTPS, порт панели и порты туннелей до включения. |
| 2 | Port List [numbered] | Правила с номерами. |
| 3 | Open Ports | Спрашивает порты, например `80,443,2053` или диапазон `400-500`. |
| 4 | Delete Ports from List | По **Rule numbers** или по **Ports**. |
| 5 | Enable Firewall | Включает ufw. |
| 6 | Disable Firewall | Выключает. |
| 7 | Firewall Status | Включён ли и его правила. |

### 24 SSH port forwarding {#_24-ssh-port-forwarding}

Привязывает панель к одному адресу, чтобы она была достижима только через SSH-туннель, и печатает команду для него, например `ssh -L 2222:127.0.0.1:PORT root@SERVER`; затем откройте `http://localhost:2222/…` на своём компьютере. Без сертификата предупреждает, что панель не защищена.

| # | Пункт | Делает |
|---|---|---|
| 1 | Set listen IP | **Use default IP (127.0.0.1)** или **Set a custom IP**. |
| 2 | Clear listen IP | Снова слушать все адреса. |

### 25 PostgreSQL {#_25-postgresql}

Текущий движок панели показан под пунктами как **Panel database now**.

| # | Пункт | Делает |
|---|---|---|
| 1 | Install PostgreSQL (server + wui database) | Ставит сервер и создаёт роль и базу `wui`. |
| 2 | Migrate SQLite -> PostgreSQL | Переносит данные панели в PostgreSQL и переключает панель. |
| 3 | Status (server & port 5432) | Работает ли сервер и слушает ли. |
| 4 | Start PostgreSQL | |
| 5 | Stop PostgreSQL | |
| 6 | Restart PostgreSQL | |
| 7 | Enable Autostart on boot | |
| 8 | View PostgreSQL Log | |
| 9 | Backup & Restore (either engine) | Меню резервных копий ниже. |
| 10 | Migrate PostgreSQL -> SQLite | Переносит обратно в один файл SQLite. |

### Backup & Restore (`w-ui backup`) {#backup-restore-w-ui-backup}

| # | Пункт | Делает |
|---|---|---|
| 1 | Create a backup | Снимает копию и печатает путь архива. |
| 2 | Restore from a backup | Спрашивает путь архива, подготавливает и применяет при перезапуске. |
| 3 | List backups | Архивы в каталоге копий. |

Архив содержит базу, все ключи туннелей и учётные данные клиентов: обращайтесь с ним как с файлом паролей. Копия любой версии W-UI, на SQLite или PostgreSQL, восстанавливается здесь. См. [Резервное копирование и восстановление](/ru/operations/backup-restore).

### 26 Enable BBR {#_26-enable-bbr}

| # | Пункт | Делает |
|---|---|---|
| 1 | Enable BBR | Переключает управление перегрузкой TCP на BBR. |
| 2 | Disable BBR | Возвращает прежнее значение. |

### 27 Update geo files {#_27-update-geo-files}

| # | Пункт | Делает |
|---|---|---|
| 1 | ipverse country lists (every country in use) | Обновляет списки адресов стран для правил маршрутизации. |
| 2 | Fetch one country now (e.g. ir, ru, cn) | Спрашивает двухбуквенный код страны. |

## Подкоманды {#subcommands}

```
w-ui start | stop | restart | restart-tunnels | status
w-ui settings                 what the panel is actually running with
w-ui enable | disable         start on boot, or not
w-ui log | banlog             the panel's log; fail2ban's ban log
w-ui update | update-dev      update to the latest release, or to the dev build
w-ui legacy                   install an older version
w-ui install | uninstall
w-ui update-all-geofiles      refresh the country lists; restarts the panel if any changed
w-ui backup                   the Backup & Restore menu
w-ui postgres                 the PostgreSQL menu (also: postgresql)
w-ui setup-fail2ban           install and configure fail2ban's sign-in jail
```

Любое другое слово печатает этот список.

::: tip Некому ответить
Вопрос скрипта, на который некому ответить (ввод из конвейера или cron), отвечается **no**. Неинтерактивный запуск никогда не установит, не обновит и не удалит ничего случайно.
:::

## Разбор: вы забыли пароль панели {#walkthrough-you-forgot-the-panel-password}

1. Подключитесь к серверу по SSH от root.
1. Запустите `w-ui` и выберите **7** (**Reset username and password**).
1. Введите новые имя и пароль или нажмите Enter, чтобы сгенерировать.
1. Ответьте, выключать ли двухфакторную (да, если потерян и аутентификатор).
1. Дайте перезапустить панель и войдите с напечатанным. Выберите **11**, чтобы увидеть адрес панели снова.
