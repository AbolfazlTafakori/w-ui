---
description: "面板如何保护自己、秘密存在哪里，以及您在此之上应做的简短清单：防火墙、两步验证、异机加密备份。"
---

# 安全 {#security}

本页描述 W-UI 已为保护自身和您的客户做了什么、秘密存在哪里及如何保护，以及您应自己做的步骤。只读一节就读[清单](#what-you-should-do)。

## 面板替您做什么 {#what-the-panel-does-for-you}

- **默认 HTTPS。** 安装程序为您的域名或服务器地址取证书并无人值守续期。
- **无可寻找。** 随机端口和随机 URL 路径。之外任何路径（含登录页）返回 404。
- **无可猜测。** 生成的管理员密码；没有 `admin` / `admin`。
- **登录限速**（按地址和账户），以及在反复失败后封地址的 fail2ban jail（`w-ui` → **22. Connection limit**）。只监视面板登录，客户隧道和您的 SSH 不受影响。除非 `WUI_ENABLE_FAIL2BAN=false` 安装程序会设置。
- **两步验证**（TOTP：Google Authenticator 等应用的六位码），仅在密码正确后才要求，因此从不暴露哪些账户开了它。
- **严格的 Content-Security-Policy**，每请求 nonce，注入脚本无法运行。
- **登录信息不出现在客户页面。** L2TP、PPTP、IKEv2 和 OpenConnect 登录打码显示，各在点击时单独拉取复制、计数并记录。链接原始文本、下载和归档同样打码。它挡住什么、什么没有页面能挡见[订阅页面](/zh/panel/subscription#sign-ins-are-masked)。
- **非特权服务账户。** 面板以 `wui` 运行，仅 `CAP_NET_ADMIN` 和 `CAP_NET_BIND_SERVICE`，`ProtectSystem=strict` 下，一个可写目录。
- **秘密不外流。** 密码是 bcrypt 哈希。API 令牌以哈希存储且只显示一次。接口和设备私钥从不出现在面板用于显示的任何内容中，只在客户自己文件里。
- **不提供低于 TLS 1.2。**
- **证书到期前提醒。** 设置顶部安全警告在面板或订阅服务所用证书剩余不足两周时提示，过期后更醒目。续期仍由 acme.sh 负责；这只是让到期不由客户告诉您。
- **代理引擎以 root 服务运行。** xray、sing-box 和 MASQUE 服务器由 root 代理组件启动，使用前检查面板所写。Xray 原始覆盖原样写入 xray 配置。
- **签名发布。** 带项目公钥构建的面板拒绝签名不匹配的更新。

## 秘密在哪里 {#where-the-secrets-are}

每个客户密钥、每个管理员密码哈希和第二因素、以及作节点用的面板凭据都在数据库中。保护如下：

- **服务器上**数据库为 `/var/lib/wui/wui.db`，仅面板自己用户可读：`0600`，位于该用户所有的 `0750` 目录。自 3.0 起面板启动时把文件设为私有，因更早版本让所有人可读。
- **备份中**设了备份密码时归档用它加密（[备份与恢复](/zh/operations/backup-restore#encryption)）。会话签名密钥从不在备份中，因此备份不能用来登录其面板。
- **不逐列加密。** 用不在备份中的密钥加密库内第二因素和节点凭据，会使其在另一服务器恢复后不可读，所有者无法登录自己的面板。文件权限和备份加密保护同样秘密而无此故障。
- **安装结果。** `/etc/wui/install-result.env`（权限 600，仅 root）含首个管理员密码和一个 API 令牌。

## 您应做什么 {#what-you-should-do} {#what-you-should-do}

安装后过一遍：

1. **防火墙。** 只放行 SSH、面板端口、隧道端口和续期用 80。见[端口与防火墙](/zh/operations/ports-firewall)。
2. **两步验证。** 在 **设置 → 认证** 为每个管理员开启。密码是攻击者与每个客户配置之间仅有的另一道。
3. **更换生成的密码**（若曾分享或粘贴过），或用 `w-ui` → **7. Reset username and password** 重置。
4. **备份密码。** 在 **设置 → 备份** 设置并记在别处。
5. **异机备份。** 发到 Telegram（[备份到 Telegram](/zh/examples/backup-telegram)），或把 `/var/backups/wui` 复制到别处。
6. **安装结果。** 读一次 `/etc/wui/install-result.env`，把需要的存入密码管理器后删除：`rm /etc/wui/install-result.env`。
7. **SSH。** SSH 本身用密钥而非密码。

## 报告漏洞 {#reporting-a-vulnerability}

见 [SECURITY.md](https://github.com/AbolfazlTafakori/w-ui/blob/main/SECURITY.md)。安全问题请勿开公开 issue。
