---
description: "各类隧道在每个平台上客户需要哪个应用（从 WireGuard 到 IKEv2 及代理应用），以及如何把配置导入。"
---

# 客户端应用 {#client-apps}

本页说明客户针对各类隧道在各平台装哪个应用，以及如何载入您给的东西：二维码、文件或订阅链接。**二维码**是应用用手机摄像头扫描的方形条码；**订阅链接**是携带客户全部配置并保持最新的一个地址。客户订阅页面还有手机、电脑、路由器和调制解调器的分步设置指南，从两个列表中选：设备，再选它能建立的连接。本页是总览。

## W-UI 应用 {#the-w-ui-app} {#the-w-ui-app}

W-UI 有自己的 **Android** 和 **Windows** 应用。客户添加一次订阅链接（粘贴或扫二维码），其每台服务器和协议随之到达并保持最新：用量、到期和新服务器自行刷新。

| 平台 | 下载 | 要求 |
|----------|----------|-------|
| Android | [`W-UI-x.y.z-arm64.apk`](https://github.com/AbolfazlTafakori/w-ui-app/releases/latest)（多数手机），旧 32 位手机用 `armv7`，不确定用 `universal` | Android 8.0 或更高 |
| Windows | [`W-UI-x.y.z-windows-setup.exe`](https://github.com/AbolfazlTafakori/w-ui-app/releases/latest) | Windows 10 或 11 64 位；安装 VPN 服务时需一次管理员权限 |

它支持：

| | Android | Windows |
|---|---|---|
| WireGuard, AmneziaWG | ✓ | ✓ |
| OpenVPN | ✓ | ✓ |
| 隐蔽传输（veil、drift、relay、anchor、bare、mold、mirror） | ✓ | ✓ |
| IKEv2, L2TP/IPsec | ✓ | ✓ 用户名和密码，或 L2TP 预共享密钥（Windows 自带 VPN） |
| PPTP | — | ✓（Windows 自带 VPN） |
| OpenConnect | ✓ | — |

两者也可不用订阅导入单个 WireGuard、AmneziaWG 或 OpenVPN 文件。两者都有：kill switch、分流（Android 按应用；Windows 按目标，含一键伊朗地址列表）、每台服务器真实延迟测试、PIN 应用锁（Android 另支持指纹）、英语和波斯语。各应用从 **设置 → 应用更新** 自更新，安装前对照发布版 `SHA256SUMS` 检查下载。发布来源：[w-ui-app](https://github.com/AbolfazlTafakori/w-ui-app)。

隐蔽传输只经 W-UI 应用到达客户：下面其他应用承载原版隧道。

## WireGuard {#wireguard}

| 平台 | 应用 | 导入 |
|----------|-----|--------|
| Android | [WireGuard](https://play.google.com/store/apps/details?id=com.wireguard.android) | **+** → *Scan from QR code*，或 *Import from file* 选 `.conf` |
| iOS | [WireGuard](https://apps.apple.com/app/wireguard/id1441195209) | **+** → *Create from QR code*，或 *Create from file or archive* |
| Windows | [WireGuard for Windows](https://www.wireguard.com/install/) | *Import tunnel(s) from file*，或 *Add empty tunnel* 后粘贴文本 |
| macOS | App Store 的 WireGuard | *Import tunnel(s) from file* |
| Linux | `wireguard-tools` | `wg-quick up ./customer.conf` |

文件、可复制文本和二维码携带相同内容：客户私钥、地址，以及您接口的公钥和端点。**每设备发一份**，因为每个设备有自己的密钥。

## AmneziaWG {#amneziawg}

*amnezia* 模式的 WireGuard 接口需要 AmneziaWG 应用而非原版 WireGuard。混淆参数在文件中，原版应用看不懂。

| 平台 | 应用 |
|----------|-----|
| Android | [AmneziaWG](https://play.google.com/store/apps/details?id=org.amnezia.awg) |
| iOS | [AmneziaWG](https://apps.apple.com/app/amneziawg/id6478942365) |
| Windows / macOS / Linux | [AmneziaVPN](https://amnezia.org/) 导入 `.conf`，或 `amneziawg-tools` |

导入同 WireGuard：二维码、文件或粘贴文本。每个 AmneziaWG 文件在客户页面和面板中还作为 **AmneziaVPN key** 提供，即 AmneziaVPN 应用可导入的链接或二维码。

## OpenVPN {#openvpn}

| 平台 | 应用 |
|----------|-----|
| Android / iOS | OpenVPN Connect |
| Windows / macOS | OpenVPN Connect，或 OpenVPN GUI / Tunnelblick |
| Linux | `openvpn --config customer.ovpn` |

手机上客户从订阅页面用设备旁 ⤓ 下载文件。到手是 `device-1.ovpn` 而非 `.txt`，直接在 OpenVPN Connect 打开。

面板生成的 `.ovpn` 是完整的：CA、`tls-crypt` 密钥和服务器地址都在内，一点即导入。设备的**用户名和密码**也在内，连接不提示。太旧读不了该部分的客户端（OpenVPN 2.5 之前）会询问，输入同一对即可。无需为每个客户装证书。

## OpenConnect {#openconnect}

OpenConnect 即 Cisco Secure Client（AnyConnect）和 `openconnect` 客户端拨号目标：TLS 内的 VPN，默认 443，能通时走 UDP 上 DTLS。

| 平台 | 应用 |
|----------|-----|
| Windows / macOS / iPhone / Android / ChromeOS | Cisco Secure Client |
| Linux | NetworkManager 的 OpenConnect 插件，或 `openconnect` |
| 路由器 | OpenWrt 的 OpenConnect 包 |

客户输入服务器地址和登录信息。订阅页面上登录信息打码；复制按钮按下时才取值。

## IKEv2 {#ikev2}

IKEv2 是 Android 12 及以上、iPhone、Mac 和 Windows 内置的 VPN，无需应用。隧道提供 Android 四种登录类型：用户名和密码、预共享密钥、证书和 EAP 中的证书。

订阅页面给每个设备步骤、服务器证书，证书类型另给设备自己的 `.p12`。标准 UDP 500 和 4500 被封时，若给隧道自定端口，strongSwan 应用、Linux 和路由器可用；内置客户端无法设其他端口。

## L2TP/IPsec {#l2tp-ipsec}

L2TP/IPsec 内置于 Windows、macOS、iPhone 和许多路由器。客户输入服务器地址、用户名和密码及隧道预共享密钥。三者在订阅页面打码，用按钮复制，按下时才取值并记日志。

## PPTP {#pptp}

PPTP 用于别无选择的路由器和调制解调器。需要 MS-CHAPv2 加 128 位 MPPE，拒绝不加密设备。按今天标准它很弱，面板在提供处都会说明；仅给用不了更好方案的设备。

## 代理应用与订阅 {#proxy-apps-and-subscriptions}

v2rayNG、v2rayN、Hiddify、NekoBox、Streisand 等直接用**订阅链接**。在应用中添加为订阅，它读取面板给出的链接列表：本面板及 3x-ui、Pasarguard 节点的 Xray 入站，Hysteria2、TUIC 和 AnyTLS 入站，以及每个 WireGuard 文件的 `wireguard://` 链接。ShadowTLS 和 MASQUE 文件没有链接形式：从订阅页面取。见[链接与应用](/zh/panel/proxies#links-and-apps)。没有链接形式的文件（如 OpenVPN 配置）留在订阅页面。

## 订阅链接 {#subscription-links}

浏览器打开订阅链接是含每设备每主机配置、下载和二维码的页面（[订阅页面](/zh/panel/subscription)）。接受订阅链接的应用按 设置 → 订阅 中间隔重拉，因此之后的改动无需新文件即可到达。

## 客户说“连不上”时 {#when-a-customer-says-it-does-not-connect}

见[故障排除 → 客户连不上](/zh/help/troubleshooting#a-customer-cannot-connect)。
