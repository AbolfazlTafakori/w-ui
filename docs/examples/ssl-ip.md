---
description: "HTTPS on the server's own address, with no domain at all: Let's Encrypt's six-day certificate, checked for renewal every six hours."
---

# A certificate for the IP, no domain

This walkthrough gives the panel a trusted HTTPS certificate for the server's bare IP address, so you need no domain at all. It is the installer's default.

Let's Encrypt issues certificates for IP addresses under its **short-lived** profile: valid about six days, meant to be renewed automatically. W-UI sets that renewal up for you.

## What you need

- A public IPv4 address on the server (an IPv6 can be added).
- Port 80 reachable from the internet, in the cloud provider's firewall too. Every renewal uses it.

## At install

At the certificate question, press Enter: **2. Let's Encrypt for IP Address** is the default. Unattended, pass `--ip-cert` (or `--ip-cert 203.0.113.9`).

## On an installed panel

1. Open port 80 if a firewall is on: `ufw allow 80/tcp`.
2. Run `w-ui`, choose **20. SSL certificate**, then **6. Get SSL for IP Address (6-day cert, auto-renews)**.
3. Answer the questions:

   | Question | Answer |
   |---|---|
   | (detected address) | Shown as `Server IP detected: …`; check it is yours. |
   | Do you have an IPv6 address to include? | Your IPv6, or Enter to skip. |
   | Port to use for ACME HTTP-01 listener | Enter for `80`. |

   If port 80 is in use, the menu asks for another port. Let's Encrypt still connects to 80, so you must then forward external port 80 to the port you name.

4. The certificate is issued, installed, and the panel restarts. The menu ends with `Validity: ~6 days (auto-renews via acme.sh, checked every 6 hours)`.

## Check it worked

```bash
systemctl list-timers wui-cert-renew.timer
openssl s_client -connect 203.0.113.9:41234 </dev/null 2>/dev/null | openssl x509 -noout -dates
```

The first shows the next run, within six hours. The second prints `notBefore` and `notAfter`, about six days apart. Then open `https://203.0.113.9:41234/<your URL path>/` in a browser: no warning.

## Renewal

`wui-cert-renew.timer` runs acme.sh every six hours; acme.sh renews when the certificate is six days old. The panel re-reads the files when they change, so nothing restarts.

::: warning
Port 80 has to stay reachable. If it is closed, renewal fails and the certificate expires within days. The security warnings at the top of Settings say so when less than two weeks are left.
:::
