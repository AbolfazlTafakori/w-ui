---
description: "What a backup holds, how to take one by hand or on a schedule, how to encrypt it, how to restore it from the panel or the terminal, what is checked before anything changes, and how an archive moves between SQLite and PostgreSQL and across versions."
---

# Backup and restore

This page explains what a W-UI backup contains, every way to take one, how to protect it with a password, and how to restore it on the same server or a new one. It also lists every check a restore makes before it changes anything (deepened in 3.3.0), how archives cross between the two database engines and between versions, and where every file lives.

A **backup** is one archive file that holds the panel's database and data directory. It is the one thing that cannot be regenerated: the interfaces' private keys and every customer's credentials. Lose those, and every customer has to be issued new files. The binary, the packages and the certificate can all be replaced; the backup cannot. Treat the archive like a password file.

## What is in it

One `.tar.gz` (or `.tar.gz.enc` when encrypted), holding:

- **`wui.db`**: a consistent SQLite snapshot, taken with `VACUUM INTO` rather than as a raw copy that could be caught mid-write. It is only in backups from a SQLite panel. If the snapshot cannot be taken, the live file is **not** archived in its place, since it can lack changes still in the write-ahead log; the dump below carries the database instead. A backup with neither is not written, and the failure is reported.
- **`wui-dump/`**: the whole database as a stream, in parts of at most 8 MiB (`00001.jsonl`, `00002.jsonl`, …). It is in every backup, whichever engine, and on PostgreSQL it is the database. This is the copy that crosses engines and versions: a column a newer panel added is left at its default, and a column it dropped is ignored.
  - **One moment.** Every table is read inside one read-only transaction (REPEATABLE READ on PostgreSQL), so a backup taken while customers are being added or removed never holds a file without its customer. It takes no lock that holds back the panel.
  - **Small and steady on memory.** Rows are written as they are read, one part in memory at a time: measured at 50,000 customers with a file on each of seven protocols (2.4 million rows), the backup held under 5 MiB, against more than a gigabyte for the JSON copy older versions wrote.
  - **Exact.** Every number is written as stored, the largest byte counters included, and every time to the microsecond, which is what both engines keep.
  - **Checked.** Every table ends with its number of rows and the SHA-256 of its rows, and the dump ends with a line saying it is complete. Checking an archive, and every restore before it touches anything, reads it to the last row; a cut, damaged or altered dump is refused.
  - Older backups carry **`wui-export.json`** instead, every table in one JSON document. They still restore.
- **Everything else in `/var/lib/wui`**, such as OpenVPN's PKI and server files and the generated profiles. Left out are the backups themselves, SQLite's write-ahead sidecars, a restore waiting to be applied, an update waiting for the update helper, and `keys/`.

::: tip Nothing in a backup opens the panel it came from
The key that sessions are signed with, and the backup password, live in `/var/lib/wui/keys/`, which is never archived and never restored over. Before 3.0 the session key was in the database, so a backup could be used to sign in to its panel as its owner. 3.0 moved the key out and made a new one, so every backup taken before carries a key that opens nothing.
:::

## Encryption

Set a **Backup password** under **Settings → Backups**, and every archive from then on is encrypted with it, the ones sent to Telegram included. The password must be at least 10 characters.

1. Open **Settings → Backups**.
2. Type the password in **Backup password** and press **Save**. The panel answers "Backup password saved; archives are encrypted from now on", and the field shows **Archives are encrypted**.
3. Write the password down somewhere other than this server.

To stop encrypting, press **Stop encrypting**; the panel shows "Archives are no longer encrypted".

What you need to know:

- An encrypted archive is named `….tar.gz.enc`, cannot be read without the password, and is refused whole if it was cut short or changed.
- The password is kept in `/var/lib/wui/keys/backup.password`: not in the database, and not in any backup. Archives taken before it was set stay as they were.
- **An encrypted archive restores only where the same password is set.** On a new server, set the password first, then upload the archive.
- Without a password, archives are plain `.tar.gz`. If the Telegram bot sends them, the panel's security warnings say so, and so does every archive's caption in the chat, until a password is set.
- For experts: AES-256-GCM in 64 KiB chunks, each bound to its place and to whether it is the last. The key is scrypt (N=2¹⁵, r=8, p=1) of the password and a random salt per archive.

::: danger
Lose the password and every encrypted archive is useless. Nobody, the panel included, can open it.
:::

## Taking a backup

| Where | How |
|---|---|
| The panel | **Overview → Backup & Restore → Download backup**: the archive downloads to your computer. Or **Settings → Backups → Back up now**, which writes it to the server's list, where any archive can be downloaded. |
| On a schedule | **Settings → Backups**: **Take a backup every** (zero turns scheduled backups off) and **Keep** (how many archives to keep; older ones are removed after each backup). Written to `/var/backups/wui`. The schedule is read from the newest archive on disk, so restarting the panel does not postpone it. |
| The terminal | `w-ui backup` → **1. Create a backup**, which prints the archive's path. Or `wui backup create`, run with the panel's environment (the menu supplies it). |
| Telegram | Automatically, at the time set in **Settings → Telegram Bot → Backup** ([Telegram bot](/panel/telegram#automatic-backup)); or at once, with the bot's **💾 DB backup** button. See [Backups to Telegram](/examples/backup-telegram). |
| Uninstall | A last copy is written to `/root/wui-last-copy-<date>.tar.gz` before anything is removed. |

Two backups taken in the same second, such as a manual one beside a scheduled one, or a restore's safety copy beside either, get distinct names (`…-2.tar.gz`) instead of one overwriting the other.

To list the archives on the server: `w-ui backup` → **3. List backups**, which prints each name, size and time.

### Keep a copy off the server

A backup on the same disk dies with the disk. Copy archives elsewhere regularly. From your own computer:

```bash
scp root@203.0.113.9:/var/backups/wui/*.tar.gz* ./wui-backups/
```

Or let the Telegram bot deliver them.

## Restoring

A **restore** replaces every customer, key and account on this server with the archive's. It never unpacks over the live data. The archive is checked end to end, a copy of what is there now (the **safety copy**) is taken first, and the files are staged beside the data directory. The **next start** applies them, since that is the only moment nothing has the database open.

### From the panel

1. If the archive is encrypted, make sure **Settings → Backups → Backup password** is the password it was taken with.
2. Go to **Overview → Backup & Restore**.
3. Decide on **Keep this server's addresses** (on by default; see [Addresses](#addresses) below).
4. Press **Choose a file**, pick the archive, and confirm **Restore**.
5. The panel checks the archive, takes the safety copy, and restarts itself. The page reloads once the panel is back, not after a guessed number of seconds.
6. Sign in with the **archive's** administrator name and password: the accounts come from the archive.

To restore an archive already on the server, use **Settings → Backups → Restore** on its row. **Upload an archive** there adds one from another server to the list.

### From the terminal

1. Copy the archive to the server, for example to `/root/backup.tar.gz`.
2. Run `w-ui backup`, choose **2. Restore from a backup**, and give the path.
3. Confirm. The menu answers with what it staged and where the safety copy is, restarts the panel, and says "Restored; the panel is running on the archive's data". If the panel does not come back, it says so and points you to `journalctl -u wui -n 50`.

Or by hand:

```bash
wui backup restore /root/backup.tar.gz
systemctl restart wui
```

`wui backup restore` prints `staged N files from …; the current data is kept at …` and then `restart the panel to apply it: systemctl restart wui`. Add `--move-addresses` to take the archive's addresses instead of this server's. Run as root, as the menu is, what it writes is given to the panel's own user, so the panel can read the staged restore.

::: warning
Do not unpack the archive by hand with `tar`. Its paths are relative to the data directory, and a manual unpack skips every check below, the safety copy and the clean-up.
:::

### Checking an archive without restoring

```bash
wui backup check /root/backup.tar.gz
```

It reads the archive through and prints, for example, `ok: the archive is whole; its database copy holds 42 tables and 180311 rows, every one matching its checksum (taken … on sqlite, version 3.3.0)`. For an older archive with only a SQLite file or `wui-export.json`, it says the archive is whole and that the restore checks the database as it loads.

### What is checked, and what happens if it fails

These checks run before anything changes. 3.3.0 added and tightened several of them.

- **The archive is read whole first.** A cut, damaged or altered archive, or an encrypted one without the right password, is refused, and nothing is staged.
- **The archive being restored is never deleted** to keep within the number of backups kept, even when the safety copy taken first would otherwise push it out.
- **A database file in the archive is opened and checked first.** A damaged one, or one from a panel with database changes this one does not know, is refused then, with nothing staged; it is never found by a panel that will not start.
- **A database dump from a newer panel is refused** before anything is loaded. Update this panel first.
- **The load is one transaction**, read back and checked against the backup before it is kept. If it is refused at the start, the files restored with it are put back as they were, and the panel runs on its own data and its own files.
- **The panel's latest writes are kept** whenever its database file is not itself replaced.
- **Uploads** take archives up to 8 GiB; a larger file is refused as too large, with the limit named.
- **A backup with a switched-off tunnel or node, or a customer allowed no device,** restores exactly. Before 3.3.0 such a backup was refused at the restore.

If a restore fails after the restart, your previous data is still in the safety copy in `/var/backups/wui/`: restore that archive the same way.

### What a restore keeps from this server

**How this panel is reached never changes.** Its port, URL path, domain, certificate files, trusted proxies and the subscription service's own listener are kept from this server, whatever the archive says. Older versions took them from the archive, which could put the panel on a port the firewall never opened, under a path nobody had, or, with a certificate path that does not exist here, stop it from starting at all.

The customers, keys and **accounts** do come from the archive.

### Addresses

Each tunnel tells customers which address to connect to (its endpoint). By default, this server's own addresses are kept over the archive's: the usual reason to restore on another machine is that the first one is gone, and its address with it. To clone one machine onto another and keep the archive's addresses, turn off **Keep this server's addresses** in the panel, or add `--move-addresses` on the command line.

## Across engines and versions

W-UI runs on SQLite (one file, the default) or PostgreSQL (a database server, for very large customer counts). An archive from either restores into either.

| Backup from | Restoring into | What happens |
|---|---|---|
| SQLite | SQLite | The snapshot file is put back: an exact copy. |
| SQLite | PostgreSQL | The dump is loaded into PostgreSQL, with ids kept and sequences moved past them. |
| PostgreSQL | PostgreSQL | The dump is loaded. |
| PostgreSQL | SQLite | The dump is loaded into a fresh SQLite file. |
| An older W-UI | A newer one | The schema is migrated first, then the data lands in it. |
| A newer W-UI | An older one | Refused with a clear message when the dump's format is newer than the panel understands. Update the panel first. |

A dump is loaded in **one transaction**. As it is read, every table's count and checksum is checked; then what was written is read back from the database, still inside the transaction, and held to the backup: every table's rows, and every value by its checksum. Only then is it committed. Anything short of that (a damaged file, a value the engine would change without a word) rolls everything back, the panel starts on the data it had, and the dump is kept beside it as `.restore-dump.jsonl.failed`. Measured at 2.4 million rows: under 10 MiB of memory, about a minute and a half into PostgreSQL and under four minutes into SQLite.

### Moving between SQLite and PostgreSQL

`w-ui` → **25. PostgreSQL** (or `w-ui postgres`):

| Option | What it does |
|---|---|
| **1** Install PostgreSQL | Installs the server and makes the panel's `wui` database and role. |
| **2** Migrate SQLite -> PostgreSQL | Moves the panel's data to PostgreSQL. |
| **9** Backup & Restore (either engine) | Opens the backup menu. |
| **10** Migrate PostgreSQL -> SQLite | Moves it back. |

A move:

1. takes a backup on the engine the panel is on, and checks it to the last row. A backup that does not check out moves nothing;
2. stages the restore while still on that engine, so this server's own addresses are read from the real data;
3. switches the connection, starts the panel, and waits for it to report the load, however long a large panel takes;
4. if the load fails, or the panel stops, puts the panel back on the engine and the data it had, by itself.

The old engine's data is left where it was, in case of a change of mind. Tunnels stay up throughout: moved on the test server both ways with every WireGuard peer and OpenVPN session kept, and every customer's subscription link answering byte for byte as before.

## Where things are

| Path | What |
|---|---|
| `/var/backups/wui/` | Scheduled backups and the panel's own, with retention. Outside the data directory, so a restore cannot overwrite them and an uninstall leaves them. |
| `/var/lib/wui/keys/` | The session key and `backup.password`. Never in a backup. |
| `/var/lib/wui/.restore-pending/` | A staged restore, applied and removed at the next start. |
| `/var/lib/wui/.restore-import.json` | A dump waiting to be loaded, for a restore across engines. Removed once loaded; kept as `.failed` if it could not be loaded. |
| `/root/wui-last-copy-*.tar.gz` | The copy an uninstall leaves. |

## Related

- [Move the panel to another server](/examples/move-server)
- [Backups to Telegram](/examples/backup-telegram)
- [Security](/operations/security)
