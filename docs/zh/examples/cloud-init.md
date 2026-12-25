---
description: "无需终端即可安装，可通过 cloud-init、初始化脚本或批量管理工具完成，并从文件中读取结果。"
---

# 使用 cloud-init 无人值守安装 {#unattended-install-with-cloud-init}

本教程在不提任何问题的情况下安装 W-UI，通过 **cloud-init**（多数云服务商在创建服务器时以“user data”形式提供的脚本框），并说明安装后在哪里找到地址、密码和 API 令牌。

安装程序提出的每个问题都有对应的参数或环境变量，`-y` 表示什么都不问：未给出的项取默认值。

## 步骤 {#steps}

1. **编写 user data。** 创建服务器时，在服务商的 **User data** / **cloud-init** 框中粘贴：

   ```yaml [cloud-config]
   #cloud-config
   runcmd:
     - >
       WUI_SSL_MODE=ip WUI_ADMIN_USER=ops
       bash -c "bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh) --port 2053 -y"
   ```

   这会申请 IP 证书，将管理员命名为 `ops`，把面板放在端口 2053，并生成密码。

2. **创建服务器**，等待几分钟让安装完成。为了签发证书，服务商防火墙中必须开放端口 80。

3. **读取结果。** SSH 登录后执行：

   ```bash
   . /etc/wui/install-result.env
   echo "$WUI_ACCESS_URL"   # https://203.0.113.9:2053/aBcDeFgHiJkLmNoPqR/
   echo "$WUI_USERNAME $WUI_PASSWORD"
   ```

4. 用安装时签发的 API 令牌**检查面板是否运行**：

   ```bash
   curl -s -H "Authorization: Bearer $WUI_API_TOKEN" "${WUI_ACCESS_URL}api/system" | head -c 200
   ```

   返回 JSON 说明面板正在运行。然后在浏览器中打开 `WUI_ACCESS_URL` 并登录。

5. 将密码保存到安全的地方并删除该文件：`rm /etc/wui/install-result.env`。

## 结果文件 {#the-result-file}

`/etc/wui/install-result.env` 只在安装时写入一次（权限 600，仅 root 可读）；更新不会改动它。

| 变量 | 内容 |
|---|---|
| `WUI_USERNAME`, `WUI_PASSWORD` | 管理员账户。 |
| `WUI_PANEL_PORT`, `WUI_WEB_BASE_PATH` | 端口和 URL 路径。 |
| `WUI_ACCESS_URL` | 要打开的完整地址。 |
| `WUI_API_TOKEN` | 名为 `installer` 的 API 令牌。 |
| `WUI_SUB_PORT`, `WUI_SUB_URL` | 订阅服务。 |
| `WUI_DB_TYPE` | `sqlite` 或 `postgres`。 |

## 输入项 {#inputs}

| 变量 | 参数 | 含义 |
|---|---|---|
| `WUI_SSL_MODE=ip` | `--ip-cert [addr]` | 为服务器地址签发有效期六天的证书。 |
| `WUI_DOMAIN` | `--domain` | 为此域名签发证书（其 `A` 记录必须已指向本机）。 |
| `WUI_SERVER_IP` | `--ip-cert addr` | 要签发证书的地址，用于自动检测可能选错的情况。 |
| `WUI_ADMIN_USER` | `--username` | 管理员用户名（默认 `admin`）。 |
| `WUI_ADMIN_PASSWORD` | `--password` | 管理员密码（默认：自动生成）。 |
| `WUI_ENABLE_FAIL2BAN=false` | | 跳过 fail2ban 设置。 |
| | `--port`, `--sub-port` | 面板和订阅端口（默认：随机）。 |
| | `--db postgres` | 使用 PostgreSQL 而非 SQLite。 |

::: warning 警告
使用 `-y` 且既没有域名也没有 `WUI_SSL_MODE=ip` 时，面板以明文 HTTP 提供服务。除非由代理处理 TLS，否则务必给出其中之一。
:::

所有参数见[安装 → 无人值守](/zh/guide/install#unattended-installs-flags-and-environment)。
