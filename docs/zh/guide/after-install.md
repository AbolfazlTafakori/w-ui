---
description: "安装程序最后摘要逐行的含义、install-result 文件、还设置了什么，以及丢了密码怎么办。"
---

# 安装之后 {#after-the-install}

安装程序最后在一屏上给出您需要的一切。本页解释摘要每一行、为脚本保存相同值的文件、安装程序还设置了什么，以及如何找回丢失的密码。关闭终端前把摘要抄到安全处：生成的密码只在这里显示。

## 摘要 {#the-summary}

分三部分。先是总览：

```
────────────────────────────────────────────────────────────
  W-UI is installed

  Panel      https://203.0.113.9:41234/aBcDeFgHiJkLmNoPqR/
  Subs       https://203.0.113.9:52811/subscribe/<token>
  Username   kQz8mR2pLw
  Password   Hn4vT9xB2cWq7sYe

  This password was generated and is shown once. Write it down.

  Installed
    WireGuard    v1.0.20210914
    AmneziaWG    v1.0.20241018
    OpenVPN      2.6.12
    L2TP/IPsec   installed, off until used
    IKEv2        installed, off until used
    PPTP         installed, off until used
    OpenConnect  installed, off until used
    xray         26.3.27
    nftables     v1.0.9
    forwarding   on
    listening    0.0.0.0:41234
    URL path     /aBcDeFgHiJkLmNoPqR/ — nothing else on this address answers
    certificate  Let's Encrypt for 203.0.113.9, 6 days, renews itself every 6 hours

  Commands
    w-ui                        the management menu
    systemctl status wui        service state
    journalctl -u wui -f        live log
    systemctl restart wui       restart
    bash <installer> --uninstall   remove (keeps the database)

  Next open the panel, add an interface, then add clients.
────────────────────────────────────────────────────────────
```

（版本仅为示例。）**Installed** 列表中版本或 "installed" 为绿色，**not installed** 为黄色（您跳过了它，或装不上；面板在创建该类第一条隧道时安装），**missing** 或 **off** 为红色需处理。

然后是凭据框：

```
  ═══════════════════════════════════════════
       Panel Installation Complete!
  ═══════════════════════════════════════════
  Username:    kQz8mR2pLw
  Password:    Hn4vT9xB2cWq7sYe
  Port:        41234
  Sub Port:    52811
  WebBasePath: aBcDeFgHiJkLmNoPqR
  Database:    SQLite (/var/lib/wui/wui.db)
  Access URL:  https://203.0.113.9:41234/aBcDeFgHiJkLmNoPqR/
  API Token:   wui_Qm3…
  ═══════════════════════════════════════════
  ⚠ IMPORTANT: Save these credentials securely!
  ⚠ SSL Certificate: Enabled and configured
  Install result written to /etc/wui/install-result.env (mode 600).
```

没有证书时最后一条警告为 `SSL Certificate: Skipped — panel is HTTP-only. Use a reverse proxy or SSH tunnel.`

最后是 `w-ui` 子命令框（下文）。

## 各行含义 {#what-each-line-is}

| 行 | 是什么 | 之后在哪改 |
|------|-----------|--------------------------|
| Username / Password | 管理员账户 | `w-ui` → 7，或 **设置 → 认证** |
| Port | 面板应答的唯一端口（地址和域名都是） | `w-ui` → 10 |
| Owner Port | 仅带 `--owner-port` 时显示：所有者自己的端口 | **设置 → 常规** |
| Sub Port | 订阅服务端口，写在客户链接里 | **设置 → 订阅** |
| WebBasePath | 秘密路径；之外无应答 | `w-ui` → 8 |
| Database | SQLite 及其文件，或 PostgreSQL（127.0.0.1 上的 `wui`，凭据在 `/etc/wui/db.env`） | `w-ui` → 25 |
| Access URL | 浏览器打开的地址 | |
| API Token | 名为 `installer` 的 bearer 令牌，供自动化 | **设置 → 认证 → API 令牌**，或 `wui token issue` |

若无法预先创建账户，面板首次启动时创建并把密码打印到日志；摘要随后显示它，或让您运行 `journalctl -u wui | grep -A6 "First run"`。

## `/etc/wui/install-result.env` {#etc-wui-install-result-env}

脚本可读形式的相同值，仅 root 可读（权限 600）。cloud-init 脚本或登录横幅可从这里取：

```bash
WUI_USERNAME=kQz8mR2pLw
WUI_PASSWORD=Hn4vT9xB2cWq7sYe
WUI_PANEL_PORT=41234
WUI_WEB_BASE_PATH=aBcDeFgHiJkLmNoPqR
WUI_ACCESS_URL=https://203.0.113.9:41234/aBcDeFgHiJkLmNoPqR/
WUI_API_TOKEN=wui_Qm3…
WUI_SUB_PORT=52811
WUI_SUB_URL=https://203.0.113.9:52811/subscribe/
WUI_DB_TYPE=sqlite
```

只有安装写此文件。无论哪种方式更新都原样保留且不签发新令牌。安装程序之后运行时会读其中的 `WUI_SUB_PORT`，因此保留它，或删密码时保留副本。

::: warning 警告
该文件以明文保存密码。值放到更安全处后删掉 `WUI_PASSWORD` 行或整个文件。
:::

## 安装程序还设置了什么 {#what-else-the-installer-set-up}

- **fail2ban** 及监视面板登录日志的 jail。用 `w-ui` → 22 管理；安装时设 `WUI_ENABLE_FAIL2BAN=false` 可跳过。
- **证书续期**，由 acme.sh 的 cron 条目和 `wui-cert-renew.timer` 每六小时执行。面板自行拾取续期证书，无需重启。见[证书](/zh/guide/certificates)。
- **订阅服务**，在 Sub Port 上用面板证书开启。
- **防火墙规则**（ufw 或 firewalld 启用时）：面板端口、订阅端口和 TCP 80。服务商另有防火墙（“安全组”）时在那里开放相同端口。
- **代理组件**：`wui-xray-agent.path`、`wui-singbox-agent.path` 和 `wui-masque.path`，在有[代理入站](/zh/panel/proxies)前什么都不启动。
- **`w-ui` 命令。** 安装程序最后打印主要子命令：

```
  ╭───────────────────────────────────────────────────────╮
  │  The w-ui command                                     │
  │                                                       │
  │  w-ui             - Admin Management Script           │
  │  w-ui start       - Start                             │
  │  w-ui stop        - Stop                              │
  │  w-ui restart     - Restart                           │
  │  w-ui status      - Current Status                    │
  │  w-ui settings    - Current Settings                  │
  │  w-ui enable      - Enable Autostart on OS Startup    │
  │  w-ui disable     - Disable Autostart on OS Startup   │
  │  w-ui log         - Check logs                        │
  │  w-ui banlog      - Check Fail2ban ban logs           │
  │  w-ui update      - Update                            │
  │  w-ui legacy      - Legacy version                    │
  │  w-ui install     - Install                           │
  │  w-ui uninstall   - Uninstall                         │
  ╰───────────────────────────────────────────────────────╯
```

含 `restart-tunnels`、`update-dev`、`backup`、`postgres` 等的完整列表见 [w-ui 命令参考](/zh/reference/w-ui)。

## 检查是否在运行 {#check-that-it-is-running}

```bash
systemctl status wui      # should say active (running)
journalctl -u wui -f      # the live log; Ctrl+C to leave
```

浏览器访问不到面板时，常见原因是服务商防火墙未放行面板端口。在那里开放。

## 丢了密码？ {#lost-the-password}

打开菜单选 **7. Reset username and password**：

```bash
w-ui
```

或直接重置；命令打印一次新生成的密码：

```bash
wui admin reset --username admin
```

## 下一步 {#next}

[首次登录](/zh/guide/first-login)，然后[第一个隧道，第一个客户](/zh/guide/first-steps)。
