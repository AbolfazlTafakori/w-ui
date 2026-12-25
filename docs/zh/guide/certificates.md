---
description: "面板如何在唯一端口上提供 HTTPS：四种证书选择、续期原理、w-ui 证书菜单、文件位置，以及在自有代理后运行。"
---

# 证书 {#certificates}

证书让浏览器通过 `https://` 打开面板，使您的密码和会话在传输途中加密。面板自己在唯一端口上提供 HTTPS：无需设置反向代理，用地址和域名访问效果相同。本页涵盖安装时的四种选择、续期原理、之后如何从 `w-ui` 菜单获取或更换证书、文件位置、订阅服务的证书，以及在自有代理后该怎么做。

**Let's Encrypt** 是一家免费证书颁发机构。它通过在**端口 80** 连接您的服务器来证明您控制某个名称或地址（即“HTTP-01 验证”），因此签发或续期证书时端口 80 必须能从互联网访问。

## 安装时 {#at-install-time}

| 选项 | 有效期 | 需要 | 适合 |
|--------|----------|-------|-------|
| **1. Let's Encrypt for Domain** | 90 天，自动续期 | DNS `A` 记录指向本服务器的域名，且端口 80 可达 | 以名称分享给他人的面板 |
| **2. Let's Encrypt for IP Address**（默认） | 6 天，自动续期 | 端口 80 可达 | 任何服务器，完全没有域名也行 |
| **3. Custom SSL Certificate** | 取决于您的文件 | 完整链证书及其私钥的路径 | 已自行管理的证书，例如 certbot 或通配符证书 |
| **4. Skip SSL** | | 面板前有代理或 SSH 隧道 | 仅限高级部署 |

每个选项询问的内容见[安装 → 证书](/zh/guide/install#the-certificate)。几点说明：

- **域名：** 可选填邮箱，用于接收 Let's Encrypt 的到期通知（`--email`）。密钥为 ECDSA P-256。
- **IP 地址：** 安装程序检测公网 IPv4 地址并请您确认，还可以在同一证书中加入 IPv6 地址。它使用 Let's Encrypt 的短期配置。
- **自定义：** 文件保持原位，因此续期它们的工具照常工作，前提是面板账户 `wui` 能读取。如果读不到，它们会被复制到 `/etc/wui/certs/panel.crt` 和 `panel.key`，之后每次续期您都必须重新复制并重启面板（或给 `wui` 授予原文件的读权限）。
- **端口 80 已被占用：** 手动安装会要求为验证监听器指定另一个端口，您需把外部端口 80 转发到它。自动安装以及任何没有终端的安装会跳过证书，让占用端口 80 的程序继续占用。

如果签发失败，安装并不会失败：面板以明文 HTTP 启动，安装程序打印 Let's Encrypt 自己的错误信息，您修复原因后从菜单重试。

## 续期无需您做任何事 {#renewal-needs-nothing-from-you}

有两套机制续期证书，任意一套即可独立完成：

- acme.sh 自己的 cron 条目；
- `wui-cert-renew.timer`，一个 systemd 定时器，每六小时运行 `acme.sh --cron`（最多带 30 分钟随机延迟）。之所以需要它，是因为很多精简系统镜像没有 cron 守护进程，而且六天有效期的证书等不起每日检查。

```bash
systemctl list-timers wui-cert-renew.timer
```

续期会原地改写证书文件。**面板会自行发现：** 文件变化时它重新读取证书对，因此无需重启，隧道不会中断。

::: warning 警告
续期每次都需要端口 80。请在服务商处保持 TCP 80 开放。如果关闭，续期会静默失败，面板最终提供一张过期证书。
:::

## 之后从菜单操作 {#later-from-the-menu}

`w-ui` → **20. SSL certificate**：

| 项目 | 作用 |
|------|--------------|
| **1. Get SSL (Domain)** | 为域名签发 Let's Encrypt 证书并设置到面板 |
| **2. Revoke & Remove** | 列出证书，吊销您指定的那张，删除其文件和续期设置；如果面板正在使用它，面板退回 HTTP 并重启 |
| **3. Force Renew** | 立即续期您指定的证书 |
| **4. Show Existing Domains** | 列出每张证书的路径和到期日、自定义面板证书（如有）以及续期定时器 |
| **5. Set Cert paths for the panel** | 让面板指向 `/etc/wui/certs` 中的某张证书，或您输入的任意文件（例如 certbot 的；会授予 `wui` 读权限） |
| **6. Get SSL for IP Address (6-day cert, auto-renews)** | 为服务器 IP 地址签发证书。端口 80 必须开放。 |

`w-ui` → **21. Cloudflare SSL certificate** 使用 Cloudflare API 令牌通过 DNS 验证获取证书（含通配符），因此不需要端口 80。

当面板没有证书时，`w-ui settings` 也会提供签发 IP 证书的选项，[更新](/zh/guide/update)时同样如此。

## 文件位置 {#where-the-files-live}

| 证书 | 文件 |
|-------------|-------|
| 域名 | `/etc/wui/certs/<domain>/fullchain.pem` 和 `privkey.pem` |
| IP 地址 | `/etc/wui/certs/ip/fullchain.pem` 和 `privkey.pem` |
| 自定义（复制的） | `/etc/wui/certs/panel.crt` 和 `panel.key` |

私钥权限为 600，属主为 `wui`。acme.sh 位于 `/root/.acme.sh`。

## 订阅服务 {#the-subscription-service}

安装程序会在订阅服务自己的端口上用面板证书开启它，因此客户链接（如 `https://your.host:52811/subscribe/TOKEN`）从一开始就能用。**设置 → 订阅** 可为其指定不同端口或证书；客户收到的链接随之带上该端口和协议。

## 在自有代理后 {#behind-your-own-proxy}

1. 安装时选择 **Skip** 并绑定到 127.0.0.1，或传入 `--no-tls --local-only`。
2. 在 nginx 或 Caddy 中终止 TLS 并代理到 `http://127.0.0.1:PORT/`。
3. 在 **设置 → 常规 → 受信任代理 CIDR** 中添加代理地址，使面板能从 `X-Forwarded-For` 读取客户地址。

## 故障排除 {#troubleshooting}

| 问题 | 解决办法 |
|---------|-----|
| `the certificate was not issued` | 在服务商处和 ufw/firewalld 中开放 TCP 80；对于域名，检查其 `A` 记录是否指向本服务器地址。然后 `w-ui` → 20。 |
| 浏览器提示证书是另一个名称的 | 证书是给域名的，而您打开了地址（或反过来）。使用 `w-ui settings` 中的 **Access URL**。 |
| 证书过期 | 续期时端口 80 关闭。打开它，然后 `w-ui` → 20 → 3。 |
| 续期后自定义证书失效 | 它是被复制到 `/etc/wui/certs/panel.*` 的；重新复制，或用菜单 20 → 5 → 2 让面板指向原文件。 |
