---
description: "Бинарник wui: без аргументов это панель; с подкомандой — инструмент. Все подкоманды и флаги, что печатает каждая и на какие сигналы отвечает."
---

# Бинарный файл `wui` {#the-wui-binary}

Эта страница описывает саму программу `wui`: запуск панели, каждую подкоманду и флаг, что каждая печатает и когда отказывает, подкоманды, запускаемые systemd за вас, и сигналы работающей панели.

## Что это {#what-it-is}

`wui` — один файл `/usr/local/bin/wui`: статический бинарник со встроенным веб-интерфейсом, не требующий других библиотек. Запущенный без аргументов, он **и есть** панель. С подкомандой — инструмент для меню `w-ui`, установщика и вас из терминала.

::: tip С какой панелью работает подкоманда
`setting`, `admin`, `token` и `backup` работают с панелью, установленной на этом сервере: где её база, они читают из её службы `wui.service`. Запускайте их от root. Чтобы указать другую панель, задайте её окружение `WUI_*` (см. [Конфигурация](/ru/reference/configuration)):
```bash
set -a; . /etc/wui/wui.env 2>/dev/null; . /etc/wui/db.env; set +a
WUI_DATA_DIR=/var/lib/wui wui setting show
```
Меню `w-ui` делает то же самое. До 3.4.4 подкоманда без этого окружения создавала пустую базу в `./data` и сообщала об успехе. Просто `wui` при работающей службе запускает вторую панель, которая отказывается: `another W-UI panel is already running here`.
:::

## Все подкоманды {#every-subcommand}

```
wui                              run the panel
wui setting show                 print the effective configuration
wui setting show --json          the same, as JSON
wui setting set [flags]          change where the panel answers (applied at the next start)
wui setting reset                forget every panel setting; the admin account and the customers are kept
wui admin reset [flags]          reset the administrator account
wui token issue --name NAME      mint an API token, printed once
wui backup create [--dir DIR]    take a backup, the same archive the panel takes; prints its path
wui backup list [--dir DIR]      the backups in that directory
wui backup check FILE            read an archive through without restoring it
wui backup restore FILE          stage a restore; applied when the panel next starts
wui version                      print the version (also -v, --version)
wui help                         print the usage (also -h, --help)
wui keygen                       make a release-signing key pair
wui sign <binary>                sign a build, for a release
wui verify <binary> <sig>        check a build against the key this panel was built with
wui apply-update DATA_DIR        run by wui-update.service
wui l2tp-agent DATA_DIR          run by wui-l2tp.service
wui pptpd CONF                   started by the l2tp agent
wui xray-agent DATA_DIR          run by wui-xray-agent.service
wui singbox-agent DATA_DIR       run by wui-singbox-agent.service
wui masque-agent DATA_DIR        run by wui-masque.service
wui firewall-sync DATA_DIR       run by wui-firewall.service
```

## `setting show` {#setting-show}

Печатает конфигурацию, с которой панель реально работает: окружение с наложенными сохранёнными значениями страницы настроек, как делает сама панель при запуске. По `name: value` на строку, это разбирает скрипт `w-ui`:

| Строка | Значение |
|---|---|
| `listen`, `listenIP`, `port` | Адрес, на котором отвечает панель. |
| `basePath` | Секретный путь. |
| `scheme`, `cert`, `key` | `http` или `https` и файлы сертификата. |
| `subEnabled`, `subPort`, `subPath` | Сервис подписки. |
| `dataDir`, `dbDriver`, `dbSource` | Данные и база (пароль показан как `redacted`). |
| `collectInterval`, `defaultLocale`, `logLevel`, `logFormat` | Из окружения. |
| `admin` | Имя первого администратора или `(none)`. |
| `interfaces`, `clients`, `activeClients`, `accounts` | Количества. |

`--json` печатает один объект JSON с ключами `listen`, `dataDir`, `dbDriver`, `dbSource`, `collectInterval`, `defaultLocale`, `logLevel`, `logFormat`, `scheme`, `tls`, `tlsCert`, `tlsKey`, `basePath`, `subEnabled`, `subPort`, `subPath`, `admin`, `interfaces`, `clients`, `accounts`, `activeClients`.

## `setting set` {#setting-set}

Сохраняет те же значения, что **Настройки → Общие** и настройки подписки, без браузера. Они важнее окружения и действуют со следующего запуска.

| Флаг | Значение |
|---|---|
| `--listen ADDR` | Адрес привязки (`0.0.0.0` для всех). |
| `--port N` | Порт. |
| `--base-path PATH` | Секретный путь, под которым отдаётся панель. |
| `--cert FILE` | Сертификат для TLS. |
| `--key FILE` | Его приватный ключ. |
| `--no-tls` | Забыть сертификат и отдавать обычный HTTP. |
| `--sub-enable` | Отдавать ссылки подписки клиентов. |
| `--sub-disable` | Перестать отдавать. |
| `--sub-port N` | Собственный порт сервиса подписки (`0`: порт панели). |
| `--sub-listen ADDR` | Адрес привязки (по умолчанию все). |
| `--sub-cert FILE` | Сертификат для этого порта (по умолчанию панели). |
| `--sub-key FILE` | Его приватный ключ. |

Отвечает, где будет панель, например `saved; from the next start the panel answers at https://vpn.example.com:2053/k3x9/`, а для подписки `saved; the subscription service is off` или где она будет отдаваться. Затем выполните `systemctl restart wui`.

## `setting reset` {#setting-reset}

Забывает все настройки панели (порт, путь, сертификат, длина сессии, значения по умолчанию), сохраняя администратора и всех клиентов. Печатает `reset N panel settings; the environment's values apply from the next start`. Это пункт 9 меню `w-ui`.

## `admin reset` {#admin-reset}

Сбрасывает вход администратора или создаёт его, если нет.

| Флаг | Значение |
|---|---|
| `--username NAME` | Имя администратора (по умолчанию текущее). |
| `--password PASS` | Новый пароль, не меньше 8 символов (по умолчанию генерируется и печатается). |
| `--password-stdin` | Читать пароль из stdin, чтобы он не попал в список процессов. Не вместе с `--password`. |
| `--reset-two-factor` | Забыть и двухфакторный секрет, так что вход только по паролю. |
| `--quiet` | Ничего не печатать при успехе. |

Печатает `username: …` и `password: …`, а при генерации `note: this password was generated and is shown once`. Ошибки: `admin reset: use --password or --password-stdin, not both`, `admin reset: --password-stdin was given nothing to read`, `admin reset: password must be at least 8 characters`.

```bash
echo 'a-long-new-password' | wui admin reset --password-stdin --reset-two-factor
```

## `token issue` {#token-issue}

```
wui token issue --name NAME [--quiet]
```

Создаёт API-токен владельца (`wui_…`) для автоматизации: `token "NAME" issued; it is shown once:`, токен и как его слать (`Authorization: Bearer <token>`). `--quiet` печатает только токен. Без `issue`: `token: want "issue --name NAME"`. См. [API](/ru/reference/api).

## `backup` {#backup}

| Подкоманда | Делает |
|---|---|
| `create [--dir DIR]` | Пишет тот же архив, что планировщик панели, и печатает путь: снимок SQLite, когда есть, файлы сервера и переносимый дамп базы, так что восстанавливается в панель на любом движке и в более новый W-UI. Шифруется, когда задан пароль копий. Каталог по умолчанию: `WUI_BACKUP_DIR`. |
| `list [--dir DIR]` | По строке на архив: имя, размер в байтах и когда снят. |
| `check FILE` | Читает архив без восстановления: цел ли и совпадает ли копия базы с контрольной суммой каждой таблицы. Печатает `ok: …` с числом таблиц и строк. |
| `restore FILE [--move-addresses]` | Копирует архив в каталог копий, проверяет, сохраняет копию текущих данных рядом и подготавливает; применяет следующий запуск. Печатает `staged N files from …; the current data is kept at …` и `restart the panel to apply it: systemctl restart wui`. |

По умолчанию восстановление сохраняет адреса этого сервера (конечные точки туннелей), поскольку обычно восстанавливают, когда старой машины нет. `--move-addresses` берёт и архивные, чтобы клонировать машину. Способ доступа к самой панели сохраняется в любом случае. Файл можно указать до или после флагов. См. [Резервное копирование и восстановление](/ru/operations/backup-restore).

## Подпись релизов {#release-signing}

Эти три — для сборки и проверки релизов; оператору они нужны редко.

| Команда | Делает |
|---|---|
| `wui keygen` | Печатает новую пару Ed25519: открытую половину для сборки релизов (`-ldflags "-X github.com/abolfazl/w-ui/internal/update.PublicKey=…"`) и приватную как `WUI_SIGNING_KEY=…`. Ничего не сохраняется. |
| `wui sign <binary>` | Подписывает сборку с `WUI_SIGNING_KEY` и пишет `<binary>.sig`. |
| `wui verify <binary> <sig>` | Проверяет сборку по ключу панели. Печатает `signature ok` и выходит 0, когда подписана. |

Панель ставит обновление, только когда подпись совпадает с встроенным ключом; см. [Обновление](/ru/guide/update).

## Запускается systemd {#run-by-systemd}

Их не запускают вручную.

| Команда | Кем запускается | Делает |
|---|---|---|
| `wui apply-update DATA_DIR` | `wui-update.service`, от root | Ставит обновление, скачанное панелью в `DATA_DIR/update`, и перезапускает. |
| `wui l2tp-agent DATA_DIR` | `wui-l2tp.service`, от root, пока есть такой туннель | Ведёт туннели L2TP/IPsec, PPTP, IKEv2 и OpenConnect, описанные панелью в `DATA_DIR/l2tp`. См. [Как применяются ограничения](/ru/reference/how-it-works). |
| `wui pptpd CONF` | Агент | Собственный PPTP-сервер W-UI с конфигурацией туннеля. |
| `wui xray-agent DATA_DIR` | `wui-xray-agent.service`, от root, пока есть вход Xray | Пишет конфигурацию xray из `DATA_DIR/xray` и запускает как `wui-xray.service`. |
| `wui singbox-agent DATA_DIR` | `wui-singbox-agent.service`, от root, пока есть вход sing-box | То же для `DATA_DIR/singbox` и `wui-singbox.service`. |
| `wui masque-agent DATA_DIR` | `wui-masque.service`, от root, пока есть вход MASQUE | Это сам сервер MASQUE из `DATA_DIR/masque`. |
| `wui firewall-sync DATA_DIR` | `wui-firewall.service`, от root | Пропускает порты туннелей через ufw или firewalld, когда один включён. |

## Сигналы {#signals}

| Сигнал | Действие |
|---|---|
| `SIGHUP` (`systemctl reload wui`) | Перезапускает все туннели из сохранённой конфигурации, не останавливая панель. |
| `SIGTERM` / `SIGINT` (`systemctl stop wui`) | Останавливает панель, оставляя туннели работать. |
