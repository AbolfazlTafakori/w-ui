---
description: "What the panel does to protect itself, where its secrets are kept, and the short checklist you should work through on top: firewall, two-factor authentication, encrypted backups off the box."
---

# Security

This page describes what W-UI already does to protect itself and your customers, where its secrets live and how they are protected, and the steps you should take yourself. If you read only one section, read [the checklist](#what-you-should-do).

## What the panel does for you

- **HTTPS by default.** The installer gets a certificate for your domain or for the server's own address, and renews it unattended.
- **Nothing to find.** A random port and a random URL path. Every path outside it, the sign-in page included, answers 404.
- **Nothing to guess.** A generated administrator password; there is no `admin` / `admin`.
- **Sign-in throttling** per address and per account, and a fail2ban jail (`w-ui` → **22. Connection limit**) that bans an address after repeated failures. It watches the panel's sign-in only, so customers' tunnels and your SSH are untouched. The installer sets it up unless `WUI_ENABLE_FAIL2BAN=false`.
- **Two-factor authentication** (TOTP: a six-digit code from an app such as Google Authenticator), asked for only after the password was right, so it never reveals which accounts have it.
- **A strict Content-Security-Policy**, with a nonce per request, so injected scripts do not run.
- **Sign-ins kept off the customer's page.** L2TP, PPTP, IKEv2 and OpenConnect sign-ins are shown masked, and each is copied on a click, fetched by the page alone, counted and logged. The link's raw text, download and archive carry the mask too. See [Subscription page](/panel/subscription#sign-ins-are-masked) for what that stops, and what no page can.
- **An unprivileged service account.** The panel runs as `wui` with only `CAP_NET_ADMIN` and `CAP_NET_BIND_SERVICE`, under `ProtectSystem=strict`, with one writable directory.
- **Secrets stay put.** Passwords are bcrypt hashes. API tokens are stored as hashes and shown once. Interface and device private keys never appear in anything the panel renders for display, only in the customer's own file.
- **Nothing below TLS 1.2** is offered.
- **A word before the certificate runs out.** The security warnings at the top of Settings say when the certificate the panel or the subscription service is served with has less than two weeks left, and say it louder once it has passed. Renewal is still the job of acme.sh; this makes sure an expiry is not something you hear about from a customer.
- **Proxy engines run as root services.** xray, sing-box and the MASQUE server are started by root agents, which check what the panel wrote before using it. An Xray raw override goes into xray's configuration as written.
- **Signed releases.** A panel built with the project's public key refuses an update whose signature does not match.

## Where the secrets are

Every customer's keys, every administrator's password hash and second factor, and the credentials of the panels used as nodes are in the database. Here is what protects them:

- **On the server**, the database is `/var/lib/wui/wui.db`, readable by the panel's own user alone: `0600`, in a `0750` directory owned by that user. Since 3.0 the panel makes the file private when it starts, as earlier releases left it readable by everyone.
- **In a backup**, the archive is encrypted with the backup password when one is set ([Backup and restore](/operations/backup-restore#encryption)). The key sessions are signed with is never in a backup, so a backup cannot be used to sign in to its panel.
- **Not column by column.** Encrypting the second factor and the nodes' credentials inside the database, with a key kept out of the backup, would make them unreadable after a restore on another server, and the owner could not sign in to their own panel. The file's permissions and the backup's encryption protect the same secrets without that failure.
- **The install result.** `/etc/wui/install-result.env` (mode 600, root only) holds the first administrator password and an API token.

## What you should do

Work through this once, after installing:

1. **Firewall.** Allow only SSH, the panel port, the tunnel ports and port 80 for renewals. See [Ports and firewall](/operations/ports-firewall).
2. **Two-factor authentication.** Turn it on for every administrator under **Settings → Authentication**. The password is the only other thing between an attacker and every customer's configuration.
3. **Change the generated password** if it was ever shared or pasted anywhere, or reset it with `w-ui` → **7. Reset username and password**.
4. **Backup password.** Set one under **Settings → Backups**, and write it down elsewhere.
5. **Backups off the box.** Send them to Telegram ([Backups to Telegram](/examples/backup-telegram)), or copy `/var/backups/wui` elsewhere.
6. **The install result.** Read `/etc/wui/install-result.env` once, store what you need in a password manager, then delete it: `rm /etc/wui/install-result.env`.
7. **SSH.** Use keys rather than passwords for SSH itself.

## Reporting a vulnerability

See [SECURITY.md](https://github.com/AbolfazlTafakori/w-ui/blob/main/SECURITY.md). Please do not open a public issue for a security problem.
