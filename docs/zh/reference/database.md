---
description: "W-UI 数据库的位置（SQLite 或 PostgreSQL）、其中的每张表、备份携带的可移植转储格式，以及如何安全查看。"
---

# 数据库 {#database}

本页描述 W-UI 的数据库：它运行的两种引擎、每张表及其内容、备份携带的可移植转储、结构如何升级，以及如何自行读取数据而不弄坏任何东西。

## 数据库的用途 {#what-the-database-is-for}

**数据库**是程序保存记录的地方。W-UI 把所知一切都存在里面：客户、其设备和密钥、隧道、代理商、设置、用量历史。它是**唯一事实来源**：内核中的防火墙规则和隧道设置每两秒从它重建（见[限制如何执行](/zh/reference/how-it-works)），因此数据库怎么说，服务器就怎么做。

## 两种引擎 {#the-two-engines}

| 引擎 | 适用 | 位置 |
|---|---|---|
| **SQLite**（默认） | 客户在几千以内的任何面板。无需安装或运行任何东西。 | 单个文件 `/var/lib/wui/wui.db`，面板运行时带有 `-wal` 和 `-shm` 伴随文件。仅面板自己的用户可读。 |
| **PostgreSQL** | 大型面板，用量写入速率超出单文件承受时。 | 同机或别处的服务器。连接串为 `/etc/wui/db.env` 中的 `WUI_DB_SOURCE`，仅 root 可读。 |

安装时用 `--db postgres` 选择 PostgreSQL，或之后从 `w-ui` → 25（**PostgreSQL**）→ 1（安装服务器和 `wui` 数据库）和 2（**Migrate SQLite -> PostgreSQL**）。第 10 项可迁回。引擎由 `WUI_DB_DRIVER` 决定（见[配置](/zh/reference/configuration)）。持续集成会安装并测试两者。

## 数据表 {#tables}

面板创建的所有表。表名是 `internal/database/model` 中模型名的复数下划线形式。

| 表 | 内容 |
|---|---|
| `nodes` | 本面板及其管理的每台服务器：W-UI 面板、3x-ui 和 Pasarguard 节点，及其地址、令牌哈希和最近一次探测。 |
| `interfaces` | 隧道：名称、协议、端口、子网、模式、密钥、AmneziaWG 参数、OpenVPN 的 CA 和服务器证书、隐蔽传输，以及各协议自身设置。 |
| `clients` | 客户：名称、额度、用量、到期日或时长、设备限制（`device_limit`）、重置周期、限速、状态、订阅令牌、Telegram id、所有者。 |
| `accounts` | 每个客户设备在每条隧道上一行：其密钥或登录信息、地址、传输密钥、最近握手。 |
| `user_subs` | 多人套餐中各个用户的链接：每个用户一行，按名称。 |
| `traffic_samples` | 用量历史。 |
| `ip_leases` | 哪个隧道地址分给了哪个设备。 |
| `admins` | 所有者、管理员和代理商：bcrypt 密码哈希、第二因素、角色、上限及是否启用。 |
| `admin_interfaces` | 每个代理商或管理员可在哪些隧道上销售。 |
| `admin_menu_permissions` | 所有者允许每个管理员访问哪些页面。 |
| `api_tokens` | 所有者机器令牌（`wui_`）的哈希。 |
| `operator_tokens` | 操作员自己令牌（`wuo_`）的哈希，含到期和最近使用时间。 |
| `operator_actions` | 管理员和代理商改了什么：动作及结果，绝不含发送内容。保留 90 天。 |
| `capacity_accounts` | 每个操作员的用户数和令牌：已分配、使用中、转交。 |
| `capacity_entries` | 这些数字的每次变动；每个数字是其条目之和。 |
| `groups` | 分组及其备注。 |
| `client_groups` | 谁在哪个分组：每客户每分组一行。 |
| `account_endpoints` | 每个设备最近从哪里出现，用于共享检测。 |
| `sharing_events` | 共享历史：设备每次从多处出现或被拒的记录，客户删除后仍保留。 |
| `outbounds` | 离开服务器的途径：WireGuard 跳板、代理、服务商跳板，以及内置的 `direct` 和 `blocked`。 |
| `outbound_subs` | 出站订阅：按计划拉取并产生出站的 URL。 |
| `balancers` | 把流量分散到多个出站的标签。 |
| `routing_rules` | 路由规则，按评估顺序。 |
| `hosts` | 按隧道下发给客户的公网地址。 |
| `settings` | 所有面板设置，以 `key` / `value` 存储。每个键见[配置](/zh/reference/configuration#panel-settings-settings-table)。 |
| `schema_migrations` | 此数据库经过了哪些结构迁移。 |

会话签名密钥和备份密码不在数据库中：它们是 `/var/lib/wui/keys/` 中的文件，因此被盗的备份两者都不带。

## 结构升级 {#schema-upgrades}

启动时面板添加其模型新增的表、列和索引，然后逐个执行一次编号迁移，记录在 `schema_migrations` 中。从不删除任何东西，因此旧备份可恢复到新面板。面板不再使用的设置在启动时移除（目前：`auth.jwt_secret`）。

## 转储格式 {#the-dump-format}

备份尽可能把数据库携带两次：SQLite 文件本身，以及可恢复到任一引擎和更新版 W-UI 的**可移植转储**。PostgreSQL 上转储是唯一副本。它边读边写，一次一张表，来自同一个只读快照，因此即使客户在变动也保持一致。

归档内转储分段存放在 `wui-dump/` 下（`00001.jsonl`, `00002.jsonl`, …，每段最多 8 MiB）；按顺序读即为一个 JSON 行流：

```
{"wui":"dump","format":2,"version":"3.2.1","driver":"postgres","takenAt":"..."}
{"table":"clients","columns":["id","name",...]}
[1,"alice",...]
{"end":"clients","rows":1,"sha256":"..."}
...
{"complete":true,"tables":24,"rows":12345}
```

| 行 | 含义 |
|---|---|
| 头部 | 总在首行，以 `{"wui":"dump"` 开头。`format` 为 `2`；读取器拒绝更新的格式。 |
| `{"table":…,"columns":[…]}` | 一张表开始；按顺序给出列名。 |
| `[…]` | 一行数据，值按列顺序。字符串、布尔和 `null` 为 JSON；数字按存储原样；时间为带纳秒的 RFC 3339；字节为 `{"b":"<base64>"}`。 |
| `{"end":…,"rows":N,"sha256":"…"}` | 表结束：行数及其行内容的 SHA-256。 |
| `{"complete":true,…}` | 流完整。 |

加载时逐一核对行数和校验和，并在单个事务中运行：被截断、损坏或篡改的文件会被拒绝，数据库保持原样，绝不半途加载。`wui backup check FILE` 做同样的检查但不恢复。旧版本的归档携带的是 `wui-export.json`（所有表在一个 JSON 文档中），仍可恢复。

## 查看内部 {#looking-inside}

SQLite：

```bash
apt install sqlite3
sqlite3 /var/lib/wui/wui.db '.tables'
sqlite3 -header /var/lib/wui/wui.db 'select id,name,status,quota_bytes,used_bytes from clients;'
```

PostgreSQL：从 `/etc/wui/db.env` 读取 DSN 并用它运行 `psql`。

::: danger 随意读取；仅在面板停止时写入
数据库怎么说面板就怎么执行。仅在面板停止（`systemctl stop wui`）、清楚原因且已先备份时才修改行。几乎所有内容都有能安全修改它的 API 端点；优先用那个。
:::

## 备份 {#backups}

定时备份写到 `/var/backups/wui/`，文件名 `wui-backup-YYYYMMDD-HHMMSS.tar.gz`，设置备份密码时为 `….tar.gz.enc`。**设置 → 备份** 设定频率和保留数量，Telegram 或 Bale 机器人可接收每一份。通过面板或菜单恢复，绝不要手动解包归档：**备份与恢复** → **选择文件**，`w-ui backup` → 2，或 `wui backup restore FILE`。见[备份与恢复](/zh/operations/backup-restore)。

## 迁移到另一台服务器 {#moving-to-another-server}

在新服务器上安装并在那里恢复备份。隧道以相同的密钥和端口启动，因此一旦 DNS 或端点地址指向新机器，客户配置即可继续使用。见[把面板迁移到另一台服务器](/zh/examples/move-server)。
