---
description: "用受限的 Cloudflare API 令牌通过 DNS-01 验证，为 example.com 和 *.example.com 签发一张证书，无需端口 80。"
---

# 通过 Cloudflare 申请通配符证书 {#a-wildcard-certificate-through-cloudflare}

本教程为 DNS 托管在 Cloudflare 的域名申请一张覆盖 `example.com` 及其下所有名称（`*.example.com`）的证书。无需开放任何端口：Let's Encrypt 改为检查一条 DNS 记录（**DNS-01 验证**），acme.sh 通过 Cloudflare 的 API 创建并删除该记录。

**通配符证书**覆盖任意单级名称：`panel.example.com`、`sub.example.com` 等等。**API 令牌**是让程序在您的 Cloudflare 账户中执行有限操作的密钥。

## 步骤 {#steps}

1. **创建受限令牌。** 在 Cloudflare：**My Profile → API Tokens → Create Token**，使用 **Edit zone DNS** 模板，在 **Zone Resources** 下只选择 `example.com`。创建并复制令牌；它只显示一次。

2. **运行菜单：**

   ```bash
   w-ui
   ```

   选择 **21. Cloudflare SSL certificate**，并回答：

   | 问题 | 回答 |
   |---|---|
   | Input your domain here | `example.com`（不带 `*.`） |
   | Are you using a Cloudflare API Token or Global API Key? (t/g) | `t` |
   | Input your token here | 令牌 |
   | Would you like to modify --reloadcmd for ACME? | `n` |
   | Would you like to set this certificate for the panel? | `y` |

   acme.sh 向 Let's Encrypt 申请 `example.com` 和 `*.example.com`，把证书对安装到 `/etc/wui/certs/example.com/`，开启自动续期并为面板设置好。

3. **将某个名称指向服务器。** 在 Cloudflare DNS 中添加一条 `A` 记录，例如 `panel` → `203.0.113.9`，**DNS only**（灰色云朵）。

## 检查是否生效 {#check-it-worked}

```bash
w-ui settings | grep -E '^(cert|key):'
curl -sI https://panel.example.com:41234/ | head -1
```

证书路径位于 `/etc/wui/certs/example.com/` 下，且 `curl` 连接时没有证书错误。

现在该区域下的任何名称都可用于面板、订阅服务或“主机”页面上的主机。续期自动进行并同样使用该令牌，因此不要在 Cloudflare 中删除它。

::: tip 提示
如果改用 **Global API Key**（`g`），菜单还会询问账户邮箱。受限令牌更安全：它只能编辑一个区域的 DNS。
:::
