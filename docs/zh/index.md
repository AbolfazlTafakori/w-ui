---
layout: home

hero:
  name: W-UI
  text: 用于安全稳定访问的 VPN 面板——个人或组织皆宜
  tagline: 装在 Linux 服务器上，在网页里创建隧道和客户，给每个客户一个链接。内核精确到数据包地执行每个流量限制。
  image:
    src: /logo.png
    alt: W-UI
  actions:
    - theme: brand
      text: 安装
      link: /zh/guide/install
    - theme: alt
      text: 面板
      link: /zh/panel/overview
    - theme: alt
      text: GitHub
      link: https://github.com/AbolfazlTafakori/w-ui

features:
  - title: 由内核执行的限制
    details: 客户的流量额度是挂在其自身地址上的 nftables 配额对象。越过它的数据包在内核中丢弃，面板从不在数据路径上。
    link: /zh/reference/how-it-works
    linkText: 工作原理
  - title: 一个面板集成 VPN 与代理协议
    details: WireGuard，以及原版 WireGuard 被封处的 AmneziaWG；OpenVPN；面向手机、电脑和路由器内置 VPN 的 IKEv2、L2TP/IPsec 和 PPTP；面向 Cisco 应用的 OpenConnect；外加 VLESS、VMess、Trojan、Shadowsocks、Hysteria2、TUIC、AnyTLS、ShadowTLS 和 MASQUE。
    link: /zh/panel/interfaces
    linkText: 接口
  - title: WireGuard 被封处的 WireGuard
    details: 七种隐蔽传输（veil、anchor、mirror、drift、relay、mold、bare）把 WireGuard 隧道装在看起来像别的东西的流量里，供 W-UI 应用使用。
    link: /zh/reference/stealth
    linkText: 隐蔽传输
  - title: 每个客户一个链接
    details: 订阅链接打开含用量、到期和每份配置的页面，客户端应用读取它以自动保持最新。
    link: /zh/panel/subscription
    linkText: 订阅页面
  - title: 从本面板管理其他服务器
    details: 其他 W-UI 服务器以及 3x-ui 和 Pasarguard 面板成为本面板的节点。客户建一次，放到您选的服务器上。
    link: /zh/panel/nodes
    linkText: 节点
  - title: 代理商
    details: 一个所有者、管理员，以及在您设定的客户、流量和时间上限内销售的代理商。
    link: /zh/panel/operators
    linkText: 代理商
  - title: 从第一分钟起就是 HTTPS
    details: 安装程序为您的域名或服务器自身 IP 取得 Let's Encrypt 证书并自行续期。
    link: /zh/guide/certificates
    linkText: 证书
  - title: Telegram 和 Bale 机器人
    details: 客户流量快用尽时提醒您、投递备份，并让客户查询自己的账户。
    link: /zh/panel/telegram
    linkText: 机器人
  - title: 五种语言
    details: 面板和每个客户的订阅页面支持英语、波斯语、中文、俄语和土耳其语；机器人支持英语和波斯语。
---

## W-UI 是什么 {#what-w-ui-is}

W-UI 是免费开源的控制面板，用于在您自己的 Linux 服务器上运营 VPN 服务。一条命令安装，浏览器打开，从那里创建隧道和客户、设定每个客户的流量和天数、给每人一个链接。客户用手机或电脑上的应用，或系统内置的 VPN 连接。客户流量或时间用完时，服务器自行停止承载其流量。

每页都会遇到的几个词：

| 术语 | 含义 |
|---|---|
| **服务器** | 从主机公司租用、带公网 IP 的 Linux 机器（VPS）。W-UI 运行其上。 |
| **隧道**（面板中称**接口**） | 客户设备与您服务器间的加密连接，一种协议（如 WireGuard 或 OpenVPN）、一个端口。 |
| **端口** | 服务器上带编号的门。每条隧道监听自己的端口，服务器防火墙须放行。 |
| **客户**（Client） | 您向其售卖访问的人。各有流量额度、到期日、设备数和每设备一个文件。 |
| **订阅链接** | 每客户一个私有地址。浏览器打开显示用量；添加到应用导入全部配置。 |
| **代理商** | 您允许在您设定限制内从您面板销售的人。 |
| **节点** | 本面板管理的另一台服务器。 |

## 为什么又一个面板？ {#why-another-panel}

::: tip W-UI 有何不同
多数面板每一两秒读一次字节计数器，数字超过配额就切断客户。两次读数之间客户仍全速下载：100 Mbit 线路超配额约 **25 MB**，千兆线路约 **250 MB**。

W-UI 把限制作为 `nftables` 配额对象交给 Linux 内核。无论线速，超出量是**一个数据包**。见[限制如何执行](/zh/reference/how-it-works)。
:::

用过 3x-ui、Pasarguard 或 Marzban 的话，布局会很熟悉：接口、客户、主机、出站、路由、设置标签页，以及服务器上编号 0 到 28 的 `w-ui` 菜单。区别在底层：内核中的 VPN 隧道，旁边是运行在各自引擎上的[代理协议](/zh/panel/proxies)。W-UI 仍可把 3x-ui 或 Pasarguard 面板作节点管理，从而一个客户两者都能卖。见[从其他面板迁移](/zh/help/migration)。

## 您需要什么 {#what-you-need}

- 运行 Ubuntu 22.04、24.04 或 26.04，Debian 12 或 13，AlmaLinux 9，Rocky Linux 9 或 Fedora 41 的服务器，x86-64（amd64）或 arm64。
- SSH 上的 root 访问。
- 可选域名。没有时安装程序为服务器 IP 取证书。

## 一条命令安装 {#install-with-one-command}

以 root 经 SSH 连接服务器并运行：

```bash
bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh)
```

安装程序问手动还是自动安装。自动安装问三个问题（数据库、域名、证书），其余自行完成：每种协议的软件包、内核转发、内核支持配额的检查、无 root 的服务账户、systemd 单元、证书和 `w-ui` 命令。最后打印面板地址、用户名和密码。

::: info 下一步
1. [安装](/zh/guide/install)解释每个问题和选项。
2. [安装之后](/zh/guide/after-install)和[首次登录](/zh/guide/first-login)带您进面板。
3. [第一个隧道，第一个客户](/zh/guide/first-steps)带您建立可用连接。
4. 出问题时[故障排除](/zh/help/troubleshooting)从您看到的现象开始。
:::
