---
description: "关于 W-UI 的常见问题：它是什么、费用、运行环境、协议、客户与限制、代理商、节点、更新、备份，以及与 3x-ui、Pasarguard、Marzban 的比较。"
---

# 常见问题 {#faq}

按主题归类的常问问题的简短直白回答。每条都链接到完整页面。若是遇到故障，请看[故障排除](/zh/help/troubleshooting)。

## 基础 {#the-basics}

### W-UI 是什么？ {#what-is-w-ui}

用来在您自己的 Linux 服务器上销售 VPN 访问的网页控制面板。您创建隧道（客户使用的加密连接）和客户，给每个客户流量额度和到期日，发给他一个链接。见[什么是 W-UI](/zh/)。

### W-UI 免费且开源吗？ {#is-w-ui-free-and-open-source}

是，采用 [AGPL-3.0](https://github.com/AbolfazlTafakori/w-ui/blob/main/LICENSE)。可使用、修改并经它销售访问。若把修改版作为服务提供给他人，须向他们提供源码。

### 需要懂 Linux 吗？ {#do-i-need-to-know-linux}

只要能 SSH 连接并粘贴一条命令。安装是一条命令；之后在浏览器操作。服务器上的 `w-ui` 菜单用数字处理其余事项（重启、日志、证书、防火墙）。

### 能运行在什么上？ {#what-does-it-run-on}

Ubuntu 22.04、24.04 和 26.04，Debian 12 和 13，AlmaLinux 9，Rocky Linux 9 和 Fedora 41，x86-64（amd64）和 arm64。每个都在 CI 中从零安装。小 VPS 足以起步。

### 需要域名吗？ {#do-i-need-a-domain}

不需要。没有域名时安装程序为服务器自身 IP 取 Let's Encrypt 证书并自动续期。域名更便于分发且换服务器后仍有效，但非必须。见[证书](/zh/guide/certificates)。

### 用什么数据库？ {#which-database-does-it-use}

默认 SQLite，`/var/lib/wui` 下单文件，无需设置。安装时可选 PostgreSQL，之后可用 `w-ui` → 25 迁移。两者存相同数据。

### 面板支持哪些语言？ {#which-languages-does-the-panel-speak}

英语、波斯语、中文、俄语和土耳其语。每个操作员自选；客户订阅页面使用客户的语言。Telegram 和 Bale 机器人使用英语或波斯语，在 **设置** 中选择。

## 协议与应用 {#protocols-and-apps}

### 提供哪些协议？ {#which-protocols-does-it-serve}

WireGuard、AmneziaWG（带抗过滤混淆的 WireGuard）、OpenVPN、OpenConnect（Cisco AnyConnect 协议）、IKEv2、L2TP/IPsec 和 PPTP，以及代理协议 VLESS、VMess、Trojan、Shadowsocks、Hysteria2、TUIC、AnyTLS、ShadowTLS 和 MASQUE。多数可在一台服务器上多条，各占端口；L2TP、PPTP 和 IKEv2 每台一条。见[接口](/zh/panel/interfaces)和[代理协议](/zh/panel/proxies)。

### 该用哪个？ {#which-one-should-i-use}

WireGuard 在未封锁处最快最简单。被封时先试 AmneziaWG，再试 OpenConnect 或 TCP 443 上的 OpenVPN。IKEv2 和 L2TP/IPsec 多数设备无需应用。PPTP 老旧且加密弱；仅用于别无支持的设备。

### 什么是隐蔽传输？ {#what-are-stealth-transports}

七种（veil、anchor、mirror、drift、relay、mold、bare）把 WireGuard 隧道装在看起来像别的东西的流量里的方式，用于封 WireGuard 的网络。它们配合 W-UI 应用；原版 WireGuard 文件照常工作。见[隐蔽传输](/zh/reference/stealth)。

### 提供 VLESS、VMess、Trojan 或 REALITY 吗？ {#does-it-serve-vless-vmess-trojan-or-reality}

提供。添加接口时选 **Xray**；见[代理协议](/zh/panel/proxies)。3x-ui 或 Pasarguard 面板也可作为[节点](/zh/panel/nodes)添加，其入站显示在此。

### 哪些客户端应用可用？ {#which-client-apps-work}

- Android 和 Windows 的 [W-UI 应用](https://github.com/AbolfazlTafakori/w-ui-app/releases/latest)：添加一次订阅链接即带来所有协议和隐蔽传输。
- WireGuard 应用；AmneziaWG 隧道用 AmneziaWG 或 AmneziaVPN 应用。
- OpenVPN 用 OpenVPN Connect；OpenConnect 用 Cisco Secure Client 或 OpenConnect 客户端。
- IKEv2、L2TP/IPsec 和 PPTP 用 Android、iPhone、Mac、Windows 和多数路由器内置 VPN。
- [代理协议](/zh/panel/proxies#links-and-apps)用 v2rayNG、v2rayN、Hiddify、NekoBox 或 Streisand。

见[客户端应用](/zh/guide/client-apps)。

## 客户与限制 {#customers-and-limits}

### 如何添加客户？ {#how-do-i-add-a-customer}

在 **客户** 页按添加按钮，填名称、勾隧道、设流量额度和天数、保存。把订阅链接或文件给他。**批量添加** 用前缀和数量一次建多个。见[第一个隧道，第一个客户](/zh/guide/first-steps)。

### 什么是订阅链接？ {#what-is-a-subscription-link}

每个客户一个私有地址。浏览器中打开是其用量、剩余数据、到期和每份配置（含设备设置步骤）的页面。应用中导入全部并保持最新。见[订阅页面](/zh/panel/subscription)。

### 流量限制有多精确？ {#how-exact-are-the-data-limits}

精确到一个数据包。额度是内核中的 `nftables` 配额对象，越过它的包就在那里丢弃，与线速无关。轮询计数器的面板会超出两次读数之间下载的量。见[限制如何执行](/zh/reference/how-it-works)。

### 客户用尽时会怎样？ {#what-happens-when-a-customer-runs-out}

状态变为 **流量用尽**（时间结束为 **已过期**），设备从隧道撤下。加流量或时间后几秒内恢复；文件和链接不变。

### 套餐的 “用户数” 是什么意思？ {#what-does-users-on-a-plan-mean}

可同时连接的设备数，0（不限）到 50。超出限制的设备暂缓两分钟。一个客户最多持有 64 个设备文件。

### 时间能从客户首次连接起算吗？ {#can-the-time-start-when-the-customer-first-connects}

能。开启 **首次连接时开始**：套餐在首次连接前闲置，之后运行套餐时长。周一发出的文件不会躺在收件箱里烧掉一个月。

### 用量能每月重置吗？ {#can-usage-reset-every-month}

能。客户重置周期可为无、每天、每周或每月。

### 能限速吗？ {#can-i-limit-speed}

能，按客户。限速需内核 HTB 调度器，发行版原装内核都有。

### 客户能查自己账户吗？ {#can-customers-check-their-own-account}

能，在订阅页面，套餐上填了 ID 时也可经 Telegram 或 Bale 机器人。见 [Telegram 机器人](/zh/panel/telegram)。

## 经营 {#running-a-business}

### 别人能从我的面板销售吗？ {#can-other-people-sell-from-my-panel}

能。一个所有者、任意数量管理员和代理商。代理商在您设的客户、流量和时间上限内销售，只看自己的客户。管理员可在上限内创建自己的代理商。见[代理商](/zh/panel/operators)。

### 一个面板能管多台服务器吗？ {#can-one-panel-manage-several-servers}

能。其他 W-UI 服务器以及 3x-ui 和 Pasarguard 面板成为[节点](/zh/panel/nodes)。客户建一次并选可用服务器。节点可带用量倍率，使昂贵服务器上的一 GB 计两倍。

### 一台服务器能带多少客户？ {#how-many-customers-can-one-server-carry}

限制是网络链路和 CPU 而非面板。执行在内核中按客户有固定开销。小 VPS 上几千客户很正常。

### 有通知吗？ {#are-there-notifications}

有。Telegram 和 Bale 机器人在客户快用尽或已过期时告知您，并可发自动备份。**设置 → 邮箱** 也支持邮件。

## 更新、备份与安全 {#updates-backups-and-safety}

### 如何更新？ {#how-do-i-update}

面板提供时按 **更新**，或在服务器运行 `w-ui update`。两者都装最新发布版并保留所有客户和设置。见[更新与卸载](/zh/guide/update)。

### 更新或重启会断开客户吗？ {#does-updating-or-restarting-disconnect-customers}

不会。隧道在内核中，比面板进程活得久。面板只重启配置确实改变的隧道。更新、`systemctl restart wui` 和 `w-ui` → 14 都保持客户连接。

### 如何知道更新是真的？ {#how-do-i-know-an-update-is-genuine}

每个发布二进制都签名。面板对照内置密钥检查签名并拒绝未签名内容。`w-ui update` 检查校验和，已装面板能验时检查签名。

### 如何备份？ {#how-do-i-back-up}

概览 → **备份与恢复** → **下载备份**，或 `w-ui backup` → 1。可定时自动备份并发到 Telegram。归档含每个密钥和密码：像密码文件一样保存。见[备份与恢复](/zh/operations/backup-restore)。

### 如何迁到新服务器？ {#how-do-i-move-to-a-new-server}

在旧服务器备份，新服务器装 W-UI，在那里恢复归档，把域名指向新地址。见[把面板迁移到另一台服务器](/zh/examples/move-server)。

### 面板本身安全吗？ {#is-the-panel-itself-secure}

以非特权 `wui` 用户在加固 systemd 单元下运行，提供 HTTPS，使用秘密 URL 路径，限制失败登录，支持两步验证。见[安全](/zh/operations/security)。

## 从其他面板过来 {#coming-from-another-panel}

### 和 3x-ui、Pasarguard、Marzban 有何不同？ {#how-is-it-different-from-3x-ui-pasarguard-or-marzban}

那些管理 Xray 代理；W-UI 把 VPN 隧道和[代理协议](/zh/panel/proxies)放在一起管理，页面布局沿用其用户熟悉的方式。VPN 隧道的限制在内核执行而非轮询。W-UI 还能以节点方式叠在 3x-ui 或 Pasarguard 面板之上。见[从其他面板迁移](/zh/help/migration)。

### 能带现有用户过来吗？ {#can-i-bring-my-existing-users}

从 3x-ui 或 Pasarguard 面板可以：添加为节点并用 **导入用户**；他们保留链接和凭据。Marzban 或 wireguard-ui 没有导入器；需重新创建客户。见[从其他面板迁移](/zh/help/migration)。

## 帮助与支持 {#help-and-support}

### 哪里求助？ {#where-do-i-get-help}

从[故障排除](/zh/help/troubleshooting)和[错误信息参考](/zh/reference/errors)开始。然后开 [GitHub issue](https://github.com/AbolfazlTafakori/w-ui/issues)，附 `wui version`、发行版、协议和 `journalctl -u wui` 相关行。

### 能参与贡献吗？ {#can-i-contribute}

能：代码、翻译和文档。见[参与贡献](/zh/help/contributing)。

### 如何支持项目？ {#how-can-i-support-the-project}

W-UI 免费，其未来取决于使用它的人。见[支持 W-UI](/zh/help/donate) 获取捐赠地址（BEP20 上的 USDT，以及 TRON）。
