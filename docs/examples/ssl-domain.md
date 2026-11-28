---
description: "Point a domain name at the server and get a free Let's Encrypt certificate for it, from the installer or from the menu, with automatic renewal."
---

# A certificate for a domain

This walkthrough gives the panel a trusted HTTPS certificate for a domain name such as `panel.example.com`, so the browser shows a padlock and no warning. It takes about five minutes.

A **certificate** proves to a browser that the server really is `panel.example.com`. **Let's Encrypt** issues them free; to do so it connects to your server on port 80 and checks that the name points there (the **HTTP-01 challenge**). The certificate is valid for 90 days and renewed automatically.

## What you need

- A domain you control, and access to its DNS settings.
- Port 80 reachable from the internet, in your cloud provider's firewall too.

## Steps

1. **Point the name at the server.** At your DNS provider, add an `A` record: name `panel`, value `203.0.113.9` (your server's IPv4). If you use Cloudflare, set it to **DNS only** (grey cloud), not proxied.

2. **Wait until it resolves.** On the server:

   ```bash
   dig +short panel.example.com
   ```

   Repeat until it prints your server's address. This can take from seconds to an hour.

3. **Open port 80**, if a firewall is on:

   ```bash
   ufw allow 80/tcp
   ```

4. **Issue the certificate.** At install, choose **1. Let's Encrypt for Domain** and give the name. On an installed panel, run:

   ```bash
   w-ui
   ```

   Choose **20. SSL certificate**, then **1. Get SSL (Domain)**, and answer:

   | Question | Answer |
   |---|---|
   | Please enter your domain name | `panel.example.com` |
   | Please choose which port to use | Enter for `80` |
   | Would you like to modify --reloadcmd for ACME? | `n` (keeps `w-ui restart`) |
   | Would you like to set this certificate for the panel? | `y` |

   The menu issues the certificate with acme.sh, installs it under `/etc/wui/certs/panel.example.com/`, sets it for the panel and restarts the panel.

5. **Open the panel** at `https://panel.example.com:41234/<your URL path>/`. The padlock should show, with no warning.

## Check it worked

```bash
curl -sI https://panel.example.com:41234/ | head -1
w-ui settings | grep -E '^(cert|key|scheme):'
```

`curl` prints an `HTTP/… 404` line (the bare path is hidden on purpose) with no certificate error, and `w-ui settings` shows `scheme: https` and the certificate paths.

## Renewal

acme.sh renews by itself, from its cron entry and from `wui-cert-renew.timer`, which checks every six hours. After each renewal it runs `w-ui restart`. To renew at once: `w-ui` → **20** → **3. Force Renew**. To see the certificates you have: **20** → **4. Show Existing Domains**.

## If it fails

- **Issuing certificate failed**: port 80 is closed somewhere (server firewall, cloud firewall), or the `A` record does not point here yet. Check both and try again.
- **Port 80 in use**: another web server holds it. Stop it for the issue, or use the [wildcard through Cloudflare](/examples/wildcard-cloudflare) recipe, which needs no port.

The bare IP address still reaches the same port, only with a certificate warning. To cover the IP as well, see [A certificate for the IP](/examples/ssl-ip).
