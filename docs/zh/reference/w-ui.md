---
description: "w-ui 管理菜单：每个项目和子项、各做什么问什么，以及可不经菜单运行的每个子命令。"
---

# `w-ui` 菜单 {#the-w-ui-menu}

本页记录随面板安装的管理菜单 `w-ui`：每个编号项及子菜单项、各做什么问什么，以及不经菜单完成单项任务的子命令。

## 它是什么 {#what-it-is}

`w-ui` 是 shell 脚本 `/usr/local/bin/w-ui`，用于在服务器上而非浏览器里做的事：更新、重置忘记的密码、取证书、开防火墙、读日志。以 root 经 SSH 运行：

```bash
w-ui
```

它显示编号菜单；输数字回车。运行 `w-ui <subcommand>` 做一件事即返回，脚本就这么用。菜单是经典布局，编号对应；那里的核心在此是隧道。

```text
  W-UI  ·  WireGuard · OpenVPN · OpenConnect · IKEv2 · L2TP · PPTP   v3.4.4

  ╭──────────────────────────────────────────────────────╮
  │   0  Exit                                            │
  ├──────────────────────────────────────────────────────┤
  │ Install and update                                   │
  │   1  Install                                         │
  │   2  Update                                          │
  │   3  Update to the dev channel (latest commit)       │
  │   4  Update this menu                                │
  │   5  Install an older version                        │
  │   6  Uninstall                                       │
  ├──────────────────────────────────────────────────────┤
  │ Access                                               │
  │   7  Reset username and password                     │
  │   8  Reset the URL path                              │
  │   9  Reset settings                                  │
  │  10  Change the port                                 │
  │  11  Show current settings                           │
  ├──────────────────────────────────────────────────────┤
  │ Service                                              │
  │  12  Start                                           │
  │  13  Stop                                            │
  │  14  Restart                                         │
  │  15  Restart tunnels                                 │
  │  16  Status                                          │
  │  17  Logs                                            │
  │  18  Enable start on boot                            │
  │  19  Disable start on boot                           │
  ├──────────────────────────────────────────────────────┤
  │ Server                                               │
  │  20  SSL certificate                                 │
  │  21  Cloudflare SSL certificate                      │
  │  22  Connection limit                                │
  │  23  Firewall                                        │
  │  24  SSH port forwarding                             │
  │  25  PostgreSQL                                      │
  │  26  Enable BBR                                      │
  │  27  Update geo files                                │
  │  28  Speedtest by Ookla                              │
  ├──────────────────────────────────────────────────────┤
  │ Panel                  ● Running                     │
  │ Start on boot          Yes                           │
  │ WireGuard wg0          udp/443  ● Running            │
  │ OpenVPN OpenVpn        tcp/2053  ● Running           │
  ╰──────────────────────────────────────────────────────╯
```

框下：面板是否运行、是否开机启动，以及每条隧道一行（协议、端口、状态）。

## 各项做什么 {#what-each-one-does}

| # | 做什么 | 问什么 |
|---|------|------|
| 1 | 运行安装程序 | — |
| 2 | 拉取最新发布、验证、替换二进制和本脚本并重启。什么都不问；端口、路径、证书、数据库和管理员保留。无证书的面板会提供 | 确认 |
| 3 | 同上，来自最新提交的滚动 `dev-latest` 构建 | 确认 |
| 4 | 用已装版本发布的脚本替换本脚本 | 确认 |
| 5 | 安装指定旧版本 | 版本 |
| 6 | 移除面板、数据和单元，**先把数据复制到 `/root/wui-last-copy-…`** | 确认，默认否 |
| 7 | 新用户名和密码（未输入则生成），以及是否关闭两步验证 | 两者、2FA、是否重启 |
| 8 | 新随机 URL 路径 | 确认 |
| 9 | 所有面板设置回到环境值；管理员和客户保留 | 确认，默认否 |
| 10 | 端口，下次重启生效 | 端口 |
| 11 | 监听、端口、路径、证书、数据库和 **Access URL**，无证书时提供签发 IP 证书 | — |
| 12–14 | 启动 / 停止 / 重启服务 | — |
| 15 | 按配置重开每条隧道；面板保持运行 | — |
| 16 | `systemctl status wui` | — |
| 17 | 跟踪调试日志，或清空全部 journal 日志 | 哪个 |
| 18–19 | 开机启用 / 禁用 | — |
| 20 | 为域名或 IP 取证书、吊销、强制续期、列出、设自定义路径 | 见[证书](/zh/guide/certificates) |
| 21 | 经 Cloudflare DNS API 的通配符证书 | 域名、令牌 |
| 22 | 登录表单的 fail2ban：安装、封禁时长、全部解封、封禁日志、封 / 解单个、实时日志、状态、重启、卸载 | 哪个 |
| 23 | ufw：安装、列出、开、删、启用、禁用、状态 | 哪个 |
| 24 | 面板绑定 127.0.0.1 并打印访问它的 `ssh -L` 命令 | 哪个 |
| 25 | PostgreSQL：装服务器和面板库、数据 SQLite → PostgreSQL 或反向、状态、启停重启、自启、日志、备份与恢复 | 哪个 |
| 26 | 启用 / 禁用 BBR | 哪个 |
| 27 | 刷新路由规则用的国家列表，或拉取一个 | 哪个 |
| 28 | 安装并运行 Ookla speedtest | — |

## 子菜单 {#the-sub-menus}

各子菜单末尾为 **0 Back to Main Menu**。

### 17 Logs {#_17-logs}

| # | 项 | 作用 |
|---|---|---|
| 1 | Debug Log | 以 debug 级跟踪面板日志（`journalctl -u wui -f -p debug`）直到 Ctrl+C。 |
| 2 | Clear All logs | 轮转 systemd journal 并删除所有旧条目，针对每个服务而非仅面板。 |

### 20 SSL certificate {#_20-ssl-certificate}

| # | 项 | 作用 |
|---|---|---|
| 1 | Get SSL (Domain) | 用 acme.sh 为域名签发 Let's Encrypt 证书（默认端口 80，可另选），并提供设给面板。 |
| 2 | Revoke & Remove | 吊销您从列表选的证书并删除。 |
| 3 | Force Renew | 立即续期您选的证书。 |
| 4 | Show Existing Domains | 列出证书、各覆盖名称和续期定时器 `wui-cert-renew.timer`。 |
| 5 | Set Cert paths for the panel | 让面板指向证书：acme.sh 为面板签发的，或您输入的文件路径（certbot、`/etc/letsencrypt/...`）。 |
| 6 | Get SSL for IP Address (6-day cert, auto-renews) | 服务器 IP 的短期证书，给了 IPv6 也包含。 |

见[证书](/zh/guide/certificates)。

### 21 Cloudflare SSL certificate {#_21-cloudflare-ssl-certificate}

经 Cloudflare DNS 签发证书（含通配符）。问域名，然后 Cloudflare API 令牌（推荐，限 Zone:DNS:Edit）或 Global API Key 加账户邮箱。提供改 acme.sh 的 `--reloadcmd` 和把证书设给面板。续期自动。

### 22 Connection limit (fail2ban) {#_22-connection-limit-fail2ban}

| # | 项 | 作用 |
|---|---|---|
| 1 | Install Fail2ban and configure IP Limit | 安装 fail2ban 和封禁猜登录表单地址的 jail。 |
| 2 | Change Ban Duration | 问分钟数（默认 30）。 |
| 3 | Unban Everyone | 解除所有封禁。 |
| 4 | Ban Logs | `/var/log/wui/` 中的封禁日志。 |
| 5 | Ban an IP Address | 问地址。 |
| 6 | Unban an IP Address | 问地址。 |
| 7 | Real-Time Logs | 跟踪 fail2ban 日志。 |
| 8 | Service Status | fail2ban 服务状态。 |
| 9 | Service Restart | 重启 fail2ban。 |
| 10 | Uninstall Fail2ban and IP Limit | 提供 **Only remove IP Limit configurations** 或 **Uninstall Fail2ban and IP Limit**。 |

### 23 Firewall (ufw) {#_23-firewall-ufw}

| # | 项 | 作用 |
|---|---|---|
| 1 | Install Firewall | 装 ufw，启用前放行 SSH、HTTP、HTTPS、面板端口和隧道端口。 |
| 2 | Port List [numbered] | 带编号的规则。 |
| 3 | Open Ports | 问端口，如 `80,443,2053` 或范围 `400-500`。 |
| 4 | Delete Ports from List | 按 **Rule numbers** 或 **Ports**。 |
| 5 | Enable Firewall | 启用 ufw。 |
| 6 | Disable Firewall | 关闭。 |
| 7 | Firewall Status | 是否开启及规则。 |

### 24 SSH port forwarding {#_24-ssh-port-forwarding}

把面板绑定到一个地址使其仅经 SSH 隧道可达，打印开隧道命令如 `ssh -L 2222:127.0.0.1:PORT root@SERVER`；然后在您电脑打开 `http://localhost:2222/…`。无证书时警告面板不安全。

| # | 项 | 作用 |
|---|---|---|
| 1 | Set listen IP | **Use default IP (127.0.0.1)** 或 **Set a custom IP**。 |
| 2 | Clear listen IP | 恢复监听所有地址。 |

### 25 PostgreSQL {#_25-postgresql}

项目下方显示面板当前引擎 **Panel database now**。

| # | 项 | 作用 |
|---|---|---|
| 1 | Install PostgreSQL (server + wui database) | 装服务器并创建 `wui` 角色和库。 |
| 2 | Migrate SQLite -> PostgreSQL | 把面板数据迁到 PostgreSQL 并切换。 |
| 3 | Status (server & port 5432) | 服务器是否运行并监听。 |
| 4 | Start PostgreSQL | |
| 5 | Stop PostgreSQL | |
| 6 | Restart PostgreSQL | |
| 7 | Enable Autostart on boot | |
| 8 | View PostgreSQL Log | |
| 9 | Backup & Restore (either engine) | 下面的备份菜单。 |
| 10 | Migrate PostgreSQL -> SQLite | 数据迁回单个 SQLite 文件。 |

### Backup & Restore (`w-ui backup`) {#backup-restore-w-ui-backup}

| # | 项 | 作用 |
|---|---|---|
| 1 | Create a backup | 做备份并打印归档路径。 |
| 2 | Restore from a backup | 问归档路径、暂存，重启时应用。 |
| 3 | List backups | 备份目录中的归档。 |

归档含数据库、每个隧道密钥和客户凭据：像密码文件对待。任何 W-UI 版本、SQLite 或 PostgreSQL 的备份都能在此恢复。见[备份与恢复](/zh/operations/backup-restore)。

### 26 Enable BBR {#_26-enable-bbr}

| # | 项 | 作用 |
|---|---|---|
| 1 | Enable BBR | 把 TCP 拥塞控制切到 BBR。 |
| 2 | Disable BBR | 恢复之前设置。 |

### 27 Update geo files {#_27-update-geo-files}

| # | 项 | 作用 |
|---|---|---|
| 1 | ipverse country lists (every country in use) | 刷新路由规则用的国家地址列表。 |
| 2 | Fetch one country now (e.g. ir, ru, cn) | 问两位国家代码。 |

## 子命令 {#subcommands}

```
w-ui start | stop | restart | restart-tunnels | status
w-ui settings                 what the panel is actually running with
w-ui enable | disable         start on boot, or not
w-ui log | banlog             the panel's log; fail2ban's ban log
w-ui update | update-dev      update to the latest release, or to the dev build
w-ui legacy                   install an older version
w-ui install | uninstall
w-ui update-all-geofiles      refresh the country lists; restarts the panel if any changed
w-ui backup                   the Backup & Restore menu
w-ui postgres                 the PostgreSQL menu (also: postgresql)
w-ui setup-fail2ban           install and configure fail2ban's sign-in jail
```

其他任何词打印此列表。

::: tip 无人应答时
脚本提问而无人应答（如管道输入或 cron）时，按**否**处理。非交互运行绝不会意外安装、更新或移除任何东西。
:::

## 演练：忘了面板密码 {#walkthrough-you-forgot-the-panel-password}

1. SSH 以 root 连服务器。
1. 运行 `w-ui` 选 **7**（**Reset username and password**）。
1. 输入新用户名和密码，或回车自动生成。
1. 回答是否关闭两步验证（验证器也丢了就选是）。
1. 让它重启面板，用打印的信息登录。选 **11** 再看面板地址。
