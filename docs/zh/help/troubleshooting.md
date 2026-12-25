---
description: "出问题时从这里开始：面板打不开、客户连不上或没网、用量不计、更新或恢复被拒、AmneziaWG 被 Secure Boot 拒绝、端口被占用。每条说明如何检查、确切消息和解决办法。"
---

# 故障排除 {#troubleshooting}

本页从您看到的现象出发，而非 W-UI 内部原理。在标题中找到症状，按顺序跟着做：如何检查、可能看到的确切消息、解决办法。每条命令都在服务器上以 root 经 SSH 运行（远程终端：在您电脑上 `ssh root@YOUR-SERVER-IP`）。若消息不在此，[错误信息参考](/zh/reference/errors)列出面板、安装程序、`update.sh` 和 `w-ui` 菜单能显示的每条消息。

## 先来三条命令 {#first-three-commands}

几乎每个问题都会在其中之一现形。做别的之前先运行它们。

```bash
systemctl status wui                     # is the panel running?
journalctl -u wui -n 200 --no-pager      # its last 200 log lines
w-ui settings                            # the address, port and path it listens on
```

- `systemctl status wui` 应显示 `active (running)`。其他情况说明面板停止或在崩溃；日志说明原因。
- 日志中 `level=ERROR` 是失败，`level=WARN` 值得知道。两者带 `error=` 给出根本原因。
- `w-ui settings` 打印 **Access URL**：浏览器要打开的确切地址。

`w-ui` 菜单（输入 `w-ui` 回车）也能按数字做多数修复：14 重启面板，16 看状态，17 看日志，23 防火墙。

## 浏览器打不开面板 {#the-panel-will-not-open-in-the-browser}

### 如何检查 {#how-to-check}

1. 运行 `systemctl status wui`。不是 `active (running)` 则看[面板启动不了](#the-panel-does-not-start)。
2. 运行 `w-ui settings` 原样复制 **Access URL**。端口和秘密路径是其一部分；单 `https://IP` 打不开面板。设置页保存的值优先于环境变量，因此地址可能与记忆不同。
3. 在您电脑检查端口可达。页面超时说明有防火墙挡着。

### 解决办法 {#fixes}

- **端口关闭。** 在主机商防火墙（其控制面板）开放，再在服务器用 `w-ui` → 23（**Firewall**）。见[端口与防火墙](/zh/operations/ports-firewall)。
- **忘了路径或端口。** `w-ui` → 8（**Reset the URL path**）和 `w-ui` → 10（**Change the port**）设新的。`w-ui` → 11 显示当前值。
- **忘了用户名或密码。** `w-ui` → 7（**Reset username and password**）。丢了验证器时它也可关闭两步验证。
- **IP 地址上的证书警告。** 安装程序为 IP 签发短期 Let's Encrypt 证书并自动续期。警告说明续期失败已过期。查 `systemctl status wui-cert-renew.timer`，再用 `w-ui` → 20（**SSL certificate**）手动续期并读其打印的错误。
- **反向代理后得到 400 或 502。** 面板自身提供 HTTPS。代理到 `https://127.0.0.1:PORT` 并设 `proxy_ssl_server_name on`，或用 `--no-tls` 安装让代理处理 TLS。见[反向代理](/zh/operations/reverse-proxy)。

## 面板启动不了 {#the-panel-does-not-start}

`systemctl status wui` 显示 `failed` 或不停重启。读原因：

```bash
journalctl -u wui -n 30 --no-pager
```

| 日志中的消息 | 含义 | 解决 |
|---|---|---|
| `another W-UI panel is already running here: …` | 启动了第二个实例，常是服务运行时手动执行 `wui`。一台机器两个面板互相覆盖防火墙规则，第二个拒绝启动。 | 停掉手动启动的。只用服务。 |
| `http server: …` | 面板端口无法绑定：被其他程序占用。 | `ss -ltnp` 看谁在监听。释放端口，或用 `w-ui` → 10 换端口。 |
| `database: open …: …` | 数据库打不开。 | SQLite：检查 `/var/lib/wui` 权限。PostgreSQL：在运行吗？`w-ui` → 25 → 3 检查。 |
| `config: …` | `/etc/systemd/system/wui.service` 或 `/etc/wui/*.env` 某变量错误，消息指明。 | 修正变量后 `systemctl restart wui`。 |
| `database: migrate: …` | 结构无法更新到最新。 | 附该行报告。恢复最近备份可回退。 |

## 客户连不上 {#a-customer-cannot-connect} {#a-customer-cannot-connect}

按顺序检查，每项一分钟。

1. **客户是否生效中？** **客户** 页状态须为 **生效中**。**已过期**、**流量用尽** 或 **已停用** 的客户设备从每条隧道撤下。加流量或时间，或重新打开。
2. **隧道在运行吗？** **接口** 页隧道开关须打开。服务器上 `wg show`（WireGuard）或 `awg show`（AmneziaWG）列出运行的隧道及对端。
3. **端口开了吗？** 在服务商防火墙和 `w-ui` → 23。IKEv2 和 L2TP/IPsec 需 UDP 500 和 4500（L2TP 还需 1701），PPTP 需 TCP 1723 和 GRE。见[端口与防火墙](/zh/operations/ports-firewall)。
4. **文件指向正确地址吗？** 接口 **端点** 写入每个客户文件。[主机](/zh/panel/hosts)对 WireGuard 和 OpenVPN 覆盖它。改过服务器地址或域名则客户需重新拿文件。
5. **应用与隧道模式匹配。** AmneziaWG 隧道需 AmneziaWG（或 AmneziaVPN）应用；原版 WireGuard 隧道需 WireGuard 应用。AmneziaWG 隧道混淆值任何改动后，其上每个客户需重新拿文件；旧文件连不上。
6. **同时设备过多。** 一个文件同时用在超过客户 **用户数** 的设备上会暂缓两分钟。日志为 `connection limit reached; device held off`。提高 **用户数** 或让客户断开一台。
7. **一个地址后两台 L2TP 设备。** L2TP/IPsec 无法承载同一公网地址同时到达的两台设备；只有一台可用。给这些客户 IKEv2、WireGuard 或 OpenConnect。

### 代理入站不工作 {#a-proxy-inbound-does-not-work}

确认端口已在服务商防火墙中以正确的协议（TCP 或 UDP）开放；`ufw` 和 firewalld 由面板开放。然后读代理进程日志并看[代理协议](/zh/panel/proxies#troubleshooting)。

## 客户连上但没有网 {#the-customer-connects-but-has-no-internet}

- **转发关闭。** `sysctl net.ipv4.ip_forward` 须打印 `1`。安装程序会设置；若被重置，运行 `sysctl -w net.ipv4.ip_forward=1`。
- **防火墙丢弃经过的流量。** 开启 `ufw` 时，3.4.4 及之前的面板只开放隧道端口，客户能连接却没有网络。请更新面板，或用隧道的子网运行 `ufw route allow from SUBNET`。
- **出口网卡错。** 接口 **出口网卡** 须为服务器公网网卡。`ip route get 1.1.1.1` 显示是哪个（`dev` 后的名称）。
- **默认出站宕机。** 开启 *默认出站故障时阻断流量* 时，**出站** 顶部跳板不可达期间流量被丢弃。修复跳板或把 `direct` 移到顶部。见[出站](/zh/panel/outbounds)。
- **DNS。** 客户经隧道解析名称。**设置 → 引擎 → DNS** 显示上游服务器。
- **PPTP 连上但传不了。** 途中封了 GRE，常是服务商防火墙。换协议。
- **有东西清空了防火墙。** 日志为 `something cleared our ruleset; rewriting it`。其他程序（`ufw`、另一个 VPN 面板）清了 nftables。面板重建规则；找出并停掉清空者。

## 用量不计或限制不执行 {#usage-is-not-counted-or-limits-are-not-enforced}

### 如何检查 {#how-to-check-1}

每页顶部黄色提示 **流量额度限制未生效。限制已记录但未执行。** 日志为 `this kernel has no nft_quota support` 或 `quota enforcement inactive: limits are recorded but not applied`。**设置 → 引擎** 显示模式。

### 解决 {#fixes-1}

- **内核缺 `nft_quota`。** 发行版原装内核运行 `modprobe nft_quota` 后 `systemctl restart wui`。定制或容器内核（OpenVZ、LXC）模块须由宿主提供。在此之前面板自己应用限制，晚一个采集周期。
- **`nft` 未找到或无权限。** `…: nft not found on PATH; install nftables` 或 `…: cannot read the ruleset (needs CAP_NET_ADMIN): …`。重跑安装程序，它装 nftables 并授予能力。
- **限速未应用。** `rate limiting inactive: speed limits are recorded but not applied` 说明内核无 HTB 调度器（`sch_htb`）。流量限制仍有效。
- **节点上的用量。** 节点客户在面板读节点时计。节点在 **节点** 页 **离线** 时，其用量在再次应答后到达。

## 面板更新按钮拒绝更新 {#the-panel-s-update-button-refuses-to-update}

### 消息 {#the-message}

> This build carries no release-signing key, so it will not install an update. That is deliberate: a panel that installed an unverified binary would be worse than one that does not update.

### 原因 {#why}

面板只安装项目签名的发布版，并对照内置公钥检查。不带该密钥的构建（源码构建或旧构建）无法检查，因此拒绝而不安装未验证内容。

### 解决 {#fix}

改从服务器更新：

```bash
w-ui update
```

它以 root 运行 `update.sh`，检查下载的 SHA-256 校验和，已装面板能验时检查签名。无密钥面板打印 `the installed panel cannot check signatures; the checksum is what was verified` 并继续。新二进制带密钥，下次从面板更新即可。

### `w-ui update` 说无法下载 {#w-ui-update-says-it-could-not-download}

`Could not download … from GitHub. Nothing was changed; check the server's connection and try again.` 表示什么都没运行。检查服务器能否到 GitHub 后重跑。

### 其他更新消息 {#other-update-messages}

| 消息 | 解决 |
|---|---|
| `this panel runs without permission to replace its own binary, and the update helper is not installed on this server. …` | 以 root 执行一次：`bash <(curl -fsSL https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/update.sh)`。2.3.2 之前安装的面板需要。 |
| `the update helper did not answer. Check it on the server: …` | `systemctl status wui-update.path wui-update.service` 和 `journalctl -u wui-update -n 30`。 |
| `the download stopped at … of … bytes` | 到 GitHub 连接中断。未安装任何东西。按 **重试**，或换空闲时段。 |
| `signature check failed: the download is not a build this project signed`（来自 `w-ui update`） | 不要安装。下载内容不是项目的。 |
| `… is not newer than the installed …; nothing was installed` | 无需操作；您已是该版本或更新。 |

## 恢复被拒绝 {#a-restore-is-refused}

从概览 → **备份与恢复** → **选择文件** 或 `w-ui backup` → 2 恢复。面板现有内容先保存，因此可从备份列表撤销恢复。

| 消息 | 含义 | 解决 |
|---|---|---|
| `this backup was written by a newer panel (format …); update first` | 归档来自更新的 W-UI。 | `w-ui update` 后再恢复。 |
| `"…" is not a gzip archive` / `"…" is damaged: …` | 下载截断或文件错误。 | 重新下载归档。 |
| `"…" holds no database, so it is not a W-UI backup` | 文件不是 W-UI 备份。 | 选对文件。 |
| `could not save the current state before restoring: …` | 安全副本失败，因此未恢复。 | 释放磁盘（`df -h`）或修备份目录权限。 |
| `that file is larger than … MB, the largest backup this panel accepts` | 太大不是 W-UI 归档。 | 检查文件是否正确。 |

恢复后用**归档的**管理员登录。面板端口、路径和证书保留本服务器的。见[备份与恢复](/zh/operations/backup-restore)。

## AmneziaWG：Secure Boot 拒绝内核模块 {#amneziawg-secure-boot-refuses-the-kernel-module}

### 如何检查 {#how-to-check-2}

安装程序打印：

```
Secure Boot is on, and it refuses the AmneziaWG kernel module:
  the key DKMS signed it with is not enrolled in this machine's firmware
```

面板日志解释 AmneziaWG 为何在用户态运行：`Secure Boot refuses the amneziawg module: …`。原因也保存在 `/var/log/wui-amnezia-kmod.log`。在开启 Secure Boot 的 VMware ESXi 和 Proxmox 虚拟机上常见。

### 含义 {#what-it-means}

没有瘫痪。AmneziaWG 隧道在用户态程序 `amneziawg-go` 上运行，比内核模块慢。

### 解决 {#fix-1}

保持 Secure Boot 并加载模块：

1. 运行 `mokutil --import /var/lib/shim-signed/mok/MOK.der`（或 `/var/lib/dkms/mok.pub`，以安装程序打印为准）并设一次性密码。
2. 重启。在机器控制台（ESXi 或 Proxmox 的虚拟机控制台，不是 SSH）出现蓝色 MOK 屏幕：**Enroll MOK** → **Continue** → **Yes** → 输密码 → **Reboot**。
3. 之后模块每次开机自动加载。无需再运行。

或在固件或虚拟机设置中关闭 Secure Boot。

## 端口已被占用 {#a-port-is-already-in-use}

| 场景 | 消息 | 解决 |
|---|---|---|
| 创建或编辑隧道 | `port … is already in use on this server (…). Something else is listening there — another VPN, or another program. Choose a different port` | 换端口或停掉占用者。`ss -lunp` 列 UDP 监听，`ss -ltnp` 列 TCP。 |
| 低于 1024 | `the panel is not allowed to bind port … (…).` | 安装程序单元授予 `CAP_NET_BIND_SERVICE`；手写单元也需要。 |
| 安装时 | `port … is already served by …; pass --port with a free one` | 带 `--port N` 重跑安装程序。 |
| 证书 | `port 80 is already served by …` / `Port … is busy; cannot proceed with issuance.` | `w-ui` → 20 要求另一个端口做 Let's Encrypt 验证；把外部 80 转发到它。或经已有 Web 服务器用 `acme.sh --webroot` 签发。 |

## 隧道网段与服务器网络冲突 {#a-tunnel-range-clashes-with-the-server-s-network}

> `… overlaps … on …, a network already on this server — another program's, such as Docker or another VPN, or the server's own; pick a range nothing here uses`

隧道子网已被 Docker、另一 VPN 或服务器自身网络使用。`ip -brief address` 列出在用网段。选无人使用的，如 `10.67.0.0/16`。

## 节点显示离线 {#a-node-shows-offline}

- 在 **节点** 页按 **立即检查**。
- 检查节点自己面板能从浏览器打开，本面板上其地址含端口（3x-ui 还含秘密路径）。
- v2.0.0 到 v2.6.0 节点上 `this part of the panel is the owner's`：在节点服务器执行一次 `w-ui update`。
- `that client certificate was not signed by the authority this node trusts`：重新把 **本面板的授权凭证** 复制到节点设置。见[节点](/zh/panel/nodes)。

## 误卸载了 {#i-uninstalled-by-mistake}

卸载会留下 `/root/wui-last-copy-<date>.tar.gz`，含数据库和密钥。

1. 用安装命令重装。
2. 像任何备份那样恢复它：概览 → **备份与恢复** → **选择文件**，或 `w-ui backup` → 2。

只有卸载时面板无法生成自己归档时，该文件才是 `/var/lib/wui` 和 `/etc/wui` 的直接副本。此时停面板，解到 `/`（`tar -xzf FILE -C /`），运行 `chown -R wui:wui /var/lib/wui`，启动面板。

## 求助 {#getting-help}

开 [GitHub issue](https://github.com/AbolfazlTafakori/w-ui/issues)，附：

- `wui version`
- 发行版和 `uname -r`（内核）
- 涉及的协议
- `journalctl -u wui` 相关行（去掉密码和密钥）。
