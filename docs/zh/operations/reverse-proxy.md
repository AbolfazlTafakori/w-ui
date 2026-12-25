---
description: "在面板前放 nginx 或 Caddy：何时用、如何为此安装、可用的确切配置、受信任代理设置和订阅路径。"
---

# 反向代理 {#reverse-proxy}

本页说明如何在面板前放 nginx 或 Caddy 之类 Web 服务器，使面板与您其他网站共用端口 443。涵盖何时值得做、如何为此安装面板、可用配置、必须改的那一项面板设置，以及如何保持订阅链接正确。

**反向代理**是接收访问者请求并转给另一程序（这里是面板）的 Web 服务器。面板**不需要**它：它在自己端口上自行提供 HTTPS，地址和域名都是。仅当您已为其他网站运行代理时才用。

## 1. 为此安装面板 {#_1-install-the-panel-for-it}

安装时选 **4. Skip SSL (advanced — behind reverse proxy / SSH tunnel only)**，对 **Bind the panel to 127.0.0.1 only?** 答**是**。或无问题安装：

```bash
bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh) --no-tls --local-only --port 2053 -y
```

`--no-tls` 提供明文 HTTP（仅在代理后合理），`--local-only` 绑定 127.0.0.1 使只有本机能访问，`--port 2053` 固定端口。检查：

```bash
w-ui settings | grep -E '^(listen|scheme|basePath)'
```

应看到 `listen: 127.0.0.1:2053`、`scheme: http` 和浏览器中需要的 URL 路径（`basePath`）。

## 2. 信任代理 {#_2-trust-the-proxy}

打开 **设置 → 常规 → 受信任代理 CIDR** 输入 `127.0.0.1/32` 并 **保存**。这些是允许设置转发的 host、proto 和客户地址头的地址。没有它登录限速和“最后来源”把每个访问者看作 127.0.0.1，一个攻击者的失败会限制所有人。

## 3a. nginx {#_3a-nginx}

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

启用并取证书：

```bash
ln -s /etc/nginx/sites-available/panel /etc/nginx/sites-enabled/
nginx -t && systemctl reload nginx
certbot --nginx -d panel.example.com
```

`certbot --nginx` 添加 `listen 443 ssl` 部分并续期。

- `proxy_buffering off` 和长读超时很重要：面板保持流打开，缓冲代理会扣住。
- `client_max_body_size` 限制经代理的上传。上传恢复备份需它与归档一样大（面板本身最多收 8 GiB）；调大，或改从终端恢复。

若面板自身提供 HTTPS（默认安装如此），以 HTTPS 代理：

```nginx
proxy_pass https://127.0.0.1:2053;
proxy_ssl_server_name on;
```

## 3b. Caddy {#_3b-caddy}

```caddyfile [/etc/caddy/Caddyfile]
panel.example.com {
    reverse_proxy 127.0.0.1:2053
}
```

```bash
systemctl reload caddy
```

Caddy 自行签发续期证书，默认发送转发头。

## 4. 检查 {#_4-check-it}

浏览器打开 `https://panel.example.com/<basePath>/` 并登录。在服务器上：

```bash
curl -sI https://panel.example.com/<basePath>/ | head -1
```

`200` 表示可用。裸域名上 `404` 正常：面板 URL 路径外一律 404。`502 Bad Gateway` 表示代理到不了面板：检查 `systemctl status wui` 和 `proxy_pass` 中端口。

## 订阅路径 {#the-subscription-path}

客户订阅链接带面板公开地址。代理后把 **设置 → 订阅 → 反向代理 URI** 设为 `https://panel.example.com/subscribe/` 使链接指向代理，或给订阅服务独立端口并同样代理。订阅链接故意在面板 URL 路径之外，因此秘密路径从不交给客户。

## 让面板自身端口保持关闭 {#keep-the-panel-s-own-port-closed}

前面有代理时外部不应直达面板。如上绑定 127.0.0.1，且不在防火墙开其端口（`w-ui` → **23. Firewall**）。见[端口与防火墙](/zh/operations/ports-firewall)。
