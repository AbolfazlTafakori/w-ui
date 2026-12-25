---
description: "W-UI 如何组成：从 HTTP API 到内核的分层、哪个包负责什么，以及每次改动都受测试约束的规则。"
---

# 架构 {#architecture}

本页面向开发者。描述 W-UI 代码如何组织：从 HTTP API 到 Linux 内核的分层、哪个包负责哪条规则，以及测试套件对每次改动强制执行的架构规则。

W-UI 是一个 Go 二进制。它把一切存在一个数据库里，一个循环让内核与之一致。本页是地图：每样东西住在哪，以及让它留在那里的规则。这些规则由 `internal/archtest/arch_test.go` 在每次 `go test ./...` 时检查，因此违反规则的改动在 CI 中失败，而非在审查中。

## 分层 {#the-layers}

每层只使用它下面的层。

```
 Entry points      api (HTTP)   tgbot   cmd/wui (CLI and the start)   web (Vue)
 ─────────────────────────────────────────────────────────────────────────────────
 Reporting         oversight: the security audit, the daily report, reminders
 ─────────────────────────────────────────────────────────────────────────────────
 Domain services   service: customers, tunnels, subscriptions, groups, the engine
                   operators: the owner, administrators and resellers, sign-in
                   fleet: the nodes as the panel keeps them, and what each is sent
                   egress: outbounds, providers, balancers, routing rules
                   nodes: probing and syncing the other servers
                   endpoints: the addresses customers' files point at (hosts)
                   panelconf: the panel's own settings
 ─────────────────────────────────────────────────────────────────────────────────
 Applying it       reconciler: the loop that makes the kernel match the database
                   backend + one driver per protocol, sharing agentkit
                   enforce (nftables), shaper (tc), routing (fwmark, hops)
 ─────────────────────────────────────────────────────────────────────────────────
 Data              database (+ model, numbered migrations), scope, ipam, backup
 ─────────────────────────────────────────────────────────────────────────────────
 Small pieces      fault, listfield, tunnelport, idset, optional, membership,
                   keyfile, wgkey, totp, certfile, each protocol's conf package,
                   devguide, handover (a node handing its own customers over)
```

**root 代理进程**（`l2tpagent`，`wui-l2tp` 服务）与面板分开以 root 运行，因为 pppd、strongSwan 和 ocserv 需要 root。面板从不需要。两者通过数据目录中的文件通信：面板写每条隧道应有的样子，代理每秒写回报告。`agentkit` 是面板这一侧。

代理入站有同样模式的自有 root 代理进程：`internal/xrayagent`、`internal/singboxagent` 和 `internal/masqueagent`。`internal/xraygen` 和 `internal/singboxgen` 写引擎配置，`internal/xraylink`、`internal/sblink` 和 `internal/masquelink` 写客户导入的内容。

## 各层可做什么 {#what-each-layer-may-do}

- **入口点读取、检查是谁在问、应答。** 处理器解码请求、调用服务、写结果。放在处理器里的规则，机器人、CLI 和节点同步都不会遵守。`api` 从不查询数据库；只有 `api.go` 为构建服务而提到它。
- **领域服务拥有自己的规则。** 代理商期限从首次登录开始属于 `operators.Admins`；关闭每条隧道属于 `service.DataPlane`。一条规则，一处。
- **服务的失败有种类。** `fault.ErrInvalid`、`fault.ErrNotFound` 和 `fault.FieldError`（指明表单字段）就是 API 转成 400、404 和相应输入下消息的东西。
- **代理商的查询会为其收窄。** `scope` 给客户、设备和分组的每个查询加上所有者。这些表上的原生 SQL 被拒绝，除非调用处在证明自己按所有者收窄后为其担保（`scope.Vouch`）。
- **数据库只增长。** 表每次启动按模型增加列和索引；更早版本创建的任何东西都不移除（`additive_test.go`，对照 1.0 起每个版本写出的数据库）。更多改动是 `database/migrate.go` 中的编号迁移，运行一次并记入 `schema_migrations`。
- **JSON 是一个决定。** 模型即 API 的应答内容，因此每个模型的 JSON 固定在 `model/testdata/json-shape.golden`，路由和可访问者固定在 `api/testdata/routes.golden`，完整应答在 `cmd/wui/testdata/contract`。任何改变都会失败，直到用 `-update` 重写金标文件并审查差异。

## 测试强制的规则 {#the-rules-the-tests-enforce}

| 规则 | 原因 |
|--|--|
| 没有包导出持有函数的变量 | 从别处设置的钩子决定一个包做什么，最后设置者胜出。依赖应交给需要它的实例。 |
| 只有 `cmd/wui` 写其他包的变量 | 普通设置（文件放哪）在启动时设一次，早于任何读取。 |
| 没有隧道驱动导入另一个 | 驱动共用的在 `backend/agentkit`，使改一个协议不会弄坏另一个。 |
| `api` 不查询数据库 | 见上：处理器问服务。 |
| `egress`、`fault`、`listfield`、`tunnelport`、`backend`、`idset`、`optional`、`membership`、`endpoints`、`panelconf` 和 `handover` 不导入 `service`、`operators` 或 `fleet` 中任何一个 | 领域建在它们之上，而非相反。 |
| `service`、`operators` 和 `fleet` 互不导入 | 它们是兄弟。一方需要另一方的东西，是它声明的小接口（`operators.Customers`，由 `service.Clients` 实现）或更下层的包（`membership`，其函数接收调用者的事务，使代理商客户在删除代理商的同一事务中移交）。 |
| `service` 和 `egress` 不导入 `oversight` | 汇报面板的东西读它；从不被回调。 |
| 不丢弃任何数据库错误（`TestNoDatabaseErrorIsIgnored`） | `_ = db.Find(&x).Error` 在数据库忙时凭空造出答案。 |

## 仍是一个包的部分及原因 {#what-is-still-one-package-and-why}

`service` 仍含客户、隧道、订阅、分组、引擎页面和 3x-ui、Pasarguard 一侧，不含测试约 16 000 行。下一步分离的是客户和隧道，而它们不能靠移动文件分开：

- 客户一侧在一处自己驱动隧道服务（`Interfaces`、`CreateInterfaceInput`），并以隧道自己的失败（`ErrPoolExhausted`、`ErrDeviceLimit`）及其 AmneziaWG 预设应答。
- 隧道一侧读取谁在线（`onlineWithin`）和客户的文件用量。
- `xui.go` 和 `subscription.go` 横跨两边：各方使用其一部分。

分开它们意味着双向各一个小接口、3x-ui 代码一分为二，且都在构建客户配置的路径上。那是应单独设计和测量、对照从 2.6.4 起逐字节一致升级来做的改动，而非当作一次搬移。

## 装配 {#wiring}

`cmd/wui/main.go` 的 `run` 是按顺序的启动过程，每步是 `start.go` 中的函数。每个长寿对象在那里创建一次并交给使用者：一个 `service.Clients`、一个 `service.Interfaces`、一个 `egress.Tuning`（引擎页面操纵的）、一组负载均衡器。测试自建，未给出的（`SetLive`、`SetRemote`）回落到 CLI 会有的值。

## 观察运行 {#watching-it-run}

`GET /api/health` 对可用性检查器返回 `200` 或 `503`；`GET /api/metrics` 是给已登录者的 Prometheus 文本：每条隧道、循环上次运行、失败的用量写入、节点、备份。

## 新东西放哪 {#where-to-put-a-new-thing}

- **关于客户、隧道、操作员或节点的新规则**：拥有该表的服务（`service`、`operators`、`fleet`）上的方法，并在该包中加测试。
- **新端点**：`api/routes.go` 表中一项（它自带文档）、调用服务的处理器，以及 `go test ./internal/api -run TestTheRouteTable -update`。
- **新协议**：`internal/backend` 中与 `wgdriver` 等并列的驱动包，实现 `backend.Backend`，在 `cmd/wui` 注册，若由 root 代理运行则用 `agentkit`。
- **新列**：加在模型上，仅当 API 应显示它时带 JSON 标签，然后 `go test ./internal/database/model -update` 并看差异。
- **改旧数据**：列表末尾新增编号迁移，写成运行两次也不改变任何东西。

## 覆盖率下限 {#coverage-floors}

守护登录、代理商隔离、备份和计费的包在 `scripts/coverage-floor.sh` 中有覆盖率下限；低于它 CI 失败。

| 包 | 下限 | 守护内容 |
|---|---|---|
| `internal/radiusd` | 85% | IKEv2 或 OpenConnect 登录放谁进来 |
| `internal/scope` | 80% | 代理商只看到自己的客户 |
| `internal/keyfile` | 60% | 会话密钥和备份密码 |
| `internal/backup` | 70% | 加密归档和恢复 |
| `internal/database` | 50% | 迁移和可移植转储 |
| `internal/backend/agentkit` | 50% | root 代理进程的面板一侧 |
| `internal/listfield` | 95% | 存在单一字段中的列表（标签、域名、地址） |

加测试后提高下限欢迎；降低下限须经审查决定。
