---
description: "wui 二进制：不带参数即面板；带子命令即工具。每个子命令、每个参数、各打印什么以及响应哪些信号。"
---

# `wui` 二进制 {#the-wui-binary}

本页记录 `wui` 程序本身：运行面板、每个子命令和参数、各打印什么何时失败、systemd 替您运行的子命令，以及运行中面板响应的信号。

## 它是什么 {#what-it-is}

`wui` 是一个文件 `/usr/local/bin/wui`：内置 Web 界面的静态二进制，不需要其他库。无参数运行时**它就是**面板。带子命令时是 `w-ui` 菜单、安装程序和您可在终端使用的工具。

::: tip 子命令作用于哪个面板
`setting`、`admin`、`token` 和 `backup` 作用于本服务器上安装的面板：它们从其服务 `wui.service` 读取数据库位置。请以 root 运行。要指定另一个面板，请设置它的 `WUI_*` 环境（见[配置](/zh/reference/configuration)）：
```bash
set -a; . /etc/wui/wui.env 2>/dev/null; . /etc/wui/db.env; set +a
WUI_DATA_DIR=/var/lib/wui wui setting show
```
`w-ui` 菜单可完成同样的任务。在 3.4.4 及之前，没有该环境时运行的子命令会在 `./data` 中新建空数据库并在其上报告成功。服务运行时裸运行 `wui` 会启动第二个面板，它会拒绝：`another W-UI panel is already running here`。
:::

## 所有子命令 {#every-subcommand}

```
wui                              run the panel
wui setting show                 print the effective configuration
wui setting show --json          the same, as JSON
wui setting set [flags]          change where the panel answers (applied at the next start)
wui setting reset                forget every panel setting; the admin account and the customers are kept
wui admin reset [flags]          reset the administrator account
wui token issue --name NAME      mint an API token, printed once
wui backup create [--dir DIR]    take a backup, the same archive the panel takes; prints its path
wui backup list [--dir DIR]      the backups in that directory
wui backup check FILE            read an archive through without restoring it
wui backup restore FILE          stage a restore; applied when the panel next starts
wui version                      print the version (also -v, --version)
wui help                         print the usage (also -h, --help)
wui keygen                       make a release-signing key pair
wui sign <binary>                sign a build, for a release
wui verify <binary> <sig>        check a build against the key this panel was built with
wui apply-update DATA_DIR        run by wui-update.service
wui l2tp-agent DATA_DIR          run by wui-l2tp.service
wui pptpd CONF                   started by the l2tp agent
wui xray-agent DATA_DIR          run by wui-xray-agent.service
wui singbox-agent DATA_DIR       run by wui-singbox-agent.service
wui masque-agent DATA_DIR        run by wui-masque.service
wui firewall-sync DATA_DIR       run by wui-firewall.service
```

## `setting show` {#setting-show}

打印面板实际运行的配置：环境值叠加设置页保存值，与面板启动时一样。每行一个 `name: value`，`w-ui` 脚本解析它：

| 行 | 含义 |
|---|---|
| `listen`, `listenIP`, `port` | 面板应答地址。 |
| `basePath` | 秘密路径。 |
| `scheme`, `cert`, `key` | `http` 或 `https` 及证书文件。 |
| `subEnabled`, `subPort`, `subPath` | 订阅服务。 |
| `dataDir`, `dbDriver`, `dbSource` | 数据和数据库（密码显示为 `redacted`）。 |
| `collectInterval`, `defaultLocale`, `logLevel`, `logFormat` | 来自环境。 |
| `admin` | 首个管理员用户名，或 `(none)`。 |
| `interfaces`, `clients`, `activeClients`, `accounts` | 计数。 |

`--json` 打印一个 JSON 对象，键为 `listen`、`dataDir`、`dbDriver`、`dbSource`、`collectInterval`、`defaultLocale`、`logLevel`、`logFormat`、`scheme`、`tls`、`tlsCert`、`tlsKey`、`basePath`、`subEnabled`、`subPort`、`subPath`、`admin`、`interfaces`、`clients`、`accounts`、`activeClients`。

## `setting set` {#setting-set}

不用浏览器保存与 **设置 → 常规** 和订阅设置相同的值。优先于环境，下次启动生效。

| 参数 | 含义 |
|---|---|
| `--listen ADDR` | 绑定地址（`0.0.0.0` 为所有）。 |
| `--port N` | 端口。 |
| `--base-path PATH` | 面板所在秘密路径。 |
| `--cert FILE` | TLS 证书。 |
| `--key FILE` | 其私钥。 |
| `--no-tls` | 忘掉证书，明文 HTTP。 |
| `--sub-enable` | 提供客户订阅链接。 |
| `--sub-disable` | 停止提供。 |
| `--sub-port N` | 订阅服务独立端口（`0`：面板端口）。 |
| `--sub-listen ADDR` | 其绑定地址（默认所有）。 |
| `--sub-cert FILE` | 该端口证书（默认面板的）。 |
| `--sub-key FILE` | 其私钥。 |

回应面板将在哪里，如 `saved; from the next start the panel answers at https://vpn.example.com:2053/k3x9/`，订阅服务则 `saved; the subscription service is off` 或其提供位置。然后运行 `systemctl restart wui`。

## `setting reset` {#setting-reset}

忘掉每项面板设置（端口、路径、证书、会话时长、默认值），保留管理员和所有客户。打印 `reset N panel settings; the environment's values apply from the next start`。`w-ui` 菜单第 9 项运行它。

## `admin reset` {#admin-reset}

重置管理员登录，没有时创建一个。

| 参数 | 含义 |
|---|---|
| `--username NAME` | 管理员名（默认保留当前）。 |
| `--password PASS` | 新密码，至少 8 字符（默认生成并打印）。 |
| `--password-stdin` | 改从标准输入读密码，使其不出现在进程列表。不可与 `--password` 同用。 |
| `--reset-two-factor` | 同时忘掉两步验证密钥，仅密码即可登录。 |
| `--quiet` | 成功时不打印。 |

打印 `username: …` 和 `password: …`，生成时另有 `note: this password was generated and is shown once`。错误：`admin reset: use --password or --password-stdin, not both`、`admin reset: --password-stdin was given nothing to read`、`admin reset: password must be at least 8 characters`。

```bash
echo 'a-long-new-password' | wui admin reset --password-stdin --reset-two-factor
```

## `token issue` {#token-issue}

```
wui token issue --name NAME [--quiet]
```

为自动化生成所有者 API 令牌（`wui_…`）：`token "NAME" issued; it is shown once:`、令牌和发送方式（`Authorization: Bearer <token>`）。`--quiet` 只打印令牌。不带 `issue`：`token: want "issue --name NAME"`。见 [API](/zh/reference/api)。

## `backup` {#backup}

| 子命令 | 作用 |
|---|---|
| `create [--dir DIR]` | 写出与面板计划任务相同的归档并打印路径：有 SQLite 快照时含之、服务器文件和可移植数据库转储，因此可恢复到任一数据库引擎的面板和更新版 W-UI。设了备份密码则加密。默认目录 `WUI_BACKUP_DIR`。 |
| `list [--dir DIR]` | 每归档一行：名称、字节大小和时间。 |
| `check FILE` | 通读归档而不恢复：完整，且数据库副本每张表校验和匹配。打印 `ok: …` 及表数和行数。 |
| `restore FILE [--move-addresses]` | 把归档复制到备份目录、检查、旁存当前数据副本并暂存；下次启动应用。打印 `staged N files from …; the current data is kept at …` 和 `restart the panel to apply it: systemctl restart wui`。 |

默认恢复保留本服务器自己的地址（隧道端点）而非归档的，因为恢复通常是因旧机器没了。`--move-addresses` 也采用归档的，用于克隆机器。访问面板的方式两种情况都保留。文件可在参数前后。见[备份与恢复](/zh/operations/backup-restore)。

## 发布签名 {#release-signing}

这三个用于构建和检查发布版；运营者很少需要。

| 命令 | 作用 |
|---|---|
| `wui keygen` | 打印新 Ed25519 密钥对：公钥用于构建发布版（`-ldflags "-X github.com/abolfazl/w-ui/internal/update.PublicKey=…"`），私钥为 `WUI_SIGNING_KEY=…`。什么都不存。 |
| `wui sign <binary>` | 用 `WUI_SIGNING_KEY` 签名并写 `<binary>.sig`。 |
| `wui verify <binary> <sig>` | 对照本面板构建时密钥检查。已签名打印 `signature ok` 并以 0 退出。 |

面板仅在签名匹配内置密钥时安装更新；见[更新](/zh/guide/update)。

## 由 systemd 运行 {#run-by-systemd}

无需手动运行。

| 命令 | 运行者 | 作用 |
|---|---|---|
| `wui apply-update DATA_DIR` | `wui-update.service`，root | 安装面板下载到 `DATA_DIR/update` 的更新并重启。 |
| `wui l2tp-agent DATA_DIR` | `wui-l2tp.service`，root，有此类隧道时 | 运行面板在 `DATA_DIR/l2tp` 描述的 L2TP/IPsec、PPTP、IKEv2 和 OpenConnect 隧道。见[限制如何执行](/zh/reference/how-it-works)。 |
| `wui pptpd CONF` | 代理进程 | W-UI 自己的 PPTP 服务器，带一条隧道配置。 |
| `wui xray-agent DATA_DIR` | `wui-xray-agent.service`，root，有 Xray 入站时 | 从 `DATA_DIR/xray` 写 xray 配置并作为 `wui-xray.service` 运行。 |
| `wui singbox-agent DATA_DIR` | `wui-singbox-agent.service`，root，有 sing-box 入站时 | 同理用 `DATA_DIR/singbox` 和 `wui-singbox.service`。 |
| `wui masque-agent DATA_DIR` | `wui-masque.service`，root，有 MASQUE 入站时 | 即 MASQUE 服务器，来自 `DATA_DIR/masque`。 |
| `wui firewall-sync DATA_DIR` | `wui-firewall.service`，root | 在启用的 ufw 或 firewalld 中放行隧道端口。 |

## 信号 {#signals}

| 信号 | 效果 |
|---|---|
| `SIGHUP`（`systemctl reload wui`） | 按存储配置重启每条隧道，不停面板。 |
| `SIGTERM` / `SIGINT`（`systemctl stop wui`） | 停面板，隧道保持运行。 |
