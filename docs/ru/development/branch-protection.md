---
description: "Настройки GitHub, которые нужно включить для main и тегов релизов, чтобы в релиз не попало ничего, не виденного CI и ревью."
---

# Защита main и релизов {#protecting-main-and-releases}

Здесь перечислены настройки GitHub, не пускающие непроверенный код в релиз: набор правил для ветки `main`, такой же для тегов релизов и где должен жить ключ подписи релизов. Страница для мейнтейнеров репозитория.

Workflows, на которые они опираются, лежат в `.github/workflows`: `ci.yml` (каждый push в `main` и каждый pull request), `release.yml` (каждый тег `v*`) и `docs.yml` (публикует этот сайт на GitHub Pages при каждом push в `main`, затрагивающем `docs/`).

Это настройки GitHub, делаются один раз в **Settings** репозитория. Они ещё не включены; включите их, когда каждое задание CI ниже хотя бы раз прошло на `main`.

## Набор правил для `main` {#a-ruleset-for-main}

**Settings → Rules → Rulesets → New branch ruleset**, цель `main`:

- [ ] **Restrict deletions** и **Block force pushes**.
- [ ] **Require a pull request before merging**: одно одобрение, когда появится второй мейнтейнер; сбрасывать одобрения при новых коммитах.
- [ ] **Require status checks to pass** с **Require branches to be up to date**. Проверки, под именами, которые показывает каждое задание CI:
  - *Frontend builds and matches the committed bundle*
  - *Go vet, static analysis and tests*
  - *Installer and menu behave*
  - *Clean install on …*: все записи матрицы
  - *Upgrade from every earlier release (PostgreSQL)*
  - *Update from … by installer*, *by panel*, *by menu*: все записи
  - *Panel and node across releases …*: все записи
- [ ] **Require linear history**.
- [ ] Bypass: никого. Владелец вливает через pull request, как все; хотфикс тоже.

## Те же проверки перед `dev-latest` {#the-same-checks-before-dev-latest}

В `.github/workflows/ci.yml` задание `dev-release` перечисляет, чего ждёт, в `needs`: сейчас `go`, `frontend`, `installer` и `install-matrix`. Добавьте `upgrade`, `upgrade-postgres` и `node-compat`, когда они пройдут успешно, чтобы dev-канал нёс только сборки, прошедшие и тесты обновления.

## Набор правил для тегов релизов {#a-ruleset-for-release-tags}

**New tag ruleset**, цель `v*`:

- [ ] **Restrict creations** — только мейнтейнерам, **Restrict updates** и **Restrict deletions**. Опубликованный тег не двигается никогда.

Workflow релиза дополнительно отклоняет тег, чей коммит не прошёл CI на `main` (см. [чек-лист релиза](./release-checklist)).

## Ключ подписи {#the-signing-key}

Сейчас `release.yml` и задание `dev-release` читают `WUI_SIGNING_KEY` как секрет репозитория, а открытую половину — из переменной репозитория `WUI_SIGNING_PUBLIC_KEY`, которая встраивается в каждый бинарник.

- [ ] Перенесите `WUI_SIGNING_KEY` из секрета репозитория в **environment** с именем `release`, задав **Required reviewers** и ограничив **Deployment branches and tags** тегами `v*`; поставьте `environment: release` на задание релиза. Тогда запуск workflow на любой другой ссылке не сможет прочитать ключ.
- [ ] `dev-release` подписывает тем же ключом: дайте ему то же environment или собственный ключ для разработческих сборок.
