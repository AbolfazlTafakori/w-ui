---
description: "Установка без терминала — из cloud-init, скрипта подготовки сервера или инструмента управления парком — и получение результата из файла."
---

# Автоматическая установка через cloud-init {#unattended-install-with-cloud-init}

В этом примере W-UI устанавливается без единого вопроса из **cloud-init** (поле для скрипта, которое большинство облачных провайдеров называют «user data» при создании сервера), и показано, где потом найти адрес, пароль и API-токен.

У каждого вопроса установщика есть флаг или переменная окружения, а с `-y` он ничего не спрашивает: всё, что не задано, берётся по умолчанию.

## Шаги {#steps}

1. **Напишите user data.** При создании сервера вставьте в поле провайдера **User data** / **cloud-init**:

   ```yaml [cloud-config]
   #cloud-config
   runcmd:
     - >
       WUI_SSL_MODE=ip WUI_ADMIN_USER=ops
       bash -c "bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh) --port 2053 -y"
   ```

   Так будет получен сертификат на IP, администратор получит имя `ops`, панель встанет на порт 2053, а пароль сгенерируется.

2. **Создайте сервер** и подождите несколько минут, пока установка закончится. Для сертификата порт 80 должен быть открыт в файрволе провайдера.

3. **Прочитайте результат.** Зайдите по SSH и выполните:

   ```bash
   . /etc/wui/install-result.env
   echo "$WUI_ACCESS_URL"   # https://203.0.113.9:2053/aBcDeFgHiJkLmNoPqR/
   echo "$WUI_USERNAME $WUI_PASSWORD"
   ```

4. **Проверьте, что панель работает**, с API-токеном, который выдала установка:

   ```bash
   curl -s -H "Authorization: Bearer $WUI_API_TOKEN" "${WUI_ACCESS_URL}api/system" | head -c 200
   ```

   Ответ в JSON означает, что панель запущена. Затем откройте `WUI_ACCESS_URL` в браузере и войдите.

5. Сохраните пароль в надёжном месте и удалите файл: `rm /etc/wui/install-result.env`.

## Файл результата {#the-result-file}

`/etc/wui/install-result.env` записывается один раз, при установке (режим 600, только root); обновление его не трогает.

| Переменная | Что это |
|---|---|
| `WUI_USERNAME`, `WUI_PASSWORD` | Администратор. |
| `WUI_PANEL_PORT`, `WUI_WEB_BASE_PATH` | Порт и путь в URL. |
| `WUI_ACCESS_URL` | Полный адрес для открытия. |
| `WUI_API_TOKEN` | API-токен с именем `installer`. |
| `WUI_SUB_PORT`, `WUI_SUB_URL` | Сервис подписки. |
| `WUI_DB_TYPE` | `sqlite` или `postgres`. |

## Входные параметры {#inputs}

| Переменная | Флаг | Значение |
|---|---|---|
| `WUI_SSL_MODE=ip` | `--ip-cert [addr]` | Шестидневный сертификат на адрес сервера. |
| `WUI_DOMAIN` | `--domain` | Сертификат на этот домен (его запись `A` уже должна указывать сюда). |
| `WUI_SERVER_IP` | `--ip-cert addr` | Адрес для сертификата, если автоопределение выбрало бы не тот. |
| `WUI_ADMIN_USER` | `--username` | Имя администратора (по умолчанию `admin`). |
| `WUI_ADMIN_PASSWORD` | `--password` | Пароль администратора (по умолчанию генерируется). |
| `WUI_ENABLE_FAIL2BAN=false` | | Не настраивать fail2ban. |
| | `--port`, `--sub-port` | Порты панели и подписки (по умолчанию случайные). |
| | `--db postgres` | PostgreSQL вместо SQLite. |

::: warning Внимание
С `-y` и без домена и без `WUI_SSL_MODE=ip` панель работает по обычному HTTP. Всегда задавайте одно из двух, если TLS не занимается прокси.
:::

Все флаги — в разделе [Установка → Автоматическая установка](/ru/guide/install#unattended-installs-flags-and-environment).
