---
description: "一条命令安装 W-UI：支持的系统、安装程序的每个问题及答案含义、每个参数和环境变量、安装了什么，以及如何解决可能的问题。"
---

# 安装 {#install}

本页带您从一台新服务器到运行中的面板。涵盖服务器需要什么、安装 W-UI 的一条命令、安装程序问的每个问题及各答案含义、无人值守安装的参数和环境变量、安装程序放到服务器上的一切，以及如何解决可能遇到的问题。从未管理过服务器就从头读到尾；有经验则表格即参考。

## 开始之前 {#before-you-start}

本页用到的几个词：

- **服务器**（或 VPS）：您租用并经网络控制的数据中心计算机。通过 **SSH**（安全远程终端）在其上输命令。
- **root**：Linux 服务器上的管理员账户。安装程序须以 root 运行。
- **端口**：服务器上带编号的门。每个监听程序用自己的端口，例如 HTTPS 用 443。
- **隧道**：客户设备与您服务器间的加密连接。WireGuard、OpenVPN 等是隧道种类。
- **证书**（TLS/SSL）：让浏览器以带锁的 `https://` 打开面板，使密码在途中加密。

## 服务器要求 {#what-the-server-needs}

| | |
|---|---|
| 操作系统 | Ubuntu 22.04、24.04 或 26.04；Debian 12 或 13；AlmaLinux 9；Rocky Linux 9；Fedora 41。每次发布在 CI 中逐一全新安装。 |
| 其他系统 | 安装程序读 `/etc/os-release`。Ubuntu、Debian 及自称类似者按 Debian 系（apt）处理；Fedora、RHEL、CentOS、AlmaLinux、Rocky 和 Oracle Linux 及类似者按 RHEL 系（dnf）。其他停止并显示 `unsupported distribution`。 |
| 架构 | x86-64（`amd64`）或 arm64（`aarch64`）。其他停止并显示 `unsupported architecture`。 |
| 内核 | 带用于精确流量限制的 `nft_quota` 和用于限速的 HTB 调度器。原版 Ubuntu、Debian 和多数 VPS 内核两者都有；安装程序会测试并告诉您。 |
| 初始化系统 | systemd。没有时（某些容器）安装程序仍完成，但只写服务文件不启动，并告诉您如何手动启动。 |
| 访问 | root，以及到 GitHub 和发行版软件源的出网访问 |
| 端口 | 面板端口（TCP）、订阅端口（TCP）、之后每条隧道一个端口；想要免费 Let's Encrypt 证书则 TCP 80 须从互联网可达 |

::: tip
用全新服务器。W-UI 与机器礼貌共处（从不占用他人端口，不动其他项目的服务和 PostgreSQL 角色），但干净服务器没有可冲突之物。
:::

## 运行安装程序 {#run-the-installer}

1. 以 root（或可用 `sudo` 的用户）SSH 连接服务器。
2. 运行：

   ```bash
   bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh)
   ```

   不是 root？先 `sudo -i`，或 `curl -fsSL https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh | sudo bash`。两种方式问题都出现在您终端上。
3. 回答问题（下文）。全部**先**问完，再下载任何东西，因此最后一个回答后可放着运行。完整安装需几分钟；构建 AmneziaWG 再多几分钟。
4. 完成后把最后摘要抄到安全处。见[安装之后](/zh/guide/after-install)。

只看参数不安装：脚本加 `--help`。

## 第一个问题：手动还是自动 {#first-question-manual-or-automatic}

```
How do you want to install?
  1) Manual     — you choose the port, the URL path, the administrator, the database,
                  the certificate and what is installed
  2) Automatic  — three questions (database, domain, certificate); everything else is
                  chosen and set up for you, and shown at the end (default)
▸ Choose [2]:
```

按 **Enter** 走自动安装。`--auto` 或 `--manual`（或 `WUI_INSTALL_MODE=auto|manual`）提前回答。

### 自动安装 {#automatic-install}

只问三个问题，其余替您决定。

1. **数据库。** SQLite 或 PostgreSQL（见下文[数据库问题](#the-database)）。默认 SQLite。
2. **域名。** 若您有 DNS `A` 记录指向本服务器的域名，输入它，面板为它取得 Let's Encrypt 证书（90 天，自动续期）。安装程序立即检查记录。尚未指向时会说明（`<domain> does not point at this server (<address>) yet`）并问 **Use it anyway?**（默认否）。没有域名留空。
3. **无域名时：** *Get a free SSL certificate for this server's IP address? (recommended; 6 days, renews itself)* 默认是。找不到公网地址或答否时，面板以明文 HTTP 运行，直到您从菜单取证书（`w-ui` → 20）。

其余按手动问题一路回车的方式选：随机空闲面板端口、随机空闲订阅端口、随机 18 位 URL 路径、生成的 10 位管理员名和 16 位密码、所有协议。安装程序随后显示将做什么（端口、数据库、管理员、地址、协议）并直接执行。

若证书无法签发，自动安装跳过而不询问。例如服务器上已有程序占用端口 80 时，那个程序不动，面板以明文 HTTP 启动。

### 手动安装 {#manual-install}

按此顺序问每项，然后复述并问 **Start the install with these?**（默认是）。答 `n` 安装停止并显示 `cancelled — nothing was changed`。

| # | 问题 | 默认（Enter） | 含义 |
|---|----------|-----------------|---------------|
| 1 | *Choose the panel port yourself?* | 否：1024–62000 随机空闲端口 | 打开面板的端口。答是则输入 1 到 65535；他人已监听的端口以 `port N is already served by <program> — pick another` 拒绝。数字提示处回车仍给随机端口。 |
| 2 | *Choose the subscription port yourself?* | 否：随机空闲端口 | 客户订阅链接中的端口。不能是面板端口。 |
| 3 | *Choose the panel's URL path yourself?* | 否：随机 18 位路径 | 面板应答的秘密路径，如 `/aBcDeFgHiJkLmNoPqR/`。之外一律 404（含登录页）。由字母、数字和 `- _ . ~` 组成的单段；两端斜杠去掉，拒绝 `api`，留空即无路径（安装程序警告任何人都能找到面板）。 |
| 4 | *Choose the administrator name and password yourself?* | 否：两者自动生成 | 是则：*Administrator username*（默认 `admin`）和盲输两次、至少 8 字符的密码。空密码则生成。 |
| 5 | 数据库 | SQLite | 见[下文](#the-database)。 |
| 6 | 证书 | 2（IP 地址） | 见[下文](#the-certificate)。 |
| 7 | *Install every protocol?* | 是 | 见[下文](#the-protocols)。 |

一路回车则结果无可猜：随机端口、随机路径、随机管理员、生成密码、为服务器自身地址的证书。

::: tip 为什么随机？
知名端口加 `admin` 之类知名用户名是扫描器首先尝试的。随机值不花您任何代价：安装程序最后全部打印，`w-ui settings` 可再看。
:::

### 数据库 {#the-database} {#the-database}

```
Database
  1) SQLite      — one file, nothing to install; fine up to a few thousand customers (default)
  2) PostgreSQL  — for a large number of customers; installed and configured here
```

- **SQLite** 全部存一个文件 `/var/lib/wui/wui.db`。不装别的。除非预期数千客户以上，否则选它。
- **PostgreSQL** 是数据库服务器。安装程序从发行版安装（Debian/Ubuntu 为 `postgresql`，RHEL 系为 `postgresql-server`），创建角色 `wui` 和数据库 `wui`（生成 32 字符密码），连接串存 `/etc/wui/db.env`（权限 600）。向 `pg_hba.conf` 添加行，只允许角色 `wui` 经 127.0.0.1 进自己的库；服务器上其他行、角色或数据库不动。

不被锁定：任一种的备份都能恢复到另一种，菜单（`w-ui` → 25）可互迁。见[备份与恢复](/zh/operations/backup-restore)。

### 证书 {#the-certificate} {#the-certificate}

```
SSL Certificate Setup (RECOMMENDED)
  1) Let's Encrypt for Domain (90-day validity, auto-renews)
  2) Let's Encrypt for IP Address (6-day validity, auto-renews)
  3) Custom SSL Certificate (path to existing files)
  4) Skip SSL (advanced — behind reverse proxy / SSH tunnel only)
Note: options 1 & 2 need port 80 reachable from the internet.
Note: option 4 serves the panel over plain HTTP.
▸ Choose [2]:
```

| 选择 | 后续问题 | 结果 |
|--------|---------------------|--------|
| **1** 域名 | *Domain pointing at this server*（空：无证书，明文 HTTP），然后 *Email for expiry notices (optional)* | 域名的 90 天 Let's Encrypt 证书。域名未解析到本机时问 **Try anyway?**（默认否）。 |
| **2** IP 地址 | *Is `<address>` the correct incoming public IPv4 address for this server?*（默认是；否则输入），然后 *IPv6 address to include (blank to skip)* | 地址的 6 天 Let's Encrypt 证书，自动续期。无需域名。 |
| **3** 自定义 | *Domain the certificate was issued for*（空：用地址）、*Path to the certificate*（fullchain `.crt` 或 `.pem`）、*Path to the private key* | 您的文件原地使用。面板账户 `wui` 读不了时（`/etc/letsencrypt/live` 下的密钥仅 root）复制到 `/etc/wui/certs/panel.crt` 和 `panel.key`，每次续期后须重新复制。 |
| **4** 跳过 | *Bind the panel to 127.0.0.1 only?*（默认否） | 明文 HTTP。没有反向代理或 SSH 隧道时密码不加密传输。使用时答是。 |

无论选哪个，面板在一个端口应答，地址和域名都是。细节、续期和之后修改见[证书](/zh/guide/certificates)。

请求证书时端口 80 已占用，手动安装问 *Another port for the ACME listener (forward external 80 to it; blank to give up)*。Let's Encrypt 总连 80，因此须把外部 80 转发到您输入的端口。空则跳过证书。

### 协议 {#the-protocols} {#the-protocols}

```
Protocols
  WireGuard always; besides it OpenVPN, AmneziaWG, L2TP/IPsec, IKEv2, PPTP,
  OpenConnect, and xray with sing-box for the proxy protocols. Each stays off
  until a tunnel uses it.
▸ Install every protocol? [Y/n]:
```

答 `n` 则逐个询问（默认都是）：**OpenVPN?**、**AmneziaWG (obfuscated WireGuard; builds a kernel module)?**、**L2TP/IPsec?**、**IKEv2?**、**PPTP?**、**OpenConnect (Cisco AnyConnect compatible)?**、**xray and sing-box (proxy outbounds: VLESS, VMess, Trojan, Shadowsocks...)?** 答否也会使 Xray 和 Sing-box [代理入站](/zh/panel/proxies)没有程序。

略去的协议不会丢失：创建该类第一条隧道时面板安装。全部安装只占磁盘，因为有隧道使用前什么都不运行。

## 无人值守安装：参数和环境变量 {#unattended-installs-flags-and-environment} {#unattended-installs-flags-and-environment}

没有终端（cloud-init、CI、脚本）或传 `-y` 时什么都不问：每个答案来自参数、环境变量或默认值。

| 参数 | 效果 |
|------|--------|
| `--auto` / `--manual` | 不经询问选安装模式 |
| `-y`, `--yes` | 什么都不问；用参数、环境和默认值 |
| `--port N` | 面板端口（默认随机）。无人值守时端口被占用则停止并提示 `pass --port with a free one`。 |
| `--sub-port N` | 订阅端口（默认随机） |
| `--owner-port N` | 仅所有者的第二端口。操作员在面板端口登录，永远看不到所有者页面（设置、隧道、节点、备份）。默认无：共用一端口。须与面板端口不同。 |
| `--db sqlite\|postgres` | 数据库（默认 `sqlite`） |
| `--path SEG` / `--no-path` | URL 路径，或无 |
| `--username NAME` / `--password PASS` | 管理员（默认两者生成） |
| `--domain NAME` | 该域名的 Let's Encrypt 证书 |
| `--ip-cert [ADDR]` | 服务器地址的 6 天 Let's Encrypt 证书，未给地址则检测 |
| `--email ADDR` | Let's Encrypt 到期通知发往 |
| `--tls-cert PATH` / `--tls-key PATH` | 已有的证书及其密钥 |
| `--no-tls` | 明文 HTTP；仅在代理或 SSH 隧道后 |
| `--local-only` | 仅监听 127.0.0.1 |
| `--no-amnezia`, `--no-openvpn`, `--no-l2tp`, `--no-ikev2`, `--no-pptp`, `--no-openconnect`, `--no-proxy-cores` | 跳过该协议软件包 |
| `--local PATH` | 安装您自己构建的二进制（须为本服务器架构的 Linux 程序） |
| `--from-source` | 从源码构建面板，需要时安装 Go |
| `--uninstall` | 移除服务、二进制和单元；保留数据库 |
| `--purge` | 移除全部含数据库（先在 `/root` 存最后一份副本） |
| `-h`, `--help` | 打印参数 |

环境变量同效：

| 变量 | 等同 |
|----------|---------|
| `WUI_INSTALL_MODE=auto\|manual` | `--auto` / `--manual` |
| `WUI_SUB_PORT`, `WUI_OWNER_PORT` | `--sub-port`, `--owner-port` |
| `WUI_DB_DRIVER=sqlite\|postgres` | `--db` |
| `WUI_ADMIN_USER`, `WUI_ADMIN_PASSWORD` | `--username`, `--password` |
| `WUI_BASE_PATH` | `--path` |
| `WUI_LISTEN_ADDR` | 监听地址（`127.0.0.1` 即 `--local-only`） |
| `WUI_DOMAIN`, `WUI_ACME_EMAIL` | `--domain`, `--email` |
| `WUI_SSL_MODE=ip`, `WUI_SERVER_IP`, `WUI_SSL_IPV6` | `--ip-cert`，带可选地址和要包含的 IPv6 |
| `WUI_TLS_CERT`, `WUI_TLS_KEY` | `--tls-cert`, `--tls-key` |
| `WUI_ENABLE_FAIL2BAN=false` | 跳过 fail2ban 设置 |
| `WUI_REPO`, `WUI_BRANCH` | 从 fork 或镜像安装（默认 `AbolfazlTafakori/w-ui`、`main`） |

没有任何证书选项时，无人值守安装以明文 HTTP 运行。例：

```bash
# cloud-init: a certificate for the address, panel on 2053, nothing asked
WUI_SSL_MODE=ip bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh) --port 2053 -y
```

## 安装程序做什么 {#what-the-installer-does}

问题之后按以下步骤执行，各打印为 `==> step`：

1. **基础包：** `curl`、`ca-certificates`、`gnupg`、`tar`、`iproute2`、`nftables`、`iptables`、`procps` 和 `qrencode`（RHEL 系来自 EPEL；缺失时面板仍自己画二维码）。先修复前次遗留的半配置 `dpkg` 或损坏的 AmneziaWG PPA。
2. **WireGuard：** `wireguard-tools`（Debian/Ubuntu 另有 `wireguard`）并加载内核模块。
3. **AmneziaWG**（混淆 WireGuard）：经 DKMS 的内核模块（Ubuntu `ppa:amnezia/ppa`，RHEL 系 `amneziavpn/amneziawg` COPR）及匹配内核头。无法构建或加载模块时构建 `amneziawg-go`，在用户态运行同一协议：稍慢但可用。另装 `wui-amnezia-kmod.service`，内核升级后开机重建模块。
4. **OpenVPN** 及 `easy-rsa`，并确保 `/dev/net/tun` 存在。
5. **L2TP/IPsec**（strongSwan、`xl2tpd`、`ppp`）、**IKEv2**（strongSwan 及 EAP 插件）、**PPTP**（`ppp`）、**OpenConnect**（`ocserv`）：安装后停止并禁用，在隧道使用前不占端口。原已运行的同类服务是您的，保持原样。UDP 500、4500 或 1701 被占用会告知。
6. **xray**（v26.3.27，来自 XTLS GitHub 发布）和 **sing-box**（1.14.7，W-UI 从同一源码带按用户统计自行构建，来自 W-UI 发布），各校验 SHA-256。仅 amd64 和 arm64。
7. **转发：** 开启 IPv4 和 IPv6 转发，写 `/etc/sysctl.d/99-wui.conf` 使重启后保留。
8. **执行检查：** 确认 `nft` 可用、内核支持配额对象（精确流量限制）和 HTB（限速）。
9. **面板：** 最新发布的二进制到 `/usr/local/bin/wui`，对照发布版 `SHA256SUMS`（不匹配则停止）。`w-ui` 菜单到 `/usr/local/bin/w-ui`。
10. **服务账户** `wui`（无登录 shell）及目录 `/var/lib/wui`（数据）、`/etc/wui`（配置）、`/var/backups/wui`（备份）。
11. **数据库**和**证书**，按您所选。
12. **systemd 单元：** `wui.service`（加固，以 `wui` 运行，仅 `CAP_NET_ADMIN` 和 `CAP_NET_BIND_SERVICE`）；`wui-update.path`（让面板安装自己的更新）；`wui-l2tp.path`（有 L2TP、PPTP、IKEv2 和 OpenConnect 隧道时运行）；`wui-firewall.path`（在 ufw 或 firewalld 中开放 VPN 隧道端口）；`wui-xray-agent.path`、`wui-singbox-agent.path` 和 `wui-masque.path`（有[代理入站](/zh/panel/proxies#on-the-server)时运行）；签发了 Let's Encrypt 证书时另有 `wui-cert-renew.timer`。
13. **管理员**账户和**订阅服务**，用面板证书在其端口开启，客户链接从第一分钟起可用。
14. **防火墙：** ufw 或 firewalld 启用时放行面板端口、订阅端口、所有者端口和（Let's Encrypt 时）TCP 80。两者都未启用时提醒您在服务商防火墙开端口。
15. **启动**、名为 `installer` 的 **API 令牌**，以及登录表单的 **fail2ban**（`WUI_ENABLE_FAIL2BAN=false` 跳过）。
16. **摘要。** 逐行含义见[安装之后](/zh/guide/after-install)。

## 在 nginx 或其他代理后 {#behind-nginx-or-another-proxy}

1. 手动安装时证书问题选 **4**，对 *Bind the panel to 127.0.0.1 only?* 答**是**（无人值守：`--no-tls --local-only`）。
2. 代理指向 `http://127.0.0.1:PORT/` 并在那里终止 TLS。
3. 面板中在 **设置 → 常规 → 受信任代理 CIDR** 添加代理地址，使面板从 `X-Forwarded-For` 读取客户真实地址。

## 再次运行安装程序 {#running-the-installer-again}

在已有面板的服务器上，安装程序即**更新**。它说：

```
A panel is already installed and running on this machine.
This will upgrade it, keeping its port, its path and its data.
```

什么都不问，保留端口、路径、证书、数据库、管理员和已装协议，替换二进制并重启服务。不能加第二个面板：一台机器上两个面板互相覆盖防火墙规则，因此第二个拒绝启动。节点是另一台机器上的另一个面板。见[更新](/zh/guide/update)。

## 故障排除 {#troubleshooting}

### Secure Boot 拒绝 AmneziaWG 模块 {#secure-boot-refuses-the-amneziawg-module}

在开启 **Secure Boot** 的机器上（VMware ESXi、Proxmox 和某些云常见），内核只加载固件中登记密钥签名的模块。DKMS 用本机生成的密钥签 AmneziaWG 模块，因此模块能构建但不能加载。安装程序打印：

```
! Secure Boot is on, and it refuses the AmneziaWG kernel module:
!   the key DKMS signed it with is not enrolled in this machine's firmware
```

没有任何东西瘫痪：期间混淆隧道在 `amneziawg-go` 上运行，只是慢些。要用内核模块并保持 Secure Boot：

1. 运行 `mokutil --import /var/lib/shim-signed/mok/MOK.der`（DKMS 3 上密钥可能是 `/var/lib/dkms/mok.pub`；安装程序打印正确路径）并设一次性密码。
2. 重启，在机器控制台（ESXi 或 Proxmox 的虚拟机控制台；SSH 不够）出现蓝色 MOK 屏幕：**Enroll MOK → Continue → Yes →** 密码 **→ Reboot**。
3. 之后模块开机自动加载。无需再运行任何东西。

或在固件或虚拟机设置中关闭 Secure Boot。每次开机后 `wui-amnezia-kmod` 把结果写入 `/var/log/wui-amnezia-kmod.log`。

### 其他问题 {#other-problems}

| 现象 | 原因 | 处理 |
|---|---|---|
| `error: run as root` | 不是 root | `sudo -i` 后重跑 |
| `unsupported distribution` / `unsupported architecture` | 系统不在支持列表 | 用 x86-64 或 arm64 上受支持的系统 |
| `no headers for kernel …` / `amneziawg failed to build against kernel …` | 当前内核无头文件，或内核太新 | 无需处理；AmneziaWG 回落到 `amneziawg-go`。内核升级重启后重试模块。 |
| `AmneziaWG has no packages for <release> yet` | PPA 尚未为您的 Ubuntu 发布 | 无需处理；用用户态 AmneziaWG。安装程序从不添加会弄坏 apt 的 PPA。 |
| `some package sources could not be refreshed` | 某第三方 apt 源损坏 | 安装从发行版源继续；之后修复或移除所列源 |
| `this kernel has no nft_quota support` | 定制、精简或容器内核 | 流量限制用轮询执行，快客户可能超额。用服务商原版内核。 |
| `this kernel has no HTB scheduler` | 同上 | 限速记录但不应用 |
| `/dev/net/tun is missing` | 容器无 TUN | 在服务商处启用 TUN；`modprobe tun` |
| `port 80 is already served by …` | 80 上有另一 Web 服务器 | 手动安装给另一端口并把 80 转发过去。或停掉该服务器后 `w-ui` → 20。 |
| `the certificate was not issued` 后跟 Let's Encrypt 原文 | 服务商关闭了 80，或 DNS 未指向本机 | 开放 TCP 80、修正 DNS，然后 `w-ui` → 20（域名：1，地址：6）。期间面板以明文 HTTP 运行。 |
| `checksum mismatch` | 下载损坏或被篡改 | 重跑；持续则检查网络或镜像 |
| `no answer — the terminal closed before the questions were finished` | 提问期间 SSH 断开 | 重跑；尚未安装任何东西 |
| `service failed to start — see: journalctl -u wui -n 50 --no-pager` | 面板未启动 | 运行该命令看末尾几行 |
| `Fail2ban setup did not finish` | fail2ban 未装上 | 面板可用；之后 `w-ui` → 22 设置 |

更多见[故障排除](/zh/help/troubleshooting)。

## 下一步 {#next}

[安装之后](/zh/guide/after-install)解释最后摘要；然后[首次登录](/zh/guide/first-login)。
