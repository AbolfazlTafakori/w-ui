---
description: "Every environment variable W-UI reads, every setting key it stores in the database, their defaults and limits, which one wins, and where each file lives."
---

# Configuration

This page lists everything that configures W-UI: the environment variables it reads when it starts, the settings it keeps in its database (what the **Settings** pages change), their defaults and allowed values, the order in which they win over each other, and the files and folders the panel uses.

## Two places configuration lives

W-UI has no configuration file to edit and keep in sync. Its configuration lives in two places:

1. **Environment variables.** An environment variable is a named value handed to a program when it starts, like `WUI_LISTEN=0.0.0.0:2053`. W-UI reads only variables whose names begin with `WUI_`. The installer writes them as `Environment=` lines in the systemd unit `/etc/systemd/system/wui.service`; `/etc/wui/wui.env` is read after the unit and overrides it; `/etc/wui/db.env` holds the two database variables, readable by root only. They decide what the panel needs before it can open its database: where the data is, which database, how to log.
1. **Settings in the database.** Everything you change on the **Settings** pages is stored as a row in the `settings` table (see [Database](/reference/database)). Most are read live; where the panel listens is read once at start.

## Environment variables

| Variable | Default | Allowed | Meaning |
|---|---|---|---|
| `WUI_LISTEN` | `127.0.0.1:2096` | `host:port`, not empty | The address the panel serves on. The installer sets a random free port. |
| `WUI_OWNER_LISTEN` | (empty) | `host:port`, not the same as `WUI_LISTEN` | A second address for the owner alone (install `--owner-port`; also **Owner port** in settings). `WUI_LISTEN` then serves admins and resellers: the owner's pages answer `404` there, and the owner signs in only here. Each port has its own session cookie and sign-in throttle. Empty: one port for everybody. |
| `WUI_BASE_PATH` | `/` | One path segment of letters, digits and `- _ . ~`; not `api` | The secret URL prefix the whole panel answers on. `xyz`, `/xyz` and `/xyz/` all mean `/xyz/`. Every path outside it answers `404`, the sign-in page included. |
| `WUI_TLS_CERT` / `WUI_TLS_KEY` | (empty) | Both or neither; existing files that form a pair | Serve HTTPS with this certificate and key. Checked at start: a pair that does not match stops the panel with a message rather than failing every connection. |
| `WUI_TRUSTED_PROXIES` | `127.0.0.0/8`, `::1/128` | Comma-separated addresses or CIDRs | Machines allowed to set `X-Forwarded-For` and the other forwarded headers. An entry that does not parse is logged and skipped. |
| `WUI_DATA_DIR` | `./data` (installer: `/var/lib/wui`) | A directory | The SQLite database and the panel's state. |
| `WUI_DB_DRIVER` | `sqlite` | `sqlite`, `postgres` | The database engine. |
| `WUI_DB_SOURCE` | `<data dir>/wui.db` for SQLite | A file path, or a PostgreSQL DSN | Where the database is. Required for `postgres`. Shown everywhere with the password replaced by `redacted`. |
| `WUI_BACKUP_DIR` | `<data dir>/backups` (installer: `/var/backups/wui`) | A directory | Where scheduled backups go. Outside the data directory, removing the data does not remove the copies. |
| `WUI_COLLECT_INTERVAL` | `2s` | A Go duration, at least `1s` | How often usage is read and limits are evaluated. Quota accuracy does not depend on it: the kernel enforces the limit between ticks. |
| `WUI_DEFAULT_LOCALE` | `en` | `en`, `fa`, `zh`, `ru`, `tr` | The interface language for new administrators. |
| `WUI_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` | How much the panel logs. |
| `WUI_LOG_FORMAT` | `text` | `text`, `json` | The log line format. |
| `WUI_PPROF` | (empty, off) | `host:port` | A profiling server (Go's pprof) for finding a leak or a hang. It asks for no sign-in: give it a loopback address only, such as `127.0.0.1:6060`, and remove it afterwards. |
| `WUI_DEBUG` | (empty) | A list of areas, `all`, or `true`/`false` | See below. |
| `WUI_SIGNING_KEY` | (empty) | The value `wui keygen` printed | Read only by `wui sign`, to sign a release build. The panel never reads it. |

### `WUI_DEBUG`

`WUI_DEBUG` means two things depending on its value:

- **A comma-separated list of areas**, or `all`, turns on debug lines for those parts of the panel whatever `WUI_LOG_LEVEL` is. The areas are `capacity` (units taken, given and refused), `traffic` (usage written), `cutoff` (customers ended and why), `limit` (connections counted and held off), `nodes` (what nodes were sent and said) and `bot` (the Telegram and Bale bots). Example: `WUI_DEBUG=capacity,cutoff`. Off, they cost nothing measurable, and no line carries a password, token, key or link.
- **`true`**: the database layer logs every SQL statement with its values, keys and tokens included. For development only, never on a server with real customers.

### Errors at start

A value the panel cannot use stops it at start with a line in `journalctl -u wui`, for example `config: WUI_COLLECT_INTERVAL is 500ms, minimum is 1s`. Every such message is in [Errors → Starting the panel](/reference/errors#starting-the-panel).

## Which value wins

For where the panel answers (listen address, port, owner port, base path, certificate, trusted proxies), the order is:

1. What the settings page saved, through **Settings → General**, `PUT /api/settings` or `wui setting set`.
1. `/etc/wui/wui.env`.
1. The unit's `Environment=` lines.
1. The defaults above.

An empty saved value leaves the environment's value alone. So a port changed in the panel sticks across reinstalls, and the environment is only what a fresh install runs on. These saved values apply at the next start: press **Restart** in the panel (`POST /api/panel/restart`) or run `systemctl restart wui`. `wui setting show` prints the result.

## Panel settings (`settings` table)

Each row is a `key` and a text `value`. The **JSON** column is the field name in `GET` / `PUT /api/settings`. A stored value that does not parse is ignored, so one bad row never stops the panel.

### Access and display

| Key | JSON | Default | Limits | Meaning |
|---|---|---|---|---|
| `panel.listen` | `webListen` | (environment) | An IP address | Listen IP. Applied at the next start. |
| `panel.domain` | `webDomain` | (empty) | | The panel's domain name. |
| `panel.port` | `webPort` | (environment) | 0 to 65535 | The panel's port. Applied at the next start. |
| `panel.ownerPort` | `ownerPort` | 0 (none) | 0 to 65535, not the panel's port | A port for the owner alone. Applied at the next start. |
| `panel.basePath` | `webBasePath` | (environment) | One segment, like `/panel/` | The secret path. Applied at the next start. |
| `panel.certFile` / `panel.keyFile` | `webCertFile` / `webKeyFile` | (environment) | | The TLS pair. Applied at the next start. |
| `panel.trustedProxies` | `trustedProxyCIDRs` | (environment) | Addresses or CIDRs, comma-separated | Who may set forwarded headers. |
| `panel.sessionMinutes` | `sessionMaxAge` | 720 | 1 to 525600 | How long a sign-in lasts, in minutes. `panel.sessionHours` is the old unit, read once to migrate. |
| `panel.defaultLocale` | `defaultLocale` | `WUI_DEFAULT_LOCALE` | `en`, `fa` | The default interface language. |
| `panel.outbound` | `panelOutbound` | (empty: direct) | An outbound tag | The outbound the panel's own traffic leaves through. |
| `panel.pageSize` | `pageSize` | 25 | 0 to 1000; 0 shows everything | Rows per table page. |
| `panel.timeLocation` | `timeLocation` | (empty: server's zone) | An IANA zone, like `Asia/Tehran` | The time zone scheduled work runs in. |
| `panel.datepicker` | `datepicker` | `gregorian` | `gregorian`, `jalalian` | The calendar dates are shown in. |
| `panel.expireDiffDays` | `expireDiff` | 3 | 0 or more | Days left at which a customer counts as running out. |
| `panel.trafficDiffGB` | `trafficDiff` | 1 | 0 or more | GB left at which a customer counts as running out. |
| `panel.informEnable` / `panel.informURI` | `externalTrafficInformEnable` / `externalTrafficInformURI` | off | URI begins with `http://` or `https://` | POST each usage collection to this address. |

### Defaults for new customers

| Key | JSON | Default | Limits |
|---|---|---|---|
| `client.defaultQuotaBytes` | `defaultQuotaBytes` | 0 (unlimited) | bytes |
| `client.defaultExpiryDays` | `defaultExpiryDays` | 0 (never) | 0 to 3650 |
| `client.defaultDeviceLimit` | `defaultDeviceLimit` | 1 | 1 to 64 |
| `client.defaultRateBitsPerSec` | `defaultRateBitsPerSec` | 0 (no speed limit) | bits per second |
| `client.defaultResetCycle` | `defaultResetCycle` | `none` | `none`, `daily`, `weekly`, `monthly` |
| `client.defaultInterfaceId` | `defaultInterfaceId` | 0 (none) | a tunnel id |

### Telegram bot (`notify.*`)

| Key | JSON | Default | Meaning and limits |
|---|---|---|---|
| `notify.enabled` | `notifyEnabled` | off | Needs a chat id when on. |
| `notify.botToken` | `notifyBotToken` | | Write-only: read back as `********`; sending `********` keeps the stored one. |
| `notify.chatId` | `notifyChatId` | | Where messages go. |
| `notify.kinds` | `notifyKinds` | none | Comma-separated event kinds to send. |
| `notify.lang` | `notifyLang` | `en` | `en` or `fa`. |
| `notify.apiServer` | `notifyAPIServer` | (Telegram's own) | Replaces `api.telegram.org`; begins with `http://` or `https://`. |
| `notify.runTime` | `notifyRunTime` | `@daily` | When the periodic report goes: a crontab line, or `@hourly`, `@daily`, `@weekly`, `@monthly`, `@every 30m`. |
| `notify.backup` / `notify.backupTime` | `notifyBackup` / `notifyBackupTime` | off | Send the database to the chat on this schedule (same forms; not more often than every 10 minutes; required when on). |
| `notify.cpuThreshold` / `notify.memoryThreshold` / `notify.outboundDownThreshold` | `notifyCPUThreshold` / `notifyMemoryThreshold` / `notifyOutboundDownThreshold` | 80 / 80 / 50 | Percent, 0 to 100. Shared with the Bale bot. |
| `notify.backupLastAt` / `notify.backupLastSchedule` | | | Kept by the bot: when the last automatic backup went, and on which schedule. |

### Bale bot (`bale.*`)

Bale is an Iranian messenger whose bot API matches Telegram's. Its keys mirror the Telegram ones on a bot and chat of its own: `bale.enabled` (`baleEnabled`, needs a chat id), `bale.botToken` (`baleBotToken`, write-only), `bale.chatId` (`baleChatId`), `bale.kinds` (`baleKinds`), `bale.lang` (`baleLang`, default `fa`), `bale.runTime` (`baleRunTime`, default `@daily`), `bale.backup` / `bale.backupTime` (`baleBackup` / `baleBackupTime`, default `@daily`), and `bale.backupLastAt` / `bale.backupLastSchedule`, kept by the bot.

### Email (`mail.*`)

| Key | JSON | Default | Limits |
|---|---|---|---|
| `mail.enabled` | `mailEnabled` | off | When on: a server, a from address (or user name) and a recipient are required. |
| `mail.host` / `mail.port` | `mailHost` / `mailPort` | / 587 | port 0 to 65535 |
| `mail.username` / `mail.password` | `mailUsername` / `mailPassword` | | the password is write-only, like the bot token |
| `mail.from` / `mail.fromName` / `mail.to` | `mailFrom` / `mailFromName` / `mailTo` | | |
| `mail.encryption` | `mailEncryption` | `starttls` | `starttls`, `tls`, `none` |
| `mail.kinds` | `mailKinds` | none | the events to email |

### Backups

| Key | JSON | Default | Limits |
|---|---|---|---|
| `backup.everyHours` | `backupEveryHours` | 24 | 0 to 720; 0 is off |
| `backup.keep` | `backupKeep` | 7 | 0 to 365 |

The backup password is not a setting: it is the file `backup.password` in `/var/lib/wui/keys/`, never in the database or a backup. Set it with `PUT /api/backups/password` (at least 10 characters).

### Subscription service (`sub.*`)

Set on the **Subscriptions** settings page or `PUT /api/subscription`.

| Key | JSON | Meaning |
|---|---|---|
| `sub.enabled` | `enabled` | Serve customers' links. |
| `sub.path` | `path` | Where the service answers, default `/subscribe/`. Takes effect on the next request. |
| `sub.host` | `host` | The host put in each link; empty is the address the panel was reached on. |
| `sub.title` | `title` | The profile name apps show. |
| `sub.updateHours` | `updateHours` | How often apps are told to refetch. |
| `sub.reverseProxyUri` | `reverseProxyUri` | The public prefix when a proxy sits in front. |
| `sub.listen` / `sub.port` / `sub.certFile` / `sub.keyFile` | `listen` / `port` / `certFile` / `keyFile` | A listener of its own (port 0: the panel's). Applied at start. |
| `sub.encode` | `encode` | Return text subscriptions base64-encoded. |
| `sub.supportUrl` / `sub.profileUrl` / `sub.announce` | `supportUrl` / `profileUrl` / `announce` | Shown in the customer's app. |
| `sub.template` | `template` | The look of the customer's page in a browser. |
| `sub.former` | `former` | Up to 5 earlier addresses still answered, so old links keep working. |

### Routing (`routing.*`)

Set on the **Routing** page or `PUT /api/routing`: `routing.blockBitTorrent`, `routing.blockIps`, `routing.blockDomains`, `routing.blockPorts`, `routing.directIps`, `routing.directDomains`, `routing.defaultOutbound`, `routing.ipv4Domains`, `routing.failClosed`, `routing.splitMode`, `routing.splitList`, `routing.splitOutbound`. See [Routing](/panel/routing).

### Kept by the panel itself

These are written by the panel, not by a form. Do not edit them.

| Key | Holds |
|---|---|
| `engine.settings` | The engine settings as one JSON document (`GET` / `PUT /api/engine`). |
| `provider.warp`, `provider.nord`, `provider.pia` | The WARP device and the NordVPN and PIA accounts. |
| `nodes.mtls_ca_cert`, `nodes.mtls_ca_key`, `nodes.mtls_client_cert`, `nodes.mtls_client_key` | This panel's node authority and client certificate. |
| `nodes.mtls_trust_ca` | The authority a managing panel must present (`POST /api/nodes/mtls/trust`). |
| `nodes.panelTag` | This panel's tag on 3x-ui and Pasarguard nodes. |
| `sharing.historyImport` | That the server's log was read back into the sharing record. |
| `usage.files_since` | When per-file usage counting began. |

`auth.jwt_secret` is retired: since 3.0 the session key is the file `/var/lib/wui/keys/session.key`, and the row is removed at start.

## Paths

| Path | What |
|---|---|
| `/usr/local/bin/wui` | The panel. |
| `/usr/local/bin/w-ui` | The menu. |
| `/etc/systemd/system/wui.service` | The unit. `wui-l2tp`, `wui-firewall` and `wui-update` are the root helpers beside it. |
| `/etc/wui/` | `wui.env`, `db.env`, `certs/`, `install-result.env`. |
| `/var/lib/wui/` | `wui.db`, `keys/`, `openvpn/`, `l2tp/`, `geoip/`, `hops/`, `history.gob`. |
| `/var/lib/wui/keys/` | The session-signing key and the backup password. Never archived, never restored over. |
| `/var/backups/wui/` | Scheduled backups. |
| `/var/log/wui/` | fail2ban's ban log. |
| `/root/.acme.sh/` | acme.sh and its renewal state. |

## Walkthrough: move the panel to another port

1. Open **Settings → General**, set the port, and save. Or on the server: `wui setting set --port 2087`.
1. Restart the panel: the **Restart** button, or `systemctl restart wui`.
1. Open the new address. `wui setting show` prints it as `listen`, `port` and `basePath`.
1. If a firewall is on, open the new port first: `w-ui` → 23.
