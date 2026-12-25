---
description: "W-UI HTTP API 的每个端点：如何登录或使用令牌、谁可以调用什么、请求、应答和错误的形态，以及完整路由表。"
---

# API {#api}

本页是面板 HTTP API 的完整参考：程序如何登录、哪类调用者可访问各端点、请求和应答长什么样、错误如何返回，以及面板注册的全部 202 条路由（按作用对象分组）。

## API 是什么，为什么要用 {#what-an-api-is-and-why-you-would-use-it}

**API**（应用程序接口）是让程序而非人使用面板的方式。您的脚本发送 HTTP 请求，例如“创建名为 Ali、10 GB 的客户”，面板以 JSON（程序易读的纯文本格式）应答。可用于从自己的商店或机器人销售、批量创建客户，或从监控系统观察面板。

面板自己的 Web 界面用的正是这套 API。不存在界面能用而调用者不能用的私有通道，因此能点的，程序都能做。

## 地址 {#the-address}

每个端点都在面板的秘密路径（**base path**，`WUI_BASE_PATH` 或 **设置 → 常规**）之下，再加 `/api/`。若面板在 `https://vpn.example.com:2053/k3x9/`，客户列表在：

```
https://vpn.example.com:2053/k3x9/api/clients
```

客户订阅链接是例外：它们在 base path 之外、订阅路径上提供（默认 `/subscribe/`，即 `/subscribe/<token>`），使面板秘密路径从不交给客户。见[订阅](#subscription-links-outside-api)。

::: tip 面板自带文档
面板侧边栏的 **API** 按组列出每个端点，带示例请求体和含您访问面板所用地址的 `curl` 命令。`GET /api/docs`（需登录）以 JSON 返回同样内容：`baseUrl`、`groups`（各含 `name` 和 `routes`）和 `auth`。它由注册路由的同一张表构建，因此只能描述存在的端点。本页也由该表生成并对照 `internal/api/testdata/routes.golden` 检查。
:::

## 登录 {#signing-in}

证明身份有两种方式。

### 1. API 令牌（用于脚本） {#_1-an-api-token-for-scripts}

**令牌**是代替密码的长随机秘密。每个请求在 `Authorization` 头中发送：

```
Authorization: Bearer wui_…
```

有两种：

| 前缀 | 谁签发 | 能访问什么 |
|---|---|---|
| `wui_` | 所有者：安装程序打印一个（并写入 `/etc/wui/install-result.env`）、**设置 → 认证 → API 令牌**、`POST /api/tokens` 或 `wui token issue --name NAME`。 | 所有者能访问的一切，标为需要登录者本人的路由除外（见下）。这也是一个面板把另一个作为[节点](/zh/panel/nodes)管理时用的令牌。所有者有自己端口时，操作员端口上不接受它。 |
| `wuo_` | 操作员：`POST /api/operator/tokens`。管理员从管理员的令牌容量中为自己或其代理商签发；所有者可为任何人；代理商不能签发。 | 该操作员能访问的内容，按每次请求时的状态：被暂停则令牌立即失效。绝不涉及账户、操作员、设置或其他令牌。有效 `days` 天（缺省 90；`0` 永不过期；最多 365）。 |

秘密只显示一次且仅以哈希存储，无法再显示。丢失则撤销并另签。

::: warning 令牌不能做什么
令牌属于机器。代码中标为 **operator** 的路由回应 `403 this needs a signed-in administrator, not an API token`：您自己的账户和两步验证、签发或撤销令牌、备份、注册节点及其信任、面板设置和模板、重启，以及创建、修改、重启或删除隧道——WireGuard 隧道的 PostUp 会在服务器上运行 shell。客户、设备、主机、出站和路由对所有者令牌开放；这正是它的用途。
:::

### 2. 会话（用于浏览器） {#_2-a-session-for-a-browser}

带用户名和密码的 `POST /api/auth/login` 返回 `{"token":"…","expiresAt":"…","admin":{…}}`，同时设置 `HttpOnly` cookie（`wui_bind`；所有者有自己端口时为 `wui_bind_owner` 或 `wui_bind_op`）。之后每个请求**两半都需要**：`Authorization: Bearer …` 中的令牌和 cookie。只保留令牌的脚本会被拒。脚本请改用 API 令牌；必须用会话时请保留 cookie jar：

```bash
curl -c jar -X POST 'https://vpn.example.com:2053/k3x9/api/auth/login' \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"…"}'
# then: curl -b jar -H "Authorization: Bearer <token>" …
```

开启两步验证时，不带 `code` 的登录回应 `{"needCode":true}` 且不建会话；带 `"code":"123456"` 重发。会话持续 **设置 → 会话时长**（默认 720 分钟）。改密码结束所有会话（含当前）。

### 密码错误过多 {#too-many-wrong-passwords}

同一地址 5 次登录失败后，下一次以 `429` 拒绝 30 秒，之后每次失败等待翻倍至 15 分钟。停止失败一小时后该地址被遗忘。消息会说明等多久。

## 谁可以调用什么 {#who-may-call-what}

面板有三类人，外加机器：

- **所有者**，安装面板并控制机器；
- **管理员**，客户方面的第二双手，触及不到服务器设置；
- **代理商**，在所有者设的限制内只看只卖自己的客户；
- **令牌**：下表中指 `wui_` 所有者令牌。操作员的 `wuo_` 令牌访问其操作员可访问的内容。

**谁** 列中：**O** 所有者，**A** 管理员，**R** 代理商，**T** 所有者 API 令牌，**anyone** 无需登录。未列出者回应 `401`（未登录）或 `403`（拒绝）。

另有附加规则：

- 代理商和管理员只能访问自己的客户（管理员另含其代理商的客户）；数据库本身收窄每个列表。
- 所有者在某管理员菜单中取消勾选某页后，该页路由对其拒绝：**Customers** 控制客户、client 和 `GET /api/operator/servers` 路由，**Groups** 控制分组路由，**Resellers** 控制操作员路由。
- `GET /api/operator/sharing`、`GET /api/operator/sharing/history` 和 `GET /api/operator/activity` 需要所有者授予该管理员或代理商该页面。
- 所有者有自己端口（`WUI_OWNER_LISTEN`，**Owner port**）时，每个仅所有者路由在操作员端口回 `404`，无论是否登录。

## 请求与应答 {#requests-and-answers}

- 请求体为 JSON（`Content-Type: application/json`），`POST /api/backups/upload` 例外，它是 `multipart/form-data`，归档在名为 `archive` 的字段。
- 请求体最多 1 MiB；更大回 `413 that request is too large`。
- 未知字段会被拒绝而非忽略：`this request carried a field this server does not know: …. The panel and its interface are probably different versions`。（节点路由接受未知字段，使不同版本面板可互通。）
- 大小以字节计（`quotaBytes`：10 GiB 为 `10737418240`），速度以比特每秒，时间用 RFC 3339（`2026-01-01T00:00:00Z`）。
- 列表端点接受 `page` 和 `perPage`；`GET /api/clients/ids` 跨页返回同一筛选匹配的所有 id。
- 许多批量操作接受 `"dryRun": true`，报告将发生什么且不改动任何东西。

## 错误 {#errors}

失败请求回应含义明确的状态码和 JSON 体：

```json
{"error": "This customer already has a device called \"Phone\"", "field": "name", "code": "invalid"}
```

`field` 仅当错误属于某个输入时出现，便于表单显示在该输入下。

| 状态码 | 含义 |
|---|---|
| `400` | 请求错误；句子说明错在哪。 |
| `401` | 未登录，或令牌/会话无效。 |
| `403` | 已登录，但无权做此事。 |
| `404` | 不存在，或您无权看到。操作员端口上的每个仅所有者路由也是如此。 |
| `413` | 请求体超过 1 MiB。 |
| `429` | 登录失败过多；按消息等待。 |
| `503` | `database.busy`：另一改动占用数据库；什么都没改。应答带 `Retry-After: 5`。 |
| `500` | 面板自身故障。应答给出引用号；完整错误在日志中以其标识（`journalctl -u wui` 中带 `ref=` 的 `request failed` 行）。 |

`code` 值固定，脚本可据此匹配而句子可能变化：`invalid`、`notFound`、`capacity.insufficient`、`tokens.none`、`tokens.insufficient`、`tokens.resellerCannotIssue`、`operator.paused`、`client.deviceLimit`、`interface.addressesExhausted`、`database.busy`、`internal`。每条消息见[错误信息](/zh/reference/errors)。

## 演练：创建客户并取其链接 {#walkthrough-create-a-customer-and-fetch-their-link}

1. 取所有者令牌：服务器上 `wui token issue --name shop`，或 **设置 → 认证 → API 令牌**。复制 `wui_…` 值。
1. 找隧道 id：
   ```bash
   curl -s -H "Authorization: Bearer $TOKEN" https://vpn.example.com:2053/k3x9/api/interfaces
   ```
1. 在隧道 1 和 2 上创建 10 GiB、两设备的客户：
   ```bash
   curl -s -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
     -d '{"name":"Ali","interfaceIds":[1,2],"quotaBytes":10737418240,"deviceLimit":2,"resetCycle":"none","deviceNames":["Phone","Laptop"]}' \
     https://vpn.example.com:2053/k3x9/api/clients
   ```
   应答含新客户及其 `id`。
1. 取要发给他的订阅链接：`GET /api/clients/{id}/subscription`。
1. 之后加 30 天：`POST /api/clients/extend`，带 `{"ids":[ID],"kind":"time","days":30}`。

## 全部路由 {#every-route}

下表是本版本面板注册的每条路由。**作用** 列是面板对该路由的描述，需要请求体时后附示例。

### 认证 {#authentication}

| 端点 | 谁 | 作用 |
|---|---|---|
| `POST /api/auth/login` | anyone | 用用户名和密码换取令牌。仅开启两步验证时需要 code。缺少时回应 {"needCode":true} 且不创建会话。 请求体：`{"username":"admin","password":"…","code":"123456"}` |
| `GET /api/meta` | anyone | 本服务器支持什么，供登录页使用。 |
| `GET /api/i18n/{locale}` | anyone | 某语言的界面字符串。 |
| `GET /api/auth/me` | O A R | 当前登录的管理员。 |
| `PATCH /api/auth/me` | O A R | 修改自己的偏好。 请求体：`{"locale":"fa"}` |
| `POST /api/auth/password` | O A R | 改用户名、密码或两者。所有会话结束（含当前）。 请求体：`{"currentPassword":"…","newUsername":"…","newPassword":"…"}` |
| `POST /api/auth/totp/start` | O A R | 开始登记第二因素。返回密钥和 otpauth URI。确认验证码前什么都不存储。 |
| `POST /api/auth/totp/confirm` | O A R | 证明验证码可用并保存密钥。 请求体：`{"secret":"…","code":"123456"}` |
| `POST /api/auth/totp/disable` | O A R | 关闭第二因素。需再次输入密码，使借来的会话无法移除它。 请求体：`{"password":"…"}` |
| `GET /api/operator/tokens` | O A R | 您自己的 API 令牌；所有者看到每个操作员的，管理员看到自己和其代理商的。不保存秘密，因此不列出：只有用于区分的前缀、到期时间和最后使用时间。 |
| `POST /api/operator/tokens` | O A R | 签发 API 令牌：管理员从其令牌容量中为自己或某代理商签发；所有者可为任何人。代理商不能签发：403。每签发一个花掉管理员一个令牌，撤销不退。它能访问其操作员可访问的内容（按每次请求时状态，暂停则立即停止），绝不涉及账户、操作员、设置或其他令牌。days：缺省 90，0 为永不，最多 365。秘密只返回一次且仅以哈希存储。 请求体：`{"name":"shop","days":90,"forAdminId":0}` |
| `DELETE /api/operator/tokens/{id}` | O A R | 撤销 API 令牌：自己的；所有者可撤销任何人的；管理员可撤销其代理商的。 |

### 客户 {#customers}

| 端点 | 谁 | 作用 |
|---|---|---|
| `GET /api/clients` | O A R T | 列出客户。接受 page、perPage、search、status、group 和 sort。 |
| `POST /api/clients` | O A R T | 创建客户及其设备。interfaceIds 是该客户可用的每台服务器；额度、到期和设备限制在它们间共享，某台被封时其余用同一购买继续工作。单服务器仍可用 interfaceId。设 startOnFirstUse 和 durationDays 使计时从首次连接开始。 请求体：`{"name":"Ali","interfaceIds":[1,2],"quotaBytes":10737418240,"deviceLimit":2,"resetCycle":"none","deviceNames":["Phone","Laptop"]}` |
| `GET /api/clients/{id}` | O A R T | 一个客户及其设备。 |
| `GET /api/clients/{id}/profiles` | O A R T | 一次性返回客户持有的每个设备的每份配置。即 GET /api/devices/{id}/profiles 对每个设备所给内容的合并：客户、每条隧道及其主机只读一次而非每设备一次。 |
| `PATCH /api/clients/{id}` | O A R T | 修改客户套餐、状态或可达服务器。发送 interfaceIds 会替换服务器集合：新增的为其每个设备签发凭据，移除的删除凭据。用量和到期不动。 请求体：`{"quotaBytes":21474836480,"status":"active","interfaceIds":[1,3]}` |
| `DELETE /api/clients/{id}` | O A R T | 删除客户并释放其地址。 |
| `POST /api/clients/{id}/devices` | O A R T | 在该客户可达的每台服务器上签发另一设备。每台服务器返回一个账户。设备限制按设备计而非账户。 请求体：`{"name":"Tablet"}` |
| `POST /api/clients/{id}/rotate-keys` | O A R T | 为该客户文件签发新凭据：新的 WireGuard 密钥对和预共享密钥、新 OpenVPN 密码。此前发出的一切几秒内失效。地址、用户名和用量保留。空请求体轮换所有文件；user 限定到某用户的文件，protocol 限定某种类，accountIds 指定文件，subToken 同时轮换订阅链接。 请求体：`{"accountIds":[],"user":0,"protocol":"","subToken":false}` |
| `POST /api/clients/{id}/reset` | O A R T | 把某客户用量归零。 |
| `GET /api/clients/{id}/configs` | O A R T | 每个设备的配置打包为 zip。加 ?format=base64 或 ?format=plain 改为订阅格式。 |
| `POST /api/clients/bulk` | O A R T | 一次启用、停用、重置或删除多个。 请求体：`{"action":"disable","ids":[1,2,3]}` |
| `POST /api/clients/servers/attach` | O A R T | 给所选客户这些服务器，保留已有的。是添加而非替换：客户保留原有每台，因为拥有多台的理由是一台被封时还有其余。 请求体：`{"ids":[1,2,3],"interfaceIds":[2]}` |
| `POST /api/clients/servers/detach` | O A R T | 从所选客户移除这些服务器。会导致无任何服务器者被拒绝并列名。 请求体：`{"ids":[1,2,3],"interfaceIds":[1]}` |
| `POST /api/clients/adjust` | O A R T | 一次延长或修改多个客户套餐。对已过期客户 addDays 从现在算起，而非旧日期。 请求体：`{"ids":[1,2],"addDays":30,"quotaBytes":53687091200}` |
| `POST /api/clients/extend` | O A R T | 给所选客户加或收回时间或流量。一月 30 天；流量按 1024 换算。无上限客户跳过。时间移动各客户自己的到期日；首次连接起算且未开始的套餐除非设 includeWaiting 否则跳过。收回的流量止于客户已用量。dryRun 说明将发生什么。 请求体：`{"ids":[1,2],"kind":"time","months":0,"days":3,"hours":12} or {"ids":[1,2],"kind":"traffic","gb":10,"subtract":false}` |
| `POST /api/clients/transfer` | O A R T | 把客户转给另一操作员或还给所有者。所有者可转任何客户给任何人；管理员在自己与其代理商之间；代理商不可。接收方用户数按销售扣除，不够则拒绝，客户须符合其销售规则。客户恰好放到接收方服务器上（保留、添加或移除），接收方为所有者或全隧道管理员时保留原有。流量从移动起计给接收方；carryUsage 也计之前用量。链接和凭据不动。dryRun 说明将发生什么。 请求体：`{"ids":[1,2],"to":7,"carryUsage":false}` |
| `GET /api/clients/ids` | O A R T | 列表筛选匹配的每个客户（跨所有页）。查询同 GET /api/clients；即“全选”所选内容。 |
| `POST /api/clients/reset-all` | O A R T | 把每个客户用量归零。 |
| `POST /api/clients/purge` | O A R T | 删除给定状态的所有客户。 请求体：`{"status":"expired"}` |
| `POST /api/clients/batch` | O A R T | 从一个模板创建多个客户。 请求体：`{"prefix":"user","count":25,"interfaceId":1,"quotaBytes":10737418240}` |
| `GET /api/clients/export` | O A R T | 下载客户列表。不含密钥或用量计数：记录谁买了什么。 |
| `POST /api/clients/import` | O A R T | 载回客户列表。onConflict 为 skip、rename 或 replace。skip 为默认且从不覆盖。 请求体：`{"interfaceId":1,"onConflict":"skip","clients":[…]}` |

### 设备 {#devices}

| 端点 | 谁 | 作用 |
|---|---|---|
| `GET /api/devices/{id}/profile` | O A R T | 一个设备的配置。加 ?download=1 得文件本身。 |
| `GET /api/devices/{id}/profiles` | O A R T | 设备拿到的每份配置：其接口上每主机一份，以主机命名。 |
| `DELETE /api/devices/{id}` | O A R T | 移除设备并释放地址。 |
| `GET /api/l2tp/devices` | O A R T | 有 L2TP 指南的每个系统、路由器和调制解调器及所在列表。group 为 device、router（带 IPsec）或 plain（不带 IPsec，仅在接受它的隧道上列出）。设备自身字段填好后即其配置的指南。 |

### 分组 {#groups}

| 端点 | 谁 | 作用 |
|---|---|---|
| `GET /api/groups` | O A R T | 分组及其合计。 |
| `GET /api/groups/names` | O A R T | 仅名称，供选择器。 |
| `POST /api/groups` | O A R T | 创建分组，可带或不带成员。 请求体：`{"name":"reseller-a","note":"north region"}` |
| `POST /api/groups/delete` | O A R T | 删除分组。其客户移出分组而非删除。连客户一起删除是客户页面上的另一操作。 请求体：`{"name":"reseller-a"}` |
| `POST /api/groups/rename` | O A R T | 重命名分组。 请求体：`{"from":"reseller-a","to":"reseller-north"}` |
| `POST /api/groups/assign` | O A R T | 把客户加入分组，或带 remove 移出；其他分组保留。 请求体：`{"group":"reseller-a","ids":[1,2],"remove":false}` |
| `POST /api/groups/action` | O A R T | 对分组每个成员执行操作。 请求体：`{"group":"reseller-a","action":"disable"}` |

### 接口（隧道） {#interfaces-tunnels}

| 端点 | 谁 | 作用 |
|---|---|---|
| `GET /api/interfaces` | O A R T | 列出本服务器隧道。 |
| `POST /api/interfaces` | O | 创建隧道。密钥和证书在此生成。 请求体：`{"name":"wg0","protocol":"wireguard","listenPort":51820,"subnet":"10.66.0.0/16","endpointHost":"vpn.example.com","natInterface":"eth0"}` 对[代理入站](/zh/panel/proxies)，`protocol` 为 `xray-native`、`hysteria2`、`tuic`、`anytls`、`shadowtls` 或 `masque`，设置放在 `xrayNative`、`hysteria2`、`tuic`、`anytls`、`shadowtls` 或 `masque` 中；`dataLimitBytes`、`resetCycle`、`expiresAtMs` 和 `preserveClientTraffic` 设其额度。 |
| `GET /api/interfaces/awg-draw` | O T | 为服务器上的隧道生成与其他隧道不同的 AmneziaWG 混淆配置。查询：nodeId（0 = 本服务器）、mtu（0 = 适配服务器的值）、level（modern 或 classic）、except（所属隧道，若已存在）。按服务器出口尺寸：应答带 linkMtu（链路承载量）和 mtu（适配的隧道 MTU），两者都不属于配置。什么都不存储：表单显示后随隧道发回。 |
| `PATCH /api/interfaces/{id}` | O | 修改隧道。transport 仅 OpenVPN，会移动其上每个客户，他们需重新取配置。 请求体：`{"dns":"1.1.1.1","mtu":1420,"transport":"tcp"}` |
| `GET /api/interfaces/{id}/profile` | O T | 该隧道唯一的 OpenVPN 文件，其上所有客户相同。仅 OpenVPN。发一次即可；靠创建凭据售卖访问。WireGuard 配置按设备，来自 /api/devices/{id}/profile。 |
| `POST /api/interfaces/{id}/restart` | O | 不重启面板重新打开隧道驱动。用于未能起来的隧道（端口被占、缺工具）。重启面板会为修一个而断开其他每个接口上的所有客户。 |
| `DELETE /api/interfaces/{id}` | O | 删除隧道及其上一切。 |
| `POST /api/interfaces/{id}/reset-usage` | O T | 把该隧道上所有人用量归零。客户其他不动。在多条隧道上的客户只有一个总量，因此全部清除。 |
| `POST /api/interfaces/{id}/clear` | O T | 把每个客户移出此隧道。删除隧道前必须先做。会导致无服务器者被拒绝并列名。 |
| `POST /api/interfaces/{id}/remove` | O T | 一步删除隧道及其客户。另有服务器的客户保留它只失去本条。仅在本隧道者转到 moveTo（alone "move"）或删除（alone "delete"）；无人落得没有服务器。dryRun 说明受影响者且不改动。 请求体：`{"alone":"move","moveTo":2,"dryRun":true}` |
| `POST /api/interfaces/{id}/clone` | O T | 创建设置相同的另一隧道。自有名称、端口、子网和密钥。不复制客户，AmneziaWG 副本获得全新混淆配置——共用会使两条隧道被同一规则封掉。 请求体：`{"name":"wg1","listenPort":51821,"subnet":"10.67.0.0/16"}` |

### 主机 {#hosts}

| 端点 | 谁 | 作用 |
|---|---|---|
| `GET /api/hosts` | O T | 按接口下发给客户的公网地址。 |
| `POST /api/hosts` | O T | 给接口添加公网地址。未配置主机时接口照旧用自己的端点。 请求体：`{"interfaceId":1,"name":"cdn","address":"edge.example.com","port":443,"priority":10}` |
| `PATCH /api/hosts/{id}` | O T | 修改主机。 请求体：`{"name":"cdn","address":"edge.example.com","port":443,"enabled":true}` |
| `DELETE /api/hosts/{id}` | O T | 移除主机。 |
| `POST /api/hosts/{id}/check` | O T | 像客户那样尝试连接主机。 |
| `GET /api/hosts/groups` | O T | 主机页面：每项是一个名称对应多个地址和接口。 |
| `POST /api/hosts/groups` | O T | 添加主机：名称、地址和适用接口。每接口每地址存一行。这些接口上的 WireGuard 客户随后每主机拿一份以其命名的配置；接口自身地址不再单独下发。地址留空则主机继承接口地址、仅改名。 请求体：`{"remark":"cdn-front","description":"","interfaceIds":[1,2],"hosts":["cdn.example.com","cdn2.example.com:443"],"port":0,"tags":["EU"],"enabled":true,"excludeFormats":[],"shuffle":false}` |
| `PUT /api/hosts/groups/{gid}` | O T | 用表单当前内容替换主机。 请求体：`{"remark":"cdn-front","interfaceIds":[1],"hosts":["cdn.example.com"],"port":0,"enabled":true}` |
| `DELETE /api/hosts/groups/{gid}` | O T | 移除主机及其背后每一行。 |
| `POST /api/hosts/groups/bulk` | O T | 一次启用、停用或删除多个主机。 请求体：`{"action":"disable","groupIds":["a1b2","fallback_3"]}` |
| `POST /api/hosts/groups/reorder` | O T | 设置主机下发顺序：整个列表，首位在前。 请求体：`{"groupIds":["a1b2","c3d4"]}` |
| `GET /api/hosts/tags` | O T | 主机上在用的每个标签。 |
| `POST /api/hosts/bulk` | O T | 一次启用、停用或删除多个地址。 请求体：`{"action":"disable","ids":[1,2,3]}` |
| `POST /api/hosts/reorder` | O T | 设置客户先拿到哪个地址。发送完整顺序而非单次移动：两个各挪一行的请求竞争会得到两个运营者都没要的顺序。 请求体：`{"ids":[3,1,2]}` |

### 出站、服务商和出站订阅 {#outbounds-providers-and-outbound-subscriptions}

| 端点 | 谁 | 作用 |
|---|---|---|
| `GET /api/outbounds` | O T | 离开本服务器的每条途径，按尝试顺序。 |
| `POST /api/outbounds` | O T | 添加出口：另一 WireGuard 服务器，或 SOCKS/HTTP 代理。两个内置出站 direct 和 blocked 不能创建或删除。 请求体：`{"tag":"frankfurt","kind":"wireguard","address":"de.example.com:51820","privateKey":"…","peerPubKey":"…","hopAddress":"10.9.0.2/32"}` |
| `PATCH /api/outbounds/{id}` | O T | 修改出站。改名会移动指向它的每条规则。空密钥保留已存值。 请求体：`{"tag":"frankfurt","kind":"wireguard","address":"de.example.com:51820","enabled":true}` |
| `DELETE /api/outbounds/{id}` | O T | 移除出站。有路由规则指向时拒绝。 |
| `POST /api/outbounds/order` | O T | 设置出站列出顺序。 请求体：`{"ids":[1,4,2,3]}` |
| `POST /api/outbounds/{id}/check` | O T | 测量某出站应答时间。WireGuard 端点是 UDP；测的是主机可达而非隧道是否起来。 |
| `POST /api/outbounds/check` | O T | 一次测量每个出站。 |
| `POST /api/outbounds/{id}/reset` | O T | 清零某出站流量计数。 |
| `POST /api/outbounds/reset` | O T | 清零每个出站流量计数。 |
| `POST /api/routing/apply` | O T | 立即把出站和路由规则推进内核。面板本就每几秒做一次；这是同一任务立即执行。 |
| `POST /api/outbounds/parse` | O T | 把分享链接、WireGuard .conf、OpenVPN 配置或 Xray 出站 JSON 读成出站。 请求体：`{"text":"vless://..."}` |
| `GET /api/outbounds/{id}/config` | O T | 出站运行所用的配置或 Xray 出站对象。 |
| `POST /api/wgkey` | O T | 生成 WireGuard 密钥对，或从私钥推出公钥。 请求体：`{"privateKey":""}` |
| `GET /api/outbound-subs` | O T | 列出出站订阅。 |
| `POST /api/outbound-subs` | O T | 添加订阅并拉取。 请求体：`{"remark":"HK nodes","url":"https://example.com/list","tagPrefix":"hk-","intervalMin":10,"enabled":true,"allowPrivate":false,"prepend":false}` |
| `PATCH /api/outbound-subs/{id}` | O T | 修改订阅。 请求体：`{"remark":"HK nodes","url":"https://example.com/list","tagPrefix":"hk-","intervalMin":10,"enabled":true}` |
| `DELETE /api/outbound-subs/{id}` | O T | 移除订阅及其产生的出站。 |
| `POST /api/outbound-subs/order` | O T | 设置订阅列出顺序。 请求体：`{"ids":[2,1]}` |
| `POST /api/outbound-subs/preview` | O T | 拉取 URL 并显示将产生什么，不保存。 请求体：`{"url":"https://example.com/list","tagPrefix":"hk-"}` |
| `POST /api/outbound-subs/{id}/refresh` | O T | 立即拉取某订阅。 |
| `POST /api/outbound-subs/refresh` | O T | 立即拉取每个启用的订阅。 |
| `GET /api/providers/warp` | O T | WARP 设备、其在 Cloudflare 的记录和由它生成的出站。 |
| `POST /api/providers/warp/register` | O T | 注册新 WARP 设备。 |
| `POST /api/providers/warp/license` | O T | 给设备附加 WARP+ 许可证密钥。 请求体：`{"license":"xxxxxxxx-xxxxxxxx-xxxxxxxx"}` |
| `POST /api/providers/warp/change-ip` | O T | 注册新密钥使 WARP 分配新地址。 |
| `POST /api/providers/warp/outbound` | O T | 创建或更新经 WARP 离开的 WireGuard 跳板。 |
| `DELETE /api/providers/warp` | O T | 忘记 WARP 设备。 |
| `GET /api/providers/nord` | O T | NordVPN 账户及由它生成的出站。 |
| `POST /api/providers/nord/login` | O T | 用访问令牌取 NordLynx 密钥。 请求体：`{"token":"..."}` |
| `POST /api/providers/nord/key` | O T | 保存手动输入的 NordLynx 私钥。 请求体：`{"privateKey":"..."}` |
| `POST /api/providers/nord/countries` | O T | 有 WireGuard 服务器的国家。 |
| `POST /api/providers/nord/servers` | O T | 某国的 WireGuard 服务器。 请求体：`{"countryId":81}` |
| `POST /api/providers/nord/outbound` | O T | 创建或更新到某 NordVPN 服务器的跳板。 请求体：`{"hostname":"de1234.nordvpn.com","publicKey":"..."}` |
| `DELETE /api/providers/nord` | O T | 忘记 NordVPN 账户。 |
| `GET /api/providers/pia` | O T | PIA 账户及由它生成的出站。 |
| `POST /api/providers/pia/login` | O T | 用 PIA 用户名和密码换令牌。 请求体：`{"username":"p1234567","password":"..."}` |
| `POST /api/providers/pia/regions` | O T | PIA 的地区及其 WireGuard 服务器。 |
| `POST /api/providers/pia/outbound` | O T | 向某 PIA 服务器注册密钥并创建或更新到它的跳板。 请求体：`{"regionId":"de_frankfurt","hostname":"frankfurt401"}` |
| `DELETE /api/providers/pia` | O T | 忘记 PIA 账户。 |

### 路由与负载均衡器 {#routing-and-balancers}

| 端点 | 谁 | 作用 |
|---|---|---|
| `GET /api/routing` | O T | 整个策略：开关、列表和按评估顺序的规则。 |
| `PUT /api/routing` | O T | 保存开关与列表路由。地址接受 CIDR、裸地址或 private、bogon 等命名组。 请求体：`{"blockBitTorrent":true,"blockIps":["private"],"blockDomains":["ads.example.com"],"directIps":["1.1.1.1"],"defaultOutbound":"direct"}` |
| `POST /api/routing/rules` | O T | 添加规则。规则按顺序评估，首个匹配决定。条件：sourceIps、sourcePorts、network、destIps、domains、ports、clients、groups、interfaces。给出的每项都须匹配。 请求体：`{"name":"stream via de","domains":"netflix.com","network":"tcp","outboundTag":"frankfurt"}` |
| `PATCH /api/routing/rules/{id}` | O T | 修改规则。 请求体：`{"name":"stream via de","domains":"netflix.com","outboundTag":"frankfurt","enabled":true}` |
| `DELETE /api/routing/rules/{id}` | O T | 移除规则。 |
| `POST /api/routing/rules/order` | O T | 设置评估顺序。首个匹配生效，因此这会改变行为。 请求体：`{"ids":[3,1,2]}` |
| `GET /api/balancers` | O T | 列出负载均衡器：把流量分散到多个出站的标签。 |
| `POST /api/balancers` | O T | 添加负载均衡器。strategy 为 random（按哈希把一条流给一个成员）或 leastPing。 请求体：`{"tag":"eu","strategy":"random","members":["frankfurt","paris"]}` |
| `PATCH /api/balancers/{id}` | O T | 修改负载均衡器。改名会移动指向它的每条规则。 请求体：`{"tag":"eu","strategy":"leastPing","members":["frankfurt","paris"],"enabled":true}` |
| `DELETE /api/balancers/{id}` | O T | 移除负载均衡器。有路由规则指向时拒绝。 |
| `POST /api/balancers/{id}/override` | O T | 把负载均衡器固定到某成员，或用空 target 解除。 请求体：`{"target":"de-1"}` |
| `POST /api/routing/test` | O T | 询问哪个出站会承载某连接及原因。不发送任何东西。 请求体：`{"target":"netflix.com","port":443,"protocol":"tcp"}` |

### 引擎与配置模板 {#the-engine-and-the-configuration-template}

| 端点 | 谁 | 作用 |
|---|---|---|
| `GET /api/engine` | O T | 引擎设置、默认值和解析器应答处。 |
| `PUT /api/engine` | O T | 保存引擎设置。多数立即生效；采集间隔和日志格式下次重启生效。 请求体：`{"domainStrategy":"AsIs","outboundTestUrl":"https://www.cloudflare.com/cdn-cgi/trace","dns":{"enabled":true,"servers":[{"address":"1.1.1.1"}]}}` |
| `POST /api/engine/reset` | O T | 引擎设置恢复默认。 |
| `GET /api/template` | O | 整个配置的单一 JSON 文档：入站、出站、路由、负载均衡器、DNS。 |
| `PUT /api/template` | O | 应用配置文档。接受 section=complete&#124;inbounds&#124;outbounds&#124;routing。行按名称或标签匹配：已知更新，新的创建。不删除任何东西。 请求体：`{"inbounds":[…],"outbounds":[…],"routing":{"basic":{…},"rules":[…]},"balancers":[…],"dns":{…}}` |

### 订阅 {#subscriptions}

| 端点 | 谁 | 作用 |
|---|---|---|
| `GET /api/subscription` | O T | 订阅服务是否开启及应答处。 |
| `PUT /api/subscription` | O T | 开启订阅服务并选路径。路径下一请求生效；无需重启。 请求体：`{"enabled":true,"path":"/subscribe/","title":"My VPN","updateHours":12}` |
| `POST /api/subscription/preview` | O T | 在示例数据上展示模板的一次性链接。链接一分钟内有效、仅打开一次；页面是虚构的而非某客户的。 请求体：`{"template":"aurora"}` |
| `GET /api/clients/{id}/subscription` | O A R T | 某客户的链接，没有 token 时创建。 |
| `POST /api/clients/{id}/subscription/rotate` | O A R T | 签发新链接。旧链接的每份副本立即失效。 |
| `GET /api/clients/{id}/subscription/users` | O A R T | 多用户套餐中每个用户自己的链接，未签发的现在签发。用户链接只带该用户文件（浏览器中为页面，应用中为配置）。客户自己的链接仍带所有用户的。 |
| `POST /api/clients/{id}/subscription/users/{user}/rotate` | O A R T | 给某用户签发新链接。旧的立即失效；客户链接和其他用户的不变。 |

### 操作员（管理员和代理商） {#operators-admins-and-resellers}

| 端点 | 谁 | 作用 |
|---|---|---|
| `GET /api/admins` | O A | 每个可登录的操作员及其上限和已用量。 |
| `POST /api/admins` | O A | 添加操作员。代理商只看自己创建的客户、在此指定的服务器上，任一上限达到即停止。其客户归在所有者的一个分组下，代理商永远看不到。角色 "admin" 是对所有客户的第二双手，无上限且触及不到机器。 请求体：`{"username":"reza","password":"…","role":"reseller","clientLimit":50,"quotaBytes":1099511627776,"expiresAt":"2026-01-01T00:00:00Z","interfaceIds":[1,2]}` |
| `GET /api/admins/{id}` | O A | 一个操作员。 |
| `PATCH /api/admins/{id}` | O A | 修改操作员：上限、服务器、密码，或关闭。关闭会立即停掉其持有的每个客户而不动客户自己开关，重新打开恢复原服务而非复活有意停掉的套餐。新密码结束其已开会话。 请求体：`{"enabled":false}` |
| `DELETE /api/admins/{id}` | O A | 移除操作员。加 ?clients=keep 接管其客户，或 ?clients=delete 一并删除。仍有客户而不带该参数则拒绝，因为两个答案答错代价都高。 |
| `POST /api/admins/bulk` | O A | 一次修改所选代理商。action 为 enable、disable、resetUsage、extend（days）、setQuota（quotaBytes）、setClientLimit（clientLimit）、addServers 或 removeServers（interfaceIds），或 delete（mode：keep 或 delete）。每个走与单独修改相同规则；应答给出改动数并列出每个失败。 请求体：`{"action":"extend","ids":[2,3],"days":30}` |
| `POST /api/admins/{id}/reset-usage` | O A | 重新发放代理商额度，供其已付的下个月。 |
| `POST /api/admins/{id}/move` | O | 把代理商连同所有客户移到另一管理员之下。仅所有者。to 为管理员 id，0 为所有者直属。客户、链接和服务器保持原样。代理商获得的用户数从新管理员扣（须有空闲）并归还旧的（消耗制仅未花部分）。暂停的管理员被拒。carryUsage 把代理商既往流量也计给新管理员。dryRun 说明将发生什么。 请求体：`{"to":4,"carryUsage":false,"dryRun":true}` |

### 节点与机器令牌 {#nodes-and-machine-tokens}

| 端点 | 谁 | 作用 |
|---|---|---|
| `POST /api/node/sync` | O T | 接收一条隧道的期望状态并让本面板与之一致。每次都是完整状态而非命令，因此不可达节点下次成功调用即赶上，重复到达的同步第二次什么都不做。不带额度、到期或客户名：节点只需 enabled 这一种执行。 请求体：`{"interface":{"originId":1,"name":"wg0","protocol":"wireguard","listenPort":51820,"subnet":"10.66.0.0/16","endpointHost":"de.example.com"},"clients":[{"originId":7,"enabled":true,"accounts":[…]}]}` |
| `POST /api/node/usage` | O T | 报告每个客户在此花了多少并清零计数。单事务内读取即清零。询问面板把它们加入跨所有节点的总量，因此同一数字返回两次会让客户为从未发送的流量付费。 |
| `POST /api/node/sessions` | O T | 报告此刻哪些受管凭据在线。每在线会话几字节，每几秒询问，使面板能跨所有服务器限制客户连接数。每项给出账户在面板上的 id、承载设备数和在线时长。 |
| `POST /api/node/hold` | O T | 按面板决定暂缓设备到某时刻。拥有客户的面板统计到超过套餐的连接并指出最新的。其在此的会话结束，对端保持移除到那时。 请求体：`{"holds":[{"originId":12,"until":"2026-01-01T12:00:00Z"}]}` |
| `POST /api/node/handover` | O T | 本面板自己的隧道和客户完整内容，供管理面板导入。含密钥、密码和套餐：管理面板建相同记录，客户持有的东西不变。仅本面板自己建的隧道；不含移交给它的。 |
| `POST /api/node/handover/claim` | O T | 把管理面板接管的隧道、客户和文件按其 id 标为受管。全部或全无：隧道连同其上每个客户，因为下次同步会移除它未携带者。移交的计数从本面板扣除，避免重复计费。 请求体：`{"tunnels":[{"localId":3,"originId":41}],"clients":[{"localId":9,"originId":120,"used":1048576}],"accounts":[{"localId":15,"originId":388}]}` |
| `GET /api/nodes` | O T | 本面板监视的每台服务器及上次探测结果。 |
| `POST /api/nodes` | O | 把另一 W-UI 面板注册为节点。令牌在那个面板的设置下签发。立即探测。 请求体：`{"name":"frankfurt","address":"https://vpn2.example.com:2096","token":"wui_…"}` |
| `PATCH /api/nodes/{id}` | O | 修改节点。空令牌保留已存值。 请求体：`{"name":"frankfurt","address":"https://…","enabled":true}` |
| `POST /api/nodes/{id}/remove` | O | 一步移除服务器连同隧道和客户。删除隧道的规则作用于其所有隧道：在本服务器外无隧道的客户移到另一服务器的 moveTo 或删除。W-UI 节点随后被告知拆掉本面板给它的内容。dryRun 说明受影响者且不改动。 请求体：`{"alone":"move","moveTo":2,"dryRun":true}` |
| `DELETE /api/nodes/{id}` | O | 移除节点。仍承载接口时拒绝。 |
| `GET /api/nodes/{id}/inbound-kinds` | O T | 3x-ui 或 Pasarguard 节点按版本可创建的入站种类，以及哪些接收客户。 |
| `GET /api/nodes/{id}/users` | O | W-UI、3x-ui 或 Pasarguard 节点自有用户，作为可导入的客户；已导入的标记出。 |
| `POST /api/nodes/{id}/users/import` | O | 把 W-UI、3x-ui 或 Pasarguard 节点自有用户导入为客户，保留凭据和链接。不给 keys 则导入所有未导入者。每个用户额度、用量和到期随之而来并从此归本面板；那边自身限制清除。W-UI 节点上隧道连同其上每个客户一起来，在此按原样建，节点移交它；应答含每个导入客户。 请求体：`{"keys":["alice","bob"]}` |
| `POST /api/xray/keys` | O T | 为入站表单抽密钥：reality、wireguard、shadowsocks（带 method）、uuid、mtproto（带 domain）。 请求体：`{"kind":"reality"}` |
| `POST /api/nodes/{id}/probe` | O T | 立即询问某节点，不等计划。 |
| `GET /api/tokens` | O | 签发给机器用的访问令牌。 |
| `POST /api/tokens` | O | 签发另一面板对本面板用的令牌。秘密只返回一次且仅以哈希存储。 请求体：`{"name":"frankfurt panel"}` |
| `DELETE /api/tokens/{id}` | O | 撤销令牌。 |
| `PATCH /api/tokens/{id}` | O | 暂停或恢复令牌而不重发。 请求体：`{"enabled":false}` |
| `POST /api/nodes/{id}/update` | O T | 让节点更新自己的面板。不从这里传二进制：节点自行拉取发布版并验签，因此拿下本面板并不意味着在每个节点运行您选的代码。 |
| `GET /api/nodes/mtls/authority` | O T | 本面板的节点授权凭证，粘贴到节点。仅公开部分；密钥留在此，这就是证书比令牌更有价值的原因。首次请求时生成。 |
| `POST /api/nodes/mtls/trust` | O | 要求管理本面板的面板出示客户端证书。粘贴管理面板的授权凭证。空值关闭要求，令牌成为唯一检查。 请求体：`{"caCert":"-----BEGIN CERTIFICATE----- …"}` |
| `POST /api/nodes/fetch-pin` | O T | 读取某地址出示的证书指纹。读取时不做验证，因此记录的是当下应答者。请在可信网络做，并尽可能与节点本身比对指纹。 请求体：`{"address":"https://vpn2.example.com:2096"}` |

### 服务器 {#the-server}

| 端点 | 谁 | 作用 |
|---|---|---|
| `GET /api/security/warnings` | O T | 攻击者会注意到本安装的什么。只读。这里不改任何东西；每条警告说明在哪修。 |
| `GET /api/overview` | O A R T | 主机遥测。 |
| `GET /api/overview/full` | O T | 一次调用返回遥测、面板状态和清单。单请求使页面不会显示三个时刻的三份读数。 |
| `GET /api/health` | anyone | 面板是否在干活：200 带 {"ok":true}，或 503。供可用性检查器。位于面板路径下，陌生人只被告知正常与否；已登录者还被告知原因。 |
| `GET /api/metrics` | O T | 隧道、循环、用量写入、节点和备份，Prometheus 文本格式。 |
| `GET /api/system` | O T | 版本、配置和限制是否在执行。 |
| `GET /api/configs` | O T | 本面板要求内核运行的程序，文本形式。只读。协调器每周期从数据库重写。 |
| `GET /api/logs` | O T | 近期日志行。接受 limit 和 level。 |
| `GET /api/operator/servers` | O A R T | 您销售所在服务器：各自名称、协议和是否运行，以及其上您的客户数和在线数。代理商或管理员：仅所有者给的隧道，只计自己的客户。status 为 up、off（被所有者关闭）或 down（开着但没运行）。 |
| `GET /api/operator/sharing` | O A T | 您自己客户中同时在多处出现的设备，按网络。面向所有者授予共享页面的管理员或代理商。地址按网络给出（/24，IPv6 为 /48）及其中数量，绝不给完整地址。 |
| `GET /api/operator/sharing/history` | O A T | 您自己客户（含已删除）的共享记录，最新在前。接受 limit。同 /api/operator/sharing：按网络，绝不给完整地址。 |
| `GET /api/operator/activity` | O A T | 管理员和代理商改了什么：管理员看自己和代理商的，代理商看自己的，所有者看每个操作员的。接受 limit。面向所有者授予活动页面的操作员。按路由的动作和结果，绝不含发送或应答内容。保留 90 天。所有者自己的改动在面板日志。 |
| `GET /api/problems` | O A R T | 此刻出了什么问题，各带固定代码：循环、防火墙表、用量未写、暂缓设备未断开、节点不可达或未计、隧道宕。代码：loop.failed、enforce.failed、usage.notWritten、limit.disconnectFailed、node.unreachable、node.limitPartial、tunnel.down。所有者被告知失败内容（detail）；管理员或代理商只知道与自己客户和销售服务器有关的，不带 detail。 |
| `GET /api/operator/ledger` | O A R T | 您的容量账本，最新在前：用户数或令牌的每次变动（创建、续期、结束、扣费、下发），谁做的、针对哪个客户或令牌。管理员看自己账户及代理商的，代理商看自己的，所有者看每个账户。接受 kind（users 或 tokens）、limit（最多 500）和 before（条目 id，向前翻页）。账户各行之和即余额。 |
| `GET /api/sharing` | O T | 同时在多处出现的凭据。是线索而非证据。不自动断开任何东西。 |
| `GET /api/sharing/history` | O T | 设备每次同时出现在多处或因超套餐被暂缓的记录。实时报告过后和客户删除后仍保留。接受 limit。本版本之前的时段从服务器日志回读一次。 |
| `POST /api/sharing/history/import` | O | 再次把服务器日志回读进共享记录。用于首次无法读日志的服务器。不重复添加。 |
| `GET /api/system/history` | O T | 本服务器随时间的读数，分辨率递减。接受 range：5m、1h、6h、24h、48h 或 7d。跨重启保留，最近一小时精确，更早取平均。 |
| `POST /api/tunnels/restart` | O T | 重开本服务器上每条隧道。不动记录：额度、日期和状态不变，之前放行的客户之后仍放行。 |
| `POST /api/tunnels/stop` | O T | 关闭本服务器上每条隧道。重开前无人能连接，重启后仍关闭。这是服务决定而非故障。 |
| `POST /api/tunnels/start` | O T | 重新打开每条关闭的隧道。 |
| `GET /api/system/update` | O T | 有什么发布版可用，本构建能否安装。无发布签名密钥的构建什么都装不了，并在此说明而非按按钮时。 |
| `POST /api/system/update` | O T | 拉取最新发布版、验签、安装并重启。立即回 202 后台安装；在 /api/system/update/progress 跟踪。面板自己下载发布版并对照内置密钥验证。未签名内容绝不写盘。 |
| `GET /api/system/update/progress` | O T | 更新进行到哪及运行版本。stage 为 downloading、verifying、installing、restarting 或 failed；面板启动后未装过则为空。current 变化表示面板以新构建回来。 |

### 设置与备份 {#settings-and-backups}

| 端点 | 谁 | 作用 |
|---|---|---|
| `GET /api/settings` | O A R T | 面板设置和出厂默认值。机器人令牌以占位符返回，从不返回完整值。 |
| `PUT /api/settings` | O | 保存面板设置。把令牌占位符发回则保留已存令牌。 请求体：`{"sessionMaxAge":720,"defaultLocale":"en","defaultDeviceLimit":1,"defaultResetCycle":"none"}` |
| `POST /api/panel/restart` | O | 重启面板使已存监听、路径和证书设置生效。进程退出由服务管理器重新启动；预计中断几秒。 |
| `POST /api/settings/notify/test` | O T | 发一条测试通知并报告结果。 |
| `POST /api/settings/bale/test` | O T | 从 Bale 机器人发一条测试消息并报告结果。使用已存设置，测试前先保存。 |
| `POST /api/settings/mail/test` | O T | 发一封测试邮件并报告结果。使用已存设置，测试前先保存。密码错误在此报告，而非服务器出问题那晚。 |
| `GET /api/backups` | O | 磁盘上的备份，最新在前。 |
| `POST /api/backups` | O | 立即做备份。 |
| `GET /api/backups/{name}` | O | 下载归档。含每个密钥和凭据，像密码文件对待。 |
| `DELETE /api/backups/{name}` | O | 删除归档。 |
| `GET /api/backups/password` | O | 归档是否用备份密码加密。 |
| `PUT /api/backups/password` | O | 此后每个归档用密码加密，或传空值停止。保存在服务器上，从不在数据库或备份里。加密归档只能在设置了相同密码处恢复：记下来。 请求体：`{"password":"at least ten characters"}` |
| `POST /api/backups/upload` | O | 上传在另一服务器做的归档。以 multipart/form-data 发送，归档在名为 "archive" 的字段而非 JSON。保留前检查，未经请求不恢复。 |
| `POST /api/backups/{name}/restore` | O | 用归档内容替换一切。先保存当前状态，可撤销。面板自行重启；systemd 下立即回来。 |


## 订阅链接（在 `/api/` 之外） {#subscription-links-outside-api}

订阅服务在自己的路径（**订阅** 设置，默认 `/subscribe/`）后接客户或单个用户 token，回应 `GET` 和 `HEAD`，位于面板 base path 之外，若设置则用独立端口和域名。无需登录：token 即秘密。设了监听域名时其他主机名回 `404`。

| 查询 | 应答 |
|---|---|
| （无，浏览器中） | 客户页面：用量、到期和带二维码的每份配置。 |
| （无，代理应用） | `links`，按应用 `User-Agent` 选择。 |
| `?format=conf` | 配置文件。 |
| `?format=base64` | 分享链接，base64，每行一个。 |
| `?format=links` | 纯文本分享链接。 |
| `?format=zip` | 全部文件打包 zip。 |
| `?format=wui` | W-UI 自有应用读取的 JSON 配置档（见[隐蔽传输](/zh/reference/stealth)）。 |

其他值回 `400 unknown format; it is conf, base64, links, zip or wui`。只有文件的订阅没有链接：不带 format 时回 `404 this subscription has several files and no links; open this link in a browser, or add ?format=zip`。唯一的 `POST` 是页面复制按钮发的 `?view=reveal`；其他方法不应答。

## 问题代码 {#problem-codes}

`GET /api/problems` 列出此刻出的问题，各带固定 `code`。所有者另得 `detail`；管理员或代理商只看到与自己客户和服务器有关的问题，不带 detail。

| 代码 | 出了什么问题 |
|---|---|
| `loop.failed` | 执行循环上一轮失败。 |
| `enforce.failed` | 无法写入防火墙表。 |
| `usage.notWritten` | 用量无法写入数据库。 |
| `limit.disconnectFailed` | 因连接过多应暂缓的设备无法断开。 |
| `node.unreachable` | 节点无应答。 |
| `node.limitPartial` | 无法统计节点会话，连接限制在不含它时计算。 |
| `tunnel.down` | 开启的隧道没有运行。 |

## 健康与指标 {#health-and-metrics}

- `GET /api/health` 无需登录，供可用性检查器：`200 {"ok":true}` 或 `503`。已登录者还被告知不正常的原因。它在 base path 下，检查器需要秘密路径。
- `GET /api/metrics`（所有者或所有者令牌）是 Prometheus 文本：每条隧道起停、循环上次运行、用量写入失败、节点可达性和保留的备份数。

## 相关页面 {#related-pages}

- [错误信息](/zh/reference/errors)：端点能返回的每条消息。
- [配置](/zh/reference/configuration)：`PUT /api/settings` 改动的设置及其下的环境变量。
- [`wui` 二进制](/zh/reference/wui)：`wui token issue` 及其他命令。
