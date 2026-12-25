---
description: "Install W-UI with one command: supported systems, every installer question and what each answer means, every flag and environment variable, what gets installed, and how to fix what can go wrong."
---

# Install

This page takes you from a fresh server to a running panel. It covers what the server needs, the one command that installs W-UI, every question the installer asks and what each answer means, the flags and environment variables for unattended installs, everything the installer puts on the server, and how to fix the problems you may meet. If you have never run a server before, read it from top to bottom; if you have, the tables are the reference.

## Before you start

A few words this page uses:

- **Server** (or VPS): a computer in a data centre that you rent and control over the network. You type commands on it through **SSH**, a secure remote terminal.
- **root**: the administrator account on a Linux server. The installer must run as root.
- **Port**: a numbered door on the server. Each program that listens for connections uses its own port, for example 443 for HTTPS.
- **Tunnel**: the encrypted connection between a customer's device and your server. WireGuard, OpenVPN and the others are kinds of tunnel.
- **Certificate** (TLS/SSL): what lets a browser open the panel over `https://` with a padlock, so your password is encrypted on the way.

## What the server needs

| | |
|---|---|
| Operating system | Ubuntu 22.04, 24.04 or 26.04; Debian 12 or 13; AlmaLinux 9; Rocky Linux 9; Fedora 41. Each is installed clean in CI for every release. |
| Other systems | The installer reads `/etc/os-release`. Ubuntu and Debian, and anything that says it is like them, are handled as the Debian family (apt); Fedora, RHEL, CentOS, AlmaLinux, Rocky and Oracle Linux, and anything like them, as the RHEL family (dnf). Anything else stops with `unsupported distribution`. |
| Architecture | x86-64 (`amd64`) or arm64 (`aarch64`). Anything else stops with `unsupported architecture`. |
| Kernel | One with `nft_quota` for exact data limits, and the HTB scheduler for speed limits. Stock Ubuntu, Debian and most VPS kernels have both; the installer tests them and tells you. |
| Init system | systemd. Without it (some containers) the installer still finishes, but writes the service file without starting it and tells you how to start the panel by hand. |
| Access | root, and outbound internet access to GitHub and your distribution's package mirrors |
| Ports | The panel port (TCP), the subscription port (TCP), one port per tunnel you make later, and TCP 80 reachable from the internet if you want a free Let's Encrypt certificate |

::: tip
Use a fresh server. W-UI shares the machine politely (it never takes a port something else uses, and leaves other projects' services and PostgreSQL roles alone), but a clean server has nothing to collide with.
:::

## Run the installer

1. Connect to the server with SSH as root (or as a user who can use `sudo`).
2. Run:

   ```bash
   bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh)
   ```

   Not root? Run `sudo -i` first, or `curl -fsSL https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh | sudo bash`. Either way the questions appear on your terminal.
3. Answer the questions (below). They are all asked **first**, before anything is downloaded, so after the last answer you can leave it running. A full install takes a few minutes; building AmneziaWG can add a few more.
4. When it finishes, copy the final summary somewhere safe. See [After the install](/guide/after-install).

To see the flags without installing, run the script with `--help`.

## First question: manual or automatic

```
How do you want to install?
  1) Manual     — you choose the port, the URL path, the administrator, the database,
                  the certificate and what is installed
  2) Automatic  — three questions (database, domain, certificate); everything else is
                  chosen and set up for you, and shown at the end (default)
▸ Choose [2]:
```

Press **Enter** for the automatic install. `--auto` or `--manual` (or `WUI_INSTALL_MODE=auto|manual`) answers this question in advance.

### Automatic install

It asks three questions and decides everything else for you.

1. **Database.** SQLite or PostgreSQL (see [the database question](#the-database) below). Default: SQLite.
2. **Domain.** If you own a domain name whose DNS `A` record points at this server, type it, and the panel gets a Let's Encrypt certificate for it (valid 90 days, renewed automatically). The installer checks the record at once. If it does not point here yet, it says so (`<domain> does not point at this server (<address>) yet`) and asks **Use it anyway?** (default no). Leave the domain blank if you have none.
3. **Without a domain:** *Get a free SSL certificate for this server's IP address? (recommended; 6 days, renews itself)* Default yes. If the server's public address cannot be found, or you answer no, the panel serves plain HTTP until you get a certificate from the menu (`w-ui` → 20).

The rest is chosen the way pressing Enter through the manual questions would choose it: a random free panel port, a random free subscription port, a random 18-character URL path, a generated 10-character administrator name with a generated 16-character password, and every protocol. The installer then shows what it is about to do (ports, database, administrator, address, protocols) and runs without asking anything more.

If a certificate cannot be issued, the automatic install skips it rather than asking. For example, if another program on the server already uses port 80, that program is left alone and the panel comes up on plain HTTP.

### Manual install

It asks every choice, in this order, then reads your answers back and asks **Start the install with these?** (default yes). Answer `n` and the installer stops with `cancelled — nothing was changed`.

| # | Question | Default (Enter) | What it means |
|---|----------|-----------------|---------------|
| 1 | *Choose the panel port yourself?* | no: a random free port from 1024–62000 | The port you open the panel on. If you say yes, type a number from 1 to 65535; a port another program already listens on is refused with `port N is already served by <program> — pick another`. Enter at the number prompt still gives a random port. |
| 2 | *Choose the subscription port yourself?* | no: a random free port | The port in your customers' subscription links. It may not be the panel's port. |
| 3 | *Choose the panel's URL path yourself?* | no: a random 18-character path | The secret path the panel answers on, like `/aBcDeFgHiJkLmNoPqR/`. Everything outside it answers 404, the sign-in page included. One segment of letters, digits and `- _ . ~`; slashes around it are dropped, `api` is refused, and blank means no path (the installer warns that anyone can then find the panel). |
| 4 | *Choose the administrator name and password yourself?* | no: both generated | If yes: *Administrator username* (default `admin`) and a password typed blind, at least 8 characters, typed twice. A blank password is generated. |
| 5 | Database | SQLite | See [below](#the-database). |
| 6 | Certificate | 2 (IP address) | See [below](#the-certificate). |
| 7 | *Install every protocol?* | yes | See [below](#the-protocols). |

If you press Enter through every question, nothing about the result can be guessed: a random port, a random path, a random administrator, a generated password, and a certificate for the server's own address.

::: tip Why random?
A panel on a well-known port with a well-known name such as `admin` is the first thing scanners try. Random values cost you nothing: the installer prints them all at the end, and `w-ui settings` shows them again.
:::

### The database

```
Database
  1) SQLite      — one file, nothing to install; fine up to a few thousand customers (default)
  2) PostgreSQL  — for a large number of customers; installed and configured here
```

- **SQLite** keeps everything in one file, `/var/lib/wui/wui.db`. Nothing else is installed. Choose it unless you expect many thousands of customers.
- **PostgreSQL** is a database server. The installer installs it from your distribution (`postgresql` on Debian/Ubuntu, `postgresql-server` on the RHEL family), creates a role `wui` and a database `wui` with a generated 32-character password, and stores the connection string in `/etc/wui/db.env` (mode 600). It adds lines to `pg_hba.conf` that let the role `wui` into its own database over 127.0.0.1 and nowhere else; no other line, role or database on the server is changed.

You are not locked in: a backup from either restores into the other, and the menu (`w-ui` → 25) migrates between them. See [Backup and restore](/operations/backup-restore).

### The certificate

```
SSL Certificate Setup (RECOMMENDED)
  1) Let's Encrypt for Domain (90-day validity, auto-renews)
  2) Let's Encrypt for IP Address (6-day validity, auto-renews)
  3) Custom SSL Certificate (path to existing files)
  4) Skip SSL (advanced — behind reverse proxy / SSH tunnel only)
Note: options 1 & 2 need port 80 reachable from the internet.
Note: option 4 serves the panel over plain HTTP.
▸ Choose [2]:
```

| Choice | Follow-up questions | Result |
|--------|---------------------|--------|
| **1** Domain | *Domain pointing at this server* (blank: no certificate, plain HTTP), then *Email for expiry notices (optional)* | A 90-day Let's Encrypt certificate for the domain. If the domain does not resolve to this server, you are asked **Try anyway?** (default no). |
| **2** IP address | *Is `<address>` the correct incoming public IPv4 address for this server?* (default yes; otherwise type it), then *IPv6 address to include (blank to skip)* | A 6-day Let's Encrypt certificate for the address, renewed automatically. No domain needed. |
| **3** Custom | *Domain the certificate was issued for* (blank: use the address), *Path to the certificate* (fullchain `.crt` or `.pem`), *Path to the private key* | Your own files are used where they are. If the panel's account `wui` cannot read them (a key under `/etc/letsencrypt/live` is root-only), they are copied into `/etc/wui/certs/panel.crt` and `panel.key`, and you must copy them again after each renewal. |
| **4** Skip | *Bind the panel to 127.0.0.1 only?* (default no) | Plain HTTP. Your password travels unencrypted unless a reverse proxy or an SSH tunnel is in front. Answer yes when you use one. |

Whichever you choose, the panel answers on one port, by address and by domain alike. Details, renewal and later changes: [Certificates](/guide/certificates).

If port 80 is already in use when a certificate is requested, the manual install asks *Another port for the ACME listener (forward external 80 to it; blank to give up)*. Let's Encrypt always connects to port 80, so you must forward external port 80 to the port you type. A blank answer skips the certificate.

### The protocols

```
Protocols
  WireGuard always; besides it OpenVPN, AmneziaWG, L2TP/IPsec, IKEv2, PPTP,
  OpenConnect, and xray with sing-box for the proxy protocols. Each stays off
  until a tunnel uses it.
▸ Install every protocol? [Y/n]:
```

Answer `n` and each is asked on its own (each default yes): **OpenVPN?**, **AmneziaWG (obfuscated WireGuard; builds a kernel module)?**, **L2TP/IPsec?**, **IKEv2?**, **PPTP?**, **OpenConnect (Cisco AnyConnect compatible)?**, **xray and sing-box (proxy outbounds: VLESS, VMess, Trojan, Shadowsocks...)?** Saying no also leaves the [proxy inbounds](/panel/proxies) of Xray and Sing-box without their program.

A protocol you leave out is not lost: the panel installs it when you create the first tunnel of that kind. Installing everything only costs disk space, because nothing runs until a tunnel uses it.

## Unattended installs: flags and environment

When there is no terminal (cloud-init, CI, a script), or when you pass `-y`, nothing is asked: each answer comes from a flag, an environment variable, or the default.

| Flag | Effect |
|------|--------|
| `--auto` / `--manual` | Choose the install mode without being asked |
| `-y`, `--yes` | Ask nothing; use flags, environment and defaults |
| `--port N` | The panel port (default random). In an unattended install a port in use stops the install with `pass --port with a free one`. |
| `--sub-port N` | The subscription port (default random) |
| `--owner-port N` | A second port for the owner alone. Operators then sign in on the panel port and never see the owner's pages (settings, tunnels, nodes, backups). Default none: one port for everybody. Must differ from the panel port. |
| `--db sqlite\|postgres` | The database (default `sqlite`) |
| `--path SEG` / `--no-path` | The URL path, or none |
| `--username NAME` / `--password PASS` | The administrator (default: both generated) |
| `--domain NAME` | A Let's Encrypt certificate for this domain |
| `--ip-cert [ADDR]` | A 6-day Let's Encrypt certificate for the server's address, detected unless you give it |
| `--email ADDR` | Where Let's Encrypt sends expiry notices |
| `--tls-cert PATH` / `--tls-key PATH` | A certificate you already have, and its key |
| `--no-tls` | Plain HTTP; only behind a proxy or an SSH tunnel |
| `--local-only` | Listen on 127.0.0.1 only |
| `--no-amnezia`, `--no-openvpn`, `--no-l2tp`, `--no-ikev2`, `--no-pptp`, `--no-openconnect`, `--no-proxy-cores` | Skip that protocol's packages |
| `--local PATH` | Install a binary you built yourself (it must be a Linux program for this server's architecture) |
| `--from-source` | Build the panel from source, installing Go if needed |
| `--uninstall` | Remove the service, binary and unit; keep the database |
| `--purge` | Remove everything, the database included (a last copy is saved to `/root` first) |
| `-h`, `--help` | Print the flags |

Environment variables do the same:

| Variable | Same as |
|----------|---------|
| `WUI_INSTALL_MODE=auto\|manual` | `--auto` / `--manual` |
| `WUI_SUB_PORT`, `WUI_OWNER_PORT` | `--sub-port`, `--owner-port` |
| `WUI_DB_DRIVER=sqlite\|postgres` | `--db` |
| `WUI_ADMIN_USER`, `WUI_ADMIN_PASSWORD` | `--username`, `--password` |
| `WUI_BASE_PATH` | `--path` |
| `WUI_LISTEN_ADDR` | the listen address (`127.0.0.1` is `--local-only`) |
| `WUI_DOMAIN`, `WUI_ACME_EMAIL` | `--domain`, `--email` |
| `WUI_SSL_MODE=ip`, `WUI_SERVER_IP`, `WUI_SSL_IPV6` | `--ip-cert`, with an optional address and an IPv6 address to include |
| `WUI_TLS_CERT`, `WUI_TLS_KEY` | `--tls-cert`, `--tls-key` |
| `WUI_ENABLE_FAIL2BAN=false` | skip the fail2ban setup |
| `WUI_REPO`, `WUI_BRANCH` | install from a fork or mirror (default `AbolfazlTafakori/w-ui`, `main`) |

With no certificate option at all, an unattended install serves plain HTTP. Example:

```bash
# cloud-init: a certificate for the address, panel on 2053, nothing asked
WUI_SSL_MODE=ip bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh) --port 2053 -y
```

## What the installer does

After the questions it runs these steps, each printed as `==> step`:

1. **Base packages:** `curl`, `ca-certificates`, `gnupg`, `tar`, `iproute2`, `nftables`, `iptables`, `procps`, and `qrencode` (from EPEL on the RHEL family; if it is missing the panel still draws QR codes itself). It first repairs a half-configured `dpkg` or a broken AmneziaWG PPA left by an earlier run.
2. **WireGuard:** `wireguard-tools` (and `wireguard` on Debian/Ubuntu), and loads the kernel module.
3. **AmneziaWG**, obfuscated WireGuard: the kernel module through DKMS (Ubuntu's `ppa:amnezia/ppa`, or the `amneziavpn/amneziawg` COPR on the RHEL family), with matching kernel headers. Where the module cannot be built or loaded, it builds `amneziawg-go`, which runs the same protocol in userspace: a little slower, but it works. It also installs `wui-amnezia-kmod.service`, which rebuilds the module at boot after a kernel upgrade.
4. **OpenVPN** with `easy-rsa`, and makes sure `/dev/net/tun` exists.
5. **L2TP/IPsec** (strongSwan, `xl2tpd`, `ppp`), **IKEv2** (strongSwan and its EAP plugins), **PPTP** (`ppp`), **OpenConnect** (`ocserv`): installed and then stopped and disabled, so they hold no port until a tunnel uses them. A service of the same kind that was already running is yours and is left as it was. If UDP 500, 4500 or 1701 is held by something else, you are told.
6. **xray** (v26.3.27, from XTLS's GitHub release) and **sing-box** (1.14.7, W-UI's own build of that source with per-user statistics, from W-UI's releases), each checked against its SHA-256. amd64 and arm64 only.
7. **Forwarding:** IPv4 and IPv6 forwarding on, written to `/etc/sysctl.d/99-wui.conf` so it survives a reboot.
8. **The enforcement check:** confirms `nft` works, that the kernel supports quota objects (exact data limits) and HTB (speed limits).
9. **The panel:** the binary from the latest release to `/usr/local/bin/wui`, checked against the release's `SHA256SUMS` (a mismatch stops the install). The `w-ui` menu to `/usr/local/bin/w-ui`.
10. **The service account** `wui` (no login shell) and the directories `/var/lib/wui` (data), `/etc/wui` (configuration) and `/var/backups/wui` (backups).
11. **The database** and **the certificate**, as you chose.
12. **systemd units:** `wui.service`, hardened, running as `wui` with only `CAP_NET_ADMIN` and `CAP_NET_BIND_SERVICE`; `wui-update.path` (lets the panel install its own updates); `wui-l2tp.path` (runs the L2TP, PPTP, IKEv2 and OpenConnect tunnels when they exist); `wui-firewall.path` (opens your VPN tunnels' ports in ufw or firewalld); `wui-xray-agent.path`, `wui-singbox-agent.path` and `wui-masque.path` (run the [proxy inbounds](/panel/proxies#on-the-server) when they exist); and `wui-cert-renew.timer` when a Let's Encrypt certificate was issued.
13. **The administrator** account and **the subscription service**, turned on at its port with the panel's certificate, so a customer's link works from the first minute.
14. **The firewall:** if ufw or firewalld is active, the panel port, the subscription port, the owner port and (for Let's Encrypt) TCP 80 are allowed. If neither is active, you are reminded to open the ports in your provider's firewall.
15. **Start**, an **API token** named `installer`, and **fail2ban** for the sign-in form (skip with `WUI_ENABLE_FAIL2BAN=false`).
16. **The summary.** What it shows, line by line: [After the install](/guide/after-install).

## Behind nginx or another proxy

1. In the manual install, choose **4** at the certificate question, and answer **yes** to *Bind the panel to 127.0.0.1 only?* (unattended: `--no-tls --local-only`).
2. Point the proxy at `http://127.0.0.1:PORT/` and terminate TLS there.
3. In the panel, add the proxy's address under **Settings → General → Trusted proxy CIDRs**, so the panel reads customers' real addresses from `X-Forwarded-For`.

## Running the installer again

On a server that already has the panel, the installer is an **update**. It says:

```
A panel is already installed and running on this machine.
This will upgrade it, keeping its port, its path and its data.
```

It asks nothing, keeps the port, path, certificate, database, administrator and installed protocols, replaces the binary and restarts the service. It cannot add a second panel: two panels on one machine overwrite each other's firewall rules, so the second refuses to start. A node is another panel, on another machine. See [Updating](/guide/update).

## Troubleshooting

### Secure Boot refuses the AmneziaWG module

On a machine with **Secure Boot** on (common on VMware ESXi, Proxmox and some clouds), the kernel loads only modules signed by a key enrolled in the firmware. DKMS signs the AmneziaWG module with a key it made on this machine, so the module builds but cannot load. The installer prints:

```
! Secure Boot is on, and it refuses the AmneziaWG kernel module:
!   the key DKMS signed it with is not enrolled in this machine's firmware
```

Nothing is down: obfuscated tunnels run on `amneziawg-go` meanwhile, only slower. To use the kernel module and keep Secure Boot on:

1. Run `mokutil --import /var/lib/shim-signed/mok/MOK.der` (on DKMS 3 the key may be `/var/lib/dkms/mok.pub`; the installer prints the right path) and choose a one-time password.
2. Reboot, and at the machine's console (the VM console on ESXi or Proxmox; SSH is not enough) the blue MOK screen appears: **Enroll MOK → Continue → Yes →** the password **→ Reboot**.
3. The module then loads on its own at boot. Nothing needs to be run again.

Or turn Secure Boot off in the firmware or VM settings. After each boot, `wui-amnezia-kmod` writes what happened to `/var/log/wui-amnezia-kmod.log`.

### Other problems

| What you see | Why | What to do |
|---|---|---|
| `error: run as root` | Not root | `sudo -i`, then run the command again |
| `unsupported distribution` / `unsupported architecture` | System not in the supported list | Use a supported OS on x86-64 or arm64 |
| `no headers for kernel …` / `amneziawg failed to build against kernel …` | No headers for the running kernel, or a kernel too new for the module | Nothing; AmneziaWG falls back to `amneziawg-go`. After a kernel upgrade and reboot the module is retried. |
| `AmneziaWG has no packages for <release> yet` | The PPA does not publish for your Ubuntu yet | Nothing; userspace AmneziaWG is used. The installer never adds a PPA that would break apt. |
| `some package sources could not be refreshed` | A third-party apt repository is broken | The install continues from the distribution archive; fix or remove the listed source later |
| `this kernel has no nft_quota support` | Custom, minimal or container kernel | Data limits are enforced by polling, so a fast customer can overshoot. Use the provider's stock kernel. |
| `this kernel has no HTB scheduler` | Same | Speed limits are recorded but not applied |
| `/dev/net/tun is missing` | Container without TUN | Enable TUN at your provider; `modprobe tun` |
| `port 80 is already served by …` | Another web server on 80 | Manual install: give another port and forward 80 to it. Or stop that server, then `w-ui` → 20. |
| `the certificate was not issued`, followed by Let's Encrypt's own words | Port 80 closed at the provider, or DNS not pointing here | Open TCP 80, fix the DNS record, then `w-ui` → 20 (domain: 1, address: 6). The panel meanwhile runs on plain HTTP. |
| `checksum mismatch` | Damaged or tampered download | Run again; if it persists, check your network or mirror |
| `no answer — the terminal closed before the questions were finished` | SSH dropped during the questions | Run again; nothing was installed yet |
| `service failed to start — see: journalctl -u wui -n 50 --no-pager` | The panel did not start | Run that command and read the last lines |
| `Fail2ban setup did not finish` | fail2ban did not install | The panel works; set it up later from `w-ui` → 22 |

More: [Troubleshooting](/help/troubleshooting).

## Next

[After the install](/guide/after-install) explains the final summary; then [First login](/guide/first-login).
