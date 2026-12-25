---
description: "把域名指向服务器，从安装程序或菜单为其申请免费的 Let's Encrypt 证书，并自动续期。"
---

# 域名证书 {#a-certificate-for-a-domain}

本教程为域名（如 `panel.example.com`）给面板配置受信任的 HTTPS 证书，使浏览器显示锁形图标且无警告。大约需要五分钟。

**证书**向浏览器证明该服务器确实是 `panel.example.com`。**Let's Encrypt** 免费签发；为此它会通过端口 80 连接您的服务器，检查该名称是否指向它（即 **HTTP-01 验证**）。证书有效期 90 天，并自动续期。

## 您需要什么 {#what-you-need}

- 一个您控制的域名，并能访问其 DNS 设置。
- 端口 80 可从互联网访问，云服务商的防火墙中也要放行。

## 步骤 {#steps}

1. **将名称指向服务器。** 在 DNS 服务商处添加一条 `A` 记录：名称 `panel`，值 `203.0.113.9`（您服务器的 IPv4）。如果使用 Cloudflare，设为 **DNS only**（灰色云朵），不要代理。

2. **等待解析生效。** 在服务器上执行：

   ```bash
   dig +short panel.example.com
   ```

   反复执行直到打印出您服务器的地址。可能需要几秒到一小时。

3. 如果启用了防火墙，**开放端口 80**：

   ```bash
   ufw allow 80/tcp
   ```

4. **签发证书。** 安装时选择 **1. Let's Encrypt for Domain** 并输入域名。已安装的面板上执行：

   ```bash
   w-ui
   ```

   选择 **20. SSL certificate**，再选 **1. Get SSL (Domain)**，并回答：

   | 问题 | 回答 |
   |---|---|
   | Please enter your domain name | `panel.example.com` |
   | Please choose which port to use | 直接回车即 `80` |
   | Would you like to modify --reloadcmd for ACME? | `n`（保留 `w-ui restart`） |
   | Would you like to set this certificate for the panel? | `y` |

   菜单用 acme.sh 签发证书，安装到 `/etc/wui/certs/panel.example.com/`，为面板设置好并重启面板。

5. 打开 `https://panel.example.com:41234/<your URL path>/` **访问面板**。应显示锁形图标且无警告。

## 检查是否生效 {#check-it-worked}

```bash
curl -sI https://panel.example.com:41234/ | head -1
w-ui settings | grep -E '^(cert|key|scheme):'
```

`curl` 打印一行 `HTTP/… 404`（裸路径是故意隐藏的）且没有证书错误，`w-ui settings` 显示 `scheme: https` 和证书路径。

## 续期 {#renewal}

acme.sh 会自行续期，既通过它的 cron 条目，也通过每六小时检查一次的 `wui-cert-renew.timer`。每次续期后它运行 `w-ui restart`。要立即续期：`w-ui` → **20** → **3. Force Renew**。查看已有证书：**20** → **4. Show Existing Domains**。

## 如果失败 {#if-it-fails}

- **证书签发失败**：某处端口 80 被关闭（服务器防火墙、云防火墙），或 `A` 记录尚未指向本机。检查两者后重试。
- **端口 80 被占用**：有其他 Web 服务器占着。签发时先停掉它，或改用[通过 Cloudflare 申请通配符证书](/zh/examples/wildcard-cloudflare)，该方法无需任何端口。

裸 IP 地址仍可访问同一端口，只是会有证书警告。如需同时覆盖 IP，见[为 IP 申请证书](/zh/examples/ssl-ip)。
