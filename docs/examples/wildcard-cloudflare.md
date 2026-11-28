---
description: "One certificate for example.com and *.example.com through the DNS-01 challenge with a scoped Cloudflare API token, with no port 80 needed."
---

# A wildcard certificate through Cloudflare

This walkthrough gets one certificate that covers `example.com` and every name under it (`*.example.com`), for a domain whose DNS is at Cloudflare. It needs no open port: Let's Encrypt checks a DNS record instead (the **DNS-01 challenge**), which acme.sh creates and removes through Cloudflare's API.

A **wildcard certificate** covers any single-level name: `panel.example.com`, `sub.example.com`, and so on. An **API token** is a key that lets a program do a limited set of things in your Cloudflare account.

## Steps

1. **Make a scoped token.** In Cloudflare: **My Profile → API Tokens → Create Token**, use the **Edit zone DNS** template, and under **Zone Resources** choose only `example.com`. Create it and copy the token; it is shown once.

2. **Run the menu:**

   ```bash
   w-ui
   ```

   Choose **21. Cloudflare SSL certificate**, and answer:

   | Question | Answer |
   |---|---|
   | Input your domain here | `example.com` (no `*.`) |
   | Are you using a Cloudflare API Token or Global API Key? (t/g) | `t` |
   | Input your token here | the token |
   | Would you like to modify --reloadcmd for ACME? | `n` |
   | Would you like to set this certificate for the panel? | `y` |

   acme.sh asks Let's Encrypt for `example.com` and `*.example.com`, installs the pair under `/etc/wui/certs/example.com/`, turns on automatic renewal and sets it for the panel.

3. **Point a name at the server.** In Cloudflare DNS, add an `A` record such as `panel` → `203.0.113.9`, **DNS only** (grey cloud).

## Check it worked

```bash
w-ui settings | grep -E '^(cert|key):'
curl -sI https://panel.example.com:41234/ | head -1
```

The certificate path is under `/etc/wui/certs/example.com/`, and `curl` connects without a certificate error.

Any name under the zone now works for the panel, the subscription service, or a host on the Hosts page. Renewal is automatic and also uses the token, so do not delete it in Cloudflare.

::: tip
If you use the **Global API Key** (`g`) instead, the menu also asks for the account's email. A scoped token is safer: it can only edit DNS for one zone.
:::
