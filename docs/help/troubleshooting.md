---
description: "Start here when something is wrong: the panel will not open, a customer cannot connect or has no internet, usage is not counted, an update or a restore is refused, AmneziaWG is refused by Secure Boot, a port is in use. Each entry says how to check, the exact message, and the fix."
---

# Troubleshooting

This page starts from what you see, not from how W-UI works inside. Find the symptom in the headings, then follow the entry in order: how to check, the exact message you may see, and the fix. Every command is run on the server, as root, over SSH (a remote terminal: `ssh root@YOUR-SERVER-IP` from your computer). If your message is not here, the [Errors reference](/reference/errors) lists every message the panel, the installer, `update.sh` and the `w-ui` menu can show.

## First, three commands

Almost every problem shows up in one of these. Run them before anything else.

```bash
systemctl status wui                     # is the panel running?
journalctl -u wui -n 200 --no-pager      # its last 200 log lines
w-ui settings                            # the address, port and path it listens on
```

- `systemctl status wui` should say `active (running)`. Anything else means the panel is stopped or crashing; the log says why.
- In the log, lines with `level=ERROR` are failures and `level=WARN` are things worth knowing. Both carry `error=` with the underlying cause.
- `w-ui settings` prints the **Access URL**: the exact address to open in your browser.

The `w-ui` menu (type `w-ui` and press Enter) also does most fixes by number: 14 restarts the panel, 16 shows its status, 17 its logs, 23 the firewall.

## The panel will not open in the browser

### How to check

1. Run `systemctl status wui`. If it is not `active (running)`, go to [The panel does not start](#the-panel-does-not-start).
2. Run `w-ui settings` and copy the **Access URL** exactly. The port and the secret path are part of it; `https://IP` alone does not open the panel. The values saved on the settings page take precedence over the environment, so the address may differ from what you remember.
3. From your computer, check the port is reachable. If the page times out, a firewall is in the way.

### Fixes

- **The port is closed.** Open it in your hosting provider's firewall (their control panel), then on the server with `w-ui` → 23 (**Firewall**). See [Ports and firewall](/operations/ports-firewall).
- **You forgot the path or port.** `w-ui` → 8 (**Reset the URL path**) and `w-ui` → 10 (**Change the port**) set new ones. `w-ui` → 11 shows the current ones.
- **You forgot the username or password.** `w-ui` → 7 (**Reset username and password**). It also offers to switch off two-factor sign-in if you lost your authenticator.
- **A certificate warning, on an IP address.** The installer issues a short-lived Let's Encrypt certificate for the IP itself and renews it automatically. A warning means it expired because renewal failed. Check `systemctl status wui-cert-renew.timer`, then renew by hand with `w-ui` → 20 (**SSL certificate**) and read the error it prints.
- **Behind a reverse proxy, you get 400 or 502.** The panel serves HTTPS itself. Proxy to `https://127.0.0.1:PORT` with `proxy_ssl_server_name on`, or install with `--no-tls` and let the proxy handle TLS. See [Reverse proxy](/operations/reverse-proxy).

## The panel does not start

`systemctl status wui` says `failed` or keeps restarting. Read the reason:

```bash
journalctl -u wui -n 30 --no-pager
```

| Message in the log | What it means | Fix |
|---|---|---|
| `another W-UI panel is already running here: …` | A second copy was started, often by running `wui` by hand while the service runs. Two panels on one machine overwrite each other's firewall rules, so the second refuses to start. | Stop the copy you started by hand. Use only the service. |
| `http server: …` | The panel's port could not be bound: another program holds it. | `ss -ltnp` shows what listens. Free the port, or give the panel another with `w-ui` → 10. |
| `database: open …: …` | The database could not be opened. | SQLite: check the permissions of `/var/lib/wui`. PostgreSQL: is it running? `w-ui` → 25 → 3 checks it. |
| `config: …` | A variable in `/etc/systemd/system/wui.service` or `/etc/wui/*.env` is wrong. The message names it. | Fix that variable, then `systemctl restart wui`. |
| `database: migrate: …` | The schema could not be brought up to date. | Report it with the line. Restoring the last backup is the way back. |

## A customer cannot connect

Check these in order. Each one takes a minute.

1. **Is the customer active?** On the **Clients** page, the status must be **Active**. A customer who is **Expired**, **Out of data** or **Disabled** has their devices taken off every tunnel. Add traffic or time, or switch them back on.
2. **Is the tunnel up?** On the **Interfaces** page, the tunnel's switch must be on. On the server, `wg show` (WireGuard) or `awg show` (AmneziaWG) lists running tunnels and their peers.
3. **Is the port open?** In the provider's firewall and with `w-ui` → 23. IKEv2 and L2TP/IPsec need UDP 500 and 4500 (L2TP also 1701), PPTP needs TCP 1723 and the GRE protocol. See [Ports and firewall](/operations/ports-firewall).
4. **Does the file point at the right address?** The interface's **Endpoint** is what goes into every customer's file. A [host](/panel/hosts) overrides it for WireGuard and OpenVPN. If you changed the server's address or domain, customers need their files again.
5. **The right app for the tunnel's mode.** An AmneziaWG tunnel needs the AmneziaWG (or AmneziaVPN) app; a plain WireGuard tunnel the WireGuard app. After any change to an AmneziaWG tunnel's obfuscation values, every customer on it needs their file again; an old file no longer connects.
6. **Too many devices at once.** A file used on more devices at the same time than the customer's **Users** allows is held off for two minutes. The log says `connection limit reached; device held off`. Raise **Users** or ask the customer to disconnect a device.
7. **Two L2TP devices behind one address.** L2TP/IPsec cannot carry two devices reaching the server from the same public address at once; only one works. Give those customers IKEv2, WireGuard or OpenConnect.

### A proxy inbound does not work

Check that the port is open in your provider's firewall, on the right protocol (TCP or UDP); in `ufw` and firewalld the panel opens it. Then read the agent's log and see [Proxy protocols](/panel/proxies#troubleshooting).

## The customer connects but has no internet

- **Forwarding is off.** `sysctl net.ipv4.ip_forward` must print `1`. The installer sets it; if something reset it, run `sysctl -w net.ipv4.ip_forward=1`.
- **A firewall drops what passes through.** With `ufw` on, a panel up to 3.4.4 opened the tunnel's port only, and customers connected without internet. Update the panel, or run `ufw route allow from SUBNET` with the tunnel's subnet.
- **The wrong egress card.** The interface's **Egress interface** must be the server's public network card. `ip route get 1.1.1.1` shows which one it is (the name after `dev`).
- **The default outbound is down.** With *Block traffic while the default outbound is down* on, traffic is dropped while the hop at the top of **Outbounds** is unreachable. Fix the hop, or move `direct` to the top. See [Outbounds](/panel/outbounds).
- **DNS.** Customers resolve names through the tunnel. **Settings → Engine → DNS** shows the upstream servers.
- **PPTP connects and carries nothing.** GRE is blocked on the way, usually by the provider's firewall. Use another protocol.
- **Something flushed the firewall.** The log says `something cleared our ruleset; rewriting it`. Another program (`ufw`, another VPN panel) flushed nftables. The panel rebuilds its rules; find and stop the program that flushes.

## Usage is not counted, or limits are not enforced

### How to check

A yellow notice at the top of every page says **Quota enforcement is not active. Limits are recorded but not applied.** The log says `this kernel has no nft_quota support` or `quota enforcement inactive: limits are recorded but not applied`. **Settings → Engine** shows the mode.

### Fixes

- **The kernel lacks `nft_quota`.** On a stock distribution kernel run `modprobe nft_quota`, then `systemctl restart wui`. On a custom or container kernel (OpenVZ, LXC), the module has to be provided by the host. Until then the panel applies limits itself, one collection tick late.
- **`nft` not found or not permitted.** `…: nft not found on PATH; install nftables` or `…: cannot read the ruleset (needs CAP_NET_ADMIN): …`. Re-run the installer, which installs nftables and grants the capability.
- **Speed limits not applied.** `rate limiting inactive: speed limits are recorded but not applied` means the kernel has no HTB scheduler (`sch_htb`). Data limits still work.
- **Usage on a node.** A node's customers are counted when the panel reads the node. If the node is **Offline** on the **Nodes** page, its usage arrives once it answers again.

## The panel's Update button refuses to update

### The message

> This build carries no release-signing key, so it will not install an update. That is deliberate: a panel that installed an unverified binary would be worse than one that does not update.

### Why

The panel installs only a release signed by the project, and checks it against a public key built into the binary. A build made without that key (built from source, or an older build) cannot check, so it refuses rather than install something unverified.

### Fix

Update from the server instead:

```bash
w-ui update
```

This runs `update.sh` as root. It checks the download's SHA-256 checksum, and the signature when the installed panel can check it. With a keyless panel it prints `the installed panel cannot check signatures; the checksum is what was verified` and carries on. The new binary carries the key, so the next update from the panel works.

### `w-ui update` says it could not download

`Could not download … from GitHub. Nothing was changed; check the server's connection and try again.` means nothing was run. Check that the server reaches GitHub, then run it again.

### Other update messages

| Message | Fix |
|---|---|
| `this panel runs without permission to replace its own binary, and the update helper is not installed on this server. …` | Run once, as root: `bash <(curl -fsSL https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/update.sh)`. Panels installed before 2.3.2 need this. |
| `the update helper did not answer. Check it on the server: …` | `systemctl status wui-update.path wui-update.service` and `journalctl -u wui-update -n 30`. |
| `the download stopped at … of … bytes` | The connection to GitHub broke. Nothing was installed. Press **Try again**, perhaps at a quieter hour. |
| `signature check failed: the download is not a build this project signed` (from `w-ui update`) | Do not install it. The download is not the project's. |
| `… is not newer than the installed …; nothing was installed` | Nothing to do; you already have that version or newer. |

## A restore is refused

Restoring is done from Overview → **Backup & Restore** → **Choose a file**, or `w-ui backup` → 2. What is on the panel now is saved first, so a restore can be undone from the list of backups.

| Message | What it means | Fix |
|---|---|---|
| `this backup was written by a newer panel (format …); update first` | The archive comes from a newer W-UI than this one. | `w-ui update`, then restore again. |
| `"…" is not a gzip archive` / `"…" is damaged: …` | A cut-off download or the wrong file. | Download the archive again. |
| `"…" holds no database, so it is not a W-UI backup` | The file is not a W-UI backup. | Pick the right file. |
| `could not save the current state before restoring: …` | The safety copy failed, so nothing was restored. | Free disk space (`df -h`), or fix permissions on the backup directory. |
| `that file is larger than … MB, the largest backup this panel accepts` | Too big to be a W-UI archive. | Check it is the right file. |

After a restore you sign in with the **archive's** administrator, not the one you had. The panel's port, path and certificate stay this server's. See [Backup and restore](/operations/backup-restore).

## AmneziaWG: Secure Boot refuses the kernel module

### How to check

The installer prints:

```
Secure Boot is on, and it refuses the AmneziaWG kernel module:
  the key DKMS signed it with is not enrolled in this machine's firmware
```

and the panel's log explains why AmneziaWG runs in userspace: `Secure Boot refuses the amneziawg module: …`. The reason is also kept in `/var/log/wui-amnezia-kmod.log`. This is common on VMware ESXi and Proxmox VMs with Secure Boot on.

### What it means

Nothing is down. AmneziaWG tunnels run on `amneziawg-go`, a userspace program, which is slower than the kernel module.

### Fix

To keep Secure Boot on and load the module:

1. Run `mokutil --import /var/lib/shim-signed/mok/MOK.der` (or `/var/lib/dkms/mok.pub`, whichever the installer printed) and choose a one-time password.
2. Reboot. At the machine's console (the VM console on ESXi or Proxmox, not SSH), a blue MOK screen appears: **Enroll MOK** → **Continue** → **Yes** → type the password → **Reboot**.
3. The module then loads by itself at every boot. Nothing has to be run again.

Or turn Secure Boot off in the machine's firmware or VM settings.

## A port is already in use

| Where | Message | Fix |
|---|---|---|
| Creating or editing a tunnel | `port … is already in use on this server (…). Something else is listening there — another VPN, or another program. Choose a different port` | Pick another port, or stop what holds it. `ss -lunp` lists UDP listeners, `ss -ltnp` TCP. |
| Below port 1024 | `the panel is not allowed to bind port … (…).` | The installer's unit grants `CAP_NET_BIND_SERVICE`; a hand-written unit needs it too. |
| Installing | `port … is already served by …; pass --port with a free one` | Re-run the installer with `--port N`. |
| Certificate | `port 80 is already served by …` / `Port … is busy; cannot proceed with issuance.` | `w-ui` → 20 asks for another port for the Let's Encrypt check; forward external port 80 to it. Or issue through the web server already there with `acme.sh --webroot`. |

## A tunnel range clashes with the server's network

> `… overlaps … on …, a network already on this server — another program's, such as Docker or another VPN, or the server's own; pick a range nothing here uses`

The tunnel's subnet is already used by Docker, another VPN or the server's own network. `ip -brief address` lists what is in use. Choose a range nothing uses, like `10.67.0.0/16`.

## A node shows Offline

- On the **Nodes** page press **Check now**.
- Check the node's own panel opens from your browser, and that its address on this panel includes the port (for 3x-ui, the secret path too).
- `this part of the panel is the owner's` on a node running v2.0.0 to v2.6.0: run `w-ui update` on the node server once.
- `that client certificate was not signed by the authority this node trusts`: copy **This panel's authority** into the node's settings again. See [Nodes](/panel/nodes).

## I uninstalled by mistake

Uninstalling leaves `/root/wui-last-copy-<date>.tar.gz`, which holds the database and keys.

1. Reinstall with the install command.
2. Restore that file like any backup: Overview → **Backup & Restore** → **Choose a file**, or `w-ui backup` → 2.

Only if the panel could not make its own archive at uninstall time is that file a plain copy of `/var/lib/wui` and `/etc/wui`. Then stop the panel, extract it over `/` (`tar -xzf FILE -C /`), run `chown -R wui:wui /var/lib/wui`, and start the panel.

## Getting help

Open a [GitHub issue](https://github.com/AbolfazlTafakori/w-ui/issues) with:

- `wui version`
- the distribution and `uname -r` (the kernel)
- the protocol involved
- the relevant lines from `journalctl -u wui`, with passwords and keys removed.
