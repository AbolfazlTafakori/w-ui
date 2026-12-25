---
description: "原地更新 W-UI 而不丢数据或断开 WireGuard 客户、试用开发构建、回退到旧版本、安全卸载，以及备份在哪。"
---

# 更新与卸载 {#updating-and-uninstalling}

本页说明如何把 W-UI 升到新版本、更新保留和检查什么、如何试用滚动开发构建、如何回退到更早版本，以及如何移除面板而不误丢客户数据。

## 更新 {#update}

四种方式，效果相同：

| 方式 | 方法 |
|-----|-----|
| 菜单 | 运行 `w-ui` 选 **2. Update** 并确认 |
| 一条命令 | `w-ui update` |
| 不经菜单 | `bash <(curl -fsSL https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/update.sh)` |
| 从面板 | 面板的 **更新** 按钮（面板下载并检查发布版；`wui-update.path` 以 root 安装） |

### 更新做什么 {#what-an-update-does}

1. 找到带您架构构建的最新发布版并显示 `installed:` 和 `available:`。
2. 下载并对照发布版 `SHA256SUMS`。不匹配则停止。
3. 用已装面板内置密钥检查发布版**签名**。非本项目签名的构建被拒：`signature check failed: the download is not a build this project signed`。无法验签的旧面板会说明并依赖校验和。
4. 替换 `/usr/local/bin/wui` 和 `w-ui` 命令，刷新助手单元，确保装有 L2TP/IPsec 和代理内核（使用前关闭），安装[代理入站](/zh/panel/proxies#on-the-server)的代理单元，重启面板。
5. 打印面板设置和 **Access URL**。

### 保留什么 {#what-it-keeps}

**什么都不问。** 端口、URL 路径、证书、数据库、管理员、设置、客户和密钥全部保留。`/etc/wui/install-result.env` 保持安装所写，不新建 API 令牌。

WireGuard 客户在重启期间保持连接：其隧道是内核对象，面板只重启配置确实改变的接口。

两项缺失时会补上，因为面板不应没有它们：

- **无证书：** 出现红色 **NO SSL CERTIFICATE DETECTED** 框并问与安装程序相同的证书问题（见[证书](/zh/guide/certificates)）。无终端时提示之后用 `w-ui` → 20。
- **URL 路径缺失或短于 4 字符：** 设新随机路径并打印（`a new one is set: /…/`）。记下来。

## 开发构建 {#the-dev-build}

`w-ui update-dev` 或菜单项 **3. Update to the dev channel (latest commit)** 安装最新提交的滚动 `dev-latest` 构建，用于在发布前试修复。数据保留。不经菜单：

```bash
WUI_UPDATE_TAG=dev-latest bash <(curl -fsSL https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/update.sh)
```

用正常更新回到稳定版。

## 只更新菜单 {#updating-only-the-menu}

菜单项 **4. Update this menu** 用您已装版本（无则 `main`）发布的 `w-ui` 脚本替换。之后重新运行 `w-ui`。

## 回退到旧版本 {#going-back-to-an-earlier-version}

1. 运行 `w-ui legacy` 或菜单项 **5. Install an older version**。
2. 在 `Enter the panel version (like 1.4.0):` 输入版本，带不带 `v` 均可。

或直接：`bash <(curl -fsSL …/update.sh) v1.2.0`。

回退到 3.0 之前版本会先拆除 3.0 在面板旁运行之物：L2TP 代理（及其承载的 L2TP、IKEv2、PPTP 或 OpenConnect 隧道）和防火墙助手。旧版本两者都没有。WireGuard 和 OpenVPN 客户不受影响。

## 卸载 {#uninstall}

::: danger
卸载移除面板**及其运行的每条隧道**。客户断线。
:::

两种方式，删除范围不同：

| 命令 | 移除 | 保留 |
|---------|---------|-------|
| `w-ui uninstall` 或菜单 **6. Uninstall**（先询问，默认否） | 服务、证书续期定时器、二进制、`/etc/wui` 和 `/var/lib/wui` | `/var/backups/wui` |
| 安装程序 `--uninstall` | 服务及助手单元（含代理组件和引擎单元）、二进制和 `w-ui` 命令 | `/var/lib/wui` 数据库和 `/var/backups/wui` |
| 安装程序 `--purge` | `--uninstall` 移除的一切，加 `/var/lib/wui`、`/etc/wui` 和 `wui` 用户 | `/var/backups/wui` |

删除数据时，数据库和每个密钥的副本先写到 `/root/wui-last-copy-<date>-<time>.tar.gz`（权限 600）。在错误服务器上卸载是可挽回的错误：重装并恢复该归档（[备份与恢复](/zh/operations/backup-restore)）。

WireGuard、OpenVPN、strongSwan、xl2tpd 和 nftables 保留安装，因服务器上其他东西可能使用。

之后重装：

```bash
bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh)
```

## 备份 {#backups}

面板自动备份到数据目录之外的 `/var/backups/wui`，使移除面板永不删除它们。在概览设频率和数量：**备份与恢复 → 所有备份 →**，然后 *备份间隔* 和 *保留*。**设置 → Telegram 机器人 → 备份** 按自己计划发到 Telegram。

在 shell 中 `w-ui backup` 制作或恢复。归档是一致快照：数据库从不在写入中被当文件读取。见[备份与恢复](/zh/operations/backup-restore)。

## 更新失败时 {#if-an-update-fails}

| 消息 | 处理 |
|---------|-----------|
| `W-UI is not installed on this machine; run install.sh instead` | 用[安装程序](/zh/guide/install) |
| `no release … with a build for <arch> was found` | 检查输入的版本，或服务器到 GitHub 的访问 |
| `could not fetch the installer library from GitHub` | 服务器访问不到 GitHub；检查网络或 DNS |
| `Could not download … from GitHub. Nothing was changed; check the server's connection and try again.` | `w-ui update` 下载不了脚本。什么都没运行；重试 |
| `The update did not finish; the reason is above.` | 更新失败，命令以错误结束。修复其上打印的原因 |
| `the panel did not come back — see: journalctl -u wui -n 50 --no-pager` | 读日志；用 `w-ui legacy` 回到原版本是安全的 |
