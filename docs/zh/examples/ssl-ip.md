---
description: "完全不需要域名，在服务器自身地址上启用 HTTPS：Let's Encrypt 的六天证书，每六小时检查续期。"
---

# 无域名，为 IP 申请证书 {#a-certificate-for-the-ip-no-domain}

本教程为服务器的裸 IP 地址给面板配置受信任的 HTTPS 证书，因此完全不需要域名。这是安装程序的默认选项。

Let's Encrypt 在其 **short-lived**（短期）配置下为 IP 地址签发证书：有效期约六天，需自动续期。W-UI 会替您设置好续期。

## 您需要什么 {#what-you-need}

- 服务器上有公网 IPv4 地址（可再添加 IPv6）。
- 端口 80 可从互联网访问，云服务商防火墙也要放行。每次续期都要用到它。

## 安装时 {#at-install}

在证书问题处直接回车：**2. Let's Encrypt for IP Address** 是默认项。无人值守安装时传入 `--ip-cert`（或 `--ip-cert 203.0.113.9`）。

## 在已安装的面板上 {#on-an-installed-panel}

1. 如果启用了防火墙，开放端口 80：`ufw allow 80/tcp`。
2. 执行 `w-ui`，选择 **20. SSL certificate**，再选 **6. Get SSL for IP Address (6-day cert, auto-renews)**。
3. 回答问题：

   | 问题 | 回答 |
   |---|---|
   | （检测到的地址） | 显示为 `Server IP detected: …`；确认是您的地址。 |
   | Do you have an IPv6 address to include? | 您的 IPv6，或回车跳过。 |
   | Port to use for ACME HTTP-01 listener | 回车即 `80`。 |

   如果端口 80 被占用，菜单会要求另一个端口。Let's Encrypt 仍然连接 80，因此您必须把外部端口 80 转发到您指定的端口。

4. 证书签发、安装，面板重启。菜单最后显示 `Validity: ~6 days (auto-renews via acme.sh, checked every 6 hours)`。

## 检查是否生效 {#check-it-worked}

```bash
systemctl list-timers wui-cert-renew.timer
openssl s_client -connect 203.0.113.9:41234 </dev/null 2>/dev/null | openssl x509 -noout -dates
```

第一条显示下一次运行时间（六小时以内）。第二条打印 `notBefore` 和 `notAfter`，相差约六天。然后在浏览器打开 `https://203.0.113.9:41234/<your URL path>/`：应无警告。

## 续期 {#renewal}

`wui-cert-renew.timer` 每六小时运行一次 acme.sh；证书满六天时 acme.sh 续期。面板在文件变化时会重新读取，因此无需重启任何东西。

::: warning 警告
端口 80 必须保持可达。如果关闭，续期失败，证书会在几天内过期。当剩余不足两周时，“设置”页面顶部的安全警告会提示。
:::
