---
description: "Все переменные окружения, которые читает W-UI, все ключи настроек в базе, их значения по умолчанию и пределы, что побеждает и где лежит каждый файл."
---

# Конфигурация {#configuration}

Здесь перечислено всё, что настраивает W-UI: переменные окружения, читаемые при запуске, настройки в базе (то, что меняют страницы **Настройки**), их значения по умолчанию и допустимые, порядок, в котором они перекрывают друг друга, и файлы и каталоги панели.

## Два места, где живёт конфигурация {#two-places-configuration-lives}

У W-UI нет файла конфигурации, который нужно редактировать и держать согласованным. Конфигурация живёт в двух местах:

1. **Переменные окружения.** Переменная окружения — именованное значение, передаваемое программе при запуске, например `WUI_LISTEN=0.0.0.0:2053`. W-UI читает только переменные, чьи имена начинаются с `WUI_`. Установщик пишет их строками `Environment=` в юнит systemd `/etc/systemd/system/wui.service`; `/etc/wui/wui.env` читается после юнита и перекрывает его; `/etc/wui/db.env` содержит две переменные базы, доступные только root. Они решают то, что панели нужно до открытия базы: где данные, какая база, как писать журнал.
1. **Настройки в базе.** Всё, что вы меняете на страницах **Настройки**, хранится строкой в таблице `settings` (см. [База данных](/ru/reference/database)). Большинство читается вживую; где панель слушает — один раз при запуске.

## Переменные окружения {#environment-variables}

| Переменная | По умолчанию | Допустимо | Значение |
|---|---|---|---|
| `WUI_LISTEN` | `127.0.0.1:2096` | `host:port`, не пусто | Адрес, на котором отдаёт панель. Установщик задаёт случайный свободный порт. |
| `WUI_OWNER_LISTEN` | (пусто) | `host:port`, не равный `WUI_LISTEN` | Второй адрес только для владельца (установка `--owner-port`; также **Owner port** в настройках). `WUI_LISTEN` тогда обслуживает администраторов и реселлеров: страницы владельца отвечают там `404`, а владелец входит только здесь. У каждого порта свои cookie сессии и ограничение входа. Пусто: один порт для всех. |
| `WUI_BASE_PATH` | `/` | Один сегмент пути из букв, цифр и `- _ . ~`; не `api` | Секретный префикс URL, на котором отвечает вся панель. `xyz`, `/xyz` и `/xyz/` значат `/xyz/`. Всё вне его отвечает `404`, включая страницу входа. |
| `WUI_TLS_CERT` / `WUI_TLS_KEY` | (пусто) | Оба или ни одного; существующие файлы, образующие пару | Отдавать HTTPS с этим сертификатом и ключом. Проверяется при запуске: несовпадающая пара останавливает панель с сообщением, а не роняет каждое соединение. |
| `WUI_TRUSTED_PROXIES` | `127.0.0.0/8`, `::1/128` | Адреса или CIDR через запятую | Машины, которым разрешено задавать `X-Forwarded-For` и прочие forwarded-заголовки. Неразбираемая запись пишется в журнал и пропускается. |
| `WUI_DATA_DIR` | `./data` (установщик: `/var/lib/wui`) | Каталог | База SQLite и состояние панели. |
| `WUI_DB_DRIVER` | `sqlite` | `sqlite`, `postgres` | Движок базы. |
| `WUI_DB_SOURCE` | `<data dir>/wui.db` для SQLite | Путь к файлу или DSN PostgreSQL | Где база. Обязательно для `postgres`. Везде показывается с паролем, заменённым на `redacted`. |
| `WUI_BACKUP_DIR` | `<data dir>/backups` (установщик: `/var/backups/wui`) | Каталог | Куда идут плановые копии. Вне каталога данных удаление данных не удаляет копии. |
| `WUI_COLLECT_INTERVAL` | `2s` | Длительность Go, не меньше `1s` | Как часто читается расход и оцениваются лимиты. Точность квот от этого не зависит: ядро применяет лимит между тиками. |
| `WUI_DEFAULT_LOCALE` | `en` | `en`, `fa`, `zh`, `ru`, `tr` | Язык интерфейса для новых администраторов. |
| `WUI_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` | Сколько пишет панель. |
| `WUI_LOG_FORMAT` | `text` | `text`, `json` | Формат строк журнала. |
| `WUI_PPROF` | (пусто, выкл.) | `host:port` | Сервер профилирования (pprof из Go) для поиска утечки или зависания. Не спрашивает входа: давайте только loopback-адрес, например `127.0.0.1:6060`, и убирайте после. |
| `WUI_DEBUG` | (пусто) | Список областей, `all` или `true`/`false` | См. ниже. |
| `WUI_SIGNING_KEY` | (пусто) | Значение, напечатанное `wui keygen` | Читается только `wui sign` для подписи релизной сборки. Панель не читает никогда. |

### `WUI_DEBUG` {#wui-debug}

`WUI_DEBUG` значит две вещи в зависимости от значения:

- **Список областей через запятую** или `all` включает debug-строки этих частей панели, каким бы ни был `WUI_LOG_LEVEL`. Области: `capacity` (единицы взятые, данные и отклонённые), `traffic` (записанный расход), `cutoff` (законченные клиенты и почему), `limit` (подсчитанные и удерживаемые подключения), `nodes` (что узлам отправлено и что они ответили) и `bot` (боты Telegram и Bale). Пример: `WUI_DEBUG=capacity,cutoff`. Выключенные ничего измеримого не стоят, и ни одна строка не несёт пароля, токена, ключа или ссылки.
- **`true`**: слой базы пишет каждый SQL-оператор со значениями, включая ключи и токены. Только для разработки, никогда на сервере с настоящими клиентами.

### Ошибки при запуске {#errors-at-start}

Значение, которое панель не может использовать, останавливает её при запуске со строкой в `journalctl -u wui`, например `config: WUI_COLLECT_INTERVAL is 500ms, minimum is 1s`. Все такие сообщения — в [Ошибки → Запуск панели](/ru/reference/errors#starting-the-panel).

## Что побеждает {#which-value-wins}

Для того, где отвечает панель (адрес прослушивания, порт, порт владельца, базовый путь, сертификат, доверенные прокси), порядок:

1. Сохранённое страницей настроек: **Настройки → Общие**, `PUT /api/settings` или `wui setting set`.
1. `/etc/wui/wui.env`.
1. Строки `Environment=` юнита.
1. Значения по умолчанию выше.

Пустое сохранённое значение оставляет значение окружения. Так что порт, изменённый в панели, держится после переустановок, а окружение — лишь то, на чём работает свежая установка. Сохранённые значения действуют со следующего запуска: нажмите **Перезапустить** в панели (`POST /api/panel/restart`) или выполните `systemctl restart wui`. `wui setting show` печатает результат.

## Настройки панели (таблица `settings`) {#panel-settings-settings-table}

Каждая строка — `key` и текстовое `value`. Колонка **JSON** — имя поля в `GET` / `PUT /api/settings`. Сохранённое значение, которое не разбирается, игнорируется, так что одна плохая строка не останавливает панель.

### Доступ и отображение {#access-and-display}

| Ключ | JSON | По умолчанию | Пределы | Значение |
|---|---|---|---|---|
| `panel.listen` | `webListen` | (окружение) | IP-адрес | IP прослушивания. Со следующего запуска. |
| `panel.domain` | `webDomain` | (пусто) | | Доменное имя панели. |
| `panel.port` | `webPort` | (окружение) | 0 – 65535 | Порт панели. Со следующего запуска. |
| `panel.ownerPort` | `ownerPort` | 0 (нет) | 0 – 65535, не порт панели | Порт только для владельца. Со следующего запуска. |
| `panel.basePath` | `webBasePath` | (окружение) | Один сегмент, например `/panel/` | Секретный путь. Со следующего запуска. |
| `panel.certFile` / `panel.keyFile` | `webCertFile` / `webKeyFile` | (окружение) | | Пара TLS. Со следующего запуска. |
| `panel.trustedProxies` | `trustedProxyCIDRs` | (окружение) | Адреса или CIDR через запятую | Кто может задавать forwarded-заголовки. |
| `panel.sessionMinutes` | `sessionMaxAge` | 720 | 1 – 525600 | Сколько длится вход, в минутах. `panel.sessionHours` — старая единица, читается один раз для миграции. |
| `panel.defaultLocale` | `defaultLocale` | `WUI_DEFAULT_LOCALE` | `en`, `fa` | Язык интерфейса по умолчанию. |
| `panel.outbound` | `panelOutbound` | (пусто: напрямую) | Тег outbound | Outbound, через который уходит собственный трафик панели. |
| `panel.pageSize` | `pageSize` | 25 | 0 – 1000; 0 показывает всё | Строк на странице таблицы. |
| `panel.timeLocation` | `timeLocation` | (пусто: пояс сервера) | Зона IANA, например `Asia/Tehran` | Часовой пояс плановых задач. |
| `panel.datepicker` | `datepicker` | `gregorian` | `gregorian`, `jalalian` | Календарь, в котором показываются даты. |
| `panel.expireDiffDays` | `expireDiff` | 3 | 0 или больше | Остаток дней, при котором клиент считается заканчивающимся. |
| `panel.trafficDiffGB` | `trafficDiff` | 1 | 0 или больше | Остаток ГБ, при котором клиент считается заканчивающимся. |
| `panel.informEnable` / `panel.informURI` | `externalTrafficInformEnable` / `externalTrafficInformURI` | выкл. | URI начинается с `http://` или `https://` | POST каждого сбора расхода на этот адрес. |

### Значения по умолчанию для новых клиентов {#defaults-for-new-customers}

| Ключ | JSON | По умолчанию | Пределы |
|---|---|---|---|
| `client.defaultQuotaBytes` | `defaultQuotaBytes` | 0 (без ограничений) | байты |
| `client.defaultExpiryDays` | `defaultExpiryDays` | 0 (никогда) | 0 – 3650 |
| `client.defaultDeviceLimit` | `defaultDeviceLimit` | 1 | 1 – 64 |
| `client.defaultRateBitsPerSec` | `defaultRateBitsPerSec` | 0 (без ограничения скорости) | бит в секунду |
| `client.defaultResetCycle` | `defaultResetCycle` | `none` | `none`, `daily`, `weekly`, `monthly` |
| `client.defaultInterfaceId` | `defaultInterfaceId` | 0 (нет) | id туннеля |

### Бот Telegram (`notify.*`) {#telegram-bot-notify}

| Ключ | JSON | По умолчанию | Значение и пределы |
|---|---|---|---|
| `notify.enabled` | `notifyEnabled` | выкл. | При включении нужен id чата. |
| `notify.botToken` | `notifyBotToken` | | Только запись: читается как `********`; отправка `********` сохраняет имеющийся. |
| `notify.chatId` | `notifyChatId` | | Куда идут сообщения. |
| `notify.kinds` | `notifyKinds` | нет | Виды событий для отправки через запятую. |
| `notify.lang` | `notifyLang` | `en` | `en` или `fa`. |
| `notify.apiServer` | `notifyAPIServer` | (собственный Telegram) | Заменяет `api.telegram.org`; начинается с `http://` или `https://`. |
| `notify.runTime` | `notifyRunTime` | `@daily` | Когда идёт периодический отчёт: строка crontab или `@hourly`, `@daily`, `@weekly`, `@monthly`, `@every 30m`. |
| `notify.backup` / `notify.backupTime` | `notifyBackup` / `notifyBackupTime` | выкл. | Отправлять базу в чат по этому расписанию (те же формы; не чаще раза в 10 минут; обязательно при включении). |
| `notify.cpuThreshold` / `notify.memoryThreshold` / `notify.outboundDownThreshold` | `notifyCPUThreshold` / `notifyMemoryThreshold` / `notifyOutboundDownThreshold` | 80 / 80 / 50 | Проценты, 0 – 100. Общие с ботом Bale. |
| `notify.backupLastAt` / `notify.backupLastSchedule` | | | Ведёт бот: когда ушла последняя автоматическая копия и по какому расписанию. |

### Бот Bale (`bale.*`) {#bale-bot-bale}

Bale — иранский мессенджер, чей Bot API совпадает с API Telegram. Его ключи повторяют телеграмные для своих бота и чата: `bale.enabled` (`baleEnabled`, нужен id чата), `bale.botToken` (`baleBotToken`, только запись), `bale.chatId` (`baleChatId`), `bale.kinds` (`baleKinds`), `bale.lang` (`baleLang`, по умолчанию `fa`), `bale.runTime` (`baleRunTime`, по умолчанию `@daily`), `bale.backup` / `bale.backupTime` (`baleBackup` / `baleBackupTime`, по умолчанию `@daily`) и `bale.backupLastAt` / `bale.backupLastSchedule`, ведомые ботом.

### Почта (`mail.*`) {#email-mail}

| Ключ | JSON | По умолчанию | Пределы |
|---|---|---|---|
| `mail.enabled` | `mailEnabled` | выкл. | При включении обязательны сервер, адрес отправителя (или имя пользователя) и получатель. |
| `mail.host` / `mail.port` | `mailHost` / `mailPort` | / 587 | порт 0 – 65535 |
| `mail.username` / `mail.password` | `mailUsername` / `mailPassword` | | пароль только для записи, как токен бота |
| `mail.from` / `mail.fromName` / `mail.to` | `mailFrom` / `mailFromName` / `mailTo` | | |
| `mail.encryption` | `mailEncryption` | `starttls` | `starttls`, `tls`, `none` |
| `mail.kinds` | `mailKinds` | нет | события для почты |

### Резервные копии {#backups}

| Ключ | JSON | По умолчанию | Пределы |
|---|---|---|---|
| `backup.everyHours` | `backupEveryHours` | 24 | 0 – 720; 0 выключено |
| `backup.keep` | `backupKeep` | 7 | 0 – 365 |

Пароль резервных копий — не настройка: это файл `backup.password` в `/var/lib/wui/keys/`, никогда не в базе и не в копии. Задаётся через `PUT /api/backups/password` (не меньше 10 символов).

### Сервис подписки (`sub.*`) {#subscription-service-sub}

Задаётся на странице настроек **Подписки** или `PUT /api/subscription`.

| Ключ | JSON | Значение |
|---|---|---|
| `sub.enabled` | `enabled` | Отдавать ссылки клиентов. |
| `sub.path` | `path` | Где отвечает сервис, по умолчанию `/subscribe/`. Действует со следующего запроса. |
| `sub.host` | `host` | Хост в каждой ссылке; пусто — адрес, по которому достали панель. |
| `sub.title` | `title` | Имя профиля в приложениях. |
| `sub.updateHours` | `updateHours` | Как часто приложениям велено забирать заново. |
| `sub.reverseProxyUri` | `reverseProxyUri` | Публичный префикс, когда впереди прокси. |
| `sub.listen` / `sub.port` / `sub.certFile` / `sub.keyFile` | `listen` / `port` / `certFile` / `keyFile` | Собственный слушатель (порт 0: порт панели). Применяется при запуске. |
| `sub.encode` | `encode` | Возвращать текстовые подписки в base64. |
| `sub.supportUrl` / `sub.profileUrl` / `sub.announce` | `supportUrl` / `profileUrl` / `announce` | Показываются в приложении клиента. |
| `sub.template` | `template` | Вид страницы клиента в браузере. |
| `sub.former` | `former` | До 5 прежних адресов, всё ещё отвечающих, чтобы старые ссылки работали. |

### Маршрутизация (`routing.*`) {#routing-routing}

Задаётся на странице **Маршрутизация** или `PUT /api/routing`: `routing.blockBitTorrent`, `routing.blockIps`, `routing.blockDomains`, `routing.blockPorts`, `routing.directIps`, `routing.directDomains`, `routing.defaultOutbound`, `routing.ipv4Domains`, `routing.failClosed`, `routing.splitMode`, `routing.splitList`, `routing.splitOutbound`. См. [Маршрутизацию](/ru/panel/routing).

### Ведутся самой панелью {#kept-by-the-panel-itself}

Их пишет панель, а не форма. Не редактируйте.

| Ключ | Что хранит |
|---|---|
| `engine.settings` | Настройки движка одним документом JSON (`GET` / `PUT /api/engine`). |
| `provider.warp`, `provider.nord`, `provider.pia` | Устройство WARP и учётные записи NordVPN и PIA. |
| `nodes.mtls_ca_cert`, `nodes.mtls_ca_key`, `nodes.mtls_client_cert`, `nodes.mtls_client_key` | Удостоверяющий центр узлов и клиентский сертификат этой панели. |
| `nodes.mtls_trust_ca` | Удостоверение, которое должна предъявлять управляющая панель (`POST /api/nodes/mtls/trust`). |
| `nodes.panelTag` | Метка этой панели на узлах 3x-ui и Pasarguard. |
| `sharing.historyImport` | Что журнал сервера прочитан в запись общего доступа. |
| `usage.files_since` | С какого времени считается расход по файлам. |

`auth.jwt_secret` упразднён: с 3.0 ключ сессий — файл `/var/lib/wui/keys/session.key`, а строка удаляется при запуске.

## Пути {#paths}

| Путь | Что |
|---|---|
| `/usr/local/bin/wui` | Панель. |
| `/usr/local/bin/w-ui` | Меню. |
| `/etc/systemd/system/wui.service` | Юнит. `wui-l2tp`, `wui-firewall` и `wui-update` — root-помощники рядом. |
| `/etc/wui/` | `wui.env`, `db.env`, `certs/`, `install-result.env`. |
| `/var/lib/wui/` | `wui.db`, `keys/`, `openvpn/`, `l2tp/`, `geoip/`, `hops/`, `history.gob`. |
| `/var/lib/wui/keys/` | Ключ подписи сессий и пароль копий. Не архивируются и не перезаписываются восстановлением. |
| `/var/backups/wui/` | Плановые копии. |
| `/var/log/wui/` | Журнал банов fail2ban. |
| `/root/.acme.sh/` | acme.sh и состояние продления. |

## Разбор: перевести панель на другой порт {#walkthrough-move-the-panel-to-another-port}

1. Откройте **Настройки → Общие**, задайте порт и сохраните. Или на сервере: `wui setting set --port 2087`.
1. Перезапустите панель: кнопка **Перезапустить** или `systemctl restart wui`.
1. Откройте новый адрес. `wui setting show` печатает его как `listen`, `port` и `basePath`.
1. Если включён файрвол, сначала откройте новый порт: `w-ui` → 23.
