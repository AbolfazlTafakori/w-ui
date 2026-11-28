---
description: "Where W-UI's database lives, SQLite or PostgreSQL, every table in it, the portable dump format backups carry, and how to look inside safely."
---

# Database

This page describes W-UI's database: the two engines it runs on, every table and what it holds, the portable dump a backup carries, how the schema is upgraded, and how to read the data yourself without breaking anything.

## What the database is for

A **database** is where a program keeps its records. W-UI keeps everything it knows there: customers, their devices and keys, tunnels, resellers, settings, usage history. It is the **source of truth**: the firewall rules and tunnel settings in the kernel are rebuilt from it every two seconds (see [How enforcement works](/reference/how-it-works)), so whatever the database says is what the server does.

## The two engines

| Engine | When | Where |
|---|---|---|
| **SQLite** (default) | Any panel up to the low thousands of customers. Nothing to install or run. | One file, `/var/lib/wui/wui.db`, with its `-wal` and `-shm` companions while the panel runs. Readable by the panel's own user alone. |
| **PostgreSQL** | Large panels, where the usage writer's insert rate outgrows one file. | A server on the same machine or elsewhere. The connection string is `WUI_DB_SOURCE` in `/etc/wui/db.env`, readable by root only. |

Choose PostgreSQL at install with `--db postgres`, or later from `w-ui` → 25 (**PostgreSQL**) → 1 (install the server and the `wui` database) and 2 (**Migrate SQLite -> PostgreSQL**). Item 10 moves it back. The engine is `WUI_DB_DRIVER` (see [Configuration](/reference/configuration)). Continuous integration installs and tests both.

## Tables

Every table, as the panel creates it. Names are the model names in `internal/database/model`, in the plural with underscores.

| Table | Holds |
|---|---|
| `nodes` | This panel and every server it manages: W-UI panels, 3x-ui and Pasarguard nodes, their address, token hash and last probe. |
| `interfaces` | Tunnels: name, protocol, port, subnet, mode, keys, AmneziaWG parameters, OpenVPN's authority and server certificate, stealth transport, and each protocol's own settings. |
| `clients` | Customers: name, quota, usage, expiry or duration, device limit (`device_limit`), reset cycle, speed limit, status, subscription token, Telegram id, owner. |
| `accounts` | One row per customer device per tunnel: its keys or sign-in, address, transport secret, last handshake. |
| `user_subs` | The links of individual users in a plan for several: one row per user, by name. |
| `traffic_samples` | Usage history. |
| `ip_leases` | Which tunnel address is given to which device. |
| `admins` | The owner, the admins and the resellers: a bcrypt password hash, the second factor, role, ceilings, and whether they are switched on. |
| `admin_interfaces` | Which tunnels each reseller or admin may sell on. |
| `admin_menu_permissions` | Which pages the owner allowed each admin. |
| `api_tokens` | Hashes of the owner's machine tokens (`wui_`). |
| `operator_tokens` | Hashes of operators' own tokens (`wuo_`), with expiry and last use. |
| `operator_actions` | What admins and resellers changed: the action and how it ended, never what was sent. Kept 90 days. |
| `capacity_accounts` | Each operator's users and tokens: given, in use, handed on. |
| `capacity_entries` | Every movement of those figures; each figure is the sum of its entries. |
| `groups` | Groups, with their note. |
| `client_groups` | Who is in which group: one row per customer per group. |
| `account_endpoints` | Where each device was last seen from, for sharing detection. |
| `sharing_events` | The sharing history: each time a device was seen from several places or held off, kept after the customer is deleted. |
| `outbounds` | Ways out of the server: WireGuard hops, proxies, provider hops, and the built-in `direct` and `blocked`. |
| `outbound_subs` | Outbound subscriptions: a URL fetched on a schedule that produces outbounds. |
| `balancers` | Tags that spread traffic over several outbounds. |
| `routing_rules` | Routing rules, in evaluation order. |
| `hosts` | The public addresses customers are handed, per tunnel. |
| `settings` | Every panel setting as `key` / `value`. Every key is listed in [Configuration](/reference/configuration#panel-settings-settings-table). |
| `schema_migrations` | Which schema migrations this database has been through. |

The key sessions are signed with and the backup password are not in the database: they are files in `/var/lib/wui/keys/`, so a stolen backup carries neither.

## Schema upgrades

At start the panel adds whatever new tables, columns and indexes its models have, then runs its numbered migrations once each, recording them in `schema_migrations`. Nothing is ever dropped, so an older backup restores into a newer panel. Settings the panel no longer uses are removed at start (today: `auth.jwt_secret`).

## The dump format

A backup carries the database twice when it can: the SQLite file itself, and a **portable dump** that restores into either engine and into a newer W-UI. On PostgreSQL the dump is the only copy. It is written as it is read, one table at a time, from one read-only snapshot, so it is consistent even while customers change.

Inside the archive the dump is in parts under `wui-dump/` (`00001.jsonl`, `00002.jsonl`, …, each at most 8 MiB); read in order they are one stream of JSON lines:

```
{"wui":"dump","format":2,"version":"3.2.1","driver":"postgres","takenAt":"..."}
{"table":"clients","columns":["id","name",...]}
[1,"alice",...]
{"end":"clients","rows":1,"sha256":"..."}
...
{"complete":true,"tables":24,"rows":12345}
```

| Line | Meaning |
|---|---|
| Header | Always first, beginning with `{"wui":"dump"`. `format` is `2`; a reader refuses a newer one. |
| `{"table":…,"columns":[…]}` | A table begins; its column names in order. |
| `[…]` | One row, values in column order. Strings, booleans and `null` as JSON; numbers exactly as stored; times as RFC 3339 with nanoseconds; bytes as `{"b":"<base64>"}`. |
| `{"end":…,"rows":N,"sha256":"…"}` | The table ends: its row count and the SHA-256 of its row lines. |
| `{"complete":true,…}` | The stream is whole. |

A load checks every count and checksum as it goes and runs in one transaction: a cut, corrupted or altered file is refused and the database is left as it was, never half-loaded. `wui backup check FILE` runs the same check without restoring. Archives from older versions carry `wui-export.json` (every table in one JSON document) instead; they still restore.

## Looking inside

For SQLite:

```bash
apt install sqlite3
sqlite3 /var/lib/wui/wui.db '.tables'
sqlite3 -header /var/lib/wui/wui.db 'select id,name,status,quota_bytes,used_bytes from clients;'
```

For PostgreSQL, read the DSN from `/etc/wui/db.env` and use `psql` with it.

::: danger Read freely; write only with the panel stopped
The panel enforces whatever the database says. Change rows only with the panel stopped (`systemctl stop wui`), only if you know why, and with a backup taken first. Almost everything has an API endpoint that changes it safely; prefer that.
:::

## Backups

Scheduled backups go to `/var/backups/wui/` as `wui-backup-YYYYMMDD-HHMMSS.tar.gz`, or `….tar.gz.enc` when a backup password is set. **Settings → Backups** sets how often and how many to keep, and the Telegram or Bale bot can receive each one. Restore through the panel or the menu, never by unpacking the archive by hand: **Backup & Restore** → **Choose a file**, `w-ui backup` → 2, or `wui backup restore FILE`. See [Backup and restore](/operations/backup-restore).

## Moving to another server

Install on the new server and restore a backup there. Tunnels come up with the same keys and ports, so customers' configurations keep working once DNS or the endpoint address points at the new machine. See [Move the panel to another server](/examples/move-server).
