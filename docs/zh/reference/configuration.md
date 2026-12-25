---
description: "W-UI 读取的每个环境变量、存于数据库的每个设置键、默认值和限制、谁优先，以及每个文件在哪。"
---

# 配置 {#configuration}

本页列出配置 W-UI 的一切：启动时读取的环境变量、数据库中的设置（**设置** 页所改）、默认值和允许值、它们的优先顺序，以及面板使用的文件和目录。

## 配置住在两处 {#two-places-configuration-lives}

W-UI 没有要编辑并保持同步的配置文件。配置在两处：

1. **环境变量。** 启动时传给程序的命名值，如 `WUI_LISTEN=0.0.0.0:2053`。W-UI 只读 `WUI_` 开头的。安装程序以 `Environment=` 行写入 systemd 单元 `/etc/systemd/system/wui.service`；`/etc/wui/wui.env` 在单元之后读取并覆盖；`/etc/wui/db.env` 存两个数据库变量，仅 root 可读。它们决定面板打开数据库前需要的东西：数据在哪、哪个数据库、如何记日志。
1. **数据库中的设置。** **设置** 页所改的一切以 `settings` 表一行存储（见[数据库](/zh/reference/database)）。多数实时读取；面板监听位置启动时读一次。

## 环境变量 {#environment-variables}

| 变量 | 默认值 | 允许值 | 含义 |
|---|---|---|---|
| `WUI_LISTEN` | `127.0.0.1:2096` | `host:port`，非空 | 面板服务地址。安装程序设随机空闲端口。 |
| `WUI_OWNER_LISTEN` | (empty) | `host:port`，不同于 `WUI_LISTEN` | 仅所有者的第二地址（安装 `--owner-port`；设置中 **Owner port**）。`WUI_LISTEN` 随后服务管理员和代理商：所有者页面在那里回 `404`，所有者只在此登录。各端口有自己的会话 cookie 和登录限速。空：所有人一端口。 |
| `WUI_BASE_PATH` | `/` | 字母、数字和 `- _ . ~` 的单段；非 `api` | 整个面板应答的秘密 URL 前缀。`xyz`、`/xyz`、`/xyz/` 都表示 `/xyz/`。之外一律 `404`，含登录页。 |
| `WUI_TLS_CERT` / `WUI_TLS_KEY` | (empty) | 两者都给或都不给；构成配对的现有文件 | 用此证书和密钥提供 HTTPS。启动时检查：不匹配则面板带消息停止，而非让每个连接失败。 |
| `WUI_TRUSTED_PROXIES` | `127.0.0.0/8`, `::1/128` | 逗号分隔地址或 CIDR | 可设置 `X-Forwarded-For` 等转发头的机器。解析不了的条目记日志并跳过。 |
| `WUI_DATA_DIR` | `./data`（安装程序：`/var/lib/wui`） | 目录 | SQLite 数据库和面板状态。 |
| `WUI_DB_DRIVER` | `sqlite` | `sqlite`, `postgres` | 数据库引擎。 |
| `WUI_DB_SOURCE` | SQLite 为 `<data dir>/wui.db` | 文件路径或 PostgreSQL DSN | 数据库位置。`postgres` 必填。处处显示时密码替换为 `redacted`。 |
| `WUI_BACKUP_DIR` | `<data dir>/backups`（安装程序：`/var/backups/wui`） | 目录 | 定时备份去处。在数据目录外，删数据不删副本。 |
| `WUI_COLLECT_INTERVAL` | `2s` | Go 时长，至少 `1s` | 读用量和评估限制的频率。配额精度与之无关：周期之间由内核执行。 |
| `WUI_DEFAULT_LOCALE` | `en` | `en`, `fa`, `zh`, `ru`, `tr` | 新管理员界面语言。 |
| `WUI_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` | 日志多少。 |
| `WUI_LOG_FORMAT` | `text` | `text`, `json` | 日志行格式。 |
| `WUI_PPROF` | (empty, off) | `host:port` | 用于查泄漏或卡死的分析服务器（Go pprof）。无需登录：仅给回环地址如 `127.0.0.1:6060`，用后移除。 |
| `WUI_DEBUG` | (empty) | 区域列表、`all` 或 `true`/`false` | 见下。 |
| `WUI_SIGNING_KEY` | (empty) | `wui keygen` 打印的值 | 仅 `wui sign` 读取以签发布构建。面板从不读。 |

### `WUI_DEBUG` {#wui-debug}

`WUI_DEBUG` 按值有两种含义：

- **逗号分隔的区域列表**或 `all`，为面板这些部分开调试行，与 `WUI_LOG_LEVEL` 无关。区域为 `capacity`（单位取、给、拒）、`traffic`（用量写入）、`cutoff`（结束客户及原因）、`limit`（连接计数和暂缓）、`nodes`（发给节点和节点所说）和 `bot`（Telegram 和 Bale 机器人）。例：`WUI_DEBUG=capacity,cutoff`。关闭时无可测开销，且任何行不带密码、令牌、密钥或链接。
- **`true`**：数据库层记录每条 SQL 语句及其值，含密钥和令牌。仅开发用，绝不在有真实客户的服务器上。

### 启动错误 {#errors-at-start}

面板无法使用的值在启动时停住它并在 `journalctl -u wui` 写一行，如 `config: WUI_COLLECT_INTERVAL is 500ms, minimum is 1s`。所有此类消息见[错误信息 → 启动面板](/zh/reference/errors#starting-the-panel)。

## 哪个值优先 {#which-value-wins}

面板在哪应答（监听地址、端口、所有者端口、基础路径、证书、受信任代理），顺序为：

1. 设置页经 **设置 → 常规**、`PUT /api/settings` 或 `wui setting set` 保存的。
1. `/etc/wui/wui.env`。
1. 单元的 `Environment=` 行。
1. 上述默认值。

保存值为空则保留环境值。因此面板中改的端口在重装后仍在，环境只是全新安装所用。这些保存值下次启动生效：在面板按 **重启**（`POST /api/panel/restart`）或运行 `systemctl restart wui`。`wui setting show` 打印结果。

## 面板设置（`settings` 表） {#panel-settings-settings-table} {#panel-settings-settings-table}

每行一个 `key` 和文本 `value`。**JSON** 列是 `GET` / `PUT /api/settings` 中字段名。解析不了的存储值被忽略，因此一行坏值不会停面板。

### 访问与显示 {#access-and-display}

| 键 | JSON | 默认值 | 限制 | 含义 |
|---|---|---|---|---|
| `panel.listen` | `webListen` | (environment) | IP 地址 | 监听 IP。下次启动生效。 |
| `panel.domain` | `webDomain` | (empty) | | 面板域名。 |
| `panel.port` | `webPort` | (environment) | 0 到 65535 | 面板端口。下次启动生效。 |
| `panel.ownerPort` | `ownerPort` | 0 (none) | 0 到 65535，非面板端口 | 仅所有者端口。下次启动生效。 |
| `panel.basePath` | `webBasePath` | (environment) | 单段，如 `/panel/` | 秘密路径。下次启动生效。 |
| `panel.certFile` / `panel.keyFile` | `webCertFile` / `webKeyFile` | (environment) | | TLS 对。下次启动生效。 |
| `panel.trustedProxies` | `trustedProxyCIDRs` | (environment) | 地址或 CIDR，逗号分隔 | 谁可设转发头。 |
| `panel.sessionMinutes` | `sessionMaxAge` | 720 | 1 到 525600 | 登录时长（分钟）。`panel.sessionHours` 是旧单位，读一次用于迁移。 |
| `panel.defaultLocale` | `defaultLocale` | `WUI_DEFAULT_LOCALE` | `en`, `fa` | 默认界面语言。 |
| `panel.outbound` | `panelOutbound` | (empty: direct) | 出站标签 | 面板自身流量经它离开。 |
| `panel.pageSize` | `pageSize` | 25 | 0 到 1000；0 全部显示 | 表格每页行数。 |
| `panel.timeLocation` | `timeLocation` | (empty: server's zone) | IANA 时区，如 `Asia/Tehran` | 计划任务时区。 |
| `panel.datepicker` | `datepicker` | `gregorian` | `gregorian`, `jalalian` | 日期所用日历。 |
| `panel.expireDiffDays` | `expireDiff` | 3 | 0 或更大 | 剩余天数到此客户算即将用完。 |
| `panel.trafficDiffGB` | `trafficDiff` | 1 | 0 或更大 | 剩余 GB 到此算即将用完。 |
| `panel.informEnable` / `panel.informURI` | `externalTrafficInformEnable` / `externalTrafficInformURI` | off | URI 以 `http://` 或 `https://` 开头 | 每次采集 POST 到此地址。 |

### 新客户默认值 {#defaults-for-new-customers}

| 键 | JSON | 默认值 | 限制 |
|---|---|---|---|
| `client.defaultQuotaBytes` | `defaultQuotaBytes` | 0 (unlimited) | 字节 |
| `client.defaultExpiryDays` | `defaultExpiryDays` | 0 (never) | 0 到 3650 |
| `client.defaultDeviceLimit` | `defaultDeviceLimit` | 1 | 1 到 64 |
| `client.defaultRateBitsPerSec` | `defaultRateBitsPerSec` | 0 (no speed limit) | 比特每秒 |
| `client.defaultResetCycle` | `defaultResetCycle` | `none` | `none`, `daily`, `weekly`, `monthly` |
| `client.defaultInterfaceId` | `defaultInterfaceId` | 0 (none) | 隧道 id |

### Telegram 机器人（`notify.*`） {#telegram-bot-notify}

| 键 | JSON | 默认值 | 含义和限制 |
|---|---|---|---|
| `notify.enabled` | `notifyEnabled` | off | 开启时需聊天 id。 |
| `notify.botToken` | `notifyBotToken` | | 只写：回读为 `********`；发 `********` 保留原值。 |
| `notify.chatId` | `notifyChatId` | | 消息去处。 |
| `notify.kinds` | `notifyKinds` | none | 要发送的事件种类，逗号分隔。 |
| `notify.lang` | `notifyLang` | `en` | `en` 或 `fa`。 |
| `notify.apiServer` | `notifyAPIServer` | (Telegram's own) | 替代 `api.telegram.org`；以 `http://` 或 `https://` 开头。 |
| `notify.runTime` | `notifyRunTime` | `@daily` | 定期报告时间：crontab 行或 `@hourly`、`@daily`、`@weekly`、`@monthly`、`@every 30m`。 |
| `notify.backup` / `notify.backupTime` | `notifyBackup` / `notifyBackupTime` | off | 按此计划把数据库发到聊天（格式相同；间隔不小于 10 分钟；开启时必填）。 |
| `notify.cpuThreshold` / `notify.memoryThreshold` / `notify.outboundDownThreshold` | `notifyCPUThreshold` / `notifyMemoryThreshold` / `notifyOutboundDownThreshold` | 80 / 80 / 50 | 百分比 0 到 100。与 Bale 机器人共享。 |
| `notify.backupLastAt` / `notify.backupLastSchedule` | | | 机器人保存：上次自动备份时间和所用计划。 |

### Bale 机器人（`bale.*`） {#bale-bot-bale}

Bale 是机器人 API 与 Telegram 一致的伊朗通讯软件。其键在自己的机器人和聊天上与 Telegram 键对应：`bale.enabled`（`baleEnabled`，需聊天 id）、`bale.botToken`（`baleBotToken`，只写）、`bale.chatId`（`baleChatId`）、`bale.kinds`（`baleKinds`）、`bale.lang`（`baleLang`，默认 `fa`）、`bale.runTime`（`baleRunTime`，默认 `@daily`）、`bale.backup` / `bale.backupTime`（`baleBackup` / `baleBackupTime`，默认 `@daily`），以及机器人保存的 `bale.backupLastAt` / `bale.backupLastSchedule`。

### 邮件（`mail.*`） {#email-mail}

| 键 | JSON | 默认值 | 限制 |
|---|---|---|---|
| `mail.enabled` | `mailEnabled` | off | 开启时须有服务器、发件地址（或用户名）和收件人。 |
| `mail.host` / `mail.port` | `mailHost` / `mailPort` | / 587 | 端口 0 到 65535 |
| `mail.username` / `mail.password` | `mailUsername` / `mailPassword` | | 密码只写，同机器人令牌 |
| `mail.from` / `mail.fromName` / `mail.to` | `mailFrom` / `mailFromName` / `mailTo` | | |
| `mail.encryption` | `mailEncryption` | `starttls` | `starttls`, `tls`, `none` |
| `mail.kinds` | `mailKinds` | none | 要邮件的事件 |

### 备份 {#backups}

| 键 | JSON | 默认值 | 限制 |
|---|---|---|---|
| `backup.everyHours` | `backupEveryHours` | 24 | 0 到 720；0 关闭 |
| `backup.keep` | `backupKeep` | 7 | 0 到 365 |

备份密码不是设置：它是 `/var/lib/wui/keys/` 中文件 `backup.password`，从不在数据库或备份里。用 `PUT /api/backups/password` 设置（至少 10 字符）。

### 订阅服务（`sub.*`） {#subscription-service-sub}

在 **订阅** 设置页或 `PUT /api/subscription` 设置。

| 键 | JSON | 含义 |
|---|---|---|
| `sub.enabled` | `enabled` | 提供客户链接。 |
| `sub.path` | `path` | 服务应答处，默认 `/subscribe/`。下一请求生效。 |
| `sub.host` | `host` | 写入链接的主机；空为访问面板所用地址。 |
| `sub.title` | `title` | 应用显示的配置档名。 |
| `sub.updateHours` | `updateHours` | 告诉应用多久重拉。 |
| `sub.reverseProxyUri` | `reverseProxyUri` | 前置代理时公开前缀。 |
| `sub.listen` / `sub.port` / `sub.certFile` / `sub.keyFile` | `listen` / `port` / `certFile` / `keyFile` | 独立监听器（端口 0：面板的）。启动时生效。 |
| `sub.encode` | `encode` | 文本订阅 base64 返回。 |
| `sub.supportUrl` / `sub.profileUrl` / `sub.announce` | `supportUrl` / `profileUrl` / `announce` | 客户应用中显示。 |
| `sub.template` | `template` | 客户浏览器页面外观。 |
| `sub.former` | `former` | 最多 5 个仍应答的旧地址，使旧链接可用。 |

### 路由（`routing.*`） {#routing-routing}

在 **路由** 页或 `PUT /api/routing` 设置：`routing.blockBitTorrent`、`routing.blockIps`、`routing.blockDomains`、`routing.blockPorts`、`routing.directIps`、`routing.directDomains`、`routing.defaultOutbound`、`routing.ipv4Domains`、`routing.failClosed`、`routing.splitMode`、`routing.splitList`、`routing.splitOutbound`。见[路由](/zh/panel/routing)。

### 面板自己保存的 {#kept-by-the-panel-itself}

由面板而非表单写入。勿编辑。

| 键 | 内容 |
|---|---|
| `engine.settings` | 引擎设置的单一 JSON 文档（`GET` / `PUT /api/engine`）。 |
| `provider.warp`, `provider.nord`, `provider.pia` | WARP 设备及 NordVPN、PIA 账户。 |
| `nodes.mtls_ca_cert`, `nodes.mtls_ca_key`, `nodes.mtls_client_cert`, `nodes.mtls_client_key` | 本面板节点授权凭证和客户端证书。 |
| `nodes.mtls_trust_ca` | 管理面板须出示的授权凭证（`POST /api/nodes/mtls/trust`）。 |
| `nodes.panelTag` | 本面板在 3x-ui 和 Pasarguard 节点上的标记。 |
| `sharing.historyImport` | 服务器日志已回读入共享记录。 |
| `usage.files_since` | 按文件用量计数开始时间。 |

`auth.jwt_secret` 已退役：自 3.0 起会话密钥是文件 `/var/lib/wui/keys/session.key`，该行在启动时删除。

## 路径 {#paths}

| 路径 | 内容 |
|---|---|
| `/usr/local/bin/wui` | 面板。 |
| `/usr/local/bin/w-ui` | 菜单。 |
| `/etc/systemd/system/wui.service` | 单元。`wui-l2tp`、`wui-firewall` 和 `wui-update` 是旁边的 root 助手。 |
| `/etc/wui/` | `wui.env`, `db.env`, `certs/`, `install-result.env`。 |
| `/var/lib/wui/` | `wui.db`, `keys/`, `openvpn/`, `l2tp/`, `geoip/`, `hops/`, `history.gob`。 |
| `/var/lib/wui/keys/` | 会话签名密钥和备份密码。从不归档，从不被恢复覆盖。 |
| `/var/backups/wui/` | 定时备份。 |
| `/var/log/wui/` | fail2ban 封禁日志。 |
| `/root/.acme.sh/` | acme.sh 及其续期状态。 |

## 演练：把面板换端口 {#walkthrough-move-the-panel-to-another-port}

1. 打开 **设置 → 常规**，设端口并保存。或在服务器：`wui setting set --port 2087`。
1. 重启面板：**重启** 按钮，或 `systemctl restart wui`。
1. 打开新地址。`wui setting show` 以 `listen`、`port` 和 `basePath` 打印。
1. 有防火墙时先开新端口：`w-ui` → 23。
