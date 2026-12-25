---
description: "运营者最常做之事的分步教程，每篇都以可用的结果和检查方法收尾。"
---

# 示例 {#examples}

每个示例都是一篇完整教程：按编号步骤从全新面板一直做到可用的结果，命令可以原样复制，最后一步说明如何检查是否生效。它们假定 W-UI 已安装（[安装](/zh/guide/install)），且您能以 root 身份在服务器上打开终端。

全文中，`203.0.113.9` 代表您服务器的地址，`panel.example.com` 代表您的域名，`41234` 代表面板端口；请替换为您自己的（`w-ui settings` 会打印端口）。

## 证书 {#certificates}

- [域名证书](/zh/examples/ssl-domain)：为 `panel.example.com` 申请 Let's Encrypt 证书，通过安装程序或菜单。
- [无域名，为 IP 申请证书](/zh/examples/ssl-ip)：裸地址上的 HTTPS，证书有效期六天并自动续期。
- [通过 Cloudflare 申请通配符证书](/zh/examples/wildcard-cloudflare)：一张证书覆盖 `*.example.com`，无需端口 80。

## 路由客户流量 {#routing-customers-traffic}

- [全部流量走干净的服务器](/zh/examples/hop-all-traffic)：客户连到本机，流量从另一台服务器出去。
- [本地流量直连，其余走跳板](/zh/examples/split-routing)：本国网站不绕行。
- [Cloudflare WARP 出站](/zh/examples/warp)：几次点击即可获得 Cloudflare 的免费出口地址。
- [屏蔽广告和 BitTorrent](/zh/examples/blocking-rules)：为所有人或某个客户丢弃不需要的流量。

## 运维服务器 {#running-the-server}

- [备份到 Telegram](/zh/examples/backup-telegram)：每个备份都发送到您的聊天。
- [使用 cloud-init 无人值守安装](/zh/examples/cloud-init)：不用终端安装，并从文件读取结果。
- [把面板迁移到另一台服务器](/zh/examples/move-server)：同样的面板、客户和密钥，换新硬件。
