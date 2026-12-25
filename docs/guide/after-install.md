---
description: "What the installer's final summary says line by line, the install-result file, what else was set up, and what to do if you lost the password."
---

# After the install

The installer ends with everything you need on one screen. This page explains each line of that summary, the file that keeps the same values for scripts, what else the installer set up, and how to recover a lost password. Copy the summary somewhere safe before you close the terminal: the generated password is shown only here.

## The summary

It comes in three parts. First, the overview:

```
────────────────────────────────────────────────────────────
  W-UI is installed

  Panel      https://203.0.113.9:41234/aBcDeFgHiJkLmNoPqR/
  Subs       https://203.0.113.9:52811/subscribe/<token>
  Username   kQz8mR2pLw
  Password   Hn4vT9xB2cWq7sYe

  This password was generated and is shown once. Write it down.

  Installed
    WireGuard    v1.0.20210914
    AmneziaWG    v1.0.20241018
    OpenVPN      2.6.12
    L2TP/IPsec   installed, off until used
    IKEv2        installed, off until used
    PPTP         installed, off until used
    OpenConnect  installed, off until used
    xray         26.3.27
    nftables     v1.0.9
    forwarding   on
    listening    0.0.0.0:41234
    URL path     /aBcDeFgHiJkLmNoPqR/ — nothing else on this address answers
    certificate  Let's Encrypt for 203.0.113.9, 6 days, renews itself every 6 hours

  Commands
    w-ui                        the management menu
    systemctl status wui        service state
    journalctl -u wui -f        live log
    systemctl restart wui       restart
    bash <installer> --uninstall   remove (keeps the database)

  Next open the panel, add an interface, then add clients.
────────────────────────────────────────────────────────────
```

(The versions are examples.) In the **Installed** list a version or "installed" is green, **not installed** is yellow (you skipped it, or it could not be installed; the panel installs it with the first tunnel of that kind), and **missing** or **off** is red and needs attention.

Then the box with the credentials:

```
  ═══════════════════════════════════════════
       Panel Installation Complete!
  ═══════════════════════════════════════════
  Username:    kQz8mR2pLw
  Password:    Hn4vT9xB2cWq7sYe
  Port:        41234
  Sub Port:    52811
  WebBasePath: aBcDeFgHiJkLmNoPqR
  Database:    SQLite (/var/lib/wui/wui.db)
  Access URL:  https://203.0.113.9:41234/aBcDeFgHiJkLmNoPqR/
  API Token:   wui_Qm3…
  ═══════════════════════════════════════════
  ⚠ IMPORTANT: Save these credentials securely!
  ⚠ SSL Certificate: Enabled and configured
  Install result written to /etc/wui/install-result.env (mode 600).
```

Without a certificate the last warning reads `SSL Certificate: Skipped — panel is HTTP-only. Use a reverse proxy or SSH tunnel.`

Last, the box of `w-ui` subcommands (below).

## What each line is

| Line | What it is | Where to change it later |
|------|-----------|--------------------------|
| Username / Password | The administrator account | `w-ui` → 7, or **Settings → Authentication** |
| Port | The one port the panel answers on, by address and by domain | `w-ui` → 10 |
| Owner Port | Only shown with `--owner-port`: the owner's own port | **Settings → General** |
| Sub Port | The subscription service's port, carried in customers' links | **Settings → Subscription** |
| WebBasePath | The secret path; nothing outside it answers | `w-ui` → 8 |
| Database | SQLite and its file, or PostgreSQL (`wui` on 127.0.0.1, credentials in `/etc/wui/db.env`) | `w-ui` → 25 |
| Access URL | The address to open in a browser | |
| API Token | A bearer token named `installer`, for automation | **Settings → Authentication → API Token**, or `wui token issue` |

If the account could not be created up front, the panel creates one on first start and prints its password to the log; the summary then shows it, or tells you to run `journalctl -u wui | grep -A6 "First run"`.

## `/etc/wui/install-result.env`

The same values in a form a script can read, readable by root only (mode 600). A cloud-init script or a login banner can pick them up from here:

```bash
WUI_USERNAME=kQz8mR2pLw
WUI_PASSWORD=Hn4vT9xB2cWq7sYe
WUI_PANEL_PORT=41234
WUI_WEB_BASE_PATH=aBcDeFgHiJkLmNoPqR
WUI_ACCESS_URL=https://203.0.113.9:41234/aBcDeFgHiJkLmNoPqR/
WUI_API_TOKEN=wui_Qm3…
WUI_SUB_PORT=52811
WUI_SUB_URL=https://203.0.113.9:52811/subscribe/
WUI_DB_TYPE=sqlite
```

Only the install writes this file. An update, whichever way you run it, leaves it exactly as it is and issues no new token. The installer does read `WUI_SUB_PORT` from it on a later run, so keep it, or keep a copy, if you delete the password from it.

::: warning
The file holds the password in plain text. Once the values are somewhere safer, delete the `WUI_PASSWORD` line or the file.
:::

## What else the installer set up

- **fail2ban** with a jail that watches the panel's sign-in log. Manage it from `w-ui` → 22; set `WUI_ENABLE_FAIL2BAN=false` at install time to skip it.
- **The certificate's renewal**, by acme.sh's cron entry and by `wui-cert-renew.timer`, every six hours. The panel picks up a renewed certificate on its own and nothing restarts. See [Certificates](/guide/certificates).
- **The subscription service**, on at the Sub Port with the panel's certificate.
- **Firewall rules** in ufw or firewalld, if one is active, for the panel port, the subscription port and TCP 80. If your provider has its own firewall (a "security group"), open the same ports there.
- **The proxy agents**, `wui-xray-agent.path`, `wui-singbox-agent.path` and `wui-masque.path`, which start nothing until a [proxy inbound](/panel/proxies) exists.
- **The `w-ui` command.** The installer ends by printing its main subcommands:

```
  ╭───────────────────────────────────────────────────────╮
  │  The w-ui command                                     │
  │                                                       │
  │  w-ui             - Admin Management Script           │
  │  w-ui start       - Start                             │
  │  w-ui stop        - Stop                              │
  │  w-ui restart     - Restart                           │
  │  w-ui status      - Current Status                    │
  │  w-ui settings    - Current Settings                  │
  │  w-ui enable      - Enable Autostart on OS Startup    │
  │  w-ui disable     - Disable Autostart on OS Startup   │
  │  w-ui log         - Check logs                        │
  │  w-ui banlog      - Check Fail2ban ban logs           │
  │  w-ui update      - Update                            │
  │  w-ui legacy      - Legacy version                    │
  │  w-ui install     - Install                           │
  │  w-ui uninstall   - Uninstall                         │
  ╰───────────────────────────────────────────────────────╯
```

The full list, with `restart-tunnels`, `update-dev`, `backup`, `postgres` and the rest, is in the [w-ui command reference](/reference/w-ui).

## Check that it is running

```bash
systemctl status wui      # should say active (running)
journalctl -u wui -f      # the live log; Ctrl+C to leave
```

If the browser cannot reach the panel, the usual cause is a provider firewall that does not allow the panel port. Open it there.

## Lost the password?

Open the menu and choose **7. Reset username and password**:

```bash
w-ui
```

Or reset it directly; the command prints a new generated password once:

```bash
wui admin reset --username admin
```

## Next

[First login](/guide/first-login), then [First tunnel, first customer](/guide/first-steps).
