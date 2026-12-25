---
description: "Один сертификат для example.com и *.example.com через проверку DNS-01 с ограниченным API-токеном Cloudflare, без порта 80."
---

# Wildcard-сертификат через Cloudflare {#a-wildcard-certificate-through-cloudflare}

В этом примере выпускается один сертификат, покрывающий `example.com` и все имена под ним (`*.example.com`), для домена, чей DNS находится в Cloudflare. Открытые порты не нужны: вместо этого Let's Encrypt проверяет DNS-запись (**проверка DNS-01**), которую acme.sh создаёт и удаляет через API Cloudflare.

**Wildcard-сертификат** покрывает любое имя одного уровня: `panel.example.com`, `sub.example.com` и так далее. **API-токен** — это ключ, позволяющий программе делать ограниченный набор действий в вашей учётной записи Cloudflare.

## Шаги {#steps}

1. **Сделайте ограниченный токен.** В Cloudflare: **My Profile → API Tokens → Create Token**, возьмите шаблон **Edit zone DNS** и в **Zone Resources** выберите только `example.com`. Создайте и скопируйте токен; он показывается один раз.

2. **Запустите меню:**

   ```bash
   w-ui
   ```

   Выберите **21. Cloudflare SSL certificate** и ответьте:

   | Вопрос | Ответ |
   |---|---|
   | Input your domain here | `example.com` (без `*.`) |
   | Are you using a Cloudflare API Token or Global API Key? (t/g) | `t` |
   | Input your token here | токен |
   | Would you like to modify --reloadcmd for ACME? | `n` |
   | Would you like to set this certificate for the panel? | `y` |

   acme.sh запрашивает у Let's Encrypt `example.com` и `*.example.com`, кладёт пару в `/etc/wui/certs/example.com/`, включает автоматическое продление и назначает сертификат панели.

3. **Направьте имя на сервер.** В DNS Cloudflare добавьте запись `A`, например `panel` → `203.0.113.9`, **DNS only** (серое облако).

## Проверка {#check-it-worked}

```bash
w-ui settings | grep -E '^(cert|key):'
curl -sI https://panel.example.com:41234/ | head -1
```

Путь к сертификату лежит в `/etc/wui/certs/example.com/`, а `curl` подключается без ошибки сертификата.

Теперь любое имя в этой зоне подходит для панели, сервиса подписки или хоста на странице «Хосты». Продление автоматическое и тоже использует токен, поэтому не удаляйте его в Cloudflare.

::: tip Совет
Если вместо этого вы используете **Global API Key** (`g`), меню спросит ещё email учётной записи. Ограниченный токен безопаснее: он может только править DNS одной зоны.
:::
