---
description: "从 3x-ui、Pasarguard、Marzban 或 wireguard-ui 转到 W-UI：各概念在这里叫什么、什么自动迁移什么不能，以及各自的分步说明。"
---

# 从其他面板迁移 {#coming-from-another-panel}

本页面向已在运行 3x-ui、Pasarguard、Marzban、wireguard-ui 或另一套 W-UI 的您。把您熟悉的词对应到这里的词，如实说明什么能自动带过来什么不能，并给出各面板步骤。简言之：**3x-ui** 或 **Pasarguard** 面板用户可带着原链接导入；**另一套 W-UI** 的用户用备份或节点移交迁移；**Marzban** 和 **wireguard-ui** 没有导入器，需重新创建客户。

## 词语对照 {#the-words-mapped}

| 3x-ui | Pasarguard, Marzban | wireguard-ui | W-UI |
|---|---|---|---|
| Inbound | Inbound（核心配置） | 服务器唯一的 WireGuard 接口 | **接口**：一种协议、一个端口上的一条隧道 |
| Client (email) | User | Client | **客户**：每设备一个文件 |
| 客户端 id 或密码 | 用户的代理项 | 客户端密钥对 | 设备密钥（WireGuard、AmneziaWG）或用户名密码（其他协议） |
| Total GB、Expiry、IP limit | Data limit、Expire | — | 流量额度、到期日、**用户数**（同时设备数） |
| Subscription URL | Subscription URL | — | 订阅链接，带客户页面 |
| Outbounds、Routing、Balancers | 核心设置 | — | 出站、路由、负载均衡器 |
| Xray 设置 | 核心设置 | 全局设置 | **设置 → 引擎** |
| 编号菜单 | CLI | — | `w-ui` 菜单，0 到 28 |
| Nodes | Nodes | — | 节点：其他 W-UI、3x-ui 或 Pasarguard 面板 |
| Admins | Admins | Users | 所有者、管理员和[代理商](/zh/panel/operators) |

## 有何不同 {#what-is-different}

- **协议。** W-UI 自己运行 VPN 隧道（WireGuard、AmneziaWG、OpenVPN、OpenConnect、IKEv2、L2TP/IPsec、PPTP）并提供[代理协议](/zh/panel/proxies)，含带 REALITY 的 VLESS。也可保留 Xray 面板作为[节点](/zh/panel/nodes)添加。
- **内核执行限制。** 流量限制超出一个包，而非两次读数之间的量。
- **故障即关闭的默认出站。** 全部流量所经跳板宕机时可丢弃流量而非从服务器自身地址泄漏。
- **无域名的 HTTPS**，用服务器 IP 的证书。

## 从 3x-ui {#from-3x-ui}

3x-ui 面板原地不动，成为 W-UI 节点。其用户保留凭据、链接和您已发出的订阅；对他们毫无变化。此后额度、用量和到期由 W-UI 维护，您还能向他们卖 W-UI 隧道。

**支持：** 3x-ui 2.0 及以上。

### 需要 3x-ui 提供什么 {#what-you-need-from-3x-ui}

| 3x-ui 版本 | 给 W-UI 什么 |
|---|---|
| 3.0 之前 | 面板用户名和密码。 |
| 3.0 到 3.2 | API 令牌，外加用户名和密码供出站（3.0 上还供链接）。 |
| 3.3 及以后 | API 令牌，在 3x-ui 面板 **Settings → API tokens** 生成。 |

该登录不能开启两步验证。

### 步骤 {#steps}

1. 在单独服务器上装 W-UI。不要装在 3x-ui 服务器上：[安装](/zh/guide/install)。
2. 在 W-UI 打开 **节点** 按 **添加节点**。
3. **类型**：选 **3x-ui 面板（2.0 及以上）**。
4. **地址**：含秘密路径的 3x-ui 访问 URL，照 3x-ui 打印：`https://IP:port/path`。
5. 填 **访问令牌**，版本需要时填 **用户名** 和 **密码**（见表）。
6. **证书检查**：3x-ui 有真实证书选 **正常验证**。自签名用 **仅接受一个证书** 并在可信网络按 **读取** 取指纹。
7. 保存。二十秒内 3x-ui 入站以隧道形式出现在 W-UI；每 20 秒读取。
8. 节点行上按 **导入用户**。列表显示每个用户的额度、用量、到期和入站；已导入的标 **已是此处的客户**。
9. 勾选要的用户（或全部保留）按 **导入 {n} 个**。

每个用户发生什么：

- 成为 W-UI 客户，在其原有每个入站上各一个文件。
- 额度、用量和到期随之而来。其在 3x-ui 上自身限制清除，3x-ui 绝不按 W-UI 不再维护的数字结束他们。
- 3x-ui 上关闭的用户在 W-UI 也保持关闭。
- 之后在 3x-ui 新建的用户不会自动接管；再按 **导入用户**。

::: warning 一个文件两台设备
某些 3x-ui 版本不报告各地址何时出现。面板会提示 **此 3x-ui 不报告每个地址的出现时间，因此这里一个文件上的两台设备只能靠 3x-ui 自身的 IP 限制拦截，这需要该服务器上运行 fail2ban。**
:::

## 从 Pasarguard {#from-pasarguard}

同 3x-ui：Pasarguard 面板成为节点，用户保留链接。

**支持：** Pasarguard 1.0 及以上，且接有自己的节点。

| Pasarguard 版本 | 给 W-UI 什么 |
|---|---|
| 5.2 之前 | 管理员用户名和密码，不开两步验证。 |
| 5.2 及以后 | API key，在 Pasarguard 面板 **API keys** 下生成。 |

### 步骤 {#steps-1}

1. 在 W-UI：**节点** → **添加节点**。
2. **类型**：**Pasarguard 面板（1.0 及以上）**。
3. **地址**：`https://IP-or-domain:port`。
4. API key，或用户名和密码。
5. 保存，等其内核入站以隧道出现，在行上按 **导入用户** 和 **导入 {n} 个**。

您在 Pasarguard 入站上的每个文件是那边一个用户，位于 W-UI 为该入站维护的分组。

## 从 Marzban {#from-marzban}

没有 Marzban 导入器，Marzban 也不能作节点添加。W-UI 自己运行同样的 Xray 协议（见[代理协议](/zh/panel/proxies)），但用户现有凭据不会带过来。

1. 在服务器上装 W-UI。
2. 创建要卖的隧道：[第一个隧道，第一个客户](/zh/guide/first-steps)。
3. 创建客户。批量用 **客户** → **批量添加**（前缀加数量）；一起设额度和天数。若不希望他们切换前时间就在走，开 **首次连接时开始**。
4. 把新订阅链接发给每个客户。Marzban 链接不延续。

若必须让现有链接继续可用，改用 Pasarguard（Marzban 继任者）并把它作节点添加。

## 从 wireguard-ui {#from-wireguard-ui}

没有 wireguard-ui 导入器，W-UI 不接管其他程序的 WireGuard 接口。

1. 记下 wireguard-ui 服务器的端口和子网。在**新**服务器装 W-UI，或先停用并禁用 wireguard-ui：两个程序管一个 WireGuard 接口或一个防火墙会打架。
2. 在 W-UI 创建 WireGuard 接口。复用同一服务器时用不同接口名和端口，或先删 wireguard-ui 的接口（`ip link del wg0`）。
3. 创建客户（多个用 **批量添加**）并发新文件或订阅链接。每个客户拿新密钥；旧文件失效。

::: tip 隧道网段已占用
若 W-UI 提示 `… overlaps … on …, a network already on this server`，旧接口仍在。删掉它或换网段。
:::

## 从另一套 W-UI {#from-another-w-ui}

按目标有三种方式。

| 您想要 | 用 | 密钥 |
|---|---|---|
| 迁移整台服务器及全部内容 | 在新服务器恢复[备份](/zh/operations/backup-restore) | 保留 |
| 用本面板管理现有 W-UI 并接管其客户 | 作节点添加（**类型**：**W-UI 面板**），然后 **导入用户** | 保留 |
| 只复制客户列表 | **客户** → **导入客户**，用 **导出客户** 生成的文件 | 新生成 |

**备份。** 旧服务器：概览 → **备份与恢复** → **下载备份**。新服务器：**选择文件** 和 **恢复**。之后用归档的管理员登录。见[把面板迁移到另一台服务器](/zh/examples/move-server)。

**节点。** 节点自己的隧道和客户原样在本面板创建：相同密钥、端口、地址和密码，无人需要新文件。其订阅链接变为本面板的。隧道连同其上每个客户移动，因此选一个客户会带来与其共享隧道的所有人。

**导入客户。** 列表携带套餐而非密钥。创建的每个客户在您于 **放到** 下所选接口上拿新文件。同名时选 **跳过：此处的客户保持不变**、**并列导入，在名称后加序号** 或 **替换该客户的套餐，保留其文件**。

## 迁移之后 {#after-moving}

- 检查每条隧道 **端点**：须为本服务器地址或域名。
- 在防火墙开放各隧道端口：[端口与防火墙](/zh/operations/ports-firewall)。
- 链接变化处给客户发新链接。
- 做第一次备份。
