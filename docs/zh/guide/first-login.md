---
description: "找到凭据、打开面板、修改端口、路径和管理员账户、开启两步验证，并了解登录表单受什么保护。"
---

# 首次登录 {#first-login}

安装完成后，第一件事是登录并**加固面板**，然后才在上面添加客户。本页说明在哪里找到地址和凭据、如何打开面板、如何修改端口、URL 路径和管理员账户、如何开启两步验证，以及登录表单如何防止密码猜测。

## 找到地址和凭据 {#find-the-address-and-credentials}

面板地址由三部分组成：

```text
https://<address-or-domain>:<port>/<path>/
```

- **地址或域名**：服务器的 IP 地址，或证书签发给的域名；
- **端口**：安装程序选定的面板端口；
- **路径**：秘密的 URL 路径。路径之外的任何请求都无响应，连登录页也不例外。

安装程序把它们全部打印出来，并写入一个只有 root 能读的文件：

```bash [/etc/wui/install-result.env  (mode 600)]
WUI_USERNAME=…
WUI_PASSWORD=…
WUI_PANEL_PORT=…
WUI_WEB_BASE_PATH=…
WUI_ACCESS_URL=…
WUI_API_TOKEN=…
WUI_SUB_PORT=…
WUI_SUB_URL=…
WUI_DB_TYPE=sqlite
```

如果丢了，以下任一方式都可再次显示端口、路径和 **Access URL**（不含密码）：

```bash
w-ui              # menu → 11 (Show current settings)
w-ui settings     # the same, without the menu
```

如果面板没有证书，`w-ui settings` 会当场提供为 IP 地址签发证书的选项。

::: warning 警告
不存在需要修改的默认 `admin` / `admin`，因为两者都是生成的。如果您图方便给安装程序传了 `--username admin --password …`，请立即修改。
:::

## 登录 {#sign-in}

1. 在浏览器中打开 **Access URL**。请完整输入，包括末尾的 `/` 路径。
2. 输入用户名和密码。
3. 使用 6 天 IP 证书或域名证书时，浏览器显示锁形图标。明文 HTTP 时会发出警告：请先启用 HTTPS 再继续（`w-ui` → 20）。

用户名或密码错误时提示 **用户名或密码不正确。** 不会说明是哪一个错了。

## 修改端口和路径 {#change-the-port-and-the-path}

不常见的端口和长随机**路径**能让面板不出现在扫描器的名单上。两者从一开始就是随机的。修改方法：

| 修改项 | 在服务器上 | 在面板中 |
|--------|-----------------|--------------|
| 路径 | `w-ui` → **8. Reset the URL path** 生成新的 18 位随机路径并重启面板 | **设置 → 常规 → URI 路径** |
| 端口 | `w-ui` → **10. Change the port**：输入 1–65535，然后重启 | **设置 → 常规 → 监听端口** |

两者在下次重启时生效。请先记下新地址；如果服务商有防火墙，重启前先在那里开放新端口。

### 所有者专用端口 {#a-port-for-the-owner-alone}

**设置 → 常规 → 所有者专用端口**（或安装程序的 `--owner-port`）给您（所有者）第二个端口。管理员和代理商仍在面板端口登录，那里没有您的所有者页面。留空或 `0` 表示所有人共用一个端口。下次启动时生效。

## 修改管理员账户 {#change-the-administrator}

- **在服务器上：** `w-ui` → **7. Reset username and password**。确认后输入用户名和密码，或直接回车得到随机的 10 位用户名和 18 位密码。随后会询问 *Do you want to disable currently configured two-factor authentication?*：如果丢失了验证器应用，回答 `y`。新值只打印一次。
- **直接执行：** `wui admin reset --username NAME` 打印一次新生成的密码。
- **在面板中：** **设置 → 认证 → 管理员凭据**。

修改密码会使所有会话退出登录。

## 两步验证 {#two-factor-authentication}

两步验证（2FA）在密码之后还要求手机上的六位验证码，因此仅凭被盗的密码无法登录。

1. 在手机上安装验证器应用，例如 Google Authenticator、Aegis 或 1Password。
2. 在面板中打开 **设置 → 认证 → 两步验证**，按 **启用两步验证**。
3. 用该应用扫描二维码。
4. 输入应用中的一个验证码以确认。

此后登录页**仅在密码正确后**才要求验证码，因此表单绝不会暴露哪些账户开启了两步验证。验证码错误得到同样的 **用户名或密码不正确。**

关闭两步验证需要验证码或您的密码，因此只要还记得密码，手机丢了也不会把您锁在外面。如果两者都丢了，`w-ui` → 7 从服务器重置账户；在两步验证问题处回答 `y`。

## 登录表单受什么保护 {#what-protects-the-sign-in-form}

| 保护措施 | 作用 |
|------------|--------------|
| 限速 | 每个地址和每个账户有五次免费尝试，之后等待 30 秒，每失败一次翻倍，最长 15 分钟。安静一小时的记录会被遗忘。 |
| 单一错误信息 | 用户名、密码或验证码错误都得到同一条信息。 |
| fail2ban | 安装程序设置它监视面板日志；屡次违规者被封禁。用 `w-ui` → **22. Connection limit** 管理。 |
| 会话 | 默认 12 小时（**设置 → 常规 → 会话时长**）；修改密码时全部结束。 |
| 路径 | 路径之外无任何响应，包括登录页。 |

## 下一步 {#next}

- [第一个隧道，第一个客户](/zh/guide/first-steps)
- [安全](/zh/operations/security)
