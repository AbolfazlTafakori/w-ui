---
description: "The wui binary: run with no arguments it is the panel; with a subcommand it is a tool. Every subcommand, every flag, what each prints, and the signals it answers."
---

# The `wui` binary

This page documents the `wui` program itself: running the panel, every subcommand and flag, what each one prints and when it fails, the subcommands systemd runs for you, and the signals the running panel answers.

## What it is

`wui` is one file, `/usr/local/bin/wui`: a static binary with the web interface built in, needing no other library. Run with no arguments, it **is** the panel. Run with a subcommand, it is a tool the `w-ui` menu, the installer and you can use from a terminal.

::: tip Which panel a subcommand acts on
`setting`, `admin`, `token` and `backup` act on the panel installed on this server: they read where its database is from its service, `wui.service`. Run them as root. To name another panel, set its `WUI_*` environment (see [Configuration](/reference/configuration)):
```bash
set -a; . /etc/wui/wui.env 2>/dev/null; . /etc/wui/db.env; set +a
WUI_DATA_DIR=/var/lib/wui wui setting show
```
The `w-ui` menu covers the same tasks. Up to 3.4.4 a subcommand run without that environment made an empty database in `./data` and reported success on it. Running bare `wui` while the service runs starts a second panel, which refuses: `another W-UI panel is already running here`.
:::

## Every subcommand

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

## `setting show`

Prints the configuration the panel actually runs with: the environment, with the settings page's saved values laid over it, as the panel itself does at start. One `name: value` per line, which the `w-ui` script parses:

| Line | Meaning |
|---|---|
| `listen`, `listenIP`, `port` | The address the panel answers on. |
| `basePath` | The secret path. |
| `scheme`, `cert`, `key` | `http` or `https`, and the certificate files. |
| `subEnabled`, `subPort`, `subPath` | The subscription service. |
| `dataDir`, `dbDriver`, `dbSource` | The data and the database (password shown as `redacted`). |
| `collectInterval`, `defaultLocale`, `logLevel`, `logFormat` | From the environment. |
| `admin` | The first administrator's username, or `(none)`. |
| `interfaces`, `clients`, `activeClients`, `accounts` | Counts. |

`--json` prints one JSON object with the keys `listen`, `dataDir`, `dbDriver`, `dbSource`, `collectInterval`, `defaultLocale`, `logLevel`, `logFormat`, `scheme`, `tls`, `tlsCert`, `tlsKey`, `basePath`, `subEnabled`, `subPort`, `subPath`, `admin`, `interfaces`, `clients`, `accounts`, `activeClients`.

## `setting set`

Saves the same values as **Settings → General** and the subscription settings, without a browser. They win over the environment and apply at the next start.

| Flag | Meaning |
|---|---|
| `--listen ADDR` | The address to bind (`0.0.0.0` for every address). |
| `--port N` | The port. |
| `--base-path PATH` | The secret path the panel is served under. |
| `--cert FILE` | Certificate to serve TLS with. |
| `--key FILE` | Its private key. |
| `--no-tls` | Forget the certificate and serve plain HTTP. |
| `--sub-enable` | Serve customers' subscription links. |
| `--sub-disable` | Stop serving them. |
| `--sub-port N` | A port of the subscription service's own (`0`: the panel's port). |
| `--sub-listen ADDR` | The address it binds (default: every address). |
| `--sub-cert FILE` | Certificate for that port (default: the panel's). |
| `--sub-key FILE` | Its private key. |

It answers with where the panel will be, for example `saved; from the next start the panel answers at https://vpn.example.com:2053/k3x9/`, and for the subscription service `saved; the subscription service is off` or where it will be served. Then run `systemctl restart wui`.

## `setting reset`

Forgets every panel setting (port, path, certificate, session length, defaults) and keeps the administrator and every customer. Prints `reset N panel settings; the environment's values apply from the next start`. The `w-ui` menu's item 9 runs it.

## `admin reset`

Resets the administrator's sign-in, or creates one when there is none.

| Flag | Meaning |
|---|---|
| `--username NAME` | The administrator's name (default: keep the current one). |
| `--password PASS` | The new password, at least 8 characters (default: generate one and print it). |
| `--password-stdin` | Read the password from standard input instead, so it never appears in the process list. Not together with `--password`. |
| `--reset-two-factor` | Forget the two-factor secret as well, so the account signs in with the password alone. |
| `--quiet` | Print nothing on success. |

It prints `username: …` and `password: …`, and `note: this password was generated and is shown once` when it made one. Errors: `admin reset: use --password or --password-stdin, not both`, `admin reset: --password-stdin was given nothing to read`, `admin reset: password must be at least 8 characters`.

```bash
echo 'a-long-new-password' | wui admin reset --password-stdin --reset-two-factor
```

## `token issue`

```
wui token issue --name NAME [--quiet]
```

Mints an owner API token (`wui_…`) for automation: `token "NAME" issued; it is shown once:`, the token, and how to send it (`Authorization: Bearer <token>`). `--quiet` prints only the token. Without `issue`: `token: want "issue --name NAME"`. See [API](/reference/api).

## `backup`

| Subcommand | Does |
|---|---|
| `create [--dir DIR]` | Writes the same archive the panel's scheduler writes and prints its path: the SQLite snapshot when there is one, the server files, and the portable database dump, so it restores into a panel on either database engine and into a newer W-UI. Sealed when a backup password is set. Default directory: `WUI_BACKUP_DIR`. |
| `list [--dir DIR]` | One line per archive: name, size in bytes, and when it was taken. |
| `check FILE` | Reads the archive through without restoring: whole, and its database copy matching every table's checksum. Prints `ok: …` with the number of tables and rows. |
| `restore FILE [--move-addresses]` | Copies the archive into the backup directory, checks it, keeps a copy of the current data beside it, and stages it; the next start applies it. Prints `staged N files from …; the current data is kept at …` and `restart the panel to apply it: systemctl restart wui`. |

By default a restore keeps this server's own addresses (tunnel endpoints) over the archive's, since the usual reason to restore is that the old machine is gone. `--move-addresses` takes the archive's too, for cloning one machine onto another. How the panel itself is reached is kept either way. The file may come before or after the flags. See [Backup and restore](/operations/backup-restore).

## Release signing

These three are for building and checking releases; an operator rarely needs them.

| Command | Does |
|---|---|
| `wui keygen` | Prints a new Ed25519 key pair: the public half to build releases with (`-ldflags "-X github.com/abolfazl/w-ui/internal/update.PublicKey=…"`), and the private half as `WUI_SIGNING_KEY=…`. Nothing is stored. |
| `wui sign <binary>` | Signs a build with `WUI_SIGNING_KEY` and writes `<binary>.sig`. |
| `wui verify <binary> <sig>` | Checks a build against the key this panel was built with. Prints `signature ok` and exits 0 when it is signed. |

The panel installs an update only when its signature matches the key built into it; see [Updating](/guide/update).

## Run by systemd

You do not run these by hand.

| Command | Run by | Does |
|---|---|---|
| `wui apply-update DATA_DIR` | `wui-update.service`, as root | Installs the update the panel downloaded into `DATA_DIR/update` and restarts it. |
| `wui l2tp-agent DATA_DIR` | `wui-l2tp.service`, as root, while such a tunnel exists | Runs the L2TP/IPsec, PPTP, IKEv2 and OpenConnect tunnels the panel describes in `DATA_DIR/l2tp`. See [How enforcement works](/reference/how-it-works). |
| `wui pptpd CONF` | The agent | W-UI's own PPTP server, with a tunnel's configuration. |
| `wui xray-agent DATA_DIR` | `wui-xray-agent.service`, as root, while an Xray inbound exists | Writes xray's configuration from `DATA_DIR/xray` and runs it as `wui-xray.service`. |
| `wui singbox-agent DATA_DIR` | `wui-singbox-agent.service`, as root, while a sing-box inbound exists | The same for `DATA_DIR/singbox` and `wui-singbox.service`. |
| `wui masque-agent DATA_DIR` | `wui-masque.service`, as root, while a MASQUE inbound exists | Is the MASQUE server, from `DATA_DIR/masque`. |
| `wui firewall-sync DATA_DIR` | `wui-firewall.service`, as root | Lets the tunnels' ports through ufw or firewalld, when one is on. |

## Signals

| Signal | Effect |
|---|---|
| `SIGHUP` (`systemctl reload wui`) | Restarts every tunnel from its stored configuration without stopping the panel. |
| `SIGTERM` / `SIGINT` (`systemctl stop wui`) | Stops the panel and leaves the tunnels running. |
