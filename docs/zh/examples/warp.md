---
description: "几次点击即可添加 Cloudflare WARP 出站，用于封锁您服务器地址的目标，可设为默认或只用于指定网站。"
---

# Cloudflare WARP 出站 {#a-cloudflare-warp-outbound}

本教程把 Cloudflare WARP 添加为出站，使客户流量（全部，或仅访问指定网站的部分）以 Cloudflare 的地址而不是您服务器的地址出去。当某网站封锁了您主机商的地址时很有用。

**WARP** 是 Cloudflare 基于 WireGuard 的免费服务。面板会替您向 Cloudflare 注册一个 WARP 设备，并把它变成一个 WireGuard 出站。

## 步骤 {#steps}

1. 进入 **出站**，打开 **更多**，选择 **WARP**。
2. 按 **创建 WARP 账户**。面板向 Cloudflare 注册一个设备并显示账户信息。
3. 可选：如果您有 WARP+ 密钥（26 个字符），填入 **WARP / WARP+ 许可证密钥**。
4. 按 **添加出站**。列表中出现一个 WARP 的 WireGuard 出站。
5. 用 **HTTP** **检测**它：出口国家变为 Cloudflare 的。

## 使用方式 {#use-it}

二选一：

- **用于全部流量：** 行菜单 → **移到顶部**，然后 **保存**。所有客户流量现在经 WARP 出去。
- **仅用于指定网站：** **路由 → 路由规则 → 添加规则**，把名称填入 **域名**（例如 `example.com`），将 **出站标签** 设为该 WARP 出站，然后 **保存**。其他流量保持原路由。

## 检查是否生效 {#check-it-worked}

用 **路由 → 路由测试** 测试所选域名之一，应指向 WARP 出站。在已连接的设备上，该网站现在应能打开。

当当前地址也被封锁时，**更换 IP** 会向 Cloudflare 请求另一个地址。

::: warning 警告
WARP 免费档面向个人使用，而非服务器。重度使用请运行自己的付费跳板（[全部流量走干净的服务器](/zh/examples/hop-all-traffic)）。
:::
