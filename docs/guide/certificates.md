---
description: "How the panel serves HTTPS on its one port: the four certificate choices, how renewal works, the w-ui certificate menus, where the files live, and running behind your own proxy."
---

# Certificates

A certificate lets a browser open the panel over `https://`, so your password and session are encrypted on the way. The panel serves HTTPS itself, on its one port: there is no reverse proxy to set up, and the address and the domain reach it the same way. This page covers the four choices at install time, how renewal works, how to get or change a certificate later from the `w-ui` menu, where the files live, the subscription service's certificate, and what to do behind your own proxy.

**Let's Encrypt** is a free certificate authority. It proves you control a name or address by connecting to your server on **port 80** (the "HTTP-01 challenge"), so port 80 must be reachable from the internet while a certificate is issued or renewed.

## At install time

| Choice | Validity | Needs | Suits |
|--------|----------|-------|-------|
| **1. Let's Encrypt for Domain** | 90 days, renewed automatically | A domain whose DNS `A` record points at this server, and port 80 reachable | A panel you share by name |
| **2. Let's Encrypt for IP Address** (default) | 6 days, renewed automatically | Port 80 reachable | Any server, with no domain at all |
| **3. Custom SSL Certificate** | Whatever your files say | The paths to a full-chain certificate and its key | Certificates you already manage, from certbot or a wildcard |
| **4. Skip SSL** | | A proxy or an SSH tunnel in front of the panel | Advanced setups only |

What each choice asks is on [Install → The certificate](/guide/install#the-certificate). A few details:

- **Domain:** an optional email gets Let's Encrypt's expiry notices (`--email`). The key is ECDSA P-256.
- **IP address:** the installer detects the public IPv4 address and asks you to confirm it, and can add an IPv6 address to the same certificate. It uses Let's Encrypt's short-lived profile.
- **Custom:** the files stay where they are, so whatever renews them keeps working, as long as the panel's account `wui` can read them. If it cannot, they are copied to `/etc/wui/certs/panel.crt` and `panel.key`, and after each renewal you must copy them again and restart the panel (or give `wui` read access to the originals).
- **Port 80 already taken:** the manual install asks for another port for the challenge listener, and you forward external port 80 to it. The automatic install, and any install with no terminal, skips the certificate and leaves port 80 to whatever holds it.

If issuing fails, the install does not: the panel comes up on plain HTTP, the installer prints Let's Encrypt's own error, and you fix the cause and try again from the menu.

## Renewal needs nothing from you

Two mechanisms renew the certificate, and either is enough on its own:

- acme.sh's own cron entry;
- `wui-cert-renew.timer`, a systemd timer that runs `acme.sh --cron` every six hours (with up to 30 minutes of random delay). It exists because many small images ship without a cron daemon, and because a six-day certificate cannot wait for a daily check.

```bash
systemctl list-timers wui-cert-renew.timer
```

A renewal rewrites the certificate's files in place. **The panel notices by itself:** it reads the pair again when the files change, so nothing restarts and no tunnel drops.

::: warning
Renewal needs port 80 again, every time. Keep TCP 80 open at your provider. If it is closed, renewal fails silently and the panel ends up serving an expired certificate.
:::

## Later, from the menu

`w-ui` → **20. SSL certificate**:

| Item | What it does |
|------|--------------|
| **1. Get SSL (Domain)** | Issues a Let's Encrypt certificate for a domain and sets it on the panel |
| **2. Revoke & Remove** | Lists the certificates, revokes the one you name, removes its files and renewal; if the panel was serving it, the panel goes back to HTTP and restarts |
| **3. Force Renew** | Renews the one you name now |
| **4. Show Existing Domains** | Lists each certificate with its paths and expiry date, a custom panel certificate if any, and the renewal timer |
| **5. Set Cert paths for the panel** | Points the panel at a certificate in `/etc/wui/certs`, or at any files you type (certbot's, for example; `wui` is given read access) |
| **6. Get SSL for IP Address (6-day cert, auto-renews)** | Issues a certificate for the server's IP address. Port 80 must be open. |

`w-ui` → **21. Cloudflare SSL certificate** gets a certificate, wildcards included, over the DNS challenge with a Cloudflare API token, so port 80 is not needed.

`w-ui settings` also offers an IP certificate when the panel has none, and so does [an update](/guide/update).

## Where the files live

| Certificate | Files |
|-------------|-------|
| Domain | `/etc/wui/certs/<domain>/fullchain.pem` and `privkey.pem` |
| IP address | `/etc/wui/certs/ip/fullchain.pem` and `privkey.pem` |
| Custom, copied | `/etc/wui/certs/panel.crt` and `panel.key` |

The private key is mode 600 and owned by `wui`. acme.sh lives in `/root/.acme.sh`.

## The subscription service

The installer turns on the subscription service on its own port with the panel's certificate, so a customer's link such as `https://your.host:52811/subscribe/TOKEN` works from the first minute. **Settings → Subscription** can give it a different port or certificate; the link customers receive then carries that port and scheme.

## Behind your own proxy

1. Choose **Skip** at install time and bind to 127.0.0.1, or pass `--no-tls --local-only`.
2. Terminate TLS in nginx or Caddy and proxy to `http://127.0.0.1:PORT/`.
3. Add the proxy's address under **Settings → General → Trusted proxy CIDRs**, so the panel reads customers' addresses from `X-Forwarded-For`.

## Troubleshooting

| Problem | Fix |
|---------|-----|
| `the certificate was not issued` | Open TCP 80 at your provider and in ufw/firewalld; for a domain, check that its `A` record shows this server's address. Then `w-ui` → 20. |
| The browser says the certificate is for another name | You opened the address while the certificate is for the domain (or the reverse). Use the **Access URL** from `w-ui settings`. |
| The certificate expired | Port 80 was closed at renewal time. Open it and use `w-ui` → 20 → 3. |
| A custom certificate stopped working after renewal | It was copied into `/etc/wui/certs/panel.*`; copy it again, or use menu 20 → 5 → 2 to point the panel at the originals. |
