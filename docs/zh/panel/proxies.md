---
description: "代理协议：xray 上的 VLESS、VMess、Trojan 和 Shadowsocks，sing-box 上的 Hysteria2、TUIC、AnyTLS 和 ShadowTLS，以及 MASQUE。每个字段、链接、服务和限制。"
---

# 代理协议 {#proxy-protocols}

除[接口](/zh/panel/interfaces)中的 VPN 隧道外，面板还提供代理入站。代理入站在同一个 **接口** 页面上用 **添加接口** 创建，客户以同样方式放到它上面，也计入同一份流量额度。

| **协议** 中的菜单项 | 类型 | 服务器上的程序 |
| --- | --- | --- |
| **Xray** | VLESS、VMess、Trojan、Shadowsocks | xray |
| **Sing-box** | Hysteria2、TUIC、AnyTLS、ShadowTLS | sing-box |
| **Sing-box** | MASQUE（列在该系列下，但由 W-UI 自己的引擎提供） | 无 |

3x-ui 或 Pasarguard 节点上的入站是另一回事：见[节点](/zh/panel/nodes)。

## 如何选择 {#which-to-choose}

| 选择 | 端口 | 适用场景 | 客户需要什么 |
| --- | --- | --- | --- |
| VLESS + Reality | TCP | 受过滤网络上的首选。无需域名和证书。 | v2rayNG、v2rayN、Hiddify、NekoBox、Streisand 及其他 xray 应用 |
| 经 WebSocket、gRPC、HTTPUpgrade 或 XHTTP 的 VLESS、VMess 或 Trojan | TCP | 流量必须经过 CDN 或反向代理。需要域名和证书。 | 同上应用 |
| Shadowsocks | TCP（及 UDP） | 只会 Shadowsocks 2022 的简单应用或路由器。 | 支持 Shadowsocks 2022 的应用 |
| Hysteria2 | UDP | 丢包多或慢的长链路。UDP 能通时速度快。 | Hysteria2 应用 |
| TUIC | UDP | 类似 Hysteria2 的较轻量 QUIC 代理。 | TUIC v5 应用 |
| AnyTLS | TCP | 带 TLS 的 TCP，用填充塑造数据包大小。 | AnyTLS 应用 |
| ShadowTLS | TCP | 线路上的握手必须是某个真实知名网站的握手。 | 基于 sing-box 的应用 |
| MASQUE | UDP | 看起来像 HTTP/3 的完整 IP 隧道。 | MASQUE (CONNECT-IP) 客户端；见[链接与应用](#links-and-apps) |

有些网络封锁或限速 UDP 协议。请提供一个 TCP 和一个 UDP 协议，让客户用能连上的那个。

## 创建 VLESS Reality 入站 {#create-a-vless-reality-inbound}

1. 打开 **接口** 并按 **添加接口**。
2. **协议** 选 **Xray**。**协议类型** 保持 VLESS，**传输** 保持 TCP。
3. 填 **备注**（入站名称，默认 `xray0`）和 **端点**：客户拨号的域名或 IP。
4. **端口** 保持 443，或选另一个空闲端口。**安全** 标签保持 **Reality**。
5. **Reality 站点** 保持 `www.speedtest.net`，或填一个支持 TLS 1.3 且客户可访问的站点。
6. 保存。面板生成密钥对和 short id。
7. 若启用了 `ufw` 或 firewalld，面板会自行在其中开放端口。服务商防火墙里请自己开放：TCP 443。
8. 在此入站上添加客户（见[客户](/zh/panel/clients)），把链接或订阅页发给他。

## 创建 Hysteria2 入站 {#create-a-hysteria2-inbound}

1. 打开 **接口** 并按 **添加接口**。
2. **协议** 选 **Sing-box**，然后 **变体** 选 Hysteria2。
3. 填 **接口**（名称）和 **端点**。端口保持 443（UDP）。
4. **安全** 标签上，**证书** 保持 **自签名（已生成）**。链接会让应用不验证证书。若要验证，请使用自己的证书。
5. 可选：若普通 QUIC 被过滤，把 **混淆** 设为 **Salamander**。密码留空，面板会生成。
6. 保存。若启用了 `ufw` 或 firewalld，面板会在其中开放端口；服务商防火墙里请自己开放 UDP 443。
7. 在此入站上添加客户并把订阅页发给他。

## 每个代理入站的共同点 {#what-every-proxy-inbound-shares}

- **服务器**：本服务器或某个 W-UI 节点。之后无法更改。
- 名称和 **端点** 必填。类型创建后无法更改。
- **端口** 1-65535，默认 443。若另一隧道已占用，表单会建议下一个号。面板按入站实际使用的网络检查端口：Xray、AnyTLS 和 ShadowTLS 为 TCP；Hysteria2、TUIC、MASQUE、mKCP 以及唯一 ALPN 为 `h3` 的 XHTTP 为 UDP；Shadowsocks 两者都查。因此一个 TCP 入站和一个 UDP 入站可以共用一个端口号，例如 443 上的 VLESS 和 Hysteria2。
- **启用了 `ufw` 或 firewalld 时，面板会在其中开放入站端口**，入站删除后再关闭，与其他隧道一样。**地址** 为本机回环（如 `127.0.0.1`）的 Xray 入站保持关闭：它位于本机的 Web 服务器之后。服务商的防火墙始终由您自己开放。
- 密钥、密码和自签名证书由面板生成，编辑入站时保留。

### 额度与有效期 {#allowance-and-lifetime}

| 字段 | 默认值 | 含义 |
| --- | --- | --- |
| **总流量**（GB） | 空（不限） | 该入站传输总量的上限。达到上限时入站被下线，直到计数器重置或您提高上限。 |
| **流量重置** | 从不 | 从不、每小时、每天、每周或每月，从创建或上次重置起算。 |
| **到期** | 空（从不） | 这一天之后入站停止。 |
| **重置时保留设备用量** | 关 | 重置时不把各设备的数字清零。 |

## Xray 入站 {#xray-inbounds}

表单有 **基础**、**传输**、**安全**、**嗅探**、**路由** 和 **高级** 标签页。Shadowsocks 没有安全标签页。

### 基础 {#basics}

| 字段 | 默认值 | 含义与限制 |
| --- | --- | --- |
| **地址** | 空 | xray 监听的单个 IP。留空监听全部。必须是 IP 地址。 |
| **协议类型** | VLESS | VLESS（现代默认）、VMess（旧客户端）、Trojan（看起来像 HTTPS；选它会把安全设为 TLS，可再改回 Reality）或 Shadowsocks。 |
| **传输** | TCP | 见[传输](#transport)。Shadowsocks 不提供。 |
| Shadowsocks cipher | `2022-blake3-aes-128-gcm` | 或 `2022-blake3-aes-256-gcm`。已有设备后不要更改：它们的密钥长度是旧的。 |
| Shadowsocks **网络** | TCP + UDP | TCP + UDP、TCP 或 UDP。 |
| **拒绝重放的 nonce** | 关 | Shadowsocks：丢弃 IV 曾出现过的连接。 |
| **VLESS 加密（抗量子）** | 关 | 仅 VLESS。在 VLESS 内部的抗量子层，替代 TLS 或 Reality。面板生成密钥；应用必须支持。 |
| **禁用 XTLS 流控** | 关 | 带 TLS 或 Reality 的 TCP 上 VLESS 使用流控 `xtls-rprx-vision`。应用不支持时关闭它。 |

**回落**（TCP 上的 VLESS 或 Trojan）：不是客户的访问者或探测者被交给 Web 服务器，使端口可与真实网站共用。规则自上而下匹配。每行有 **SNI**、**ALPN**（`h2`、`http/1.1` 或 `h3`）、**路径**、**目标**（端口、主机加端口，或套接字路径）和 **xver**（0、1 或 2）。没有目标的行会被丢弃。

**订阅**（链接如何生成）：

| 字段 | 默认值 | 含义 |
| --- | --- | --- |
| **分享地址策略** | 节点地址 | 链接携带哪个地址：端点主机、**入站监听地址**（即上面的地址）或 **自定义**。监听或自定义地址为空时回落到端点主机。 |
| **自定义分享地址** | 空 | 仅主机：不带协议头、端口或路径。选自定义时必填。 |
| **订阅排序** | 0 | 小者在订阅中靠前。不能为负。 |
| **从订阅中排除** | 关 | 订阅中不包含此入站。已发出的链接仍可用。 |

[额度与有效期](#allowance-and-lifetime)字段也在本标签页。

### 传输 {#transport}

| 传输 | 是什么 | 字段 |
| --- | --- | --- |
| TCP | 原样；搭配 Reality 或回落。 | **HTTP 伪装** 及 **伪装主机** 和 **伪装路径**（逗号分隔；空路径为 `/`）。 |
| WebSocket | 可过 CDN 或反向代理。 | **路径**、**主机**、**额外请求头**（每行一个 `Header: value`）、**心跳（秒）**（0 表示不发送）。 |
| gRPC | 多路复用 HTTP/2。 | **服务名称**、**多路模式**、**Authority**。 |
| HTTPUpgrade | 较轻量的类 WebSocket 载体。 | **路径**、**主机**、**额外请求头**。 |
| XHTTP | 基于 HTTP。 | **路径**、**主机**、**XHTTP 模式**（`auto`、`packet-up`、`stream-up`、`stream-one`）、**XHTTP extra**（在高级标签页）。 |
| mKCP | UDP；以带宽换更低延迟。 | **伪装 (mKCP)**（`none`、`srtp`、`utp`、`wechat-video`、`dtls`、`wireguard`）、**Seed（密钥）**、**MTU**、**TTI（毫秒）**、**上行（MB/s）**、**下行（MB/s）**、**拥塞控制**。数字留空沿用 xray 默认值。 |

**接受 PROXY protocol**（TCP、WebSocket、HTTPUpgrade）：从 CDN 或负载均衡器添加的头中读取客户真实地址。仅在发送该头的设备后面开启。

**套接字选项**在开启 **调整监听套接字** 前不生效。每个空值都是 xray 默认。仅在有明确理由时修改。

| 选项 | 取值 |
| --- | --- |
| **接受 PROXY protocol**、**TCP Fast Open**、**多路径 TCP**、**仅 IPv6** | 开或关 |
| **透明代理** | `off`, `redirect`, `tproxy` |
| **域名策略** | `AsIs`, `UseIP`, `UseIPv4`, `UseIPv6`, `UseIPv6v4`, `UseIPv4v6`, `ForceIP`, `ForceIPv4`, `ForceIPv6`, `ForceIPv6v4`, `ForceIPv4v6` |
| **拥塞算法** | `bbr`, `cubic`, `reno` |
| **SO_MARK**、**绑定网卡**、**拨号代理** | 标记号、网络设备、出站标签 |
| **保活空闲（秒）**、**保活间隔（秒）**、**用户超时（毫秒）**、**TCP 最大段** | 数字 |

Shadowsocks 只适用套接字选项。

### 安全 {#security}

**安全** 为 **Reality**、**TLS** 或 **None**。Reality 用于 VLESS 和 Trojan，工作于 TCP、gRPC 和 XHTTP；换用其他传输时表单切到 TLS。**指纹**（TLS 和 Reality）是应用模仿的浏览器：`chrome`（默认）、`firefox`、`safari`、`ios`、`android`、`edge`、`360`、`qq`、`random`、`randomized`。

#### Reality {#reality}

| 字段 | 默认值 | 含义 |
| --- | --- | --- |
| **Reality 站点** | `www.speedtest.net` | 借用其握手的站点。可用逗号列多个名称；第一个是目标（端口 443）和链接中的名称。至少一个。 |
| **SpiderX 路径** | 空 | 应用在该站点上爬取的路径。 |
| **PROXY 版本** | 0 | 向目标发送 PROXY 头：0（关）、1 或 2。 |
| **最低客户端版本** / **最高客户端版本** | 空 | 拒绝超出此范围的 xray 客户端。 |
| **最大时间差（毫秒）** | 0 | 允许的时钟差；0 为 xray 默认。 |
| **握手日志** | 关 | 调试时记录握手。 |
| **后量子（ML-DSA-65）** | 关 | 服务器另用 ML-DSA-65 密钥对握手签名，以防未来的量子计算机。面板生成密钥对，链接以 `pqv` 携带公钥，应用须足够新。关闭会丢弃该密钥对。站点的证书链须长于约 3500 字节，如 `dl.google.com`；表单会用它替换默认站点。 |

#### TLS {#tls}

::: tip 面板的证书
**使用面板的证书**（默认开启）用面板自身的证书提供该入站，并随其续期更新。证书必须在有效期内且签发给 **服务器名称 (SNI)**；没有时入站不会保存，消息会指出需要哪个名称。

[节点](/zh/panel/nodes)上的入站不能使用它，因为私钥将不得不离开本服务器：请为其单独提供证书。
:::

| 字段 | 默认值 | 含义与限制 |
| --- | --- | --- |
| **服务器名称 (SNI)** | 空 | 证书签发的名称，也是链接请求的名称。留空则使用传输的 **Host**，没有则使用端点主机。 |
| **证书来源** | 粘贴 PEM | **粘贴 PEM**（**证书（PEM）**、**私钥（PEM）**）或 **服务器上的文件路径**（**证书文件**、**私钥文件**）。 |
| **OCSP stapling（秒）** | 0（关） | 装订 OCSP 的刷新间隔。 |
| **构建证书链** | 关 | xray 组装完整链。 |
| **ALPN** | 空 | `h2`、`http/1.1`、`h3`。 |
| **最低 TLS 版本** / **最高 TLS 版本** | 空 | `1.0`、`1.1`、`1.2`、`1.3`。 |
| **拒绝未知 SNI** | 关 | 拒绝针对其他名称的握手。 |
| **加密套件** | 空 | 冒号分隔，仅 TLS 1.2。 |
| **ECH（加密的 Client Hello）** | 关 | 隐藏真实服务器名称。此时 **公开（掩护）名称** 必填。仅 TLS；面板生成密钥。 |

### 嗅探 {#sniffing}

**嗅探**（默认关）读取真实目标。路由中的域名规则和 BitTorrent 屏蔽需要它。**探测** 选 `http`、`tls`、`quic` 和 `fakedns`（前三个已预选）。**仅元数据** 不读载荷，**仅用于路由** 按嗅探到的名称路由但保留原地址，**排除的域名** 和 **排除的 IP**（逗号分隔）不作处理。

### 路由 {#routing}

| 选项 | 效果 |
| --- | --- |
| **关闭 — 全部直接发出** | 无规则。 |
| **面板全局（推荐）** | 表单默认项。遵循[出站](/zh/panel/outbounds)和[路由](/zh/panel/routing)页面。 |
| **此入站专用** | 下面编辑器中设置的规则、出站和 DNS。 |

xray 上的面板全局路由有限制：OpenVPN 和 Hysteria 出站及其规则被略去；针对 TCP、UDP 以外网络的规则被略去；分流隧道和面板自己的 DNS 解析器不应用。被略去的项写入面板日志。

自定义编辑器包含：

- **域名策略**：`AsIs`（默认）、`IPIfNonMatch` 或 `IPOnDemand`。
- **规则**，自上而下应用：**发送到**（某出站、**直连** 或 **Block**）、**网络**（任意、`tcp`、`udp`、`tcp,udp`）、**域名**、**IP**、**源 IP**、**端口**、**源端口**、**协议**（`http`、`tls`、`quic`、`bittorrent`；需要嗅探）。
- **出站**：唯一的 **标签**（不能是 `api`、`direct` 或 `block`）、协议（`freedom`、`blackhole`、`dns`、`vless`、`vmess`、`trojan`、`shadowsocks`、`socks`、`http`、`wireguard`、`loopback`）以及两个 xray 原生 JSON 框：**设置（JSON）** 和 **传输设置（JSON）**。
- **DNS**：**服务器**、**查询策略**（默认、`UseIP`、`UseIPv4`、`UseIPv6`）和 **静态主机**，每行一个 `name address`。

**地理数据**（除非路由关闭否则显示）为 `geoip:` 和 `geosite:` 规则提供 `geoip.dat` 和 `geosite.dat`，位于 `/usr/local/share/wui-xray`。

- **手动 — 由我放置文件**（默认）：自己把两个文件复制到那里。若规则需要缺失的文件，改动不生效，xray 保持之前的配置，错误会指出缺哪个文件。面板默认屏蔽的 `geoip:private` 不需要文件。
- **自动 — 替我下载**：缺失或超过 7 天的文件在 xray 启动或重启时下载。**下载来源（可选）** 是 `http` 或 `https` 的基础 URL；留空使用 GitHub 上 `Loyalsoldier/v2ray-rules-dat` 的最新发布。单次下载限时 2 分钟、限 100 MiB。

### 高级 {#advanced}

- **原始覆盖**：**协议 settings 覆盖**、**Stream settings 覆盖** 和 **Sniffing 覆盖**。每项是合并到生成入站上的 JSON 对象；键重叠时以您的为准。面板不检查内容，错误的值可能使所有 Xray 入站的 xray 停止。
- **XHTTP extra**：合并进 XHTTP 设置的 JSON 对象。
- **端口分配**：**单端口（默认）**、`always`（同上，显式写出）或 `random`（监听一段不断变化的端口）。**刷新（分钟）** 默认 5，**端口数量** 默认 3；两者不能为负。防火墙须放行所用端口。
- **外部代理**：为转发到本入站的 CDN 边缘、反向代理或隧道生成额外链接。每个前端有 **地址**（必填）、**端口**（留空为入站端口）、**安全**（**安全：与入站相同**、`none` 或 `tls`）、**备注**、**SNI**、**指纹** 和 **ALPN**。入站自身的链接保留。

## Sing-box 入站 {#sing-box-inbounds}

表单有 **基础**、**安全** 和 **高级** 标签页。ShadowTLS 没有高级标签页。

### Hysteria2、TUIC 和 AnyTLS 的 TLS {#tls-of-hysteria2-tuic-and-anytls}

| 字段 | 默认值 | 含义 |
| --- | --- | --- |
| **服务器名称 (SNI)** | 空 | 证书和链接中的名称。留空用端点主机。之后修改不会重新生成自签名证书。 |
| **证书** | 自签名（已生成） | 或 **服务器上的文件**（**证书路径**、**密钥路径**）或 **粘贴 PEM**（**证书 (PEM)**、**私钥 (PEM)**）。仅用文件时链接才要求应用验证证书。 |
| **ALPN**（高级 TLS） | Hysteria2 和 TUIC 为 `h3`，AnyTLS 无 | 逗号或空格分隔。 |
| **最低 TLS 版本** / **最高 TLS 版本** | 默认 | `1.0` 到 `1.3`。 |
| **密码套件** | 空 | 仅 TLS 1.2。 |

### Hysteria2 {#hysteria2}

| 字段 | 默认值 | 含义 |
| --- | --- | --- |
| **混淆** | None | **Salamander** 用共享密码打乱 QUIC 数据包。**Gecko** 还塑造数据包大小。链接会写明所用的那一种；Gecko 需要应用支持。 |
| **混淆密码** | 自动生成 | 入站上所有设备共享。 |
| **最小包大小** / **最大包大小** | 512 / 1200 | 仅 Gecko。最小值不得超过最大值。 |
| **伪装** | None (a plain 404) | 浏览器看到的内容：**反向代理一个站点**（**站点 URL**，必填）、**提供一个目录**（**目录**，必填）或 **固定响应**（**状态码** 100-599、**响应正文**、`Name: value` 行形式的 **响应头**）。 |
| **忽略客户端带宽** | 关 | 服务器使用自己的拥塞控制 (BBR)。下面两项限制则不下发。 |
| **上传 (Mbps)** / **下载 (Mbps)** | 0 | 服务器视角下每个客户端的带宽；0 交给应用决定。 |
| **BBR 配置** | 默认 | `conservative`、`standard` 或 `aggressive`。 |

### TUIC {#tuic}

| 字段 | 默认值 | 含义 |
| --- | --- | --- |
| **拥塞控制** | 默认 (cubic) | `cubic`、`new_reno` 或 `bbr`；写在链接中。 |
| **UDP 中继模式** | 默认 | `native` 或 `quic`；仅在链接中携带。 |
| **心跳 (秒)** | 0（默认） | 穿越 NAT 的保活。 |
| **认证超时（秒）** | 0（3 秒） | 新连接完成登录可用的时间。链路极慢时调大。 |
| **0-RTT 握手** | 关 | 少一个往返；首批数据可能被攻击者重放。 |

每个设备是一个 UUID 及由其派生的密码。

### AnyTLS {#anytls}

**填充方案**：每行一条塑造数据包大小的规则。留空沿用 sing-box 内置方案。规则由 sing-box 检查，而非面板。

### ShadowTLS {#shadowtls}

ShadowTLS 版本 3 呈现真实网站的握手，内部承载 Shadowsocks 2022 代理。它没有自己的证书。面板生成掩护密码和内层密钥。

| 字段 | 默认值 | 含义 |
| --- | --- | --- |
| **握手站点** / **端口** | `www.microsoft.com` / 443 | 真实 TLS 站点。选一个总是在线且本服务器可访问的。 |
| **通配 SNI** | 关 | `authed` 把已登录客户端自己的服务器名称转发给该站点；`all` 对所有连接都这样做。 |
| **加密方式** | `2022-blake3-aes-128-gcm` | 或 `2022-blake3-aes-256-gcm`、`2022-blake3-chacha20-poly1305`。已有设备后不要更改：密钥将不再匹配。 |
| **放宽严格模式** | 关 | 接受不做严格版本 3 握手的客户端。安全性较低。 |
| **按名称握手** | 无 | 由 **请求名称**、**握手服务器** 和端口（443）组成的行：该名称转发到它自己的站点。没有名称的行被丢弃。 |

## MASQUE {#masque}

MASQUE 是 HTTP/3 内的 IP 隧道 (CONNECT-IP)。选 **Sing-box**，再选 MASQUE。它没有高级标签页。

| 字段 | 默认值 | 含义 |
| --- | --- | --- |
| **子网** | `10.95.0.0/16` | 每设备一个地址；第一个是服务器的。 |
| **出口网卡** | `eth0` | 流量离开所经的服务器网卡。 |
| **服务器名称 (SNI)** | 端点主机 | 同上。 |
| **证书** | 自签名（已生成） | 自签名、文件或 PEM，同上。没有高级 TLS。 |

MTU 为 1280，DNS 为 `1.1.1.1`，除非通过 API 设置。请求路径为 `/connect-ip`，设备用 HTTP Basic 登录：用户名 `acct-…` 及其密码。

## 链接与应用 {#links-and-apps}

| 协议 | 客户得到什么 |
| --- | --- |
| VLESS | 一个 `vless://` 链接 |
| VMess | 一个 `vmess://` 链接 |
| Trojan | 一个 `trojan://` 链接 |
| Shadowsocks | 一个 `ss://` 链接 |
| Hysteria2 | 一个 `hysteria2://` 链接 |
| TUIC | 一个 `tuic://` 链接 |
| AnyTLS | 一个 `anytls://` 链接 |
| ShadowTLS | 一个 `.json` 文件：两个 sing-box 出站，供基于 sing-box 的应用使用 |
| MASQUE | 一个 `.json` 文件，含服务器、端口、路径、用户名、密码、服务器名称、地址、DNS 和 MTU。请像密码一样保管 |

链接在客户的[订阅页面](/zh/panel/subscription)上，能放二维码的附二维码。[主机](/zh/panel/hosts)对它们适用。

::: info 在 3.4.4 及更早版本中
- 面板不会在 `ufw` 或 firewalld 中开放这些端口，其自身证书也到不了 Xray 入站。
- 对有 sing-box 或 MASQUE 设备的客户，二维码和信息窗口会失败，代理应用也收不到 sing-box 链接。
- MASQUE 文件没有密码，W-UI 节点上的代理入站到达时没有设置。请同时更新面板及其节点。
- 代理客户一半以上的流量没有计入，mKCP 入站会让所有人的 xray 停止，编辑过的入站在面板重启前仍用旧设置。
:::

## 计量与限制 {#metering-and-limits}

- 每个引擎按设备统计字节。额度、到期和暂停与其他隧道一样：设备从入站中移除。
- **Xray**：增删设备无需重启。修改、添加或删除入站会重启 xray 并断开所有 Xray 入站的会话。切断设备会在几秒内结束其已打开的连接；同一地址后的其他客户会自动重连。内核无法结束的情况（mKCP，或前面有 CDN 或中继）会重启 xray，最多每十分钟一次。
- **一个坏入站只影响它自己。** 引擎拒绝的入站，或端口被其他程序占用的入站会被略过，并显示为未运行及原因；其他入站照常工作，它每分钟重试一次。更新面板不会断开 xray 或 sing-box 的会话。
- **客户无法访问服务器自身。** 通过代理没有人能访问 `127.0.0.1`、链路本地地址或服务器的本地服务。Sing-box 入站还遵循[路由](/zh/panel/routing)页的屏蔽 IP、屏蔽端口和 BitTorrent 屏蔽；Xray 入站在使用**全面板**路由时遵循它们。
- **Sing-box**：每次改动（包括增删一个设备）都会重启 sing-box，暂时断开所有 sing-box 入站的会话。应用会重连。
- **MASQUE**：增删设备不会断开其他人的会话。修改入站自身的设置只重启该入站。
- **限速**需要隧道设备，因此不会减慢 Xray 或 Sing-box 入站。MASQUE 有隧道设备。
- **在线状态和[共享检测](/zh/panel/sharing)**：Xray 和 MASQUE 报告谁在线及其来源地址。Hysteria2、TUIC、AnyTLS 和 ShadowTLS 只报告字节数，因此其设备不显示为在线，基于地址的限制看不到它们。

## 在服务器上 {#on-the-server}

`install.sh` 安装 xray `v26.3.27`（来自 XTLS 的 GitHub 发布）和 sing-box `1.14.7`（W-UI 用同一源码带 `with_v2ray_api` 自行构建，可按用户统计；官方构建不能）。两者都用 SHA-256 校验。仅支持 amd64 和 arm64。`--no-proxy-cores` 跳过它们；MASQUE 无需额外程序。

| 引擎 | 代理单元（启动者） | 引擎单元 | 文件 |
| --- | --- | --- | --- |
| xray | `wui-xray-agent.service` (`wui-xray-agent.path`) | `wui-xray.service` | `/var/lib/wui/xray/`, `/usr/local/etc/wui-xray/config.json` |
| sing-box | `wui-singbox-agent.service` (`wui-singbox-agent.path`) | `wui-singbox.service` | `/var/lib/wui/singbox/`, `/usr/local/etc/wui-singbox/config.json` |
| MASQUE | `wui-masque.service` (`wui-masque.path`) | 无：代理本身就是服务器 | `/var/lib/wui/masque/` |

面板在上述目录写 `state.json`；代理进程（`wui xray-agent`、`wui singbox-agent`、`wui masque-agent`，以 root 运行）执行它并写 `report.json`。没有入站时什么都不运行。重启 xray 或 sing-box 代理进程时引擎及其会话继续运行；重启 MASQUE 代理进程会断开其会话。引擎的控制端口只监听本机：`127.0.0.1:10085`（xray）和 `127.0.0.1:18639`（sing-box）。

```bash
journalctl -u wui-xray-agent -u wui-xray -n 100
journalctl -u wui-singbox-agent -u wui-singbox -n 100
journalctl -u wui-masque -n 100
```

## 故障排除 {#troubleshooting}

| 现象 | 检查什么 |
| --- | --- |
| 应用超时 | `ufw`、firewalld 和服务商防火墙中的端口，协议要对（TCP 或 UDP）。然后看网络是否封锁 UDP。 |
| 引擎服务无应答 | 上述代理进程的日志。超过 20 秒的报告视为过期。 |
| `xray is not installed; put the xray binary on this server` 或 `sing-box is not installed; put the sing-box binary on this server` | 不带 `--no-proxy-cores` 重新运行安装程序。 |
| 应用提示证书错误 | 自签名证书须由应用接受。要用真实证书，请用文件并把服务器名称设为签发时的名称。 |
| Reality 哪儿都连不上 | Reality 站点须能从服务器访问并支持 TLS 1.3。检查服务器和应用的时钟。 |
| 带 TLS 的 Xray 入站握手失败 | 证书必须在有效期内且签发给 **服务器名称 (SNI)**，见 [TLS](#tls)。 |
| 客户页面上没有配置 | 入站关闭、超过上限或已到期，或引擎从未启动。 |

每条消息的解释见[错误信息](/zh/reference/errors#proxy-protocols)。
