---
description: "W-UI 按协议使用哪些端口、面板和安装程序替您开放哪些，以及只开放这些的 ufw、nftables 和云防火墙现成规则。"
---

# 端口与防火墙 {#ports-and-firewall}

本页列出 W-UI 及其隧道使用的每个端口，说明面板和安装程序自行开放什么，并给出 ufw、nftables 和云服务商防火墙的现成规则。规则很简单：只开您用的。

**端口**是服务器上带编号的门；各服务经 TCP 或 UDP 监听自己的号。**防火墙**决定外人能敲哪些门。隧道端口关闭时客户应用超时且无错误提示，因此“什么都连不上”时先查它。

## 端口 {#ports}

| 端口 | 协议 | 用途 |
|------|----------|---------|
| `22` | TCP | SSH。保持开放，否则把自己锁在外面。 |
| *panel port* | TCP | 面板。安装时随机；`w-ui settings` 在 `port:` 行打印。 |
| `80` | TCP | ACME (Let's Encrypt) 验证，签发及每次续期。 |
| *subscription port* | TCP | 仅当订阅服务有独立监听器（`w-ui settings` 中 `subPort:`）。 |
| *per interface* | UDP | 每个 WireGuard 或 AmneziaWG 接口的监听端口。 |
| `443`，或所选 | TCP 或 UDP | OpenVPN，按接口。 |
| `443`，或所选 | TCP 和 UDP | OpenConnect：TCP 上 TLS，同号 UDP 上 DTLS。 |
| `500`, `4500` | UDP | IKEv2 及 L2TP 下的 IPsec。 |
| `1701` | UDP | IPsec 内的 L2TP。 |
| ESP（IP 协议 50） | | 不在 NAT 后的客户端的 IPsec。NAT 后走 UDP 4500 内。 |
| `1723` | TCP | PPTP 控制连接。 |
| GRE（IP 协议 47） | | PPTP 数据。没有它 PPTP 客户端连上后传不了东西。 |
| *veil port* | UDP | WireGuard 隧道的 veil 传输。面板开放。 |
| *anchor / mirror port* | TCP | WireGuard 隧道的 anchor 或 mirror 传输（443 最像 Web 服务器）。面板开放。 |
| 您 Web 服务器上的 `443` | TCP | drift、relay、mold 和 bare 经您的 Web 服务器或 CDN 到网关。网关自身端口监听 127.0.0.1 且保持关闭，除非前端在另一台机器。 |
| `443`，或所选 | TCP | Xray、AnyTLS 或 ShadowTLS 入站。 mKCP 用 UDP。 |
| `443`，或所选 | UDP | Hysteria2、TUIC 或 MASQUE 入站。 |
| `10085`, `18639` | TCP | xray 和 sing-box 控制端口，仅 127.0.0.1。什么都不用开。 |
| *own port* | 随协议 | 另给端口的 L2TP、PPTP 或 IKEv2 隧道。标准端口仍需要；见[接口](/zh/panel/interfaces#ports-of-their-own-l2tp-pptp-and-ikev2)。 |

查看服务器实际监听：

```bash
ss -tulpn
```

## 替您开放什么 {#what-is-opened-for-you}

- **面板。** ufw 或 firewalld 启用时面板自行放行其隧道端口，含 GRE 和 ESP：`wui-firewall.service` 开新隧道所需、关它为已删隧道开的，绝不关您的规则。[代理入站](/zh/panel/proxies)的端口同样放行。它还放行每条 VPN 隧道的客户：他们发往互联网的流量（ufw 默认丢弃），以及对隧道地址上面板 DNS 的查询。
- **安装程序。** 在已启用的防火墙里开面板端口、订阅端口和（续期经它时）端口 80。绑定 127.0.0.1 的面板不开任何端口。
- **您。** SSH 由您保持开放，云服务商处的一切亦然。

## ufw（从菜单） {#ufw-from-the-menu}

`w-ui` → **23. Firewall**：

| 选项 | 作用 |
|---|---|
| **1** Install Firewall | 缺失时装 ufw。尚未启用时放行 SSH、HTTP、HTTPS、面板端口和每个运行中的 WireGuard、AmneziaWG、OpenVPN 端口，再启用。 |
| **2** Port List [numbered] | `ufw status numbered`。 |
| **3** Open Ports | 开列表如 `80,443,2053` 或范围 `400-500`（范围开 TCP 和 UDP）。 |
| **4** Delete Ports from List | 按规则号或端口删。 |
| **5** / **6** Enable / Disable Firewall | `ufw enable` / `ufw disable`。 |
| **7** Firewall Status | `ufw status verbose`。 |

## ufw（手动） {#ufw-by-hand}

开放您运行协议对应的行（把 `41234` 换成面板端口，`51820` 换成各 WireGuard 端口）：

```bash
ufw allow 22/tcp
ufw allow 41234/tcp          # the panel port
ufw allow 80/tcp             # certificate renewal
ufw allow 51820/udp          # each WireGuard interface
ufw allow 443/tcp            # OpenVPN over TCP, or OpenConnect
ufw allow 443/udp            # OpenConnect's DTLS
ufw allow 500,4500/udp       # IKEv2 and L2TP/IPsec
ufw allow 1701/udp           # L2TP
ufw allow proto esp from any # IPsec without NAT
ufw allow 1723/tcp           # PPTP
ufw allow proto gre from any # PPTP's data
ufw route allow from 10.66.0.0/16             # each VPN tunnel's subnet: its internet
ufw allow from 10.66.0.0/16 to any port 53    # and its DNS
ufw --force enable
ufw status verbose
```

::: warning
启用默认拒绝策略前先放行 SSH，关闭第一个会话前用第二个 SSH 会话测试，以免把自己锁在外面。
:::

## nftables {#nftables}

```nft [/etc/nftables.conf]
table inet filter {
  chain input {
    type filter hook input priority 0; policy drop;
    ct state established,related accept
    iif lo accept
    tcp dport { 22, 80, 443, 1723, 41234 } accept
    udp dport { 443, 500, 1701, 4500, 51820 } accept
    meta l4proto { esp, gre } accept
    icmp type echo-request accept
  }
}
```

加载并检查：

```bash
nft -c -f /etc/nftables.conf   # syntax check only
nft -f /etc/nftables.conf
systemctl enable nftables
```

面板在您旁边保有自己的表（`inet wui`、`inet wui_policy`），从不碰 `filter`。

## 云防火墙 {#cloud-firewalls}

Hetzner、DigitalOcean、AWS 等在包到达服务器*之前*过滤。在那里开相同端口，服务商列出时加 GRE 和 ESP。安装程序代办不了并会说明。

## 从外部检查端口 {#checking-a-port-from-outside}

在另一台机器：

```bash
nc -vz 203.0.113.9 41234      # TCP: "succeeded" means open
nc -vzu 203.0.113.9 51820     # UDP: no answer is normal; a "refused" means closed
```

UDP 隧道的真正测试是客户端连接且面板中握手时间更新。

## 相关 {#related}

- [安全](/zh/operations/security)
- [反向代理](/zh/operations/reverse-proxy)
