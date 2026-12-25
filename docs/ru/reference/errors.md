---
description: "Все сообщения, которые могут показать панель, установщик, скрипт обновления и меню w-ui, что каждое значит и что с ним делать."
---

# Ошибки {#errors}

Каждая ошибка W-UI — это предложение, называющее, что не так. Здесь они перечислены все по месту, где встречаются, с тем, что каждая значит и что делать. Сообщения приведены дословно; `…` обозначает меняющееся значение (имя, число, путь).

## Где появляются ошибки {#where-errors-appear}

| Где | Как |
|---|---|
| **Панель** | Красное всплывающее уведомление, а для введённого вами поля — сообщение под этим полем. |
| **API** | JSON: `{"error": "…", "code": "…"}`; для одного поля ещё и `"field": "name"`. Статус `400` — неверный ввод, `401` — не выполнен вход, `403` — отказано, `404` — нет такого, `413` — слишком большое, `429` — заблокировано на время, `503` — база занята (повторите), `500` — вина самой панели (подробности в журнале, никогда не в ответе). |
| **Журнал панели** | `journalctl -u wui`. `level=ERROR` — что-то не удалось; `level=WARN` — стоит знать; оба несут `error=` с причиной. |
| **Установщик** | `error: …` красным, и установка останавливается. Всё до этого сделано, после — ничего. |
| **`update.sh`** | То же; неудачное обновление оставляет работать старую панель. |
| **Меню `w-ui`** | `[ERR] …` красным. |

### Коды ошибок {#error-codes}

`code` рядом с отказом неизменен: скрипт может различать случаи по нему, а предложение может меняться.

| Код | Значение |
|---|---|
| `invalid` | Ввод неверен; предложение (и `field`, когда есть) говорит, какой. |
| `notFound` | Названного нет, или вызывающему его видеть нельзя. |
| `capacity.insufficient` | Для этого изменения не хватает пользователей. |
| `tokens.none` / `tokens.insufficient` | Нет API-токенов или не осталось для выпуска. |
| `tokens.resellerCannotIssue` | Токены реселлера выпускает его администратор. |
| `operator.paused` | Оператор или кто-то выше него приостановлен. |
| `client.deviceLimit` | Лимит устройств вне диапазона. |
| `interface.addressesExhausted` | У туннеля не осталось адресов. |
| `database.busy` | Базу держало другое изменение; ничего не изменено. Повторите через несколько секунд. |
| `internal` | Вина самой панели, записана в журнал под номером, указанным в предложении. |

Ошибка с текстом **internal error** — это баг или сломанный сервер, а не плохой ввод: найдите в `journalctl -u wui -n 50` строку, начинающуюся с `request failed`, и сообщите о ней с этой строкой.

### Коды проблем {#problem-codes}

Некоторые неисправности — не ответ на запрос, а состояние сервера. Их показывает **Обзор**, а `GET /api/problems` перечисляет, у каждой постоянный код:

| Код | Значение | Что делать |
|---|---|---|
| `loop.failed` | Последний проход цикла применения ограничений не удался. | `journalctl -u wui -n 50`; см. [Движок применения ограничений](#the-enforcement-engine). |
| `enforce.failed` | Не удалось записать таблицу файрвола. | Проверьте, что `nft` работает и модули ядра загружены. |
| `usage.notWritten` | Расход не удалось записать в базу. | Место на диске; для PostgreSQL — что сервер работает. |
| `limit.disconnectFailed` | Не удалось отключить устройство, удерживаемое из-за слишком большого числа подключений. | В подробностях сказано, какой туннель; перезапустите его. |
| `node.unreachable` | Узел не ответил. | Проверьте, что узел работает и доступен с этого сервера. |
| `node.limitPartial` | Сессии узла подсчитать не удалось, поэтому лимиты подключений считались без него. | Как выше; снимается, когда узел ответит. |
| `tunnel.down` | Включённый туннель не работает. | **Перезапустить** туннель; его ошибка говорит, почему он остановился. |

## Вход и сессии {#signing-in-and-sessions}

| Сообщение | Значение | Что делать |
|---|---|---|
| `incorrect username or password` | Одно из них неверно. Ответ одинаков для обоих намеренно, чтобы имя нельзя было угадать отдельно. | Проверьте оба. Сброс: `w-ui` → 7 или `wui admin reset --username NAME`. |
| `that code is not right` / `that code is not right. Check your phone's clock is correct and try the next one.` | Двухфакторный код не подошёл. Код действует 30 секунд; телефон с уходящими часами выдаёт коды, которые сервер отклоняет. | Дождитесь следующего кода. Включите автоматическое время на телефоне. Потерян аутентификатор: `w-ui` → 7 и ответьте **y** на отключение двухфакторной аутентификации. |
| `that password or code is not right` | Включение или выключение двухфакторной аутентификации требует текущий пароль (и код, если включена). | Введите заново. |
| `too many attempts from this address; try again in … ` (429) | Вход ограничивается по адресу и учётной записи после повторных неудач. | Подождите указанное время. Если это были не вы, `w-ui` → 22 покажет, кто стучится. |
| `your session has ended; sign in again` | Токен не прислан или нет cookie токена; токен, скопированный из одного браузера в другой, сам по себе не работает. | Войдите заново в этом браузере. |
| `this needs a signed-in administrator, not an API token` (403) | API-токен, то есть машинный, попытался сделать то, что может только администратор: учётная запись или двухфакторная аутентификация самого администратора, выпуск токенов, резервные копии, регистрация узлов, настройки панели, перезапуск. | Сделайте это, войдя в панель. Токен — для автоматизации и для другой панели, использующей эту как узел. |
| `too many requests` (429, subscription link) | Этот адрес запросил много несуществующих ссылок подписки: сканирование. Настоящие ссылки по-прежнему отдаются; замедляется только угадывание. | Подождите время из `Retry-After`. |
| `session expired, sign in again` | Срок токена истёк (Настройки → Общие → Длительность сеанса), или он выпущен не этой панелью. | Войдите заново. |
| `you were signed out everywhere; sign in again` | После выпуска этого токена изменили пароль или вышли везде. | Войдите заново. |
| `that access token is not valid` | API-токен `wui_…`, отозванный или никогда не существовавший. | Выпустите на странице API или `wui token issue --name NAME`. |
| `not signed in` | `/api/auth/me` вызван без сессии. | Войдите. |
| `the current password is incorrect` (403) | Для смены пароля нужен старый. | Введите заново; забыт: `w-ui` → 7. |
| `the new password must be at least 8 characters` | Новый пароль слишком короткий. | Выберите длиннее. |
| `a username of at least 3 characters` / `that username is too long` / `a username uses letters, digits, and - _ . only` / `"…" is taken` | Те же правила, что у нового оператора, без учёта регистра. | Другое имя. |
| `give a new username, a new password, or both` | Форма изменения отправлена пустой. | Заполните то, что нужно изменить. |

## Запросы, которые панель не может прочитать {#requests-the-panel-cannot-read}

| Сообщение | Значение | Что делать |
|---|---|---|
| `the request body could not be read as JSON` | Тело не является корректным JSON. | Из скрипта: проверьте кавычки; отправляйте `Content-Type: application/json`. Из панели: перезагрузите страницу; это расхождение версий. |
| `the request had no body` | POST/PUT пришёл пустым. | Отправьте документ. |
| `that request is too large` (413) | Тела ограничены 1 МБ; у загрузок (резервные копии, профили) свои, большие лимиты. | Для резервной копии используйте эндпоинт загрузки; для прочего запрос неверен. |
| `this request carried a field this server does not know: …. The panel and its interface are probably different versions` | В JSON есть ключ, ненужный серверу. | Перезагрузите панель после обновления; из скрипта уберите поле. |
| `unsupported language "…"; available: …` | `/api/i18n/xx` для языка, которого нет в поставке. | Используйте `en`, `fa`, `ru`, `tr` или `zh`. |
| `that is not a range this panel keeps. Ask for 5m, 1h, 6h, 24h, 48h or 7d` | Историю запросили за окно, которого в хранилище нет. | Используйте одно из этих. |
| `action must be enable, disable or delete` | Массовое действие с неизвестной командой. | Одна из трёх. |
| `no file was sent` / `that file could not be read: it did not arrive whole, or was not sent as a file` | Загрузка без файловой части или оборванная в пути. | Прикрепите файл и отправьте снова. |
| `that file is larger than %d MB, the largest backup this panel accepts` (413) | Загрузка больше самого крупного архива, который читает панель. | Такой большой файл — не резервная копия W-UI; проверьте, тот ли файл. |
| `this panel runs without permission to replace its own binary, and the update helper is not installed on this server. …` (412) | Панель работает без привилегий, а на этом сервере ещё нет `wui-update.path`: любой сервер, установленный до 2.3.2. | Выполните один раз от root команду из сообщения: `bash <(curl -fsSL https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/update.sh)`. |
| `this build carries no release-signing key, so it will not install an update` / `the downloaded panel is not signed by this project` / `that release has no signature beside its build` / `that release has no build for …` / `could not reach the release list: …` / `this project has published no releases yet` / `the release list answered …` / `already on the newest release` | Обновление из панели. Ничего не изменено. | Попробуйте позже или обновите через `update.sh`. |
| `the update helper did not answer. Check it on the server: systemctl status wui-update.path wui-update.service` / `could not ask the helper: …` / `the new panel did not start: …` | Помощник не сработал; старая панель продолжает работать. | Выполните показанную команду. |
| `the update helper did not answer. Check it on the server: …` | Релиз оставлен помощнику, и в течение двух минут никто не ответил. | `systemctl status wui-update.path wui-update.service`; `journalctl -u wui-update -n 30`. |
| `… is not newer than the installed …; nothing was installed` | Помощник отказывается делать шаг назад, даже подписанный. | Делать нечего; панель остаётся на своей версии. |
| `an update is already being installed` (409) | *Установить* нажали, пока установка уже идёт — в другой вкладке или до перезагрузки страницы. | Подождите: диалог показывает идущую, и страница перезагрузится, когда она закончится. |
| `the download stopped at … of … bytes` | Соединение с GitHub закрылось раньше, чем релиз пришёл целиком. Ничего не установлено. | Нажмите *Повторить*; если маршрут сервера до GitHub ненадёжен, попробуйте в более тихий час. |
| `the panel's database was busy writing another change and did not free up in time, so nothing was changed. Try again in a few seconds` | Базу держало другое крупное изменение (503, код `database.busy`). | Подождите несколько секунд и повторите. |

## Клиенты {#customers-clients}

| Сообщение | Значение | Что делать |
|---|---|---|
| `name is required` | Имя пустое. | Задайте клиенту имя. |
| `at most … characters` / `no line breaks or control characters` | Имя клиента или устройства либо заметка длиннее своей колонки (имя 128, устройство 64, заметка 512) или содержит перенос строки. | Сократите; держите в одну строку. |
| `choose at least one server for this customer` | Не отмечен ни один интерфейс. | Отметьте туннели, которыми клиент может пользоваться. |
| `Not found: …` | Id интерфейса, которого нет; обычно устаревшая страница после удаления. | Перезагрузите; выберите существующий туннель. |
| `one of those interfaces does not exist` / `choose at least one interface` | То же при массовом создании. | Отметьте хотя бы один интерфейс; перезагрузите, если один удалён. |
| `device limit must be between 0 and 50` | **Пользователи**: одновременные подключения; 0 — без ограничений. | Число в этом диапазоне. |
| `… devices requested; at most … per customer` | Файлы устройств ограничены 64. | Меньше устройств у этого клиента. |
| `expiry is in the past` | Дата окончания уже прошла. | Выберите будущую дату или оставьте пустой для бессрочного. |
| `unknown reset cycle "…"` | Цикл сброса трафика панели неизвестен. | `none`, `daily`, `weekly` или `monthly`. |
| `the duration cannot be negative` | Число дней «с первого использования» меньше нуля. | Ноль или больше. |
| `this customer already has a device called "…"` | Имена устройств уникальны в пределах клиента. | Другое имя. |
| `there is no group called "…"` | Правило или массовое действие назвало несуществующую группу. | Сначала создайте группу или исправьте имя. |
| `a group called "…" already exists` / `a group needs a name` / `that name is too long` | Название группы занято, пустое или слишком длинное. | Выберите другое; не более 64 символов. |
| `a tag prefix can only contain letters, digits, - and _` / `a tag cannot contain a comma or a space` | В префиксе массового создания или теге недопустимый символ. | Используйте буквы, цифры, `-` и `_`. |
| `a username and password only apply when the customer is on an OpenVPN or L2TP tunnel` | Учётные данные введены для клиента без отмеченного туннеля OpenVPN или L2TP. | Отметьте туннель OpenVPN или L2TP или оставьте поля пустыми. |
| `an OpenVPN username is 3 to 48 characters` / `an OpenVPN username can only contain letters, digits, - _ . and @ (found "…")` | Имя пользователя нарушает правила. | Например `roya` или `roya.k`. |
| `two users were given the same username "…"; each logs in as themselves` | Две строки на вкладке «Учётные данные» несут одно имя пользователя. | Своё у каждого пользователя. |
| `the username "…" is already used on …` | Имена уникальны в пределах туннеля OpenVPN. | Другое имя. |
| `an OpenVPN password is 6 to 64 characters` / `an OpenVPN password cannot contain spaces` | Пароль нарушает правила. |  |
| `a subscription id is 8 to 64 characters` / `a subscription id can only contain letters, digits, - and _ (found "…")` | Id подписки, введённый на вкладке «Учётные данные». | Например `roya-2024-link` или оставьте пустым, чтобы он сгенерировался. |
| `that subscription id cannot be used; choose another, or leave it empty for one to be drawn` | Каждая ссылка уникальна по всей панели; чья она, не сообщается. | Другой id или никакой. |
| `too many subscription ids refused; wait a while, or leave it empty for one to be drawn` | Пять занятых id за час от одного реселлера: способ выведать, какие ссылки существуют. | Оставьте пустым. |
| `device limit reached` (400) | У клиента уже 64 файла устройств — максимум. | Удалите устройство. |
| `address pool exhausted` (400) | В подсети туннеля нет свободного адреса. | Подсеть больше на интерфейсе или другой интерфейс. |
| `no interfaces configured; create one before adding customers` (log) | Клиента создали раньше любого туннеля. | Сначала создайте интерфейс. |
| `every address on … is in use. Give it a wider subnet, or remove devices that are no longer needed` | Для нового устройства не осталось адреса. | То, что сказано. |
| `this customer already has … devices (…), which is the most one can hold` | Лимит устройств одного клиента. | Удалите устройство. |
| `customers cannot be added to a … inbound (…) of a 3x-ui panel` / `the inbound … was removed on its 3x-ui panel` | Этот вход узла не принимает клиентов. | Выберите другой туннель. |
| `no clients selected` / `… clients selected, limit is 1000` / `nothing to change` / `unknown action …` | Массовое действие без выбора, со слишком большим выбором или без дела. | Выберите до 1000 и задайте изменение. |
| `refusing to bulk delete … clients` | Эту группу клиентов нельзя удалить одним шагом. | Выберите их и удалите. |
| `how many is between 1 and 200` / `a name prefix is required for this naming` / `the prefix and postfix together are at most 48 characters` | Массовое создание. | Исправьте названное поле. |
| `created … of … before failing: …` | Массовое создание прервалось на части. Уже созданные клиенты остаются. | Прочитайте причину после двоеточия; создайте остальных. |
| `an L2TP password is printable characters with no spaces, quotes, # or backslash` | Пароль сломал бы файл секретов сервера. | Уберите эти символы. |
| `no customer called …` | Бот или запрос назвал несуществующего клиента. | Проверьте имя. |
| `no devices to configure` / `no configuration could be produced for …: its interfaces are not running` | У клиента нет устройств, или ни один его туннель не работает. | Добавьте устройство или запустите туннель. |
| `no key of kind …` | API попросили сгенерировать несуществующий тип ключа. | Используйте тип, который предлагает запрос. |
| `the traffic allowance can be at most 1 PiB` / `the duration can be at most … days` / `that is more than a hundred years` / `that is more than a pebibyte` / `kind is time or traffic` | Добавление времени или трафика с невозможным значением. | Меньшее значение. |
| `days must not be zero` / `no group named` / `the new name cannot be empty` / `group names are limited to 64 characters` / `that name is not available` / `which group?` | Действие над группой. | Исправьте значение. |
| `the file contains no clients` / `unknown conflict policy …` | Импорт. | Файл с клиентами и политика, которую предлагает форма. |
| `one of those files does not belong to this customer` / `this customer has no files to rotate` / `this customer holds no … file to rotate` / `a protocol is …, …, …, …, … or …` | Создание новых ключей для выбранных файлов. | Выберите файлы этого клиента. |
| `this customer has no user …` | Запрос назвал пользователя тарифа, которого в нём нет. | Перезагрузите клиента. |
| `each sale of yours is held to … days, so a customer needs an end date` / `each sale of yours is held to … days; this gives …` / `each sale of yours is held to … of traffic, so a customer needs a traffic limit` / `each sale of yours is held to … of traffic; this gives …` | Владелец или ваш администратор задал самую долгую и крупную продажу. | Не выходите за неё или попросите поднять. |
| `no users left` / `new credentials hand this plan on, and cost …; you have … left` | Ваши пользователи израсходованы. | Попросите ещё. |

### Передача клиентов другому оператору {#handing-customers-to-another-operator}

| Сообщение | Значение | Что делать |
|---|---|---|
| `no customers selected` | Ничего не отмечено. | Сначала отметьте клиентов. |
| `only the owner and an admin hand customers to another operator` / `an admin hands customers to themselves or their own resellers` / `customers go to an admin or a reseller` | Кто может передавать клиентов и кому. | Выберите разрешённого оператора. |
| `no operator …` / `… of the customers selected` | Оператора или части клиентов нет, или они не ваши. | Перезагрузите и выберите снова. |
| `the operator receiving them has no servers to sell; give them one first` | Получатель не смог бы их обслуживать. | Дайте ему сервер. |

## Реселлеры и операторы {#resellers-and-operators}

Что говорят реселлеру и что — владельцу на странице «Реселлеры».

### Собственная учётная запись реселлера {#a-reseller-s-own-account}

| Сообщение | Значение | Что делать |
|---|---|---|
| `your account has been switched off` | При входе: владелец выключил эту учётную запись. Все клиенты на ней тоже выключены. | Попросите владельца включить. |
| `your account has been switched off` / `your account's term has ended` / `your data allowance is used up` | При любом изменении: новый клиент, правка, сброс, новое устройство. Учётная запись приостановлена, поэтому её клиенты выключены и ничего в них нельзя менять до продления. Чтение по-прежнему работает. | Попросите владельца включить её, продлить дату или начать лимит заново. |
| `that server is not one of yours` | Выбранный сервер владелец не давал этому реселлеру или забрал. Клиенты, уже на нём, продолжают работать, их можно редактировать и переносить. | Выберите сервер из предложенного списка. |
| `this needs … at once and … of your … are free; remove or let a customer end, or ask for more` | Пользователи считаются местами одновременно, и свободных для этого клиента, его возобновления или дополнительных пользователей нет. Клиент на четырёх пользователей занимает четыре места. | Удалите клиента, дайте какому-то истечь, уменьшите пользователей клиента или попросите ещё. |
| `this needs … and you have … left; ask for more to be added` | Пользователи считаются расходуемыми единицами: создание клиента, продление и добавление пользователей тратят их, и назад они не возвращаются. | Попросите администратора или владельца добавить пользователей. |
| `your customers are counted in users, so each is for a number of users: give 1 or more` | Клиенту дали любое число пользователей сразу, а потолок пользователей такое не сосчитает. | Задайте клиенту число пользователей. |
| `too many subscription ids refused; wait a while, or leave it empty for one to be drawn` | За час выбрали пять уже занятых id подписки. | Оставьте id пустым; клиенту выберут сами. |
| `this part of the panel is the owner's` | Страница или запрос только для владельца. На узле v2.0.0–v2.6.0 так же отклоняется каждый запрос управляющей панели, и она показывает узел недоступным. | На таком узле: один раз `w-ui update` на сервере узла. |

### Страница «Реселлеры» {#the-resellers-page}

| Сообщение | Значение | Что делать |
|---|---|---|
| `only the panel's owner manages operators` | Добавлять, менять и удалять реселлера может только владелец. | Войдите как владелец. |
| `a username of at least 3 characters` / `a username uses letters, digits, and - _ . only` / `"…" is taken` | Имя нарушает правила или занято другим оператором в любом регистре. | Выберите другое; кнопка генерации подберёт подходящее. |
| `a password of at least 8 characters` | Пароль слишком короткий. | Используйте кнопку генерации. |
| `a term of 1 to … days` | Режиму *На паузе* задано число дней вне диапазона. | Введите от 1 до 3650 или выключите *На паузе* и выберите дату. |
| `another reseller's customers are already filed under "…"` | Двух реселлеров в одной группе не различить в списке клиентов. | Выберите другое название группы. |
| `"…" is one of this reseller's own groups` | Группа скрылась бы от реселлера вместе с владельческой, и его собственная группа пропала бы с его страницы. | Выберите другое название. |
| `a reseller's customers have to be filed under something` | Группу очистили. | Введите название группы. |
| `one of those servers no longer exists` | Сервер удалили, пока был открыт диалог. | Откройте диалог заново. |
| `one of those servers is on a machine reserved for another operator` | Узел, на котором он работает, закреплён за другим реселлером. | Выберите сервер на другом узле или смените владельца узла. |
| `the panel has one owner and it cannot be handed over from here` / `the owner's role cannot be changed` / `the owner cannot be switched off` / `the panel's owner cannot be deleted` | Владелец — единственная учётная запись, которую нельзя понизить, приостановить или удалить. | — |
| `change your own account from the security settings, not from here` / `you cannot delete the account you are signed in with` | Строка самого владельца с этой страницы не редактируется. | Настройки → Безопасность. |
| `… has … customers: say whether to keep them under your own account or delete them with the operator` | Удаление реселлера с клиентами требует решения о них. | Выберите *Оставить их, перенести ко мне* или *Удалить их тоже*. |
| `only the owner grants pages` / `only the owner and admins manage resellers` / `this page is not one of yours` / `could not check your pages` | Оператор использовал страницу или действие, которых ему не давали. | Попросите страницу у владельца. |
| `you have no API tokens: an admin is given them by the owner, a reseller is issued one by their admin` / `a reseller's API tokens are issued by their admin: ask your admin for one` / `you have no tokens left to issue; ask the owner for more` | Токены передаются сверху вниз. | Попросите того, кто над вами. |
| `this needs you signed in, not an API token` | Действие только для вошедшего человека. | Сделайте это в панели. |
| `give the token a name of up to 64 characters, so you know what it is for` / `a token lasts up to 365 days, or 0 for no end` / `tokens are given as a number from 0 to …` / `token capacity is an admin's; a reseller's tokens are issued by their admin` | Форма токена. | Исправьте значение. |
| `users are given as a number from 0 to …` / `a reseller under an admin with a user ceiling is given a number of users` / `that is … more users than you have free (…)` / `only users the reseller has not used can be taken back: …` | Раздача пользователей. | Число в пределах того, что у вас есть. |
| `that server is not one of yours to hand down` / `that is more traffic than you have left to hand down` | Администратор дал реселлеру больше, чем имеет сам. | Давайте только то, что у вас есть. |
| `only an admin can be let see every customer or every server` / `only the owner lets an admin see past their own customers and servers` / `an admin may create resellers only` / `an admin cannot change a reseller's role` / `only the owner sets how many tokens an admin has` / `… is not a role this panel has` / `… is not a page that can be granted` | Право, доступное только владельцу, или неизвестное значение. | Обратитесь к владельцу. |
| `the longest sale is 0 (no rule) to … days` / `the most traffic one sale gives is at most a petabyte` / `your own sales are held to … days, so your reseller's are too: 1 to …` / `your own sales are held to a traffic limit, so your reseller's are too, no larger than yours` / `a new link or password costs you users, so it costs your reseller too` | Правила продаж реселлера не могут быть мягче ваших. | Задайте их в пределах своих. |

### Перенос реселлера {#moving-a-reseller}

Владелец переносит реселлера вместе со всеми клиентами под другого администратора. См. [Реселлеры](/ru/panel/operators). `POST /api/admins/{id}/move` с `dryRun` говорит, что произошло бы.

| Сообщение | Значение | Что делать |
|---|---|---|
| `only the panel's owner moves a reseller to another admin` | Попытался администратор или реселлер. | Войдите как владелец. |
| `only a reseller is moved under an admin` / `no operator …` | Переносимая учётная запись не реселлер или пропала. | Выберите реселлера. |
| `the reseller is already there` | Цель — там, где он уже есть. | Выберите другую. |
| `that admin no longer exists` / `a reseller goes under an admin, or back to you` | Цели нет или это не администратор. | Выберите администратора или прямо под собой. |
| `that admin is paused, and every customer of … would go off with them` | Перенос под приостановленного администратора отключил бы всех. | Сначала возобновите администратора. |
| `counting the past usage would use up the traffic of … and pause them` | **Учитывать прошлый трафик** исчерпало бы лимит администратора. | Не включайте или поднимите лимит. |
| `that admin has a user ceiling and … has none; give the reseller a number of users first` | Администратор считает пользователей, а у реселлера числа нет. | Дайте реселлеру пользователей, затем переносите. |
| `that admin has … users free, and … was given …` | У нового администратора не хватает свободных пользователей. | Дайте администратору больше или уменьшите число реселлера. |
| `the reseller was moved by someone else just now; try again` | Два переноса одновременно. | Перезагрузите и повторите. |

### Время и трафик многим сразу {#time-and-traffic-for-many-at-once}

| Сообщение | Значение | Что делать |
|---|---|---|
| `select the customers first` | Ничего не выбрано; без выбора ничего не меняется. | Отметьте клиентов или заголовок и *Выбрать все*. |
| `enter an amount of time` / `enter an amount of traffic` | Все поля пустые или 0. | Введите месяцы, дни или часы либо ТБ, ГБ или МБ. |
| `… is a number of zero or more; choose add or take back for the direction` | Отрицательное или нечисловое значение. | Введите сумму как есть и выберите *Забрать*, чтобы вычесть. |
| `… customers selected; at most … at once` / `more than … customers match; narrow the filter` | Выбор больше, чем принимает один запрос. | Отфильтруйте до меньшего: по группе, статусу или поиску. |

### Многие реселлеры сразу {#many-resellers-at-once}

| Сообщение | Значение | Что делать |
|---|---|---|
| `no resellers selected` / `… resellers selected; at most … at once` | Выбор пуст или больше, чем принимает один запрос. | Выберите снова; очень большой разбейте. |
| `the panel's owner is not changed from a selection` / `your own account cannot be part of a selection; change it from the security settings` | Строка владельца никогда не меняется массово. | Меняйте в Настройки → Безопасность. |
| `a panel administrator has no ceiling to change` | Продление, потолок или серверы относятся только к реселлерам. | Не включайте администраторов в выбор. |
| `give the traffic allowance, or 0 for no limit` / `give the customer limit, or 0 for no limit` / `choose at least one server` | Не задано значение, нужное действию. | Заполните в диалоге. |
| `say whether to keep their customers under your own account or delete them too` | Массовое удаление реселлеров требует того же решения, что и одного. | Выберите *Оставить их, перенести ко мне* или *Удалить их тоже*. |

## Интерфейсы (туннели) {#interfaces-tunnels}

| Сообщение | Значение | Что делать |
|---|---|---|
| `the endpoint host can only contain letters, digits, . and - (found "…")` / `the endpoint host is too long` / `an IPv6 endpoint goes in brackets, as in [2001:db8::1]` | То, что идёт в строку Endpoint файла каждого клиента: имя хоста или адрес, ничего другого. | `vpn.example.com`, `203.0.113.5` или `[2001:db8::1]`. |
| `DNS "…" is not an IP address; give one or more, separated by commas` | Поле DNS содержит адреса резолверов. | `1.1.1.1` или `1.1.1.1, 8.8.8.8`. |
| `a device name is at most 15 characters` / `a device name can only contain letters, digits, . - and _ (found "…")` | NAT-интерфейс — это имя устройства ядра. | `eth0`, `ens3`. |
| `a tunnel needs a name` / `name is required` | Имя пустое. | Дайте туннелю имя. |
| `a tunnel called "…" already exists on …` / `a tunnel called "…" already exists on this server` | Имена уникальны в пределах сервера. | Другое имя. |
| `a tunnel name is at most 15 characters; "…" is …` / `a tunnel name can only contain letters, digits, - and _ (found "…"); it names a network device, not a host` | Имя становится устройством ядра (`wg0`); вписанный сюда домен не дал бы его поднять. | Например `wg0` или `ir443`; домен идёт в **Конечная точка**. |
| `… overlaps …, the subnet of tunnel "…"; every tunnel on a server needs its own range` | Два туннеля на одном диапазоне дают ядру два маршрута к одним адресам. | Другой диапазон, например `10.67.0.0/16`. |
| `… overlaps … on …, a network already on this server — another program's, such as Docker or another VPN, or the server's own; pick a range nothing here uses` | Диапазон уже есть на одном из сетевых устройств машины: мост Docker, интерфейс другого VPN, собственная сеть сервера. Туннель на нём забрал бы этот трафик в туннель. | Диапазон, который на сервере ничем не занят; `ip -brief address` показывает, что там есть. |
| `"…" is too small for the … devices on this tunnel` | Новая подсеть не вместит уже выданные устройства. | Больший диапазон. |
| `unknown protocol "…"` | API передали протокол, который панель не обслуживает или которого нет у узла. | `wireguard` или `openvpn`. |
| `no driver available for "…" on this server` | Здесь нет ядра или бинарника для этого протокола (`wg`/`awg`/`openvpn`). | Установите: перезапустите установщик. |
| `listen port … is out of range` | Порт вне диапазона. | 1–65535. |
| `port … is already in use on this server (…).` `Something else is listening there — another VPN, or another program.` `Choose a different port` | Порт UDP/TCP не удалось занять. | Другой порт или остановите то, что держит этот (`ss -lunp`). |
| `the panel is not allowed to bind port … (…). ` | Ниже 1024 без capability. | Юнит установщика даёт `CAP_NET_BIND_SERVICE`; самодельному юниту она тоже нужна. |
| `subnet "…": …` | Не CIDR или слишком маленькая. | Например `10.9.0.0/24`. |
| `endpoint host is required` / `endpoint host is required; it is what clients dial` | Адрес, к которому подключаются клиенты. | Публичное имя или адрес сервера. |
| `"…" needs a port, as in vpn.example.com:51820` / `"…" has no host part` / `"…" is not an address the panel can read` | Некорректная конечная точка или хост. | Напишите имя хоста или адрес; порт добавляйте, только где поле его просит. |
| `MTU … is out of range (576-9000)` | Размер пакета вне того, что допускает туннель. | Введите число из диапазона; см. [Интерфейсы](/ru/panel/interfaces#sizing-the-mtu). |
| `AmneziaWG mode applies to WireGuard only` / `unknown mode "…"` | AmneziaWG запросили для другого протокола, или режим неизвестен. | Используйте `standard` или WireGuard для AmneziaWG. |
| `a tunnel called … already exists on …` | Имена уникальны на сервере. | Другое имя. |
| `endpoint host is required; it is what clients dial` | **Конечная точка** пуста. | Имя хоста или IP. |
| `port … is already in use on this server (…). Something else is listening there — another VPN, or another program. Choose a different port` | Порт держит что-то другое. | Другой порт или остановите это (`ss -ltnup`). |
| `the panel is not allowed to bind port … (…). Ports below 1024 need CAP_NET_BIND_SERVICE` | У самодельного юнита нет capability. | Добавьте её или выберите порт выше 1024. |
| `… … is already the … port of the tunnel … on this server` / `… … is already the port of the tunnel … on this server` / `… … is held by IPsec, L2TP or PPTP themselves; choose another port, or … for the standard one` | Порт занят другим туннелем. | Другой порт. |
| `OpenConnect's DTLS needs UDP … too, or turn DTLS off` / `L2TP needs UDP 1701 and nothing else can hold it` / `PPTP needs TCP 1723 and nothing else can hold it` | Протоколу нужен и этот порт. | Освободите его или сделайте то, что сказано. |
| `transport must be udp or tcp, not …` / `only OpenVPN and WireGuard have a choice of transport` | Поле транспорта. | `udp` или `tcp`, или не указывайте. |
| `advanced WireGuard options apply to WireGuard tunnels only` / `obfuscation settings apply to AmneziaWG tunnels only` / `a pre-shared key applies to L2TP tunnels only` / `L2TP without IPsec applies to L2TP tunnels only` / `these settings apply to OpenConnect tunnels only` / `ways of signing in apply to IKEv2 tunnels only` | Прислана настройка другого протокола. | Уберите её из запроса. |
| `the pre-shared key is … to … printable characters, with no spaces, quotes, # or backslash` | Ключ L2TP. | Исправьте. |
| `an OpenConnect MTU is … to …; … leaves room for DTLS on most links` / `an … MTU is … to …; … leaves room for its headers` / `with S4 = … an MTU of … makes every data packet too big for the link; at most …, or lower S4 first` | MTU. | Значение из диапазона. |
| `… already has an … tunnel; a server carries one, because the clients use fixed ports` | L2TP, PPTP и IKEv2 — по одному на сервер. | Используйте имеющийся. |
| `… runs …; … needs W-UI 3.0 or later on the node. Update it first` / `… runs …; identifier ranges and I1-I5 need W-UI 3.0 or later on the node. Update it first` | Узел слишком старый. | Обновите узел. |
| `… is switched off; turn it on before putting a tunnel on it` | Узел выключен. | Включите его. |
| `unknown traffic reset cycle …` | Цикл сброса туннеля из API. | `none`, `hourly`, `daily`, `weekly` или `monthly`. |
| `a command may not contain a null byte` / `the hook is … characters; keep it under 4000` | PostUp или PostDown у WireGuard. | Сократите или очистите. |
| `an L2TP subnet is IPv4 with room for at least two devices` | Подсеть слишком мала. | /30 или крупнее. |
| `an inbound of a 3x-ui or Pasarguard node; change it on that panel` / `an inbound of a 3x-ui or Pasarguard node; remove it on that panel` | Принадлежит другой панели. | Делайте это там. |
| `choose the tunnel to move them to` / `there is no tunnel … to move them to` / `the tunnel … is on the server being removed; choose a tunnel on another` / `the tunnel … is an inbound of another panel; choose one of this panel's tunnels` / `customer(s) are on … and no other server: move them to another tunnel, or remove them` | Удаление туннеля или узла с клиентами. | Выберите другой туннель или удалите клиентов. |
| `no free internal subnet for the inbound` | Не осталось диапазона адресов для прокси-входа. | Удалите неиспользуемые туннели. |
| `this panel's own server cannot be removed` | Локальный сервер постоянен. | — |
| `… belongs to another panel and cannot be copied here` | Клонирование входа узла. | Сделайте его на той панели. |
| `… needs AmneziaWG, and this kernel has no …` | Обфусцированному режиму нужен модуль `amneziawg` или `amneziawg-go`. | Перезапустите установщик (он ставит оба); или обычный WireGuard. |
| `… already exists and belongs to another WireGuard …` / `… already exists and is not a tunnel this panel …` | Интерфейс ядра с этим именем уже есть и не наш. | Другое имя или удалите лишний интерфейс (`ip link del`). |
| `… did not come up within …` / `interface did not start` (log) | Драйвер не смог поднять линк. | `error=` в строке журнала: обычно порт, модуль или право. |
| `… still carries … interface(s); remove the server with its tunnels and customers, which does it in one step` | Удаление узла, у которого ещё есть туннели. | Используйте на узле **Удалить сервер**: он переносит или удаляет клиентов и туннели одним шагом (`POST /api/nodes/{id}/remove`). |
| `… device(s) still use "…"; remove it with its customers, which moves or removes them in the same step` | Удаление интерфейса с клиентами. | Используйте **Удалить туннель**: другие серверы клиентов сохраняются, а клиентов только этого туннеля переносят или удаляют (`POST /api/interfaces/{id}/remove`). |
| `an L2TP subnet is IPv4 with room for at least two devices (a /30 or larger)` | Диапазон IPv6 или слишком мал. | Диапазон IPv4 /30 или крупнее, например `10.77.0.0/16`. |
| `udp … is this tunnel's … port` | Второй порт, выбранный для туннеля, он уже использует. | Выберите другой порт. |
| `… is an inbound of a 3x-ui or Pasarguard node; change it on that panel, and it is read here within a minute` / `… is an inbound of a 3x-ui or Pasarguard node; remove it on that panel` | Вход принадлежит другой панели. | Меняйте или удаляйте там. |
| `a WireGuard profile is per device, because it carries that device's own key` | У API попросили один файл WireGuard на весь туннель. | Запросите файл устройства. |
| `… customer(s) are on … and no other server: move them to a tunnel on another, or remove them` | Удаляемый сервер — единственный у этих клиентов. | Выберите, куда их перевести, или удалите вместе с ним. |

### Скрытые транспорты {#stealth-transports}

| Сообщение | Значение | Что делать |
|---|---|---|
| `a WireGuard tunnel's transport is udp, veil, anchor, drift, relay, mold, bare or mirror, not …` | Транспорт неизвестен. | Один из этих. |
| `plain UDP is on the tunnel's own port and takes no other` / `a port of its own is needed for …, beside the tunnel's` / `port … is the tunnel's own; … needs one beside it` | Порт транспорта. | Задайте второй порт; для `udp` — никакого. |
| `only a standard WireGuard tunnel takes …; AmneziaWG's packets are its own` / `only a WireGuard tunnel's stealth transport takes a port of its own` | Протокол этого не принимает. | Используйте стандартный WireGuard. |
| `… is not an address or a range` | Запись списка прокси. | IP или CIDR. |

## Прокси-протоколы {#proxy-protocols}

Панель отклоняет значение с указанием поля, к которому оно относится. См. [Прокси-протоколы](/ru/panel/proxies).

### Любой прокси-вход {#any-proxy-inbound}

| Сообщение | Значение | Что делать |
|---|---|---|
| `native xray settings apply to an xray tunnel only` / `Hysteria2 settings apply to a Hysteria2 tunnel only` / `TUIC settings apply to a TUIC tunnel only` / `AnyTLS settings apply to an AnyTLS tunnel only` / `ShadowTLS settings apply to a ShadowTLS tunnel only` / `MASQUE settings apply to a MASQUE tunnel only` | API прислал блок одного протокола другому. | Присылайте только свой. |
| `only a native xray inbound carries xray settings` / `only a Hysteria2 inbound carries Hysteria2 settings` / `only a TUIC inbound carries TUIC settings` / `only an AnyTLS inbound carries AnyTLS settings` / `only a ShadowTLS inbound carries ShadowTLS settings` / `only a MASQUE inbound carries MASQUE settings` | То же при изменении. | Присылайте только свой. |

### Входы Xray {#xray-inbounds}

Сообщения из формы или API начинаются с `xray:`.

| Сообщение | Значение | Что делать |
|---|---|---|
| `xray: unknown variant …` / `xray: unknown transport …` / `xray: unknown security …` / `xray: unknown flow …` / `xray: unknown fingerprint …` / `xray: unknown alpn …` / `xray: unknown tls version …` / `xray: unknown mkcp header …` / `xray: unknown xhttp mode …` / `xray: unknown routing mode …` | Значение, которого API не предлагает. | Одно из предлагаемых формой. |
| `xray: reality is for vless or trojan, not …` / `xray: reality cannot wrap the … transport` | Reality нужны VLESS или Trojan поверх TCP, gRPC или XHTTP. | Смените вариант или транспорт либо используйте TLS. |
| `xray: reality needs a dest to borrow a handshake from` / `xray: reality needs at least one server name` / `xray: reality xver is 0, 1 or 2, not …` | **Сайт Reality** пуст или версия PROXY неверна. | Впишите сайт. |
| `xray: reality needs its key pair` / `xray: reality post-quantum needs its ml-dsa-65 pair` / `xray: shadowsocks needs its server key` / `xray: VLESS Encryption needs its key pair` / `xray: ECH needs its key pair` | Нет ключа, который создаёт панель. | Выключите и снова включите опцию или создайте вход заново. |
| `xray: VLESS Encryption is for vless, not …` / `xray: ECH is a TLS feature, not for …` / `xray: ECH needs a public (cover) name` | Опция не подходит. | Смените вариант или защиту; задайте имя. |
| `xray: a fallback is for vless or trojan, not …` / `xray: a fallback needs the tcp transport` / `xray: unknown fallback alpn …` / `xray: fallback xver is 0, 1 or 2, not …` | **Fallback-адреса**. | VLESS или Trojan по TCP. |
| `xray: shadowsocks needs one of its AES 2022 ciphers, not …` / `xray: shadowsocks takes no transport security` / `xray: shadowsocks is served over tcp` / `xray: unknown shadowsocks network …` | Настройки Shadowsocks. | AES-шифр 2022, без защиты, TCP. |
| `xray: a flow is for vless over tls or reality, not …/…` | Поток не подходит. | Оставьте поток панели. |
| `xray: tls needs a certificate, or the panel's own` | TLS без сертификата. | Вставьте его или укажите пути. |
| `the panel has no certificate in date for "…". Issue one for that name, set the server name to the one it has, or turn the panel's certificate off and give the inbound its own` / `the panel has no certificate in date for a TLS xray inbound; issue one, or give the inbound its own` (log) | **Использовать сертификат панели** включено, а сертификата на это имя у панели нет. | Выпустите его в меню `w-ui`, исправьте **Имя сервера (SNI)** или вставьте сертификат. |
| `only an inbound on the panel's own server takes the panel's certificate: its key would have to go to the node with it. Give this one a certificate of its own` | Вход находится на узле. | Выключите сертификат панели и дайте входу свой. |
| `xray: listen address … is not an IP` | **Адрес**. | IP или пусто. |
| `xray: unknown share address strategy …` / `xray: a custom share address needs an address` / `xray: a share address is a host only, no scheme, port or path` / `xray: subscription sort order cannot be negative` | Поля **Подписка**. | То, что сказано. |
| `xray: raw settings: …` / `xray: raw streamSettings: …` / `xray: raw sniffing: …` / `xray: xhttp extra: …` / `not a JSON object: …` | Сырое поле — не объект JSON. | Исправьте JSON или очистите. |
| `xray: unknown sockopt tproxy …` / `xray: unknown sockopt tcpcongestion …` / `xray: unknown sockopt domainStrategy …` / `xray: unknown sniffing target …` | Значения сокета или сниффинга. | Одно из предлагаемых формой. |
| `xray: unknown allocate strategy …` / `xray: allocate refresh cannot be negative` / `xray: allocate concurrency cannot be negative` | **Распределение портов**. | Исправьте значение. |
| `xray: external proxy …: …` / `a front needs a destination to dial` / `port … is out of range` / `unknown forceTls …` / `unknown fingerprint …` / `unknown alpn …` | Строка **Внешние прокси**; номер её называет. | Исправьте строку. |
| `xray: unknown geo mode …` / `xray: geo source must be an http or https URL` | **Гео-данные**. | Исправьте. |
| `xray: unknown routing domainStrategy …` / `xray: unknown dns queryStrategy …` / `xray: an outbound has no tag` / `xray: outbound tag … is reserved` / `xray: duplicate outbound tag …` / `xray: outbound … has unknown protocol …` / `xray: outbound … settings: …` / `xray: outbound … streamSettings: …` / `xray: routing rule … has no outbound` / `xray: routing rule … names unknown outbound …` / `xray: routing rule … has unknown network …` / `xray: routing rule … names unknown protocol …` | Собственная маршрутизация входа. | Исправьте названное правило или outbound. |

### Hysteria2, TUIC, AnyTLS, ShadowTLS и MASQUE {#hysteria2-tuic-anytls-shadowtls-and-masque}

Сообщение начинается с протокола, например `hysteria2: …`.

| Сообщение | Значение | Что делать |
|---|---|---|
| `tls: unknown certificate mode …` / `tls: unknown min version …` / `tls: unknown max version …` / `tls: the file mode needs a certificate and a key path` / `tls: the inline mode needs a certificate and a key` | Блок TLS. | Заполните оба или выберите самоподписанный. |
| `hysteria2: unknown obfs type …` / `hysteria2: obfs packet size cannot be negative` / `hysteria2: obfs min packet size cannot exceed max` / `hysteria2: obfs packet size is only for the gecko obfuscator` | Обфускация. | Исправьте значение. |
| `hysteria2: unknown masquerade type …` / `hysteria2: the proxy masquerade needs a URL` / `hysteria2: the file masquerade needs a directory` | Маскировка. | Заполните нужное. |
| `hysteria2: unknown bbr profile …` / `hysteria2: bandwidth cannot be negative` / `hysteria2: ignore-client-bandwidth and the up/down caps cannot both be set` | Полоса. | Задайте одно из двух. |
| `tuic: unknown congestion control …` / `tuic: unknown udp relay mode …` / `tuic: heartbeat cannot be negative` / `tuic: auth timeout cannot be negative` | Настройка TUIC. | Исправьте значение. |
| `shadowtls: unknown inner shadowsocks method …` / `shadowtls: handshake port out of range` / `shadowtls: unknown wildcard sni mode …` / `shadowtls: a per-SNI handshake needs a server name` / `shadowtls: per-SNI handshake port out of range for …` | ShadowTLS. | Исправьте значение. |

### Движки и агенты {#engines-and-agents}

Панель показывает их на туннеле и пишет в журнал; собственные строки агентов — в `journalctl` их [юнитов](/ru/panel/proxies#on-the-server).

| Сообщение | Значение | Что делать |
|---|---|---|
| `the xray engine service is not answering` / `the sing-box engine service is not answering` / `the MASQUE engine service is not answering` / `its report is stale` | Агент не запущен или перестал отчитываться. `yet; it is starting` значит «подождите». | Проверьте юнит и журнал агента. |
| `installing xray` / `installing the sing-box engine` / `installing the MASQUE engine` | Первый запуск. | Подождите. |
| `xray is not installed; put the xray binary on this server` / `sing-box is not installed; put the sing-box binary on this server` | Программы нет. | Запустите установщик без `--no-proxy-cores`. |
| `xray refused the config: …` / `sing-box refused the config: …` | Движок не принимает настройки этого входа. Он пропущен, остальные работают. | Текст после двоеточия называет настройку; обычно это сырое переопределение. |
| `… port … cannot be taken: …` | Порт входа занят другой программой. Не работает только этот вход. | Остановите её (`ss -lntup`) или смените порт. Попытка повторяется каждую минуту. |
| `xray did not stay up: …` / `sing-box did not stay up: …` / `xray stopped; starting it again` / `sing-box stopped; starting it again` | Движок завершился после запуска. Панель возвращается к рабочему состоянию и пробует снова через минуту. | `journalctl -u wui-xray -n 50` или `journalctl -u wui-singbox -n 50`. |
| `sing-box refused the config: …` | sing-box отклонил настройки; работающий продолжает работать. | Текст называет поле; часто путь к сертификату или правило набивки. |
| `starting xray: …` / `starting sing-box: …` / `writing the xray config: …` / `writing the sing-box config: …` / `writing the xray unit: …` / `writing the sing-box unit: …` | Агент не смог запустить движок. | `journalctl` юнита движка. |
| `preparing geo data: …` / `a geosite/geoip rule is set but … is not in …; place it there or set geo data to automatic` / `fetching …: …` / `the download was empty` / `the file is larger than the …-byte ceiling` | Гео-файлы. | Положите их или проверьте источник. |
| `adding devices: …` / `removing devices: …` / `building the devices to add: …` | xray отклонил изменение на лету; на следующем проходе его перезапустят. | При повторении смотрите журнал xray. |
| `a device cut off is still connected and nothing else ends it; restarting xray` | Отключённый клиент оставался на открытом соединении, которое ядро не смогло оборвать. | Ничего: все на xray переподключатся через мгновение. |
| `could not end the connections of devices cut off` / `this server's kernel cannot end a connection` | Отключённый клиент может оставаться на открытом соединении до перезапуска xray. | Ничего; если дело в ядре, более новое обрывает их сразу. |
| `an xray device was left out: it has no identity` (log) / `an xray device was left out: its identity is not unique` (log) | Повреждённое устройство. | Удалите и добавьте снова. |
| `could not read the panel's routing for native xray; this inbound keeps its own` (log) | База не читалась. | Проверьте базу панели. |
| `reading the panel's state: …` / `the panel's state was refused: …` / `state version …, this build reads …` | Агент и панель не совпадают. | Перезапустите агента после обновления. |
| `could not read xray's usage` (log) / `could not read sing-box usage` (log) / `could not read MASQUE usage` (log) / `could not write the report` (log) | Подсчёт не удался на этом проходе. | Проверьте движок и диск. |
| `reconciling the MASQUE server: …` / `opening the tunnel device: …` / `listening on udp …: …` / `the inbound carries no certificate` / `loading the certificate: …` / `enabling ip forwarding: …` / `has no host address` | Вход MASQUE не запустился. | Порт UDP, `/dev/net/tun`, сертификат или подсеть. |
| `a device has no valid overlay address; skipped` (log) / `could not proxy a device` (log) / `could not assign an address` (log) / `could not advertise the route` (log) / `the MASQUE listener stopped` (log) | Сессии MASQUE. | `error=` называет причину. |
| `protocol "…"` | Окно QR или информации клиента с устройством sing-box или MASQUE; ограничение 3.4.4. | Используйте страницу подписки клиента. |

## Хосты и группы хостов {#hosts-and-host-groups}

| Сообщение | Значение | Что делать |
|---|---|---|
| `a host has to belong to an interface` / `there is no interface …` | Хост не называет туннель или называет исчезнувший. | Выберите туннель. |
| `give the host a name so the list can be read later` / `give the host a name; it is what the config is called` | У хоста нет имени. | Задайте его. |
| `a host needs the address customers will dial` / `"…" is not a host name or address` / `"…" is not an address` | Поле адреса пустое или не хост. | Имя хоста или IP. |
| `… is not a port number` | Порт вне диапазона. | 1–65535 или 0, чтобы наследовать порт туннеля. |
| `… already has a host called "…"` | Имена хостов уникальны на интерфейсе. | Другое имя. |
| `the name is longer than 256 characters` / `the description is longer than 64 characters` | Поле хоста слишком длинное. | Сократите. |
| `"…" is not a format; the formats are …` | Исключают формат конфигурации, которого нет. | Один из перечисленных форматов. |
| `… should be just a hostname or address; the port goes in its own field` | Адрес ввели с портом или схемой. | Оставьте там только имя или адрес, а порт — в **Порт**. |

### Значения AmneziaWG {#amneziawg-values}

| Сообщение | Значение | Что делать |
|---|---|---|
| `no line breaks or #` / `text outside a tag; every part is a tag such as <b 0x01ff> or <r 16>` / `a tag is not closed with >` / `an empty or malformed tag` / `<b> takes bytes in hex, as <b 0x01ff>` / `<t> takes nothing` / `is not a tag both AmneziaWG implementations know; use b, r, rc, rd or t` / `an empty packet` / `the packet is … bytes; at most … fits the link` | Пакет I1–I5 записан неверно. | Исправьте тег или подберите новый профиль. |
| `no AmneziaWG profile fits MTU … beside this server's other tunnels` / `a profile is … or …` | Подбор профиля. | Меньший MTU. |
| `… is not whole bytes in hex` / `… takes a length, as …` / `the length is 1 to …` / `is not a tag both AmneziaWG implementations know; use b, r, rc, rd or t` | Подписной пакет (I1–I5) записан неверно. | Исправьте названный тег, как в `<b 0xf6ab>` или `<r 16>`. |

## Outbounds, балансировщики и маршрутизация {#outbounds-balancers-and-routing}

| Сообщение | Значение | Что делать |
|---|---|---|
| `an outbound needs a tag; routing rules refer to it by that name` | У outbound нет тега. | Задайте его. |
| `a tag can only contain letters, digits, - and _ (found "…")` / `that tag is too long` | Тег нарушает правила. | Буквы, цифры, `-` и `_`, короче. |
| `"…" is the name of a built-in outbound` | `direct` и `block` зарезервированы. | Другой тег. |
| `an outbound called "…" already exists` / `an outbound is already called "…"` | Теги уникальны. | Другой тег. |
| `"…" is not an outbound kind this panel serves` | Тип не из тех, что выполняет панель. | Тип, предлагаемый формой. |
| `an outbound of this kind needs an address to reach` / `"…" is not a URL. It should look like https://vpn2.example.com:2096` | Адрес отсутствует или некорректен. | Введите полный адрес, включая порт. |
| `a WireGuard hop needs the upstream peer's public key` / `that is not a WireGuard key` | Ключи — base64 из 44 символов. | Вставьте ключ из конфигурации вышестоящего сервера. |
| `an OpenVPN outbound needs the client profile (.ovpn)` / `the OpenVPN profile has no remote line` | Профиль OpenVPN отсутствует или без сервера. | Вставьте профиль целиком. |
| `a … outbound needs its outbound object; paste the JSON or a share link` | У outbound нет конфигурации. | Вставьте её или ссылку. |
| `not a share link, a WireGuard configuration, an OpenVPN profile or an Xray outbound` / `nothing to import` | Поле импорта не распознало текст. | Что-то из перечисленного, целиком. |
| `that … link is malformed` / `that vmess link is not base64` / `that vmess link does not carry JSON` / `that ss link has no host and port` / `that is not valid JSON: …` | Ссылка не разбирается. | Скопируйте заново оттуда, откуда взяли. |
| `"…" links are not something this panel can run` / `protocol "…" is not one this panel can run` | Для этой схемы у панели нет движка. | Используйте протокол, предлагаемый формой. |
| `an MTU of … is outside the usable range of 576 to 1500` / `a keepalive of … seconds is outside 0 to 65535` / `"…" is not a range; it should look like 0.0.0.0/0` | Значение WireGuard-outbound вне диапазона или некорректно. | Исправьте названное значение. |
| `"…" does not resolve, so there is nothing to test` / `give a domain or address to test` / `"…" is not a member of …` | Диалог проверки. | Проверьте имя и список участников. |
| `could not bring up an outbound hop` (log) / `outbound hop process died; restarting` (log) | Процесс хопа не удался. | `error=` называет причину: плохой ключ, недоступный вышестоящий сервер, нет бинарника. |
| `a balancer needs a tag; rules refer to it by that name` / `a balancer called "…" already exists` | У балансировщика нет тега или он занят. | Другой тег. |
| `a balancer needs at least one outbound to send traffic to` / `there is no outbound called "…"` / `"…" has no device to balance over; a balancer's members are hops` | Участниками должны быть существующие outbounds-хопы. | Добавьте существующий хоп участником. |
| `"…" is not a strategy; use random or leastPing` | Стратегия неизвестна. | `random` или `leastPing`. |
| `"…" has no device; the fallback has to be a hop` | Резервный — не хоп. | Выберите outbound-хоп. |
| `balancer "…" still includes "…"; remove it from the balancer first` / `… routing rule(s) still send traffic to "…"; change or remove them first` | Удаляют то, на что ещё ссылаются. | Сначала уберите ссылки. |
| `"…" is built in and cannot be removed` | Пытались удалить встроенный outbound. | Он остаётся; направьте правила в другое место. |
| `give the rule a comment so the list can be read later` | Правилам нужно название. | Заполните комментарий. |
| `the outbound JSON is not valid: …` / `the JSON says protocol … but the outbound is …` | Вставленный outbound. | Исправьте его. |
| `that wireguard link is malformed` / `the WireGuard file needs PrivateKey, a peer PublicKey and an Endpoint` | Импорт WireGuard. | Вставьте файл или ссылку целиком. |
| `a WireGuard hop needs the private key this server presents to the upstream peer` / `a WireGuard hop needs the address the upstream issued this server, such as 10.2.0.2/32` / `it should look like 10.2.0.2/32` / `a password was given with no username` | Поля outbound. | Заполните их. |
| `already exists as a built-in outbound and cannot be created again` / `is built in and cannot be switched off; rules would have nowhere to point` | Встроенные outbounds остаются. | Используйте другой тег. |
| `is not a split-tunnel mode; use …` / `is not a domain name or an address` / `the tunnel cannot be the blocked outbound; pick an exit traffic can leave through` / `is switched off, so the split tunnel would route nothing` / `is switched off; everything not matched by a rule would stop working` / `does not look like a domain name; enter just the name, as in example.com` | Страница «Маршрутизация». | Выберите включённый выход и простое имя. |
| `is not one the router matches` / `icmp has no ports to match` / `ends before it starts` / `or one of the named groups (…)` / `country lists are not available on this panel` / `is not a country code` / `no list is published for …` | Значения правила маршрутизации. | Исправьте значение. |
| `the test URL answered …` / `this hop has no routing mark yet` / `nothing to send through a … outbound` / `the trace did not say where the request came from` / `a WireGuard hop can only be probed on Linux` / `probing is not available` | Проверка outbound. | Хоп недоступен или его нельзя проверить; проверьте URL проверки. |
| `the longest interval is a week` / `is a private address; turn on "Allow private address" to use it` / `the URL answered …` / `no outbounds found at this URL` / `expected a JSON array of outbounds` / `still carry routing rules and were kept` | Подписки outbounds. | Проверьте URL и интервал; сначала уберите правила. |
| `log in to NordVPN first` / `log in to PIA first` / `enter the PIA username and password` / `pick a country` / `PIA did not return a token` / `the PIA token has expired; log in again` / `PIA rejected the token; log in again` / `that server is not in PIA's list` / `the PIA server could not be reached: …` / `the selected server does not advertise a NordLynx public key` / `NordVPN did not return a NordLynx private key` | Outbounds NordVPN и PIA. | Войдите заново или выберите другой сервер. |
| `a WARP+ key is 26 characters` / `no WARP device is registered` / `register a WARP device first` / `WARP answered without a device id and token` | WARP. | Зарегистрируйте устройство; проверьте ключ. |
| `is OpenVPN, which xray cannot carry; its customers on this node leave from the node itself` / `an outbound is left out of native xray routing; xray cannot carry it` (log) / `a routing rule is left out of native xray; its outbound is gone or disabled` (log) | xray не может использовать этот outbound или правило. | Используйте другой тип outbound. |
| `the kernel does not support policy routing here (…)` / `packet marking and policy routing are Linux-only, and this panel is running on …` / `customers cannot reach anything outside the tunnel until this is applied: …` (log) | Ядро не умеет маршрутизировать по правилам. | Стандартное ядро Linux; `error=` называет причину. |
| `the rule matches nothing as written; fill in at least one criterion` | Все поля совпадения пусты. | Хотя бы одно: источник, назначение, домен, порт, клиент, группа, интерфейс. |
| `"…" is not a network the router matches; use tcp, udp or icmp` / `icmp has no ports; drop the ports or pick tcp or udp` | Сеть или порты не подходят правилу. | `tcp`, `udp` или `icmp`; с `icmp` без портов. |
| `there is no outbound or balancer called "…"` | Правило называет несуществующую цель. | Выберите из списка. |
| `a client is named by id here, and "…" is not one` / `an interface is named by id here, and "…" is not one` / `there is no interface with id …` | Правила ссылаются на клиентов и туннели по номерам. | Id из списка. |
| `"…" is a balancer; the default has to be an outbound. Point a rule at the balancer instead` | Основным выбрали балансировщик. | Выберите outbound. |
| `"…" has no dot in it, so it is not a domain name` / `"…" is too long to be a domain name` | Текст не является доменным именем. | Например `example.com`. |
| `unknown domain strategy "…"` / `unknown query strategy "…"` | Стратегия DNS неизвестна. | Одна из предлагаемых формой. |
| `DNS needs at least one server to forward to` / `DNS server …: port … is out of range` | Настройки DNS неполны. | Добавьте сервер; порты 1-65535. |
| `traffic routing inactive: outbounds and routing rules are stored but not applied` (log) | Движок маршрутизации не запустился (нужны `nftables` и `CAP_NET_ADMIN`). | Исправьте то, что называет `error=`; до тех пор трафик идёт напрямую. |
| `that vless link is malformed` / `that trojan link is malformed` / `that ss link is malformed` / `that hysteria2 link is malformed` / `that proxy link is malformed` | Вставленная ссылка обрезана или повреждена. | Скопируйте всю ссылку заново оттуда, откуда взяли. |
| `… is not an address or range; it should look like 10.2.0.2/32` | Туннельный адрес WireGuard-outbound некорректен. | Адрес, выданный провайдером, с его `/32`. |
| `port range … is not usable` | Порты правила маршрутизации некорректны. | Например `443`, `80,443` или `1000-2000`. |

## Настройки подписки {#subscription-settings}

| Сообщение | Значение | Что делать |
|---|---|---|
| `"…" is already used by the panel itself` / `the path cannot start with /api/, which the panel serves` | Путь подписки перекрыл бы панель. | Другой путь, например `/subscribe/`. |
| `a path can only contain letters, digits, - and _ (found "…")` / `that path is too short to be worth having` | Путь нарушает правила. | Не меньше двух символов. |
| `an update interval of … hours is outside the useful range of 1 to 168` | Интервал вне диапазона. | От 1 до 168. |
| `"…" is not a template; choose one of …` | Шаблона не существует. | Один из перечисленных. |
| `that notice is too long` / `that title is too long` | Текст подписки слишком длинный. | Сократите. |
| `a certificate and its key go together` | Один путь без другого. | Оба или ни одного. |
| `"…" is not an IP address` | Адрес прослушивания. | Адрес или пусто для всех. |
| `… is not a port number` | Порт вне диапазона. | 1-65535. |
| `a subscription needs a URL to fetch` / `that is not an http or https URL` / `too many redirects` / `outbound subscription fetch failed` (log) | Подписки outbounds. | Проверьте URL в браузере. |
| `subscription certificate is unusable; serving it plain` (log) | Файлы сертификата слушателя подписки не читаются. | Исправьте пути или права (`chown wui`). |
| `subscription listener failed` (log) | Порт не удалось занять. | Другой порт или освободите этот. |
| `this should be the full public address, beginning with http:// or https://` / `this should be a full address, beginning with http:// or https://` / `is not a path the service can answer on` | Адрес или путь подписки. | Исправьте. |
| `unknown format; it is conf, base64, links, zip or wui` (400) | `?format=` у ссылки подписки. | Один из этих. |
| `this subscription has several files and no links; open this link in a browser, or add ?format=zip` | Запрос прокси-приложения, а ни в одном файле нет ссылки, которую оно читает; протоколы sing-box приложениям не перечисляются. | Скопируйте ссылки со страницы клиента. |
| `no such subscription` / `no subscription token` / `no such device on this subscription` | Ссылка неверна или заменена. | Отправьте клиенту актуальную ссылку. |

## Настройки панели {#panel-settings}

| Сообщение | Значение | Что делать |
|---|---|---|
| `panel port … is out of range` | Порт вне диапазона. | 1–65535. |
| `owner port … is out of range` / `the owner's port must differ from the panel's port` | **Отдельный порт владельца**: порт только для владельца. | 1–65535 и не порт самой панели; 0 выключает. |
| `listen IP "…" is not an address` | Адрес прослушивания — не IP. | Адрес или пусто. |
| `the URI path is one segment, like /panel/` | В базовом пути косая черта посередине. | Один сегмент. |
| `session duration must be between 1 and … minutes` / `page size must be between 0 and 1000` | Число вне диапазона. | Введите из диапазона. |
| `unknown language "…"` / `unknown time zone "…"` / `unknown calendar "…"` / `unknown log level "…"` / `unknown log format "…"` | Значение панели неизвестно. | Одно из предлагаемых формой. |
| `trusted proxy "…" is not an address or a CIDR` | Запись — не адрес и не диапазон. | Например `10.0.0.5` или `10.0.0.0/8`. |
| `the collection interval is 0 to 3600 seconds` / `the online window is 10 to 86400 seconds` / `the probe interval is 10 to 86400 seconds` / `the stale TTL cannot be negative` | Интервал движка вне диапазона. | Введите значение из диапазона. |
| `expiry must be between 0 and … days` / `device limit must be between 1 and …` | Значения по умолчанию для новых клиентов. | Число из диапазона. |
| `backup interval must be between 0 and … hours` / `keep between 0 and 365 backups` | Число резервного копирования вне диапазона. | Введите из диапазона. |
| `notifications need a chat id` / `unknown bot language "…"` / `notification thresholds cannot be negative` / `a threshold is a percentage, 0 to 100` / `notification time: …` | Настройки Telegram. | Исправьте названное поле; язык бота `en` или `fa`. |
| `backup time: …` / `… is more often than a backup may be taken, once every … minutes` / `… does not come round within a year` / `choose when the automatic backup is sent` | Настройки → Бот Telegram → Резервная копия: время, которое бот не может соблюсти, или его нет при включённой опции. | Выберите предложенное время или строку crontab не чаще раза в 10 минут. |
| `could not take the automatic backup` / `could not send the automatic backup` (log, and said in the chat) | Архив не удалось сделать, или Telegram его отклонил: свыше 50 МБ он вовсе не отправляется. | `error=`; большую базу скачивают из панели. Следующая уходит в очередное время. |
| `could not read when the last automatic backup went` / `could not record when the automatic backup went` (log) | Базу не удалось прочитать или записать. | Проверьте базу: место на диске, права. |
| `the Bale bot needs a chat id` / `unknown Bale bot language "…"` / `Bale report time: …` / `Bale backup time: …` | Настройки → Бот Bale: включён без чата или с негодными языком или временем. | Заполните id чата; `en` или `fa`; время, предлагаемое формой. |
| `the Telegram API server must begin with http:// or https://` / `the external traffic URI must begin with http:// or https://` / `the test URL must begin with http:// or https://` | У адреса нет схемы. | Начните с `http://` или `https://`. |
| `a mail server is required to send email` / `a from address is required to send email` / `at least one recipient is required to send email` / `mail port … is out of range` / `unknown mail encryption "…"` | Настройки почты неполны. | Заполните названное поле. |
| `could not deliver a notification` / `telegram bot could not send` / `telegram bot could not poll` (log) | Telegram недоступен или токен неверен. | `error=`: 401 — плохой токен; тайм-аут — сеть. |
| `notifications are not available` / `backups are not available` / `the Bale bot is not available` | Панель запущена без этой части. | Проверьте журнал при запуске. |
| `is not an interval like 30m or 6h` / `a crontab line has 5 or 6 fields, … has …` / `bad step in …` / `bad range in …` / `is out of range in …` | Расписание. | Исправьте строку crontab. |

## Узлы {#nodes}

| Сообщение | Значение | Что делать |
|---|---|---|
| `a node needs a name` / `a node called "…" already exists` | Имя отсутствует или занято. | Другое имя. |
| `a node needs an address` / `"…" is not a URL. It should look like https://vpn2.example.com:2096` | Адрес узла отсутствует или некорректен. | Полный URL другой панели, включая порт. |
| `"…" is a private address; turn on …` | Адрес loopback или частный отклонён для узла. | Используйте публичный адрес или включите частные узлы в настройках. |
| `a node needs an access token. Create one on that …` / `an access token is needed` | У узла нет токена. | На другой панели: API → новый токен. |
| `pinning needs a certificate to pin. Fetch it from the node, or paste a sha256/… fingerprint` | Выбрано закрепление без сертификата. | Получите его или вставьте отпечаток. |
| `there is no server with id …` / `this panel's own entry cannot be removed` | Сервера нет или это сама панель. | Перезагрузите страницу; эту панель удалить нельзя. |
| `this node only accepts a managing panel that presents a client certificate` (401) / `that client certificate was not signed by the authority this node trusts` | Узел требует mTLS, а панель не предъявила сертификат или предъявила не тот. | Настройки → Узлы на обеих сторонах: обменяйтесь сертификатом заново. |
| `node became unreachable` / `node is not in step with this panel` (log) | Узел перестал отвечать или его данные разошлись. | Проверьте панель узла; синхронизация идёт на следующем опросе. |
| `node address is plain HTTP; its token travels unencrypted` (log) | К узлу обращаются без TLS. | Дайте узлу сертификат и используйте `https://`. |
| `the TLS name is a host name: letters, digits, dots and hyphens, up to 253` / `the address must start with http:// or https://` / `a node is a W-UI, 3x-ui or Pasarguard panel` / `a node's certificate is either verified, pinned, or not checked at all` / `the allowance can start again on day 1 to 28 of the month, or 0 to never reset` / `a coefficient of … would charge nothing for traffic through this server` / `a coefficient of … charges a hundred times what the customer used` | Значение формы узла. | Исправьте. |
| `a 3x-ui node needs an API token. Make one on that panel under Settings, API tokens, then paste it here` / `a Pasarguard node needs an API key. Make one on that panel under API keys, then paste it here` / `give it an API token, or a username and password` / `3x-ui before 2.8 has no API token: give it the panel's username and password` / `3x-ui 3.1 and later is reached by API token: make one under Settings, API tokens` | Вход на другую панель. | То, что сказано. |
| `customer file(s) are on …; take them off it first, so their clients there are removed` / `this panel's own entry cannot be edited` / `give the token a name so you know what it is for` | Удаление или изменение узла или токена. | То, что сказано. |
| `that address is inside this server's own network` / `no usable address for …` / `is not an address this panel can dial` | Адрес узла частный или не разрешается. | Публичный адрес или разрешите частные узлы. |
| `could not reach it: …` / `it answered …` / `the token was refused; issue a new one on that panel` / `it answered, but not like a W-UI panel` / `it refused: …` / `that panel is older than this one` / `it has no node endpoint` / `it answered, but not like a 3x-ui panel` / `it answered, but not like a Pasarguard panel` / `the API key was refused; make a new one on that Pasarguard panel under API keys` / `the API token was refused; make a new one on that 3x-ui panel under Settings, API tokens` / `the username or password was refused` / `nothing answered there; the address needs that panel's secret path, as in its access URL` / `it refused the sign-in itself (403)` | Проверка или синхронизация узла. | Проверьте URL, токен и что другая панель работает и обновлена. |
| `the node presented no certificate at all` / `the node's certificate is not the one pinned for it: expected …, it presented …` / `this node is set to accept one certificate, but no fingerprint is stored for it` / `there is no certificate to read: … is not an https address` / `that does not look like a certificate: paste the whole block, from BEGIN CERTIFICATE to END CERTIFICATE` / `this panel has no client certificate yet; open the node's settings and copy the authority once, which mints it` | TLS узла. | Получите сертификат заново или исправьте настройку. |
| `this panel updates itself from its own page, not as a node` | Обновление этого сервера запросили как узла. | Обновляйте из **Обзора**. |
| `this panel cannot read another panel's users` / `users are brought in only from a 3x-ui or Pasarguard node` / `users are brought in only from a W-UI, 3x-ui or Pasarguard node` / `did not hand its customers over` / `cannot hand its customers over until its panel is updated to this version` / `nothing to hand over` / `a tunnel without both ids` / `may have been handed over already` | Перенос пользователей с узла. | Обновите узел; перед повтором следуйте сообщению. |
| `inbounds are made here only on 3x-ui and Pasarguard nodes` / `this panel cannot make inbounds on …` / `an inbound needs a name` / `is a … panel: choose one of its protocols` / `a port is from 1 to 65535` / `port … is already an inbound's on …` / `an inbound tagged … is already on that Pasarguard panel` / `the Pasarguard panel has no core to put the inbound in` / `the Pasarguard panel refused the inbound: …` / `the 3x-ui panel refused the inbound: …` / `has no … inbound` | Создание входа на другой панели. | Исправьте значение или посмотрите на той панели. |
| `its xray did not run with this inbound` / `its xray did not run with the outbound … (…); its settings were put back as they were` / `its xray is not running: …` / `it refused the xray settings: …` / `its subscription service is off; turn it on under Settings, Subscription, where its links come from` / `before 3.1 a client's links come from the panel's settings, read signed in: give it the panel's username and password too` / `before 3.3 its xray settings are reached signed in: give it the panel's username and password too, for the outbound` / `it gave no subscription link` / `none of its nodes is connected` / `it has no node of its own to carry anything` | Что-то на другой панели. | Исправьте там. |
| `a node needs an access token. Create one on that panel under Settings, then paste it here` | Поле токена пусто. | Создайте API-токен на панели узла и вставьте его. |
| `the username or password was refused by the Pasarguard panel` / `the username or password was refused (a panel with two-factor sign-in needs an API token instead)` | Панель узла не приняла вход. | Исправьте; при двухфакторной аутентификации на той панели используйте API-токен. |
| `it refused the sign-in itself (403); check the address and that this panel's address may sign in there` | Панель 3x-ui блокирует запрос до проверки пароля. | Проверьте адрес и базовый путь и ограничения по IP на той панели. |
| `… answered but presented no certificate` | Адрес отвечает без TLS, так что закреплять нечего. | Используйте порт HTTPS или адрес `http://`. |
| `port … is already an inbound's on that Pasarguard panel` | Два входа не могут делить там порт. | Другой порт. |
| `this panel cannot hold another panel's inbounds` | Вход 3x-ui или Pasarguard отправили панели, которая сама узел. | Создайте его из главной панели. |
| `it has no subscription id there, so that panel gives it no links` | У клиента на панели 3x-ui нет ID подписки. | Задайте его на той панели. |
| `the outbound … could not be read for xray` / `its xray settings could not be read` | Outbound, используемый для трафика узла, повреждён. | Откройте в **Исходящие**, исправьте и сохраните. |
| `a tunnel named is not one of this panel's own; it may have been handed over already` / `the handover leaves out …; a tunnel goes with every customer on it` | Передача туннелей узлу больше не соответствует тому, что есть на этой панели. | Перезагрузите страницу и начните передачу заново. |
| `…, brought in from that panel, is no longer there` | Импортированное с узла там уже удалили. | Запустите импорт заново. |

## Резервное копирование и восстановление {#backup-and-restore}

| Сообщение | Значение | Что делать |
|---|---|---|
| `"…" is not a backup file` / `"…" not found` | Имя не наше или файла нет. | Выберите из списка. |
| `"…" is not a gzip archive` / `"…" is damaged: …` | Обрезанное скачивание или не тот файл. | Скачайте заново. |
| `"…" holds no database, so it is not a W-UI backup` | В архиве нет ни `wui.db`, ни переносимого дампа. | Это не архив W-UI. |
| `"…" contains a file far too large to be one of ours` / `"…" expands to more than this can restore` | Защита по размеру от поддельного архива. | Проверьте, что это резервная копия W-UI. |
| `"…" tries to write outside the data directory` | Выход за каталог в путях архива. | Это не архив W-UI. |
| `the uploaded file is empty` | Ничего не пришло. | Отправьте файл снова. |
| `could not save the current state before restoring: …` | Страховочная копия не удалась, поэтому ничего не восстановлено. | Место на диске или права на каталог копий. |
| `this backup was written by a newer panel (format …); update first` | Переносимый дамп новее, чем понимает панель. | `w-ui update`, затем восстановите. |
| `not a portable backup: …` | `wui-export.json` не читается. | Используйте копию, сделанную этой панелью. |
| `the restored backup could not be loaded into the database; the panel is running on the data it had` (log) | Дамп не импортировался; сохранён как `.restore-import.json.failed`. | `error=` называет таблицу и колонку; сообщите об этом. |
| `the archive holds neither a database file for this engine nor a portable dump; only the other files are restored` (log) | Старый архив восстановили в другой движок. | Восстановите в панель на SQLite, снимите там новую копию и восстановите её. |
| `restored, but this server's own addresses could not be put back` (log) | Остались адреса из архива. | Проверьте конечную точку каждого интерфейса. |
| `scheduled backup failed` / `could not snapshot the database; archiving the live file instead` (log) | Не удалась автоматическая копия или копия базы для неё. | Место на диске или права; второе — только предупреждение. |
| `backup: the database could not be copied, so no backup was written; see the log for why` | Не удалось снять ни согласованный снимок SQLite, ни переносимый дамп. Копия не записывается вовсе, чтобы не хранить её без базы, что восстановление отклонило бы. Отчёт в Telegram это тоже говорит. | Прочитайте строки журнала перед этим; обычно переполнен диск (`df -h /var/backups`) или панель не может читать базу. |
| `a backup password is at least … characters` / `this archive is encrypted; set its backup password under Settings → Backup first` / `the backup password does not open this archive, or the file was changed` / `not an encrypted archive` / `the archive is too short to be one: …` | Пароль резервных копий. | Задайте пароль, с которым сделан архив. |
| `holds no files` / `cannot be restored: …` / `the archive contains an entry with no name` / `the archive contains an absolute path (…); it was not written by this panel` / `the uploaded file is larger than … MB, the largest backup this panel reads` | Архив не наш или слишком велик. | Используйте архив, записанный этой панелью. |
| `the backup's database copy is damaged or incomplete` / `not a W-UI database dump` / `it ends before it is complete` / `it ends inside table …` / `the backup's database file is damaged: …` / `the backup's database file cannot be opened: …` / `the backup's database file cannot be read: …` / `the database did not take the backup exactly` | База внутри повреждена. | Используйте другую копию. |
| `this backup was written by a newer panel (dump format …); update the panel first` / `with changes to the database this panel does not know; update this panel first` | Копия новее. | `w-ui update`, затем восстановите. |
| `holds a NUL character, which PostgreSQL cannot store; remove it on the panel the backup came from` | Переход на PostgreSQL. | Отредактируйте этот текст на панели-источнике. |
| `its database copy is out of order at …` | Повреждённый архив. | Используйте другую копию. |
| `larger than the 50 MB Telegram accepts from a bot` | Копия слишком велика для отправки в Telegram. | Возьмите через **Резервная копия** в панели или из `/var/backups/wui`. |

## Запуск панели {#starting-the-panel}

Они завершают процесс; показывает их `journalctl -u wui -n 30`.

| Сообщение | Значение | Что делать |
|---|---|---|
| `another W-UI panel is already running here: …` `Two panels on one machine overwrite each other's firewall rules, and neither notices, so this one will not start` | Запустили вторую копию. | Остановите другую или пользуйтесь ею. Так бывает при ручном запуске `wui`, пока работает сервис. |
| `config: WUI_LISTEN must not be empty` / `config: WUI_OWNER_LISTEN is the same address as WUI_LISTEN; …` / `config: unknown database driver "…", want sqlite or postgres` / `config: WUI_DB_SOURCE is required for driver "…"` / `config: unsupported locale "…", want one of en, fa, zh, ru, tr` | Переменные окружения в `/etc/systemd/system/wui.service` или `/etc/wui/*.env`. | Исправьте переменную. |
| `config: WUI_BASE_PATH "…" must be a single path segment` / `config: WUI_BASE_PATH "…" may only contain letters, digits, and - _ . ~` / `config: WUI_BASE_PATH may not be "…"; it collides with the API` | Базовый путь непригоден. | Один сегмент из букв, цифр, `-`, `_`, `.`, `~`, не `api`. |
| `config: WUI_TLS_CERT is set without WUI_TLS_KEY` / `config: WUI_TLS_KEY is set without WUI_TLS_CERT` / `config: the certificate and key do not form a usable pair: …` | Файлы TLS не образуют пару. | Оба файла, соответствующие друг другу. |
| `config: WUI_COLLECT_INTERVAL is …, minimum is 1s` | Интервал слишком мал. | `1s` или больше. |
| `database: open …: …` | Базу не удалось открыть. | SQLite: права на `/var/lib/wui`; PostgreSQL: сервер не работает или `db.env` неверен. Проверьте через `w-ui` → 25 → 3. |
| `database: migrate: …` | Схему не удалось обновить. | Сообщите вместе со строкой; обратный путь — восстановить последнюю копию. |
| `http server: …` | Порт панели не удалось занять. | Другой порт или освободите этот (`ss -ltnp`). |
| `config: WUI_OWNER_LISTEN is the same address as WUI_LISTEN; give the owner a port of their own or leave it empty` | Порт владельца равен порту панели. | Измените один. |
| `keyfile: … is … bytes, not the … of a key this panel made` | Файл ключа в каталоге данных повреждён. | Восстановите из резервной копии. |
| `SQLite is in … mode, not WAL` | Базу не удалось переключить. | Проверьте диск и права. |
| `logger: unknown level …` / `logger: unknown format …, want text or json` | `WUI_LOG_LEVEL` или формат. | Исправьте. |
| `frontend placeholder embedded; run npm run build in web/ and rebuild` (log) | Бинарник собран без веб-интерфейса. | Используйте релизную сборку. |
| `created first admin account; this password is shown once` (log) | Не ошибка: на свежей базе создан администратор. | Запишите пароль. |

## Движок применения ограничений {#the-enforcement-engine}

| Сообщение | Значение | Что делать |
|---|---|---|
| `this kernel has no nft_quota support` / `quota enforcement inactive: limits are recorded but not applied` | В ядре нет `nft_quota`, поэтому лимиты данных опираются на опрос и переполняются. | Стандартное ядро дистрибутива; `modprobe nft_quota`. Режим виден на странице «Обзор». |
| `…: nft not found on PATH; install nftables` / `…: cannot read the ruleset (needs CAP_NET_ADMIN): …` | Инструмента файрвола нет или он не разрешён. | Установщик ставит nftables и даёт capability; самодельному юниту нужно и то и другое. |
| `…: nftables is Linux-only and this panel is running on …` | Сервер не Linux. | Запускайте панель на Linux. |
| `rate limiting inactive: speed limits are recorded but not applied` / `this kernel has no HTB scheduler` | В ядре нет HTB. | Ядро с `sch_htb`; до тех пор ограничения скорости просто не применяются. |
| `something cleared our ruleset; rewriting it` / `the shaping hierarchy disappeared; rebuilding` (log) | Другая программа очистила nftables или tc. | Панель восстановила; найдите, что очищает (`ufw`, другая VPN-панель), и остановите. |
| `enforce: reduced enforcement` | Часть набора правил применить не удалось. | Строка `error=`. |
| `this server has no journalctl, so only the panel's own buffer is available` / `this panel's user cannot read the system journal` | Окно журнала не может читать системный журнал. | Оно всё равно показывает последние строки панели. Чтобы разрешить остальное, выполните команду `usermod` из сообщения; она даёт панели читать и журналы других сервисов. |

## Туннели во время работы {#tunnels-at-run-time}

| Сообщение | Значение | Что делать |
|---|---|---|
| `wgdriver: WireGuard is only available on Linux` / `ovpndriver: OpenVPN is only available on Linux` | Сервер не Linux. | Запускайте панель на Linux. |
| `ovpndriver: openvpn is not installed` / `ovpndriver: /dev/net/tun is missing; load the tun module` | Нет программы или устройства, нужных туннелю. | Перезапустите установщик или `modprobe tun`. |
| `ovpndriver: interface … has no certificates; recreate it` | PKI туннеля пропал (восстановлен из архива без него или удалён). | Удалите и создайте туннель заново; клиенты получат новые профили. |
| `ovpndriver: the server process would not start` / `ovpndriver: the server process is not running (last pid …)` | OpenVPN не запустился или остановился. | Рядом в `journalctl -u wui` есть вывод самого OpenVPN. |
| `wgdriver: awg syncconf …` / `wgdriver: configure …` | Ядро отклонило конфигурацию. | Обычно дублирующийся адрес или неверный ключ у пира; `error=` говорит, что. |
| `some peers were skipped because their keys could not be parsed` (log) | У учётной записи клиента плохой ключ. | Удалите и добавьте устройство заново. |
| `openvpn transport changed; every customer needs their configuration again` (log) | Туннель перешёл между UDP и TCP. | Раздайте новые профили. |
| `this server has used its whole transfer allowance; customers are off it` (log) | Квота самого узла (Настройки → Узлы) кончилась. | Поднимите или дождитесь сброса. |
| `a PPTP tunnel was made; its encryption has been broken for years` (log) | Предупреждение. | Предпочтите другой протокол. |
| `tunnel has used its whole allowance; it is off until the allowance resets` (log) / `tunnel has reached its expiry; it is off` (log) | Собственный потолок или срок туннеля. | Поднимите потолок, сбросьте или передвиньте дату. |
| `the root agent that runs L2TP, PPTP, IKEv2 and OpenConnect tunnels (wui-l2tp) is not answering` / `the PPP and IKEv2 service (wui-l2tp) is not answering` / `the tunnel service (wui-l2tp) is not answering` | Сервис не запущен. | `systemctl status wui-l2tp.path wui-l2tp.service`. |
| `the tunnel lets no device in; turn on a way of signing in` / `the tunnel has no certificates; recreate it` / `the tunnel has no pre-shared key; recreate it` / `the tunnel has no certificate; recreate it` | Туннель неполон. | То, что сказано. |
| `installing strongSwan and its EAP plugins` / `installing strongSwan, xl2tpd and pppd` / `installing pptpd and pppd` / `installing ocserv` / `engine is starting` | Первый туннель такого вида ставит свои программы. | Подождите несколько минут. |
| `apt-get install: …: …` / `install … yourself: this distribution (…) is not one the agent knows how to install for` / `still missing after installing: …` / `ocserv refused its configuration: …` / `ocserv did not come up; is the port free? …` / `ocserv refused its new configuration, the running one is kept: …` / `pppd is not installed` | Журнал агента. | Исправьте названное; `journalctl -u wui-l2tp`. |
| `needs AmneziaWG, and this kernel has no amneziawg module` / `already exists and is not a tunnel this panel can manage; give the interface a different name` / `already exists and belongs to another WireGuard configuration` / `ip (install iproute2)` / `tc is not installed (install iproute2)` / `already has a … qdisc that this panel did not create; leaving it alone` | Туннель или ограничение скорости настроить нельзя. | Установите названное или переименуйте. |
| `this panel's user cannot read the system journal. To allow it, run: usermod -aG systemd-journal wui && systemctl restart wui` / `this server has no journalctl` / `could not read the system journal: …` | Просмотрщик журналов. | Выполните команду или читайте журналы через `journalctl`. |
| `no swanctl configuration directory; is strongSwan's swanctl installed?` | strongSwan есть без части, нужной панели. | Перезапустите установщик. |
| `ipam: address pool exhausted` (log) | Все адреса туннеля розданы. | Подсеть больше или другой туннель. |
| `required tool not installed` / `could not prepare the interface` | Нет инструментов WireGuard или ядро отклонило устройство. | Перезапустите установщик; остаток строки говорит, что именно. |

## Команда `wui` {#the-wui-command}

| Сообщение | Значение | Что делать |
|---|---|---|
| `setting: unknown subcommand …, want "show" or "set"` / `token: want "issue --name NAME"` / `admin: unknown subcommand, want "reset"` / `backup: want "create", "list" or "restore"` / `backup: unknown subcommand …` | Команда набрана неверно. | `wui help`. |
| `setting set: nothing to change; see wui help` / `setting set: --cert and --key go together` / `setting set: --sub-cert and --sub-key go together` / `setting set: --sub-enable and --sub-disable contradict` / `setting set: --sub-port is not a port` | Флаги `wui setting set`. | Исправьте. |
| `admin reset: use --password or --password-stdin, not both` / `admin reset: --password-stdin was given nothing to read` / `admin reset: password must be at least 8 characters` | `wui admin reset`. | То, что сказано. |
| `the installed panel's settings (…) are root's to read; run this with sudo` | Команду `wui` запустил пользователь, который не может читать настройки панели. | Запустите с `sudo`. |
| `backup check: give the archive's path` / `backup restore: give the archive's path` | Файл не назван. | Добавьте путь. |
| `firewall-sync takes the panel's data directory` / `firewall-sync runs as root: the firewall is root's` / `l2tp-agent runs as root: pppd and xl2tpd will not start otherwise` / `pptpd runs as root: GRE and pppd need it` | Команда сервиса, запущенная вручную. | Их запускает система; используйте `systemctl`. |
| `xray-agent takes the panel's data directory` / `xray-agent runs only on Linux` / `xray-agent runs as root: xray and systemd need it` | Агент xray, запущенный вручную. | `systemctl status wui-xray-agent.path`. |
| `singbox-agent takes the panel's data directory` / `singbox-agent runs only on Linux` / `singbox-agent runs as root: sing-box and systemd need it` | Агент sing-box, запущенный вручную. | `systemctl status wui-singbox-agent.path`. |
| `masque-agent takes the panel's data directory` / `masque-agent runs only on Linux` / `masque-agent runs as root: the tunnel device and NAT need it` | Агент MASQUE, запущенный вручную. | `systemctl status wui-masque.path`. |
| `keygen takes no arguments` / `sign takes one file: wui sign <binary>` / `verify: want a binary and its .sig` / `set WUI_SIGNING_KEY to the private half from …` | Подпись собственных релизов. | То, что сказано. |
| `installed …, but restarting the panel failed: …: …` | Обновление на месте, но не запущено. | `systemctl restart wui`. |

## Установщик {#the-installer}

| Сообщение | Значение | Что делать |
|---|---|---|
| `run as root (sudo bash …)` | Установщику нужен root. | `sudo`. |
| `unsupported distribution: …` / `unsupported architecture: …` / `cannot read /etc/os-release; unsupported system` | Только семейства Debian/Ubuntu/RHEL на amd64 или arm64. | Используйте поддерживаемую систему. |
| `unknown option: …` | Такого флага у скрипта нет. | `bash install.sh --help`. |
| `--db must be sqlite or postgres, not …` | Неверный флаг базы. | `--db sqlite` или `--db postgres`. |
| `port … is already served by …; pass --port with a free one` | Порт панели занят чем-то другим. | `--port N` или пусть выберет сам. |
| `could not install base packages` / `wireguard-tools did not install; the panel cannot serve WireGuard without it` / `nft missing; quota enforcement cannot run without nftables` | Сбой apt/dnf. | Проверьте сеть и источники пакетов; выполните показанную команду вручную, чтобы увидеть причину. |
| `download failed` / `checksum mismatch for …: the download is not the file that was released` | Скачивание оборвалось или изменено. | Повторите; постоянное несовпадение — подменённое зеркало, не устанавливайте. |
| `--from-source needs Go on PATH` / `could not install Go; use --local <path> with a prebuilt binary` / `build failed` / `could not fetch the source` / `could not unpack the source` / `the source archive does not look like this project` | Сборка из исходников. | Используйте релиз или `--local` со своим бинарником. |
| `no such file: …` / `installed binary is not executable` | `--local` указал на непригодное. | Укажите путь к бинарнику панели, собранному для этого сервера. |
| `could not install PostgreSQL` / `could not initialise PostgreSQL` / `PostgreSQL did not come up; see: journalctl -u postgresql` / `could not create the database role` / `could not create the database` / `could not set the database password` | Шаг PostgreSQL. | Названный журнал; SQLite в одном флаге (`--db sqlite`). |
| `service failed to start — see: journalctl -u wui -n 50 --no-pager` | Панель не поднялась. | Последние строки журнала — одно из сообщений раздела *Запуск панели* выше. |
| `no answer — the terminal closed before the questions were finished` | Stdin кончился посреди вопросов. | Запустите в терминале или передайте `-y` и флаги. |
| `cancelled — nothing was changed` / `nothing was deleted` | Вы ответили «нет». | Запустите снова, если имели это в виду. |
| `cannot read randomness from /dev/urandom` | В системе нет источника случайности. | Сломанный контейнер; не устанавливайте там. |
| `port 80 is already served by …` + `no terminal to ask for another port — skipping the certificate` | Let's Encrypt нужен порт 80, а он занят; в автоматическом режиме установка продолжается без TLS. | Потом: `w-ui` → 20, где спросят другой порт. |
| `the install mode is manual or auto, not …` | Неверный режим установки. | `manual` или `auto`. |
| `--owner-port is a number from 1 to 65535` / `the owner's port must differ from the panel port (…)` | Порт владельца неверен или равен порту панели. | Другой свободный порт. |
| `… is not a Linux … program; build it for this server (GOARCH=…)` | `--local` дали бинарник для другой системы. | Соберите под архитектуру этого сервера. |
| `Go is still not on PATH after installing it` | Сборка из исходников, и Go использовать не удалось. | Откройте новую оболочку и повторите или поставьте релиз. |

## `update.sh` {#update-sh}

| Сообщение | Значение | Что делать |
|---|---|---|
| `W-UI is not installed on this machine; run install.sh instead` | Обновлять нечего. | Запустите `install.sh`. |
| `no release … with a build for … was found` | Тега нет или нет бинарника для этой архитектуры. | Проверьте имя тега; `dev-latest` для скользящей сборки. |
| `download failed` / `checksum mismatch for …` | Скачивание оборвалось или изменено. | Повторите. |
| `signature check failed: the download is not a build this project signed` | Подпись бинарника не совпадает с ключом проекта. Ничего не установлено. | Не устанавливайте. Если собираете свои релизы, подписывайте своим ключом. |
| `the installed panel cannot check signatures; the checksum is what was verified` (warning) | Установленная панель собрана без открытого ключа. | Безвредно; после этого обновления следующее проверяется по подписи. |
| `the panel did not come back — see: journalctl -u wui -n 50 --no-pager` | Новая панель не запустилась. | Сообщения раздела *Запуск панели*. |

## Меню `w-ui` {#the-w-ui-menu}

| Сообщение | Значение | Что делать |
|---|---|---|
| `Please install the panel first` / `Panel installed, Please do not reinstall` | Пункту нужна панель или она уже есть. | Сначала установите или используйте обновление. |
| `Please enter the correct number [0-28]` | Это не номер меню. | Введите число из списка. |
| `get current settings error, please check logs` | `wui setting show` не удался: базу не открыть. | `journalctl -u wui`; на PostgreSQL — работает ли он? |
| `panel Failed to start, Probably because it takes longer than two seconds to start, Please check the log information later` / `Panel restart failed, …` / `Panel stop failed, …` | Состояние не изменилось за две секунды. | `w-ui status` чуть позже; затем журнал. |
| `w-ui Failed to set Autostart` / `w-ui Failed to cancel autostart` | Не удался `systemctl enable/disable`. | Файла юнита нет: перезапустите установщик. |
| `Failed to download script, Please check whether the machine can connect Github` / `could not fetch the installer` | GitHub недоступен. | Сеть до GitHub. |
| `Could not download … from GitHub. Nothing was changed; check the server's connection and try again.` | Скрипт обновления или установки пришёл не целиком. | Проверьте соединение и повторите. |
| `The update did not finish; the reason is above.` / `The dev update did not finish; the reason is above.` | Обновление не удалось; сделанным ничего не объявляется. | Исправьте причину, напечатанную выше. |
| `Domain name cannot be empty. Please try again.` / `Invalid domain format: …` / `No domain given; cancelled` | Введённый домен пуст или некорректен. | Введите домен, например `vpn.example.com`. |
| `Port … is busy; cannot proceed with issuance.` / `Invalid port provided.` | Порт для проверки ACME. | Другой свободный порт, достижимый из интернета. |
| `Certificate issuance failed, script exiting...` / `Issuing certificate failed, please check logs` / `Failed to issue certificate for IP: …` / `IP certificate setup failed.` | Let's Encrypt отказал или не смог достучаться до сервера. | Порт 80 (или названный вами) открыт из интернета; DNS указывает сюда; не упёрлись в лимит (5 в неделю на имя). Журнал acme.sh — в `/root/.acme.sh/`. |
| `Certificate installation failed, script exiting...` / `Installing certificate failed, exiting.` / `Certificate files not found after installation` / `Error: Certificate or private key file not found for …` | Файлы не попали в `/etc/wui/certs/<name>/`. | Права; запустите пункт снова. |
| `Failed to install acme.sh` / `Install acme failed, please check logs.` / `Installation of acme.sh failed.` / `install socat failed, please check logs` | Не удалось установить acme.sh или socat. | Сеть; `curl https://get.acme.sh` вручную. |
| `Auto renew failed, certificate details:` / `Auto update setup failed, script exiting...` | Хук продления или обновления acme.sh. | Подробности напечатаны ниже. |
| `Backup failed: …` / `backup failed: …` / `Restore failed: …` / `restore failed: …` | Из `wui backup`; текст после двоеточия — собственное сообщение панели, перечисленное в разделе *Резервное копирование и восстановление*. | Прочитайте сообщение после двоеточия в разделе [Резервное копирование и восстановление](#backup-and-restore). |
| `The panel did not come back; see: journalctl -u … -n 50` | После восстановления. | Журнал; прежнее состояние сохранено. |
| `the backup does not check out, so nothing was moved: …` / `restore failed, so nothing was moved: …` | Переход между движками до каких-либо изменений. | Текст после двоеточия; панель как была. |
| `the panel could not load the data into …` / `the panel stopped while loading the data into …` | Переход между движками. Панель уже возвращена на прежний движок и данные. | Строки под сообщением и `journalctl -u wui`. |
| `the panel has not finished loading after 30 minutes; it is left running on …` | Переезд очень большой панели или слишком медленный сервер базы. | `journalctl -u wui`; следующая строка говорит, как вернуться. |
| `PostgreSQL is not installed` / `PostgreSQL is not set up for the panel yet; choose 1 first` / `PostgreSQL install failed` | Шаг PostgreSQL отсутствует или не удался. | Сначала пункт 25 → 1. |
| `No such file` | Пути восстановления не существует. | Проверьте путь. |
| `ERROR: You must be root to run this script!` | Меню нужен root. | `sudo w-ui`. |
