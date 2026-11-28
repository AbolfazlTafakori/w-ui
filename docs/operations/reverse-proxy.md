---
description: "Putting nginx or Caddy in front of the panel: when to, how to install for it, the exact server blocks that work, the trusted-proxy setting, and the subscription path."
---

# Reverse proxy

This page shows how to put a web server such as nginx or Caddy in front of the panel, so the panel shares port 443 with your other sites. It covers when it is worth doing, how to install the panel for it, working configurations, the one panel setting you must change, and how to keep subscription links correct.

A **reverse proxy** is a web server that receives visitors' requests and passes them on to another program, here the panel. The panel does **not** need one: it serves HTTPS itself on its own port, for the address and the domain alike. Use a proxy only when you already run one for other sites.

## 1. Install the panel for it

At install, choose **4. Skip SSL (advanced — behind reverse proxy / SSH tunnel only)** and answer **yes** to **Bind the panel to 127.0.0.1 only?**. Or install without questions:

```bash
bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh) --no-tls --local-only --port 2053 -y
```

`--no-tls` serves plain HTTP (only sensible behind a proxy), `--local-only` binds the panel to 127.0.0.1 so only this server can reach it, and `--port 2053` fixes the port. Check it:

```bash
w-ui settings | grep -E '^(listen|scheme|basePath)'
```

You should see `listen: 127.0.0.1:2053`, `scheme: http`, and the URL path (`basePath`), which you will need in the browser.

## 2. Trust the proxy

Open **Settings → General → Trusted proxy CIDRs** and enter `127.0.0.1/32`, then **Save**. These are the addresses allowed to set the forwarded host, proto and client-address headers. Without it, sign-in throttling and "last seen from" see every visitor as 127.0.0.1, and one attacker's failures would throttle everyone.

## 3a. nginx

```nginx [/etc/nginx/sites-available/panel]
server {
    server_name panel.example.com;

    location / {
        proxy_pass         http://127.0.0.1:2053;
        proxy_http_version 1.1;
        proxy_set_header   Host              $host;
        proxy_set_header   X-Real-IP         $remote_addr;
        proxy_set_header   X-Forwarded-For   $proxy_add_x_forwarded_for;
        proxy_set_header   X-Forwarded-Proto $scheme;
        proxy_read_timeout 300s;
        proxy_buffering    off;
    }
    client_max_body_size 16m;

    listen 80;
}
```

Enable it and get a certificate:

```bash
ln -s /etc/nginx/sites-available/panel /etc/nginx/sites-enabled/
nginx -t && systemctl reload nginx
certbot --nginx -d panel.example.com
```

`certbot --nginx` adds the `listen 443 ssl` half and renews it.

- `proxy_buffering off` and the long read timeout matter: the panel keeps streams open, and a buffering proxy holds them back.
- `client_max_body_size` limits uploads through the proxy. Restoring a backup by upload needs it as large as the archive (the panel itself takes up to 8 GiB); raise it, or restore from the terminal instead.

If the panel itself serves HTTPS, as a default install does, proxy to it as HTTPS:

```nginx
proxy_pass https://127.0.0.1:2053;
proxy_ssl_server_name on;
```

## 3b. Caddy

```caddyfile [/etc/caddy/Caddyfile]
panel.example.com {
    reverse_proxy 127.0.0.1:2053
}
```

```bash
systemctl reload caddy
```

Caddy issues and renews the certificate itself, and sends the forwarded headers by default.

## 4. Check it

Open `https://panel.example.com/<basePath>/` in a browser and sign in. From the server:

```bash
curl -sI https://panel.example.com/<basePath>/ | head -1
```

A `200` means it works. A `404` on the bare domain is expected: every path outside the panel's URL path answers 404. A `502 Bad Gateway` means the proxy cannot reach the panel: check `systemctl status wui` and the port in `proxy_pass`.

## The subscription path

Customers' subscription links carry the panel's public address. Behind a proxy, set **Settings → Subscription → Reverse Proxy URI** to `https://panel.example.com/subscribe/` so the links point at the proxy, or give the subscription service its own port and proxy that too. Subscription links stay outside the panel's URL path on purpose, so the secret path is never handed to customers.

## Keep the panel's own port closed

With a proxy in front, nothing outside should reach the panel directly. Bind it to 127.0.0.1, as above, and do not open its port in the firewall (`w-ui` → **23. Firewall**). See [Ports and firewall](/operations/ports-firewall).
