---
description: "The w-ui management menu: every item and sub-item, what each does and asks, and every subcommand you can run without the menu."
---

# The `w-ui` menu

This page documents `w-ui`, the management menu installed with the panel: every numbered item and every item of its sub-menus, what each one does and what it asks, and the subcommands that run one task without the menu.

## What it is

`w-ui` is a shell script, `/usr/local/bin/w-ui`, for the jobs you do on the server itself rather than in the browser: updating, resetting a forgotten password, getting a certificate, opening the firewall, reading the logs. Run it as root over SSH:

```bash
w-ui
```

It shows a numbered menu; type a number and press Enter. Run `w-ui <subcommand>` instead to do one thing and return, which is what scripts use. The menu is the classic one, number for number; what is the core there is the tunnels here.

```text
  W-UI  ·  WireGuard · OpenVPN · OpenConnect · IKEv2 · L2TP · PPTP   v3.0.0

  ╭──────────────────────────────────────────────────────╮
  │   0  Exit                                            │
  ├──────────────────────────────────────────────────────┤
  │ Install and update                                   │
  │   1  Install                                         │
  │   2  Update                                          │
  │   3  Update to the dev channel (latest commit)       │
  │   4  Update this menu                                │
  │   5  Install an older version                        │
  │   6  Uninstall                                       │
  ├──────────────────────────────────────────────────────┤
  │ Access                                               │
  │   7  Reset username and password                     │
  │   8  Reset the URL path                              │
  │   9  Reset settings                                  │
  │  10  Change the port                                 │
  │  11  Show current settings                           │
  ├──────────────────────────────────────────────────────┤
  │ Service                                              │
  │  12  Start                                           │
  │  13  Stop                                            │
  │  14  Restart                                         │
  │  15  Restart tunnels                                 │
  │  16  Status                                          │
  │  17  Logs                                            │
  │  18  Enable start on boot                            │
  │  19  Disable start on boot                           │
  ├──────────────────────────────────────────────────────┤
  │ Server                                               │
  │  20  SSL certificate                                 │
  │  21  Cloudflare SSL certificate                      │
  │  22  Connection limit                                │
  │  23  Firewall                                        │
  │  24  SSH port forwarding                             │
  │  25  PostgreSQL                                      │
  │  26  Enable BBR                                      │
  │  27  Update geo files                                │
  │  28  Speedtest by Ookla                              │
  ├──────────────────────────────────────────────────────┤
  │ Panel                  ● Running                     │
  │ Start on boot          Yes                           │
  │ WireGuard wg0          udp/443  ● Running            │
  │ OpenVPN OpenVpn        tcp/2053  ● Running           │
  ╰──────────────────────────────────────────────────────╯
```

Under the box: whether the panel is running, whether it starts at boot, and one line per tunnel with its protocol, port and state.

## What each one does

| # | Does | Asks |
|---|------|------|
| 1 | runs the installer | — |
| 2 | fetches the latest release, verifies it, replaces the binary and this script, and restarts. Nothing is asked; port, path, certificate, database and administrator stay. A panel with no certificate is offered one | confirm |
| 3 | the same, from the rolling `dev-latest` build of the latest commit | confirm |
| 4 | replaces this script with the one published for the installed version | confirm |
| 5 | installs a named earlier version | the version |
| 6 | removes the panel, its data and its unit, **after copying the data to `/root/wui-last-copy-…`** | confirm, default no |
| 7 | new username and password (generated unless typed), and whether to drop two-factor | both, 2FA, then whether to restart |
| 8 | a new random URL path | confirm |
| 9 | every panel setting back to the environment's; the admin and customers stay | confirm, default no |
| 10 | the port, applied at the next restart | the port |
| 11 | listen, port, path, certificate, database and **Access URL**, and an offer to get an IP certificate if there is none | — |
| 12–14 | start / stop / restart the service | — |
| 15 | every tunnel again from its configuration; the panel stays up | — |
| 16 | `systemctl status wui` | — |
| 17 | follow the debug log, or clear all journal logs | which |
| 18–19 | enable / disable at boot | — |
| 20 | get a certificate for a domain or for the IP, revoke, force-renew, list, set custom paths | see [Certificates](/guide/certificates) |
| 21 | a wildcard certificate through Cloudflare's DNS API | domain, token |
| 22 | fail2ban on the sign-in form: install, ban duration, unban all, ban log, ban / unban one, live log, status, restart, uninstall | which |
| 23 | ufw: install, list, open, delete, enable, disable, status | which |
| 24 | bind the panel to 127.0.0.1 and print the `ssh -L` command to reach it | which |
| 25 | PostgreSQL: install the server and the panel's database, move the data SQLite → PostgreSQL or back, status, start, stop, restart, autostart, log, and Backup & Restore | which |
| 26 | enable / disable BBR | which |
| 27 | refresh the country lists routing rules use, or fetch one | which |
| 28 | install and run Ookla's speedtest | — |

## The sub-menus

Each sub-menu ends with **0 Back to Main Menu**.

### 17 Logs

| # | Item | Does |
|---|---|---|
| 1 | Debug Log | Follows the panel's log at debug level (`journalctl -u wui -f -p debug`) until Ctrl+C. |
| 2 | Clear All logs | Rotates the systemd journal and deletes every old entry, for every service, not only the panel's. |

### 20 SSL certificate

| # | Item | Does |
|---|---|---|
| 1 | Get SSL (Domain) | Issues a Let's Encrypt certificate for a domain with acme.sh, on port 80 unless you choose another, and offers to set it for the panel. |
| 2 | Revoke & Remove | Revokes a certificate you choose from the list and deletes it. |
| 3 | Force Renew | Renews a certificate you choose, now. |
| 4 | Show Existing Domains | Lists the certificates, the names each covers, and the renewal timer `wui-cert-renew.timer`. |
| 5 | Set Cert paths for the panel | Points the panel at a certificate: one acme.sh made for the panel, or file paths you type (certbot, `/etc/letsencrypt/...`). |
| 6 | Get SSL for IP Address (6-day cert, auto-renews) | A short-lived certificate for the server's IP address, with an IPv6 address too if you give one. |

See [Certificates](/guide/certificates).

### 21 Cloudflare SSL certificate

Issues a certificate, wildcard included, through Cloudflare's DNS. It asks the domain, then either a Cloudflare API token (recommended, scoped to Zone:DNS:Edit) or the Global API Key with the account email. It offers to change acme.sh's `--reloadcmd` and to set the certificate for the panel. Renewal is automatic.

### 22 Connection limit (fail2ban)

| # | Item | Does |
|---|---|---|
| 1 | Install Fail2ban and configure IP Limit | Installs fail2ban and the jail that bans addresses guessing at the sign-in form. |
| 2 | Change Ban Duration | Asks the minutes (default 30). |
| 3 | Unban Everyone | Lifts every ban. |
| 4 | Ban Logs | The ban log in `/var/log/wui/`. |
| 5 | Ban an IP Address | Asks the address. |
| 6 | Unban an IP Address | Asks the address. |
| 7 | Real-Time Logs | Follows fail2ban's log. |
| 8 | Service Status | fail2ban's service status. |
| 9 | Service Restart | Restarts fail2ban. |
| 10 | Uninstall Fail2ban and IP Limit | Offers **Only remove IP Limit configurations** or **Uninstall Fail2ban and IP Limit**. |

### 23 Firewall (ufw)

| # | Item | Does |
|---|---|---|
| 1 | Install Firewall | Installs ufw and allows SSH, HTTP, HTTPS, the panel's port and the tunnels' ports before turning it on. |
| 2 | Port List [numbered] | The rules, numbered. |
| 3 | Open Ports | Asks ports, like `80,443,2053` or a range `400-500`. |
| 4 | Delete Ports from List | By **Rule numbers** or by **Ports**. |
| 5 | Enable Firewall | Turns ufw on. |
| 6 | Disable Firewall | Turns it off. |
| 7 | Firewall Status | Whether it is on, and its rules. |

### 24 SSH port forwarding

Binds the panel to one address so it is reachable only through an SSH tunnel, and prints the command to open one, such as `ssh -L 2222:127.0.0.1:PORT root@SERVER`; you then open `http://localhost:2222/…` on your own computer. Without a certificate it warns that the panel is not secure.

| # | Item | Does |
|---|---|---|
| 1 | Set listen IP | **Use default IP (127.0.0.1)** or **Set a custom IP**. |
| 2 | Clear listen IP | Listen on every address again. |

### 25 PostgreSQL

The panel's current engine is shown under the items, as **Panel database now**.

| # | Item | Does |
|---|---|---|
| 1 | Install PostgreSQL (server + wui database) | Installs the server and creates the `wui` role and database. |
| 2 | Migrate SQLite -> PostgreSQL | Moves the panel's data to PostgreSQL and switches the panel to it. |
| 3 | Status (server & port 5432) | Whether the server runs and listens. |
| 4 | Start PostgreSQL | |
| 5 | Stop PostgreSQL | |
| 6 | Restart PostgreSQL | |
| 7 | Enable Autostart on boot | |
| 8 | View PostgreSQL Log | |
| 9 | Backup & Restore (either engine) | The backup menu below. |
| 10 | Migrate PostgreSQL -> SQLite | Moves the data back to one SQLite file. |

### Backup & Restore (`w-ui backup`)

| # | Item | Does |
|---|---|---|
| 1 | Create a backup | Takes a backup and prints the archive's path. |
| 2 | Restore from a backup | Asks the archive's path, stages it, and applies it on restart. |
| 3 | List backups | The archives in the backup directory. |

The archive holds the database, every tunnel key and every customer credential: treat it like a password file. A backup from any W-UI version, on SQLite or PostgreSQL, restores here. See [Backup and restore](/operations/backup-restore).

### 26 Enable BBR

| # | Item | Does |
|---|---|---|
| 1 | Enable BBR | Switches TCP congestion control to BBR. |
| 2 | Disable BBR | Puts the previous setting back. |

### 27 Update geo files

| # | Item | Does |
|---|---|---|
| 1 | ipverse country lists (every country in use) | Refreshes the country address lists that routing rules use. |
| 2 | Fetch one country now (e.g. ir, ru, cn) | Asks a two-letter country code. |

## Subcommands

```
w-ui start | stop | restart | restart-tunnels | status
w-ui settings                 what the panel is actually running with
w-ui enable | disable         start on boot, or not
w-ui log | banlog             the panel's log; fail2ban's ban log
w-ui update | update-dev      update to the latest release, or to the dev build
w-ui legacy                   install an older version
w-ui install | uninstall
w-ui update-all-geofiles      refresh the country lists; restarts the panel if any changed
w-ui backup                   the Backup & Restore menu
w-ui postgres                 the PostgreSQL menu (also: postgresql)
w-ui setup-fail2ban           install and configure fail2ban's sign-in jail
```

Any other word prints this list.

::: tip Nobody there to answer
A question the script asks with nobody there to answer, such as piped input or a cron job, is answered **no**. A non-interactive run can never install, update or remove anything by accident.
:::

## Walkthrough: you forgot the panel password

1. Connect to the server over SSH as root.
1. Run `w-ui` and choose **7** (**Reset username and password**).
1. Type a new username and password, or press Enter to have them generated.
1. Answer whether to turn off two-factor (yes, if you lost the authenticator too).
1. Let it restart the panel, then sign in with what it printed. Choose **11** to see the panel's address again.
