---
description: "面板、安装程序、更新脚本和 w-ui 菜单可能显示的每条消息、各自含义以及处理办法。"
---

# 错误信息 {#errors}

W-UI 显示的每个错误都是一句说明哪里出错的话。本页按出现位置列出全部错误，说明含义和处理办法。消息按原样引用；`…` 代表变化的值（名称、数字、路径）。

## 错误出现在哪里 {#where-errors-appear}

| 位置 | 方式 |
|---|---|
| **面板** | 红色提示条；若是您输入的字段，则显示在该输入框下。 |
| **API** | JSON：`{"error": "…", "code": "…"}`；针对单个输入时另有 `"field": "name"`。状态码 `400` 输入错误，`401` 未登录，`403` 拒绝，`404` 不存在，`413` 过大，`429` 被锁定，`503` 数据库忙（请重试），`500` 面板自身故障（细节在日志中，绝不在应答里）。 |
| **面板日志** | `journalctl -u wui`。`level=ERROR` 是失败的事；`level=WARN` 是值得知道的事；两者都带 `error=` 给出根本原因。 |
| **安装程序** | 红色的 `error: …`，安装停止。之前的步骤已完成，之后的未执行。 |
| **`update.sh`** | 同上；更新失败时旧面板保持运行。 |
| **`w-ui` 菜单** | 红色的 `[ERR] …`。 |

### 错误代码 {#error-codes}

拒绝时附带的 `code` 是固定的：脚本可据此区分情况，而句子本身可能变化。

| 代码 | 含义 |
|---|---|
| `invalid` | 输入有误；句子（以及存在时的 `field`）指明是哪一项。 |
| `notFound` | 所指对象不存在，或调用者无权查看。 |
| `capacity.insufficient` | 剩余用户数不足以完成此改动。 |
| `tokens.none` / `tokens.insufficient` | 没有 API 令牌，或没有可签发的了。 |
| `tokens.resellerCannotIssue` | 代理商的令牌由其管理员签发。 |
| `operator.paused` | 该操作员或其上级已被暂停。 |
| `client.deviceLimit` | 设备限制超出范围。 |
| `interface.addressesExhausted` | 隧道已没有可用地址。 |
| `database.busy` | 另一项改动占用着数据库；什么都没改。几秒后重试。 |
| `internal` | 面板自身故障，按句子给出的引用号记录在日志中。 |

写着 **internal error** 的错误是程序缺陷或服务器损坏，而非输入错误：查看 `journalctl -u wui -n 50` 中以 `request failed` 开头的行，并附上该行报告。

### 问题代码 {#problem-codes}

有些故障不是对某个请求的回应，而是服务器的状态。**概览** 页显示它们，`GET /api/problems` 也列出，每个带固定代码：

| 代码 | 含义 | 处理办法 |
|---|---|---|
| `loop.failed` | 执行循环上一轮失败。 | `journalctl -u wui -n 50`；见[执行引擎](#the-enforcement-engine)。 |
| `enforce.failed` | 无法写入防火墙表。 | 检查 `nft` 可用且内核模块已加载。 |
| `usage.notWritten` | 用量无法写入数据库。 | 检查磁盘空间；PostgreSQL 则确认服务器在运行。 |
| `limit.disconnectFailed` | 因连接过多而应暂缓的设备无法被断开。 | 详情指明是哪条隧道；重启它。 |
| `node.unreachable` | 节点无应答。 | 确认节点在运行且本服务器可达。 |
| `node.limitPartial` | 无法统计某节点的会话，因此连接限制在不含它的情况下计算。 | 同上；节点应答后自动消除。 |
| `tunnel.down` | 一条已开启的隧道没有运行。 | **重启** 该隧道；其错误说明停止原因。 |

## 登录与会话 {#signing-in-and-sessions}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `incorrect username or password` | 二者之一错误。两种情况回应相同，是有意为之，避免单独猜出用户名。 | 两项都检查。用 `w-ui` → 7 或 `wui admin reset --username NAME` 重置。 |
| `that code is not right` / `that code is not right. Check your phone's clock is correct and try the next one.` | 两步验证码不匹配。验证码每 30 秒一换；时钟偏移的手机生成的码会被服务器拒绝。 | 等下一个码。把手机时钟设为自动。丢失验证器：`w-ui` → 7，对关闭两步验证回答 **y**。 |
| `that password or code is not right` | 开启或关闭两步验证需要当前密码（开启时还需验证码）。 | 重新输入。 |
| `too many attempts from this address; try again in … ` (429) | 多次失败后，按地址和账户限制登录。 | 等待所示时间。若不是您，`w-ui` → 22 可查看是谁在尝试。 |
| `your session has ended; sign in again` | 未发送令牌，或令牌的 cookie 缺失；从一个浏览器复制到另一个的令牌单独不起作用。 | 在此浏览器重新登录。 |
| `this needs a signed-in administrator, not an API token` (403) | API 令牌（机器用）尝试了只有管理员能做的事：管理员自己的账户或两步验证、签发令牌、备份、注册节点、面板设置、重启。 | 登录面板后操作。令牌用于自动化，以及把本面板当节点使用的另一个面板。 |
| `too many requests` (429, subscription link) | 该地址请求了许多不存在的订阅链接：扫描行为。真实链接仍正常提供，只放慢猜测。 | 等待 `Retry-After` 中的时间。 |
| `session expired, sign in again` | 令牌超过有效期（设置 → 常规 → 会话时长），或不是本面板签发的。 | 重新登录。 |
| `you were signed out everywhere; sign in again` | 自签发此令牌后，密码被修改或使用了 **在所有设备上退出登录**。 | 重新登录。 |
| `that access token is not valid` | `wui_…` API 令牌已撤销或从未存在。 | 在 API 页面签发，或 `wui token issue --name NAME`。 |
| `not signed in` | 在没有会话时调用了 `/api/auth/me`。 | 登录。 |
| `the current password is incorrect` (403) | 修改密码需要旧密码。 | 重新输入；忘记了：`w-ui` → 7。 |
| `the new password must be at least 8 characters` | 新密码太短。 | 换一个更长的。 |
| `a username of at least 3 characters` / `that username is too long` / `a username uses letters, digits, and - _ . only` / `"…" is taken` | 与新建操作员相同的规则，不区分大小写。 | 换个名称。 |
| `give a new username, a new password, or both` | 修改表单提交时为空。 | 填写要改的内容。 |

## 面板无法读取的请求 {#requests-the-panel-cannot-read}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `the request body could not be read as JSON` | 请求体不是有效 JSON。 | 脚本调用：检查引号；发送 `Content-Type: application/json`。面板中：刷新页面；这是版本不一致。 |
| `the request had no body` | POST/PUT 请求没有内容。 | 发送文档。 |
| `that request is too large` (413) | 请求体上限 1 MB；上传（备份、配置）有各自更大的上限。 | 备份请用上传端点；其他情况说明请求有误。 |
| `this request carried a field this server does not know: …. The panel and its interface are probably different versions` | JSON 含有服务器用不到的键。 | 更新后刷新面板；脚本中去掉该字段。 |
| `unsupported language "…"; available: …` | 对未随附的语言调用了 `/api/i18n/xx`。 | 使用 `en`、`fa`、`ru`、`tr` 或 `zh`。 |
| `that is not a range this panel keeps. Ask for 5m, 1h, 6h, 24h, 48h or 7d` | 请求的历史时间窗口存储中没有。 | 使用所列之一。 |
| `action must be enable, disable or delete` | 批量操作带未知动词。 | 三者之一。 |
| `no file was sent` / `that file could not be read: it did not arrive whole, or was not sent as a file` | 上传没有文件部分，或途中中断。 | 附上文件重新发送。 |
| `that file is larger than %d MB, the largest backup this panel accepts` (413) | 上传超过面板可读取的最大归档。 | 这么大的文件不是 W-UI 备份；检查是否选对了文件。 |
| `this panel runs without permission to replace its own binary, and the update helper is not installed on this server. …` (412) | 面板以非特权运行且本服务器尚无 `wui-update.path`：2.3.2 之前安装的每台服务器都如此。 | 以 root 执行一次消息给出的命令：`bash <(curl -fsSL https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/update.sh)`。 |
| `this build carries no release-signing key, so it will not install an update` / `the downloaded panel is not signed by this project` / `that release has no signature beside its build` / `that release has no build for …` / `could not reach the release list: …` / `this project has published no releases yet` / `the release list answered …` / `already on the newest release` | 从面板更新时出现。什么都没改。 | 稍后重试，或用 `update.sh` 更新。 |
| `the update helper did not answer. Check it on the server: systemctl status wui-update.path wui-update.service` / `could not ask the helper: …` / `the new panel did not start: …` | 更新助手失败；旧面板继续运行。 | 运行所示命令。 |
| `the update helper did not answer. Check it on the server: …` | 发布版本已交给助手，两分钟内无任何应答。 | `systemctl status wui-update.path wui-update.service`；`journalctl -u wui-update -n 30`。 |
| `… is not newer than the installed …; nothing was installed` | 助手拒绝降级，即使版本已签名。 | 无需操作；面板保持当前版本。 |
| `an update is already being installed` (409) | 正在安装时（另一标签页或刷新前）又按了 *Install*。 | 等待：对话框显示进行中的安装，完成后页面自动刷新。 |
| `the download stopped at … of … bytes` | 与 GitHub 的连接在版本下载完整前关闭。未安装任何东西。 | 按 *Try again*；若服务器到 GitHub 的线路不稳，请在空闲时段尝试。 |
| `the panel's database was busy writing another change and did not free up in time, so nothing was changed. Try again in a few seconds` | 另一项较大改动占用数据库（503，代码 `database.busy`）。 | 等几秒后重做。 |

## 客户 {#customers-clients}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `name is required` | 名称为空。 | 给客户起名。 |
| `at most … characters` / `no line breaks or control characters` | 客户名、设备名或备注超过列长（名称 128、设备 64、备注 512）或含换行。 | 缩短；保持单行。 |
| `choose at least one server for this customer` | 没有勾选任何接口。 | 勾选客户可使用的隧道。 |
| `Not found: …` | 不存在的接口 id，通常是删除后页面过期。 | 刷新；选现有隧道。 |
| `one of those interfaces does not exist` / `choose at least one interface` | 同上，批量创建时。 | 至少勾选一个接口；若有被删则刷新。 |
| `device limit must be between 0 and 50` | **用户数**：同时连接数；0 为不限。 | 填该范围内的数。 |
| `… devices requested; at most … per customer` | 设备文件上限 64。 | 给该客户少一些设备。 |
| `expiry is in the past` | 到期日已过。 | 选未来日期，或留空表示不到期。 |
| `unknown reset cycle "…"` | 面板不认识该流量重置周期。 | `none`、`daily`、`weekly` 或 `monthly`。 |
| `the duration cannot be negative` | 首次使用起算的天数小于零。 | 零或更大。 |
| `this customer already has a device called "…"` | 设备名按客户唯一。 | 换个名称。 |
| `there is no group called "…"` | 规则或批量操作指向不存在的分组。 | 先创建分组，或改正名称。 |
| `a group called "…" already exists` / `a group needs a name` / `that name is too long` | 分组名已占用、为空或过长。 | 换名称；最多 64 个字符。 |
| `a tag prefix can only contain letters, digits, - and _` / `a tag cannot contain a comma or a space` | 批量创建前缀或标签含不允许的字符。 | 使用字母、数字、`-` 和 `_`。 |
| `a username and password only apply when the customer is on an OpenVPN or L2TP tunnel` | 为没有勾选 OpenVPN 或 L2TP 隧道的客户填了凭据。 | 勾选 OpenVPN 或 L2TP 隧道，或留空。 |
| `an OpenVPN username is 3 to 48 characters` / `an OpenVPN username can only contain letters, digits, - _ . and @ (found "…")` | 用户名不符合规则。 | 例如 `roya` 或 `roya.k`。 |
| `two users were given the same username "…"; each logs in as themselves` | “凭据”标签页两行使用了同一用户名。 | 每个用户用不同的。 |
| `the username "…" is already used on …` | 用户名在每条 OpenVPN 隧道内唯一。 | 换个名称。 |
| `an OpenVPN password is 6 to 64 characters` / `an OpenVPN password cannot contain spaces` | 密码不符合规则。 |  |
| `a subscription id is 8 to 64 characters` / `a subscription id can only contain letters, digits, - and _ (found "…")` | “凭据”标签页输入的订阅 id。 | 例如 `roya-2024-link`，或留空自动生成。 |
| `that subscription id cannot be used; choose another, or leave it empty for one to be drawn` | 每个链接在整个面板内唯一；不透露它属于谁。 | 换一个 id，或不填。 |
| `too many subscription ids refused; wait a while, or leave it empty for one to be drawn` | 一个代理商一小时内五次占用 id：这是在探测哪些链接存在。 | 留空。 |
| `device limit reached` (400) | 客户已持有 64 个设备文件，为单客户上限。 | 删除一个设备。 |
| `address pool exhausted` (400) | 隧道子网没有空闲地址。 | 扩大接口子网，或换接口。 |
| `no interfaces configured; create one before adding customers` (log) | 在任何隧道之前创建了客户。 | 先创建接口。 |
| `every address on … is in use. Give it a wider subnet, or remove devices that are no longer needed` | 新设备没有可用地址。 | 按消息所说处理。 |
| `this customer already has … devices (…), which is the most one can hold` | 单个客户的设备上限。 | 删除一个设备。 |
| `customers cannot be added to a … inbound (…) of a 3x-ui panel` / `the inbound … was removed on its 3x-ui panel` | 节点的该入站不接收客户。 | 换一条隧道。 |
| `no clients selected` / `… clients selected, limit is 1000` / `nothing to change` / `unknown action …` | 批量操作未选择、选太多或无事可做。 | 最多选 1000 个并选一项改动。 |
| `refusing to bulk delete … clients` | 这组客户无法一步删除。 | 选中后删除。 |
| `how many is between 1 and 200` / `a name prefix is required for this naming` / `the prefix and postfix together are at most 48 characters` | 批量创建。 | 改正所指字段。 |
| `created … of … before failing: …` | 批量创建中途停止。已创建的客户保留。 | 读冒号后的原因；补建其余。 |
| `an L2TP password is printable characters with no spaces, quotes, # or backslash` | 该密码会破坏服务器的密钥文件。 | 去掉这些字符。 |
| `no customer called …` | 机器人或请求指向不存在的客户。 | 检查名称。 |
| `no devices to configure` / `no configuration could be produced for …: its interfaces are not running` | 客户没有设备，或其隧道都未运行。 | 添加设备，或启动隧道。 |
| `no key of kind …` | API 被要求生成不存在的密钥类型。 | 使用请求提供的类型。 |
| `the traffic allowance can be at most 1 PiB` / `the duration can be at most … days` / `that is more than a hundred years` / `that is more than a pebibyte` / `kind is time or traffic` | 添加时间或流量时给了不可能的值。 | 用小一些的值。 |
| `days must not be zero` / `no group named` / `the new name cannot be empty` / `group names are limited to 64 characters` / `that name is not available` / `which group?` | 分组操作。 | 改正该值。 |
| `the file contains no clients` / `unknown conflict policy …` | 导入。 | 提供含客户的文件和表单支持的策略。 |
| `one of those files does not belong to this customer` / `this customer has no files to rotate` / `this customer holds no … file to rotate` / `a protocol is …, …, …, …, … or …` | 为所选文件生成新密钥。 | 选本客户的文件。 |
| `this customer has no user …` | 请求指向套餐中不存在的用户。 | 刷新客户。 |
| `each sale of yours is held to … days, so a customer needs an end date` / `each sale of yours is held to … days; this gives …` / `each sale of yours is held to … of traffic, so a customer needs a traffic limit` / `each sale of yours is held to … of traffic; this gives …` | 所有者或您的管理员设定了单笔销售的最长与最大值。 | 在范围内销售，或请求放宽。 |
| `no users left` / `new credentials hand this plan on, and cost …; you have … left` | 您的用户数用完了。 | 请求更多。 |

### 把客户转给另一个操作员 {#handing-customers-to-another-operator}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `no customers selected` | 没有勾选任何客户。 | 先勾选客户。 |
| `only the owner and an admin hand customers to another operator` / `an admin hands customers to themselves or their own resellers` / `customers go to an admin or a reseller` | 谁能转出客户、转给谁。 | 选允许的操作员。 |
| `no operator …` / `… of the customers selected` | 操作员或部分客户已不存在，或不属于您。 | 刷新后重选。 |
| `the operator receiving them has no servers to sell; give them one first` | 接收方无法为其提供服务。 | 给接收方一个服务器。 |

## 代理商与操作员 {#resellers-and-operators}

代理商看到的提示，以及所有者在“代理商”页面看到的提示。

### 代理商自己的账户 {#a-reseller-s-own-account}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `your account has been switched off` | 登录时：所有者停用了此账户。其上每个客户也停用。 | 请所有者重新启用。 |
| `your account has been switched off` / `your account's term has ended` / `your data allowance is used up` | 任何改动时（新客户、编辑、重置、新设备）。账户已暂停，其客户停用且在续期前无法改动。仍可查看。 | 请所有者重新启用、延长日期或重新发放额度。 |
| `that server is not one of yours` | 所选服务器不是所有者分给该代理商的，或已收回。其上已有客户继续可用，仍可编辑或迁走。 | 从列表中选服务器。 |
| `this needs … at once and … of your … are free; remove or let a customer end, or ask for more` | 您的用户数按同时占用的席位计，当前没有空位容纳此客户、其复活或额外用户。四用户客户占四个席位。 | 删除一个客户、让一个结束、调低某客户的用户数，或申请更多用户数。 |
| `this needs … and you have … left; ask for more to be added` | 您的用户数按消耗单位计：创建、续期和加用户都消耗单位，不退还。 | 请管理员或所有者追加。 |
| `your customers are counted in users, so each is for a number of users: give 1 or more` | 客户被设为任意数量的同时用户，而用户上限无法计数。 | 给客户一个用户数。 |
| `too many subscription ids refused; wait a while, or leave it empty for one to be drawn` | 一小时内选了五个已被使用的订阅 id。 | id 留空，系统自动生成。 |
| `this part of the panel is the owner's` | 仅所有者可用的页面或请求。在 v2.0.0 到 v2.6.0 的节点上，来自管理面板的每个请求也如此，节点随之显示不可达。 | 在该节点上执行一次 `w-ui update`。 |

### “代理商”页面 {#the-resellers-page}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `only the panel's owner manages operators` | 只有所有者可添加、修改或删除代理商。 | 以所有者登录。 |
| `a username of at least 3 characters` / `a username uses letters, digits, and - _ . only` / `"…" is taken` | 用户名不符合规则，或其他操作员已使用（不区分大小写）。 | 换一个；生成按钮给出合规的。 |
| `a password of at least 8 characters` | 密码太短。 | 使用生成按钮。 |
| `a term of 1 to … days` | *暂缓* 的天数超出范围。 | 填 1 到 3650，或关闭 *暂缓* 并选日期。 |
| `another reseller's customers are already filed under "…"` | 同一分组下的两个代理商在客户列表上无法区分。 | 换分组名。 |
| `"…" is one of this reseller's own groups` | 该分组会连同所有者的分组一起对代理商隐藏，他自己的分组会从页面消失。 | 换名称。 |
| `a reseller's customers have to be filed under something` | 分组被清空了。 | 填分组名。 |
| `one of those servers no longer exists` | 对话框打开期间服务器被删除。 | 重新打开对话框。 |
| `one of those servers is on a machine reserved for another operator` | 运行它的节点保留给了另一个代理商。 | 选其他节点上的服务器，或改节点归属。 |
| `the panel has one owner and it cannot be handed over from here` / `the owner's role cannot be changed` / `the owner cannot be switched off` / `the panel's owner cannot be deleted` | 所有者账户不能降级、暂停或删除。 | — |
| `change your own account from the security settings, not from here` / `you cannot delete the account you are signed in with` | 所有者自己的行不在此页编辑。 | 设置 → 安全。 |
| `… has … customers: say whether to keep them under your own account or delete them with the operator` | 删除有客户的代理商需要决定客户去向。 | 选 *Keep them, under me* 或 *Delete them too*。 |
| `only the owner grants pages` / `only the owner and admins manage resellers` / `this page is not one of yours` / `could not check your pages` | 操作员使用了未授予的页面或操作。 | 请所有者授予该页面。 |
| `you have no API tokens: an admin is given them by the owner, a reseller is issued one by their admin` / `a reseller's API tokens are issued by their admin: ask your admin for one` / `you have no tokens left to issue; ask the owner for more` | 令牌是逐级下发的。 | 向上级申请。 |
| `this needs you signed in, not an API token` | 此操作只限登录的人。 | 在面板中操作。 |
| `give the token a name of up to 64 characters, so you know what it is for` / `a token lasts up to 365 days, or 0 for no end` / `tokens are given as a number from 0 to …` / `token capacity is an admin's; a reseller's tokens are issued by their admin` | 令牌表单。 | 改正该值。 |
| `users are given as a number from 0 to …` / `a reseller under an admin with a user ceiling is given a number of users` / `that is … more users than you have free (…)` / `only users the reseller has not used can be taken back: …` | 分配用户数。 | 填您持有范围内的数。 |
| `that server is not one of yours to hand down` / `that is more traffic than you have left to hand down` | 管理员给代理商的超过了自己所有。 | 只给您持有的。 |
| `only an admin can be let see every customer or every server` / `only the owner lets an admin see past their own customers and servers` / `an admin may create resellers only` / `an admin cannot change a reseller's role` / `only the owner sets how many tokens an admin has` / `… is not a role this panel has` / `… is not a page that can be granted` | 只有所有者拥有的权限，或未知值。 | 询问所有者。 |
| `the longest sale is 0 (no rule) to … days` / `the most traffic one sale gives is at most a petabyte` / `your own sales are held to … days, so your reseller's are too: 1 to …` / `your own sales are held to a traffic limit, so your reseller's are too, no larger than yours` / `a new link or password costs you users, so it costs your reseller too` | 代理商的销售规则不能比您的宽松。 | 设在您自己的范围内。 |

### 移动代理商 {#moving-a-reseller}

所有者可把代理商连同每个客户移到另一个管理员之下。见[代理商](/zh/panel/operators)。带 `dryRun` 的 `POST /api/admins/{id}/move` 会说明将发生什么。

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `only the panel's owner moves a reseller to another admin` | 管理员或代理商尝试了此操作。 | 以所有者登录。 |
| `only a reseller is moved under an admin` / `no operator …` | 移动的账户不是代理商，或已不存在。 | 选一个代理商。 |
| `the reseller is already there` | 目标就是他现在的位置。 | 选别的。 |
| `that admin no longer exists` / `a reseller goes under an admin, or back to you` | 目标不存在，或不是管理员。 | 选一个管理员，或直接归您名下。 |
| `that admin is paused, and every customer of … would go off with them` | 移到已暂停的管理员之下会切断所有人。 | 先恢复该管理员。 |
| `counting the past usage would use up the traffic of … and pause them` | **计入既往流量** 会耗尽管理员的额度。 | 关闭该项，或提高额度。 |
| `that admin has a user ceiling and … has none; give the reseller a number of users first` | 管理员按用户数计，而代理商没有用户数。 | 先给代理商用户数再移动。 |
| `that admin has … users free, and … was given …` | 新管理员的空闲用户数不足。 | 给管理员更多，或调低代理商的数量。 |
| `the reseller was moved by someone else just now; try again` | 同时进行了两次移动。 | 刷新后重试。 |

### 批量增加时间和流量 {#time-and-traffic-for-many-at-once}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `select the customers first` | 未选任何东西；没有选择就不改任何东西。 | 勾选客户，或勾表头并 *Select all*。 |
| `enter an amount of time` / `enter an amount of traffic` | 所有字段为空或为 0。 | 输入月、天或小时，或 TB、GB、MB。 |
| `… is a number of zero or more; choose add or take back for the direction` | 负值或非数字。 | 按原值输入，要减去就选 *Take back*。 |
| `… customers selected; at most … at once` / `more than … customers match; narrow the filter` | 选择超过一次请求可处理的量。 | 按分组、状态或搜索缩小范围。 |

### 批量处理代理商 {#many-resellers-at-once}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `no resellers selected` / `… resellers selected; at most … at once` | 选择为空，或超过一次请求可处理的量。 | 重新选择；太大的分开做。 |
| `the panel's owner is not changed from a selection` / `your own account cannot be part of a selection; change it from the security settings` | 所有者的行绝不批量更改。 | 在 设置 → 安全 中修改。 |
| `a panel administrator has no ceiling to change` | 延期、设上限或设服务器只适用于代理商。 | 从选择中去掉管理员。 |
| `give the traffic allowance, or 0 for no limit` / `give the customer limit, or 0 for no limit` / `choose at least one server` | 未给出该操作需要的值。 | 在对话框中填写。 |
| `say whether to keep their customers under your own account or delete them too` | 批量删除代理商需要与单个删除相同的决定。 | 选 *Keep them, under me* 或 *Delete them too*。 |

## 接口（隧道） {#interfaces-tunnels}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `the endpoint host can only contain letters, digits, . and - (found "…")` / `the endpoint host is too long` / `an IPv6 endpoint goes in brackets, as in [2001:db8::1]` | 写在每个客户文件 Endpoint 行上的内容：主机名或地址，别无其他。 | `vpn.example.com`、`203.0.113.5` 或 `[2001:db8::1]`。 |
| `DNS "…" is not an IP address; give one or more, separated by commas` | DNS 字段填解析器地址。 | `1.1.1.1` 或 `1.1.1.1, 8.8.8.8`。 |
| `a device name is at most 15 characters` / `a device name can only contain letters, digits, . - and _ (found "…")` | NAT 网卡是内核设备名。 | `eth0`、`ens3`。 |
| `a tunnel needs a name` / `name is required` | 名称为空。 | 给隧道起名。 |
| `a tunnel called "…" already exists on …` / `a tunnel called "…" already exists on this server` | 名称在每台服务器上唯一。 | 换个名称。 |
| `a tunnel name is at most 15 characters; "…" is …` / `a tunnel name can only contain letters, digits, - and _ (found "…"); it names a network device, not a host` | 名称会成为内核设备名（`wg0`）；在此填域名会在启动时失败。 | 例如 `wg0` 或 `ir443`；域名填在 **端点**。 |
| `… overlaps …, the subnet of tunnel "…"; every tunnel on a server needs its own range` | 两条隧道同一网段会让内核对同一地址有两条路由。 | 换一段，如 `10.67.0.0/16`。 |
| `… overlaps … on …, a network already on this server — another program's, such as Docker or another VPN, or the server's own; pick a range nothing here uses` | 该网段已在本机某网络设备上：Docker 网桥、另一个 VPN 接口、服务器自身网络。其上的隧道会把那些流量带进隧道。 | 选本机没有使用的网段；`ip -brief address` 可列出现有的。 |
| `"…" is too small for the … devices on this tunnel` | 新子网装不下已签发的设备。 | 更大的网段。 |
| `unknown protocol "…"` | API 给了面板不提供或节点没有的协议。 | `wireguard` 或 `openvpn`。 |
| `no driver available for "…" on this server` | 本机缺少该协议的内核或二进制（`wg`/`awg`/`openvpn`）。 | 安装：重新运行安装程序。 |
| `listen port … is out of range` | 端口超出范围。 | 1–65535。 |
| `port … is already in use on this server (…).` `Something else is listening there — another VPN, or another program.` `Choose a different port` | 无法绑定该 UDP/TCP 端口。 | 换端口，或停掉占用者（`ss -lunp`）。 |
| `the panel is not allowed to bind port … (…). ` | 低于 1024 且没有该能力。 | 安装程序的单元授予 `CAP_NET_BIND_SERVICE`；手写单元也需要。 |
| `subnet "…": …` | 不是 CIDR，或太小。 | 如 `10.9.0.0/24`。 |
| `endpoint host is required` / `endpoint host is required; it is what clients dial` | 客户连接的地址。 | 服务器的公网名称或地址。 |
| `"…" needs a port, as in vpn.example.com:51820` / `"…" has no host part` / `"…" is not an address the panel can read` | 端点或主机格式错误。 | 写主机名或地址；仅在字段要求时加端口。 |
| `MTU … is out of range (576-9000)` | 包大小超出隧道允许范围。 | 填范围内的数；见[接口](/zh/panel/interfaces#sizing-the-mtu)。 |
| `AmneziaWG mode applies to WireGuard only` / `unknown mode "…"` | 对其他协议要求了 AmneziaWG，或模式未知。 | 用 `standard`，或对 WireGuard 用 AmneziaWG。 |
| `a tunnel called … already exists on …` | 名称在服务器上唯一。 | 换个名称。 |
| `endpoint host is required; it is what clients dial` | **端点** 为空。 | 主机名或 IP。 |
| `port … is already in use on this server (…). Something else is listening there — another VPN, or another program. Choose a different port` | 端口被其他程序占用。 | 换端口，或停掉它（`ss -ltnup`）。 |
| `the panel is not allowed to bind port … (…). Ports below 1024 need CAP_NET_BIND_SERVICE` | 手写单元缺少该能力。 | 添加它，或选 1024 以上端口。 |
| `… … is already the … port of the tunnel … on this server` / `… … is already the port of the tunnel … on this server` / `… … is held by IPsec, L2TP or PPTP themselves; choose another port, or … for the standard one` | 另一条隧道占用了它。 | 换端口。 |
| `OpenConnect's DTLS needs UDP … too, or turn DTLS off` / `L2TP needs UDP 1701 and nothing else can hold it` / `PPTP needs TCP 1723 and nothing else can hold it` | 该协议也需要那个端口。 | 释放它，或按消息处理。 |
| `transport must be udp or tcp, not …` / `only OpenVPN and WireGuard have a choice of transport` | 传输字段。 | `udp` 或 `tcp`，或不填。 |
| `advanced WireGuard options apply to WireGuard tunnels only` / `obfuscation settings apply to AmneziaWG tunnels only` / `a pre-shared key applies to L2TP tunnels only` / `L2TP without IPsec applies to L2TP tunnels only` / `these settings apply to OpenConnect tunnels only` / `ways of signing in apply to IKEv2 tunnels only` | 发送了其他协议的设置。 | 从请求中去掉。 |
| `the pre-shared key is … to … printable characters, with no spaces, quotes, # or backslash` | L2TP 的密钥。 | 改正。 |
| `an OpenConnect MTU is … to …; … leaves room for DTLS on most links` / `an … MTU is … to …; … leaves room for its headers` / `with S4 = … an MTU of … makes every data packet too big for the link; at most …, or lower S4 first` | MTU。 | 范围内的值。 |
| `… already has an … tunnel; a server carries one, because the clients use fixed ports` | L2TP、PPTP 和 IKEv2 每台服务器各一个。 | 用现有的。 |
| `… runs …; … needs W-UI 3.0 or later on the node. Update it first` / `… runs …; identifier ranges and I1-I5 need W-UI 3.0 or later on the node. Update it first` | 节点版本过旧。 | 更新节点。 |
| `… is switched off; turn it on before putting a tunnel on it` | 节点已关闭。 | 打开它。 |
| `unknown traffic reset cycle …` | 隧道的 API 重置周期。 | `none`、`hourly`、`daily`、`weekly` 或 `monthly`。 |
| `a command may not contain a null byte` / `the hook is … characters; keep it under 4000` | WireGuard 的 PostUp 或 PostDown。 | 缩短或清理。 |
| `an L2TP subnet is IPv4 with room for at least two devices` | 子网太小。 | /30 或更大。 |
| `an inbound of a 3x-ui or Pasarguard node; change it on that panel` / `an inbound of a 3x-ui or Pasarguard node; remove it on that panel` | 它属于另一个面板。 | 在那里操作。 |
| `choose the tunnel to move them to` / `there is no tunnel … to move them to` / `the tunnel … is on the server being removed; choose a tunnel on another` / `the tunnel … is an inbound of another panel; choose one of this panel's tunnels` / `customer(s) are on … and no other server: move them to another tunnel, or remove them` | 删除带客户的隧道或节点。 | 选另一条隧道，或删除客户。 |
| `no free internal subnet for the inbound` | 没有可给代理入站的地址段。 | 删除不用的隧道。 |
| `this panel's own server cannot be removed` | 本地服务器是永久的。 | — |
| `… belongs to another panel and cannot be copied here` | 克隆节点的入站。 | 在那个面板上创建。 |
| `… needs AmneziaWG, and this kernel has no …` | 混淆模式需要 `amneziawg` 模块或 `amneziawg-go`。 | 重新运行安装程序（两者都装）；或用原版 WireGuard。 |
| `… already exists and belongs to another WireGuard …` / `… already exists and is not a tunnel this panel …` | 同名内核接口已存在且不属于本面板。 | 换名称，或删除多余接口（`ip link del`）。 |
| `… did not come up within …` / `interface did not start` (log) | 驱动无法拉起链路。 | 日志行的 `error=`：通常是端口、模块或权限。 |
| `… still carries … interface(s); remove the server with its tunnels and customers, which does it in one step` | 删除仍有隧道的节点。 | 在节点上用 **删除服务器**，一步内转移或删除其客户和隧道（`POST /api/nodes/{id}/remove`）。 |
| `… device(s) still use "…"; remove it with its customers, which moves or removes them in the same step` | 删除带客户的接口。 | 用 **删除隧道**，保留客户的其他服务器，转移或删除仅在其上的（`POST /api/interfaces/{id}/remove`）。 |
| `an L2TP subnet is IPv4 with room for at least two devices (a /30 or larger)` | 网段是 IPv6 或太小。 | /30 或更大的 IPv4 网段，如 `10.77.0.0/16`。 |
| `udp … is this tunnel's … port` | 为本隧道选的第二个端口它已在用。 | 换一个端口。 |
| `… is an inbound of a 3x-ui or Pasarguard node; change it on that panel, and it is read here within a minute` / `… is an inbound of a 3x-ui or Pasarguard node; remove it on that panel` | 该入站属于另一个面板。 | 在那里修改或删除。 |
| `a WireGuard profile is per device, because it carries that device's own key` | API 被要求为整条隧道生成一个 WireGuard 文件。 | 请求某个设备的文件。 |
| `… customer(s) are on … and no other server: move them to a tunnel on another, or remove them` | 要删除的服务器是这些客户唯一的服务器。 | 选择他们去向，或一并删除。 |

### 隐蔽传输 {#stealth-transports}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `a WireGuard tunnel's transport is udp, veil, anchor, drift, relay, mold, bare or mirror, not …` | 传输未知。 | 其中之一。 |
| `plain UDP is on the tunnel's own port and takes no other` / `a port of its own is needed for …, beside the tunnel's` / `port … is the tunnel's own; … needs one beside it` | 传输端口。 | 给第二个端口；`udp` 不给。 |
| `only a standard WireGuard tunnel takes …; AmneziaWG's packets are its own` / `only a WireGuard tunnel's stealth transport takes a port of its own` | 该协议不支持。 | 用标准 WireGuard。 |
| `… is not an address or a range` | 代理列表条目。 | IP 或 CIDR。 |

## 代理协议 {#proxy-protocols}

面板拒绝某值时附带所属字段。见[代理协议](/zh/panel/proxies)。

### 任意代理入站 {#any-proxy-inbound}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `native xray settings apply to an xray tunnel only` / `Hysteria2 settings apply to a Hysteria2 tunnel only` / `TUIC settings apply to a TUIC tunnel only` / `AnyTLS settings apply to an AnyTLS tunnel only` / `ShadowTLS settings apply to a ShadowTLS tunnel only` / `MASQUE settings apply to a MASQUE tunnel only` | API 把一种协议的配置块发给了另一种。 | 只发它自己的。 |
| `only a native xray inbound carries xray settings` / `only a Hysteria2 inbound carries Hysteria2 settings` / `only a TUIC inbound carries TUIC settings` / `only an AnyTLS inbound carries AnyTLS settings` / `only a ShadowTLS inbound carries ShadowTLS settings` / `only a MASQUE inbound carries MASQUE settings` | 同上，编辑时。 | 只发它自己的。 |

### Xray 入站 {#xray-inbounds}

来自表单或 API 的消息以 `xray:` 开头。

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `xray: unknown variant …` / `xray: unknown transport …` / `xray: unknown security …` / `xray: unknown flow …` / `xray: unknown fingerprint …` / `xray: unknown alpn …` / `xray: unknown tls version …` / `xray: unknown mkcp header …` / `xray: unknown xhttp mode …` / `xray: unknown routing mode …` | API 不提供的值。 | 表单提供的值。 |
| `xray: reality is for vless or trojan, not …` / `xray: reality cannot wrap the … transport` | Reality 需要 TCP、gRPC 或 XHTTP 上的 VLESS 或 Trojan。 | 改类型或传输，或用 TLS。 |
| `xray: reality needs a dest to borrow a handshake from` / `xray: reality needs at least one server name` / `xray: reality xver is 0, 1 or 2, not …` | **Reality 站点** 为空，或 PROXY 版本错误。 | 填站点。 |
| `xray: reality needs its key pair` / `xray: reality post-quantum needs its ml-dsa-65 pair` / `xray: shadowsocks needs its server key` / `xray: VLESS Encryption needs its key pair` / `xray: ECH needs its key pair` | 面板生成的某个密钥缺失。 | 关闭再开启该选项，或重建入站。 |
| `xray: VLESS Encryption is for vless, not …` / `xray: ECH is a TLS feature, not for …` / `xray: ECH needs a public (cover) name` | 选项不适配。 | 改类型或安全；填名称。 |
| `xray: a fallback is for vless or trojan, not …` / `xray: a fallback needs the tcp transport` / `xray: unknown fallback alpn …` / `xray: fallback xver is 0, 1 or 2, not …` | **回落**。 | TCP 上的 VLESS 或 Trojan。 |
| `xray: shadowsocks needs one of its AES 2022 ciphers, not …` / `xray: shadowsocks takes no transport security` / `xray: shadowsocks is served over tcp` / `xray: unknown shadowsocks network …` | Shadowsocks 设置。 | 2022 AES 加密、无安全层、TCP。 |
| `xray: a flow is for vless over tls or reality, not …/…` | 流控不适配。 | 把流控交给面板。 |
| `xray: tls needs a certificate, or the panel's own` | TLS 缺少证书。 | 粘贴证书或给出路径。 |
| `the panel has no certificate in date for "…". Issue one for that name, set the server name to the one it has, or turn the panel's certificate off and give the inbound its own` / `the panel has no certificate in date for a TLS xray inbound; issue one, or give the inbound its own` (log) | **使用面板的证书** 已开启，但面板没有该名称的证书。 | 从 `w-ui` 菜单签发一张，更正 **服务器名称 (SNI)**，或粘贴证书。 |
| `only an inbound on the panel's own server takes the panel's certificate: its key would have to go to the node with it. Give this one a certificate of its own` | 该入站位于节点上。 | 关闭面板的证书，为其单独提供证书。 |
| `xray: listen address … is not an IP` | **地址**。 | 一个 IP，或留空。 |
| `xray: unknown share address strategy …` / `xray: a custom share address needs an address` / `xray: a share address is a host only, no scheme, port or path` / `xray: subscription sort order cannot be negative` | **订阅** 字段。 | 按消息处理。 |
| `xray: raw settings: …` / `xray: raw streamSettings: …` / `xray: raw sniffing: …` / `xray: xhttp extra: …` / `not a JSON object: …` | 某个原始框不是 JSON 对象。 | 修正 JSON，或清空。 |
| `xray: unknown sockopt tproxy …` / `xray: unknown sockopt tcpcongestion …` / `xray: unknown sockopt domainStrategy …` / `xray: unknown sniffing target …` | 套接字或嗅探值。 | 表单提供的值。 |
| `xray: unknown allocate strategy …` / `xray: allocate refresh cannot be negative` / `xray: allocate concurrency cannot be negative` | **端口分配**。 | 改正该值。 |
| `xray: external proxy …: …` / `a front needs a destination to dial` / `port … is out of range` / `unknown forceTls …` / `unknown fingerprint …` / `unknown alpn …` | **外部代理** 中的一行；数字指明哪一行。 | 改正该行。 |
| `xray: unknown geo mode …` / `xray: geo source must be an http or https URL` | **地理数据**。 | 改正。 |
| `xray: unknown routing domainStrategy …` / `xray: unknown dns queryStrategy …` / `xray: an outbound has no tag` / `xray: outbound tag … is reserved` / `xray: duplicate outbound tag …` / `xray: outbound … has unknown protocol …` / `xray: outbound … settings: …` / `xray: outbound … streamSettings: …` / `xray: routing rule … has no outbound` / `xray: routing rule … names unknown outbound …` / `xray: routing rule … has unknown network …` / `xray: routing rule … names unknown protocol …` | 入站自身的路由。 | 改正所指的规则或出站。 |

### Hysteria2、TUIC、AnyTLS、ShadowTLS 和 MASQUE {#hysteria2-tuic-anytls-shadowtls-and-masque}

消息以协议名开头，如 `hysteria2: …`。

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `tls: unknown certificate mode …` / `tls: unknown min version …` / `tls: unknown max version …` / `tls: the file mode needs a certificate and a key path` / `tls: the inline mode needs a certificate and a key` | TLS 配置块。 | 两项都填，或选自签名。 |
| `hysteria2: unknown obfs type …` / `hysteria2: obfs packet size cannot be negative` / `hysteria2: obfs min packet size cannot exceed max` / `hysteria2: obfs packet size is only for the gecko obfuscator` | 混淆。 | 改正该值。 |
| `hysteria2: unknown masquerade type …` / `hysteria2: the proxy masquerade needs a URL` / `hysteria2: the file masquerade needs a directory` | 伪装。 | 填写所需内容。 |
| `hysteria2: unknown bbr profile …` / `hysteria2: bandwidth cannot be negative` / `hysteria2: ignore-client-bandwidth and the up/down caps cannot both be set` | 带宽。 | 二者只设其一。 |
| `tuic: unknown congestion control …` / `tuic: unknown udp relay mode …` / `tuic: heartbeat cannot be negative` / `tuic: auth timeout cannot be negative` | TUIC 调优。 | 改正该值。 |
| `shadowtls: unknown inner shadowsocks method …` / `shadowtls: handshake port out of range` / `shadowtls: unknown wildcard sni mode …` / `shadowtls: a per-SNI handshake needs a server name` / `shadowtls: per-SNI handshake port out of range for …` | ShadowTLS。 | 改正该值。 |

### 引擎与代理进程 {#engines-and-agents}

面板在隧道上显示这些并写入日志；代理进程自身的输出在其[单元](/zh/panel/proxies#on-the-server)的 `journalctl` 中。

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `the xray engine service is not answering` / `the sing-box engine service is not answering` / `the MASQUE engine service is not answering` / `its report is stale` | 代理进程未运行或停止上报。`yet; it is starting` 表示请等待。 | 检查代理单元和日志。 |
| `installing xray` / `installing the sing-box engine` / `installing the MASQUE engine` | 首次启动。 | 等待。 |
| `xray is not installed; put the xray binary on this server` / `sing-box is not installed; put the sing-box binary on this server` | 程序缺失。 | 不带 `--no-proxy-cores` 运行安装程序。 |
| `xray refused the config: …` / `sing-box refused the config: …` | 引擎不接受该入站的设置。它被略过，其他入站照常工作。 | 冒号后的文字指出是哪项设置；通常是原始覆盖。 |
| `… port … cannot be taken: …` | 入站的端口被其他程序占用。只有该入站停止。 | 停止那个程序（`ss -lntup`）或更换端口。每分钟重试一次。 |
| `xray did not stay up: …` / `sing-box did not stay up: …` / `xray stopped; starting it again` / `sing-box stopped; starting it again` | 引擎启动后退出。面板回到之前可用的状态，一分钟后重试。 | `journalctl -u wui-xray -n 50` 或 `journalctl -u wui-singbox -n 50`。 |
| `sing-box refused the config: …` | sing-box 拒绝了设置；正在运行的继续运行。 | 文本指明字段；常是证书路径或填充规则。 |
| `starting xray: …` / `starting sing-box: …` / `writing the xray config: …` / `writing the sing-box config: …` / `writing the xray unit: …` / `writing the sing-box unit: …` | 代理进程无法启动引擎。 | 查看引擎单元的 `journalctl`。 |
| `preparing geo data: …` / `a geosite/geoip rule is set but … is not in …; place it there or set geo data to automatic` / `fetching …: …` / `the download was empty` / `the file is larger than the …-byte ceiling` | geo 文件。 | 放置文件，或检查来源。 |
| `adding devices: …` / `removing devices: …` / `building the devices to add: …` | xray 拒绝了热更改；下一轮会重启它。 | 反复出现时查 xray 日志。 |
| `a device cut off is still connected and nothing else ends it; restarting xray` | 被切断的客户仍留在内核无法结束的连接上。 | 无需处理：xray 上的所有人片刻后重连。 |
| `could not end the connections of devices cut off` / `this server's kernel cannot end a connection` | 被切断的客户可能留在已打开的连接上，直到 xray 重启。 | 无需处理；若原因是内核，更新的内核会立即结束它们。 |
| `an xray device was left out: it has no identity` (log) / `an xray device was left out: its identity is not unique` (log) | 设备数据损坏。 | 删除后重新添加。 |
| `could not read the panel's routing for native xray; this inbound keeps its own` (log) | 数据库不可读。 | 检查面板数据库。 |
| `reading the panel's state: …` / `the panel's state was refused: …` / `state version …, this build reads …` | 代理进程与面板不匹配。 | 更新后重启代理进程。 |
| `could not read xray's usage` (log) / `could not read sing-box usage` (log) / `could not read MASQUE usage` (log) / `could not write the report` (log) | 某一轮计量失败。 | 检查引擎和磁盘。 |
| `reconciling the MASQUE server: …` / `opening the tunnel device: …` / `listening on udp …: …` / `the inbound carries no certificate` / `loading the certificate: …` / `enabling ip forwarding: …` / `has no host address` | 某个 MASQUE 入站未启动。 | UDP 端口、`/dev/net/tun`、证书或子网。 |
| `a device has no valid overlay address; skipped` (log) / `could not proxy a device` (log) / `could not assign an address` (log) / `could not advertise the route` (log) / `the MASQUE listener stopped` (log) | MASQUE 会话。 | `error=` 指明原因。 |
| `protocol "…"` | 拥有 sing-box 或 MASQUE 设备的客户的二维码或信息窗口；3.4.4 的限制。 | 使用客户的订阅页面。 |

## 主机与主机组 {#hosts-and-host-groups}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `a host has to belong to an interface` / `there is no interface …` | 主机未指定隧道，或指向已不存在的。 | 选隧道。 |
| `give the host a name so the list can be read later` / `give the host a name; it is what the config is called` | 主机没有名称。 | 起一个。 |
| `a host needs the address customers will dial` / `"…" is not a host name or address` / `"…" is not an address` | 地址字段为空或不是主机。 | 主机名或 IP。 |
| `… is not a port number` | 端口超出范围。 | 1–65535，或 0 继承隧道端口。 |
| `… already has a host called "…"` | 主机名在接口内唯一。 | 换名称。 |
| `the name is longer than 256 characters` / `the description is longer than 64 characters` | 某主机字段过长。 | 缩短。 |
| `"…" is not a format; the formats are …` | 要排除不存在的配置格式。 | 所列格式之一。 |
| `… should be just a hostname or address; the port goes in its own field` | 地址带了端口或协议头。 | 该处只填名称或地址，端口填在 **端口**。 |

### AmneziaWG 参数 {#amneziawg-values}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `no line breaks or #` / `text outside a tag; every part is a tag such as <b 0x01ff> or <r 16>` / `a tag is not closed with >` / `an empty or malformed tag` / `<b> takes bytes in hex, as <b 0x01ff>` / `<t> takes nothing` / `is not a tag both AmneziaWG implementations know; use b, r, rc, rd or t` / `an empty packet` / `the packet is … bytes; at most … fits the link` | I1-I5 包写错了。 | 改正标签，或重新生成配置。 |
| `no AmneziaWG profile fits MTU … beside this server's other tunnels` / `a profile is … or …` | 生成配置时。 | 更低的 MTU。 |
| `… is not whole bytes in hex` / `… takes a length, as …` / `the length is 1 to …` / `is not a tag both AmneziaWG implementations know; use b, r, rc, rd or t` | 签名包（I1 到 I5）写错了。 | 改正所指标签，如 `<b 0xf6ab>` 或 `<r 16>`。 |

## 出站、负载均衡器和路由 {#outbounds-balancers-and-routing}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `an outbound needs a tag; routing rules refer to it by that name` | 出站没有标签。 | 给它一个。 |
| `a tag can only contain letters, digits, - and _ (found "…")` / `that tag is too long` | 标签不符合规则。 | 字母、数字、`-` 和 `_`，短一些。 |
| `"…" is the name of a built-in outbound` | `direct` 和 `block` 为保留名。 | 换标签。 |
| `an outbound called "…" already exists` / `an outbound is already called "…"` | 标签须唯一。 | 换标签。 |
| `"…" is not an outbound kind this panel serves` | 该类型面板不运行。 | 表单提供的类型。 |
| `an outbound of this kind needs an address to reach` / `"…" is not a URL. It should look like https://vpn2.example.com:2096` | 地址缺失或格式错误。 | 输入含端口的完整地址。 |
| `a WireGuard hop needs the upstream peer's public key` / `that is not a WireGuard key` | 密钥为 44 个字符的 base64。 | 从上游配置粘贴密钥。 |
| `an OpenVPN outbound needs the client profile (.ovpn)` / `the OpenVPN profile has no remote line` | OpenVPN 配置缺失或没有服务器。 | 粘贴整个配置。 |
| `a … outbound needs its outbound object; paste the JSON or a share link` | 出站没有配置。 | 粘贴它，或分享链接。 |
| `not a share link, a WireGuard configuration, an OpenVPN profile or an Xray outbound` / `nothing to import` | 导入框不识别该文本。 | 其中之一，且完整。 |
| `that … link is malformed` / `that vmess link is not base64` / `that vmess link does not carry JSON` / `that ss link has no host and port` / `that is not valid JSON: …` | 分享链接无法解析。 | 从来源重新复制。 |
| `"…" links are not something this panel can run` / `protocol "…" is not one this panel can run` | 面板没有该协议头的引擎。 | 用表单提供的协议。 |
| `an MTU of … is outside the usable range of 576 to 1500` / `a keepalive of … seconds is outside 0 to 65535` / `"…" is not a range; it should look like 0.0.0.0/0` | WireGuard 出站某值超出范围或格式错误。 | 改正所指的值。 |
| `"…" does not resolve, so there is nothing to test` / `give a domain or address to test` / `"…" is not a member of …` | 测试对话框。 | 检查名称和成员列表。 |
| `could not bring up an outbound hop` (log) / `outbound hop process died; restarting` (log) | 跳板进程失败。 | `error=` 指明：密钥错误、上游不可达或二进制缺失。 |
| `a balancer needs a tag; rules refer to it by that name` / `a balancer called "…" already exists` | 负载均衡器没有标签，或已被占用。 | 换标签。 |
| `a balancer needs at least one outbound to send traffic to` / `there is no outbound called "…"` / `"…" has no device to balance over; a balancer's members are hops` | 成员须是存在的跳板出站。 | 添加现有的跳板出站为成员。 |
| `"…" is not a strategy; use random or leastPing` | 策略未知。 | `random` 或 `leastPing`。 |
| `"…" has no device; the fallback has to be a hop` | 备用出站不是跳板。 | 选跳板出站。 |
| `balancer "…" still includes "…"; remove it from the balancer first` / `… routing rule(s) still send traffic to "…"; change or remove them first` | 删除仍被引用的对象。 | 先移除引用。 |
| `"…" is built in and cannot be removed` | 要删除内置出站。 | 它保留；让规则改指别处。 |
| `give the rule a comment so the list can be read later` | 规则需要名称。 | 填备注。 |
| `the outbound JSON is not valid: …` / `the JSON says protocol … but the outbound is …` | 粘贴的出站。 | 改正。 |
| `that wireguard link is malformed` / `the WireGuard file needs PrivateKey, a peer PublicKey and an Endpoint` | WireGuard 导入。 | 粘贴整个文件或链接。 |
| `a WireGuard hop needs the private key this server presents to the upstream peer` / `a WireGuard hop needs the address the upstream issued this server, such as 10.2.0.2/32` / `it should look like 10.2.0.2/32` / `a password was given with no username` | 出站字段。 | 填写它们。 |
| `already exists as a built-in outbound and cannot be created again` / `is built in and cannot be switched off; rules would have nowhere to point` | 内置出站保留。 | 用别的标签。 |
| `is not a split-tunnel mode; use …` / `is not a domain name or an address` / `the tunnel cannot be the blocked outbound; pick an exit traffic can leave through` / `is switched off, so the split tunnel would route nothing` / `is switched off; everything not matched by a rule would stop working` / `does not look like a domain name; enter just the name, as in example.com` | 路由页面。 | 选开启的出口和普通名称。 |
| `is not one the router matches` / `icmp has no ports to match` / `ends before it starts` / `or one of the named groups (…)` / `country lists are not available on this panel` / `is not a country code` / `no list is published for …` | 路由规则的值。 | 改正该值。 |
| `the test URL answered …` / `this hop has no routing mark yet` / `nothing to send through a … outbound` / `the trace did not say where the request came from` / `a WireGuard hop can only be probed on Linux` / `probing is not available` | 测试出站。 | 跳板宕机或无法测试；检查测试 URL。 |
| `the longest interval is a week` / `is a private address; turn on "Allow private address" to use it` / `the URL answered …` / `no outbounds found at this URL` / `expected a JSON array of outbounds` / `still carry routing rules and were kept` | 出站订阅。 | 检查 URL 和间隔；先删除规则。 |
| `log in to NordVPN first` / `log in to PIA first` / `enter the PIA username and password` / `pick a country` / `PIA did not return a token` / `the PIA token has expired; log in again` / `PIA rejected the token; log in again` / `that server is not in PIA's list` / `the PIA server could not be reached: …` / `the selected server does not advertise a NordLynx public key` / `NordVPN did not return a NordLynx private key` | NordVPN 和 PIA 出站。 | 重新登录，或选另一台服务器。 |
| `a WARP+ key is 26 characters` / `no WARP device is registered` / `register a WARP device first` / `WARP answered without a device id and token` | WARP。 | 注册设备；检查密钥。 |
| `is OpenVPN, which xray cannot carry; its customers on this node leave from the node itself` / `an outbound is left out of native xray routing; xray cannot carry it` (log) / `a routing rule is left out of native xray; its outbound is gone or disabled` (log) | xray 无法使用该出站或规则。 | 换一种出站类型。 |
| `the kernel does not support policy routing here (…)` / `packet marking and policy routing are Linux-only, and this panel is running on …` / `customers cannot reach anything outside the tunnel until this is applied: …` (log) | 内核无法按规则路由。 | 使用发行版原装 Linux 内核；`error=` 指明。 |
| `the rule matches nothing as written; fill in at least one criterion` | 每个匹配字段都为空。 | 至少填来源、目标、域名、端口、客户、分组、接口之一。 |
| `"…" is not a network the router matches; use tcp, udp or icmp` / `icmp has no ports; drop the ports or pick tcp or udp` | 网络或端口与规则不符。 | `tcp`、`udp` 或 `icmp`；`icmp` 无端口。 |
| `there is no outbound or balancer called "…"` | 规则指向不存在的目标。 | 从列表中选。 |
| `a client is named by id here, and "…" is not one` / `an interface is named by id here, and "…" is not one` / `there is no interface with id …` | 规则按编号引用客户和隧道。 | 列表中的 id。 |
| `"…" is a balancer; the default has to be an outbound. Point a rule at the balancer instead` | 选了负载均衡器作默认。 | 选一个出站。 |
| `"…" has no dot in it, so it is not a domain name` / `"…" is too long to be a domain name` | 该文本不是域名。 | 如 `example.com`。 |
| `unknown domain strategy "…"` / `unknown query strategy "…"` | DNS 策略未知。 | 表单提供的值。 |
| `DNS needs at least one server to forward to` / `DNS server …: port … is out of range` | DNS 设置不完整。 | 添加服务器；端口为 1-65535。 |
| `traffic routing inactive: outbounds and routing rules are stored but not applied` (log) | 路由引擎无法启动（需要 `nftables` 和 `CAP_NET_ADMIN`）。 | 按 `error=` 修复；在此之前流量直接出去。 |
| `that vless link is malformed` / `that trojan link is malformed` / `that ss link is malformed` / `that hysteria2 link is malformed` / `that proxy link is malformed` | 粘贴的链接被截断或损坏。 | 从来源重新复制整条链接。 |
| `… is not an address or range; it should look like 10.2.0.2/32` | WireGuard 出站的隧道地址格式错误。 | 服务商给出的地址，带 `/32`。 |
| `port range … is not usable` | 路由规则端口格式错误。 | 如 `443`、`80,443` 或 `1000-2000`。 |

## 订阅设置 {#subscription-settings}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `"…" is already used by the panel itself` / `the path cannot start with /api/, which the panel serves` | 订阅路径会遮盖面板。 | 换路径，如 `/subscribe/`。 |
| `a path can only contain letters, digits, - and _ (found "…")` / `that path is too short to be worth having` | 路径不符合规则。 | 至少两个字符。 |
| `an update interval of … hours is outside the useful range of 1 to 168` | 间隔超出范围。 | 1 到 168。 |
| `"…" is not a template; choose one of …` | 模板不存在。 | 所列模板之一。 |
| `that notice is too long` / `that title is too long` | 某订阅文本过长。 | 缩短。 |
| `a certificate and its key go together` | 只给了一个路径。 | 两个都给，或都不给。 |
| `"…" is not an IP address` | 监听地址。 | 一个地址，或留空表示全部。 |
| `… is not a port number` | 端口超出范围。 | 1-65535。 |
| `a subscription needs a URL to fetch` / `that is not an http or https URL` / `too many redirects` / `outbound subscription fetch failed` (log) | 出站订阅。 | 在浏览器中检查 URL。 |
| `subscription certificate is unusable; serving it plain` (log) | 订阅监听器的证书文件无法读取。 | 修正路径或权限（`chown wui`）。 |
| `subscription listener failed` (log) | 端口无法绑定。 | 换端口，或释放它。 |
| `this should be the full public address, beginning with http:// or https://` / `this should be a full address, beginning with http:// or https://` / `is not a path the service can answer on` | 订阅地址或路径。 | 改正。 |
| `unknown format; it is conf, base64, links, zip or wui` (400) | 订阅链接上的 `?format=`。 | 其中之一。 |
| `this subscription has several files and no links; open this link in a browser, or add ?format=zip` | 代理应用来请求，但没有任何文件带它能读的链接；sing-box 协议不列给应用。 | 从客户页面复制链接。 |
| `no such subscription` / `no subscription token` / `no such device on this subscription` | 链接错误或已轮换。 | 把当前链接发给客户。 |

## 面板设置 {#panel-settings}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `panel port … is out of range` | 端口超出范围。 | 1–65535。 |
| `owner port … is out of range` / `the owner's port must differ from the panel's port` | **所有者专用端口**：只给所有者的端口。 | 1–65535，且不能是面板自身端口；0 关闭。 |
| `listen IP "…" is not an address` | 监听地址不是 IP。 | 一个地址，或留空。 |
| `the URI path is one segment, like /panel/` | 基础路径中间有斜杠。 | 只用一段。 |
| `session duration must be between 1 and … minutes` / `page size must be between 0 and 1000` | 数字超出范围。 | 填范围内的值。 |
| `unknown language "…"` / `unknown time zone "…"` / `unknown calendar "…"` / `unknown log level "…"` / `unknown log format "…"` | 面板不认识的值。 | 表单提供的值。 |
| `trusted proxy "…" is not an address or a CIDR` | 条目不是地址或网段。 | 如 `10.0.0.5` 或 `10.0.0.0/8`。 |
| `the collection interval is 0 to 3600 seconds` / `the online window is 10 to 86400 seconds` / `the probe interval is 10 to 86400 seconds` / `the stale TTL cannot be negative` | 某引擎间隔超出范围。 | 填范围内的值。 |
| `expiry must be between 0 and … days` / `device limit must be between 1 and …` | 新客户默认值。 | 范围内的数。 |
| `backup interval must be between 0 and … hours` / `keep between 0 and 365 backups` | 备份数值超出范围。 | 填范围内的值。 |
| `notifications need a chat id` / `unknown bot language "…"` / `notification thresholds cannot be negative` / `a threshold is a percentage, 0 to 100` / `notification time: …` | Telegram 设置。 | 改正所指字段；机器人语言用 `en` 或 `fa`。 |
| `backup time: …` / `… is more often than a backup may be taken, once every … minutes` / `… does not come round within a year` / `choose when the automatic backup is sent` | 设置 → Telegram 机器人 → 备份：机器人无法遵守的时间，或开启了却没选时间。 | 选提供的时间之一，或间隔不小于 10 分钟的 crontab 行。 |
| `could not take the automatic backup` / `could not send the automatic backup` (log, and said in the chat) | 归档无法生成，或被 Telegram 拒绝：超过 50 MB 根本不发送。 | `error=`；大数据库改从面板下载。下次按下一时间点发送。 |
| `could not read when the last automatic backup went` / `could not record when the automatic backup went` (log) | 数据库无法读写。 | 检查数据库：磁盘空间、权限。 |
| `the Bale bot needs a chat id` / `unknown Bale bot language "…"` / `Bale report time: …` / `Bale backup time: …` | 设置 → Bale 机器人：开启了但没有聊天，或语言或时间无法使用。 | 填聊天 id；`en` 或 `fa`；表单提供的时间。 |
| `the Telegram API server must begin with http:// or https://` / `the external traffic URI must begin with http:// or https://` / `the test URL must begin with http:// or https://` | 地址缺少协议头。 | 以 `http://` 或 `https://` 开头。 |
| `a mail server is required to send email` / `a from address is required to send email` / `at least one recipient is required to send email` / `mail port … is out of range` / `unknown mail encryption "…"` | 邮件设置不完整。 | 填所指字段。 |
| `could not deliver a notification` / `telegram bot could not send` / `telegram bot could not poll` (log) | Telegram 不可达，或令牌错误。 | `error=`：401 是令牌错误；超时是网络问题。 |
| `notifications are not available` / `backups are not available` / `the Bale bot is not available` | 面板启动时未带该部分。 | 查看启动日志。 |
| `is not an interval like 30m or 6h` / `a crontab line has 5 or 6 fields, … has …` / `bad step in …` / `bad range in …` / `is out of range in …` | 一个计划。 | 改正 crontab 行。 |

## 节点 {#nodes}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `a node needs a name` / `a node called "…" already exists` | 名称缺失或已占用。 | 换名称。 |
| `a node needs an address` / `"…" is not a URL. It should look like https://vpn2.example.com:2096` | 节点地址缺失或格式错误。 | 另一面板的完整 URL，含端口。 |
| `"…" is a private address; turn on …` | 回环或私有地址被拒作节点。 | 用公网地址，或在设置中允许私有节点。 |
| `a node needs an access token. Create one on that …` / `an access token is needed` | 节点没有令牌。 | 在另一面板：API → 新令牌。 |
| `pinning needs a certificate to pin. Fetch it from the node, or paste a sha256/… fingerprint` | 选了固定证书但没有证书。 | 获取它，或粘贴指纹。 |
| `there is no server with id …` / `this panel's own entry cannot be removed` | 服务器不存在，或就是本面板自己。 | 刷新页面；本面板不能删除。 |
| `this node only accepts a managing panel that presents a client certificate` (401) / `that client certificate was not signed by the authority this node trusts` | 节点要求 mTLS，本面板未出示或出示了错误证书。 | 两侧的 设置 → 节点：重新交换证书。 |
| `node became unreachable` / `node is not in step with this panel` (log) | 节点停止应答，或数据出现分歧。 | 检查节点自己的面板；下次轮询时同步。 |
| `node address is plain HTTP; its token travels unencrypted` (log) | 节点在无 TLS 下访问。 | 给节点证书并用 `https://`。 |
| `the TLS name is a host name: letters, digits, dots and hyphens, up to 253` / `the address must start with http:// or https://` / `a node is a W-UI, 3x-ui or Pasarguard panel` / `a node's certificate is either verified, pinned, or not checked at all` / `the allowance can start again on day 1 to 28 of the month, or 0 to never reset` / `a coefficient of … would charge nothing for traffic through this server` / `a coefficient of … charges a hundred times what the customer used` | 节点表单某值。 | 改正。 |
| `a 3x-ui node needs an API token. Make one on that panel under Settings, API tokens, then paste it here` / `a Pasarguard node needs an API key. Make one on that panel under API keys, then paste it here` / `give it an API token, or a username and password` / `3x-ui before 2.8 has no API token: give it the panel's username and password` / `3x-ui 3.1 and later is reached by API token: make one under Settings, API tokens` | 另一面板的登录方式。 | 按消息处理。 |
| `customer file(s) are on …; take them off it first, so their clients there are removed` / `this panel's own entry cannot be edited` / `give the token a name so you know what it is for` | 删除或编辑节点或令牌。 | 按消息处理。 |
| `that address is inside this server's own network` / `no usable address for …` / `is not an address this panel can dial` | 节点地址是私有的或无法解析。 | 公网地址，或允许私有节点。 |
| `could not reach it: …` / `it answered …` / `the token was refused; issue a new one on that panel` / `it answered, but not like a W-UI panel` / `it refused: …` / `that panel is older than this one` / `it has no node endpoint` / `it answered, but not like a 3x-ui panel` / `it answered, but not like a Pasarguard panel` / `the API key was refused; make a new one on that Pasarguard panel under API keys` / `the API token was refused; make a new one on that 3x-ui panel under Settings, API tokens` / `the username or password was refused` / `nothing answered there; the address needs that panel's secret path, as in its access URL` / `it refused the sign-in itself (403)` | 测试或同步节点。 | 检查 URL、令牌，以及另一面板在运行且已更新。 |
| `the node presented no certificate at all` / `the node's certificate is not the one pinned for it: expected …, it presented …` / `this node is set to accept one certificate, but no fingerprint is stored for it` / `there is no certificate to read: … is not an https address` / `that does not look like a certificate: paste the whole block, from BEGIN CERTIFICATE to END CERTIFICATE` / `this panel has no client certificate yet; open the node's settings and copy the authority once, which mints it` | 节点的 TLS。 | 重新获取证书，或修正设置。 |
| `this panel updates itself from its own page, not as a node` | 要求本服务器作为节点更新。 | 从 **概览** 更新。 |
| `this panel cannot read another panel's users` / `users are brought in only from a 3x-ui or Pasarguard node` / `users are brought in only from a W-UI, 3x-ui or Pasarguard node` / `did not hand its customers over` / `cannot hand its customers over until its panel is updated to this version` / `nothing to hand over` / `a tunnel without both ids` / `may have been handed over already` | 从节点导入用户。 | 更新节点；重试前按消息处理。 |
| `inbounds are made here only on 3x-ui and Pasarguard nodes` / `this panel cannot make inbounds on …` / `an inbound needs a name` / `is a … panel: choose one of its protocols` / `a port is from 1 to 65535` / `port … is already an inbound's on …` / `an inbound tagged … is already on that Pasarguard panel` / `the Pasarguard panel has no core to put the inbound in` / `the Pasarguard panel refused the inbound: …` / `the 3x-ui panel refused the inbound: …` / `has no … inbound` | 在另一面板上创建入站。 | 改正该值，或查看那个面板。 |
| `its xray did not run with this inbound` / `its xray did not run with the outbound … (…); its settings were put back as they were` / `its xray is not running: …` / `it refused the xray settings: …` / `its subscription service is off; turn it on under Settings, Subscription, where its links come from` / `before 3.1 a client's links come from the panel's settings, read signed in: give it the panel's username and password too` / `before 3.3 its xray settings are reached signed in: give it the panel's username and password too, for the outbound` / `it gave no subscription link` / `none of its nodes is connected` / `it has no node of its own to carry anything` | 另一面板上的问题。 | 在那里修复。 |
| `a node needs an access token. Create one on that panel under Settings, then paste it here` | 令牌字段为空。 | 在节点面板上创建 API 令牌并粘贴。 |
| `the username or password was refused by the Pasarguard panel` / `the username or password was refused (a panel with two-factor sign-in needs an API token instead)` | 节点面板未接受登录。 | 改正；该面板启用两步验证时用 API 令牌。 |
| `it refused the sign-in itself (403); check the address and that this panel's address may sign in there` | 3x-ui 面板在查看密码前就拦下请求。 | 检查地址及其基础路径，以及该面板上的 IP 限制。 |
| `… answered but presented no certificate` | 地址应答但没有 TLS，因此没有可固定的证书。 | 用 HTTPS 端口，或 `http://` 地址。 |
| `port … is already an inbound's on that Pasarguard panel` | 两个入站不能在那里共用端口。 | 换端口。 |
| `this panel cannot hold another panel's inbounds` | 3x-ui 或 Pasarguard 的入站被发给了本身是节点的面板。 | 从主面板创建。 |
| `it has no subscription id there, so that panel gives it no links` | 3x-ui 面板上的客户端没有订阅 ID。 | 在那个面板上给它一个。 |
| `the outbound … could not be read for xray` / `its xray settings could not be read` | 节点流量所用出站损坏。 | 在 **出站** 中打开、改正并保存。 |
| `a tunnel named is not one of this panel's own; it may have been handed over already` / `the handover leaves out …; a tunnel goes with every customer on it` | 向节点移交隧道与本面板现状不再一致。 | 刷新页面重新开始移交。 |
| `…, brought in from that panel, is no longer there` | 从节点导入的内容之后在那里被删除。 | 重新导入。 |

## 备份与恢复 {#backup-and-restore}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `"…" is not a backup file` / `"…" not found` | 名称不是我们的，或已不存在。 | 从列表中选。 |
| `"…" is not a gzip archive` / `"…" is damaged: …` | 下载被截断或文件错误。 | 重新下载。 |
| `"…" holds no database, so it is not a W-UI backup` | 归档既无 `wui.db` 也无可移植转储。 | 它不是 W-UI 归档。 |
| `"…" contains a file far too large to be one of ours` / `"…" expands to more than this can restore` | 防恶意归档的大小限制。 | 检查文件是否为 W-UI 备份。 |
| `"…" tries to write outside the data directory` | 归档中存在路径穿越。 | 它不是 W-UI 归档。 |
| `the uploaded file is empty` | 什么都没到达。 | 重新发送文件。 |
| `could not save the current state before restoring: …` | 安全副本失败，因此未恢复任何东西。 | 磁盘空间或备份目录权限。 |
| `this backup was written by a newer panel (format …); update first` | 可移植转储比本面板能理解的新。 | `w-ui update`，再恢复。 |
| `not a portable backup: …` | `wui-export.json` 无法读取。 | 用本面板制作的备份。 |
| `the restored backup could not be loaded into the database; the panel is running on the data it had` (log) | 转储未能导入；保留为 `.restore-import.json.failed`。 | `error=` 指明表和列；请报告。 |
| `the archive holds neither a database file for this engine nor a portable dump; only the other files are restored` (log) | 旧归档恢复到另一种引擎。 | 恢复到 SQLite 面板，在那里做新备份，再恢复。 |
| `restored, but this server's own addresses could not be put back` (log) | 归档的地址保留下来了。 | 检查各接口端点。 |
| `scheduled backup failed` / `could not snapshot the database; archiving the live file instead` (log) | 自动备份或其数据库副本失败。 | 磁盘空间或权限；第二条只是警告。 |
| `backup: the database could not be copied, so no backup was written; see the log for why` | SQLite 一致快照和可移植转储都无法生成。宁可不写备份，也不保留缺少数据库、恢复时会被拒的备份。Telegram 报告也会说明。 | 读它之前的日志行；通常是磁盘满（`df -h /var/backups`）或面板读不了数据库。 |
| `a backup password is at least … characters` / `this archive is encrypted; set its backup password under Settings → Backup first` / `the backup password does not open this archive, or the file was changed` / `not an encrypted archive` / `the archive is too short to be one: …` | 备份密码。 | 设置归档制作时的密码。 |
| `holds no files` / `cannot be restored: …` / `the archive contains an entry with no name` / `the archive contains an absolute path (…); it was not written by this panel` / `the uploaded file is larger than … MB, the largest backup this panel reads` | 归档不是我们的，或过大。 | 用本面板写出的归档。 |
| `the backup's database copy is damaged or incomplete` / `not a W-UI database dump` / `it ends before it is complete` / `it ends inside table …` / `the backup's database file is damaged: …` / `the backup's database file cannot be opened: …` / `the backup's database file cannot be read: …` / `the database did not take the backup exactly` | 其中的数据库损坏。 | 用另一份备份。 |
| `this backup was written by a newer panel (dump format …); update the panel first` / `with changes to the database this panel does not know; update this panel first` | 备份较新。 | `w-ui update`，再恢复。 |
| `holds a NUL character, which PostgreSQL cannot store; remove it on the panel the backup came from` | 迁移到 PostgreSQL 时。 | 在源面板上编辑那段文本。 |
| `its database copy is out of order at …` | 归档损坏。 | 用另一份备份。 |
| `larger than the 50 MB Telegram accepts from a bot` | 备份太大无法发到 Telegram。 | 从面板的 **备份** 或 `/var/backups/wui` 取。 |

## 启动面板 {#starting-the-panel}

这些会结束进程；`journalctl -u wui -n 30` 可看到。

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `another W-UI panel is already running here: …` `Two panels on one machine overwrite each other's firewall rules, and neither notices, so this one will not start` | 启动了第二个实例。 | 停掉另一个，或用它。服务运行时手动执行 `wui` 就会这样。 |
| `config: WUI_LISTEN must not be empty` / `config: WUI_OWNER_LISTEN is the same address as WUI_LISTEN; …` / `config: unknown database driver "…", want sqlite or postgres` / `config: WUI_DB_SOURCE is required for driver "…"` / `config: unsupported locale "…", want one of en, fa, zh, ru, tr` | `/etc/systemd/system/wui.service` 或 `/etc/wui/*.env` 中的环境变量。 | 修正变量。 |
| `config: WUI_BASE_PATH "…" must be a single path segment` / `config: WUI_BASE_PATH "…" may only contain letters, digits, and - _ . ~` / `config: WUI_BASE_PATH may not be "…"; it collides with the API` | 基础路径不可用。 | 由字母、数字、`-`、`_`、`.`、`~` 组成的单段，且不是 `api`。 |
| `config: WUI_TLS_CERT is set without WUI_TLS_KEY` / `config: WUI_TLS_KEY is set without WUI_TLS_CERT` / `config: the certificate and key do not form a usable pair: …` | TLS 文件不是可用的配对。 | 两个文件都给且匹配。 |
| `config: WUI_COLLECT_INTERVAL is …, minimum is 1s` | 间隔太短。 | `1s` 或更长。 |
| `database: open …: …` | 无法打开数据库。 | SQLite：`/var/lib/wui` 的权限；PostgreSQL：服务器未运行或 `db.env` 错误。用 `w-ui` → 25 → 3 检查。 |
| `database: migrate: …` | 无法把结构更新到最新。 | 附该行报告；恢复最近的备份可回退。 |
| `http server: …` | 面板端口无法绑定。 | 换端口，或释放它（`ss -ltnp`）。 |
| `config: WUI_OWNER_LISTEN is the same address as WUI_LISTEN; give the owner a port of their own or leave it empty` | 所有者端口与面板端口相同。 | 改其中一个。 |
| `keyfile: … is … bytes, not the … of a key this panel made` | 数据目录中的密钥文件损坏。 | 从备份恢复。 |
| `SQLite is in … mode, not WAL` | 数据库无法切换。 | 检查磁盘和权限。 |
| `logger: unknown level …` / `logger: unknown format …, want text or json` | `WUI_LOG_LEVEL` 或格式。 | 改正。 |
| `frontend placeholder embedded; run npm run build in web/ and rebuild` (log) | 未带 Web 界面构建的二进制。 | 使用发布版。 |
| `created first admin account; this password is shown once` (log) | 不是错误：全新数据库创建了管理员。 | 记下密码。 |

## 执行引擎 {#the-enforcement-engine}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `this kernel has no nft_quota support` / `quota enforcement inactive: limits are recorded but not applied` | 内核缺少 `nft_quota`，流量限制退回轮询并会超额。 | 发行版原装内核；`modprobe nft_quota`。概览页显示当前模式。 |
| `…: nft not found on PATH; install nftables` / `…: cannot read the ruleset (needs CAP_NET_ADMIN): …` | 防火墙工具缺失或无权限。 | 安装程序会装 nftables 并授予能力；手写单元两者都需要。 |
| `…: nftables is Linux-only and this panel is running on …` | 服务器不是 Linux。 | 在 Linux 上运行面板。 |
| `rate limiting inactive: speed limits are recorded but not applied` / `this kernel has no HTB scheduler` | 内核没有 HTB。 | 带 `sch_htb` 的内核；在此之前限速不生效。 |
| `something cleared our ruleset; rewriting it` / `the shaping hierarchy disappeared; rebuilding` (log) | 其他程序清空了 nftables 或 tc。 | 面板已重建；找出清空者（`ufw`、另一个 VPN 面板）并停掉。 |
| `enforce: reduced enforcement` | 规则集部分无法应用。 | 看 `error=` 行。 |
| `this server has no journalctl, so only the panel's own buffer is available` / `this panel's user cannot read the system journal` | 日志窗口无法读取系统日志。 | 仍显示面板近期行。要放开其余，运行消息给出的 `usermod` 命令；它同时让面板能读其他服务的日志。 |

## 运行中的隧道 {#tunnels-at-run-time}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `wgdriver: WireGuard is only available on Linux` / `ovpndriver: OpenVPN is only available on Linux` | 服务器不是 Linux。 | 在 Linux 上运行面板。 |
| `ovpndriver: openvpn is not installed` / `ovpndriver: /dev/net/tun is missing; load the tun module` | 隧道所需程序或设备缺失。 | 重新运行安装程序，或 `modprobe tun`。 |
| `ovpndriver: interface … has no certificates; recreate it` | 隧道的 PKI 丢失（从不含它的归档恢复，或被删除）。 | 删除并重建隧道；客户拿新配置。 |
| `ovpndriver: the server process would not start` / `ovpndriver: the server process is not running (last pid …)` | OpenVPN 未启动或已停止。 | `journalctl -u wui` 旁边有 OpenVPN 自己的输出。 |
| `wgdriver: awg syncconf …` / `wgdriver: configure …` | 内核拒绝了配置。 | 通常是地址重复或某对端密钥无效；`error=` 说明。 |
| `some peers were skipped because their keys could not be parsed` (log) | 某客户账户密钥有误。 | 删除该设备后重新添加。 |
| `openvpn transport changed; every customer needs their configuration again` (log) | 隧道在 UDP 和 TCP 间切换。 | 下发新配置。 |
| `this server has used its whole transfer allowance; customers are off it` (log) | 节点自己的额度（设置 → 节点）用完了。 | 提高或等重置。 |
| `a PPTP tunnel was made; its encryption has been broken for years` (log) | 一条警告。 | 优先用其他协议。 |
| `tunnel has used its whole allowance; it is off until the allowance resets` (log) / `tunnel has reached its expiry; it is off` (log) | 隧道自身的上限或到期。 | 提高上限、重置或改日期。 |
| `the root agent that runs L2TP, PPTP, IKEv2 and OpenConnect tunnels (wui-l2tp) is not answering` / `the PPP and IKEv2 service (wui-l2tp) is not answering` / `the tunnel service (wui-l2tp) is not answering` | 服务未运行。 | `systemctl status wui-l2tp.path wui-l2tp.service`。 |
| `the tunnel lets no device in; turn on a way of signing in` / `the tunnel has no certificates; recreate it` / `the tunnel has no pre-shared key; recreate it` / `the tunnel has no certificate; recreate it` | 隧道不完整。 | 按消息处理。 |
| `installing strongSwan and its EAP plugins` / `installing strongSwan, xl2tpd and pppd` / `installing pptpd and pppd` / `installing ocserv` / `engine is starting` | 某类首条隧道会安装所需程序。 | 等几分钟。 |
| `apt-get install: …: …` / `install … yourself: this distribution (…) is not one the agent knows how to install for` / `still missing after installing: …` / `ocserv refused its configuration: …` / `ocserv did not come up; is the port free? …` / `ocserv refused its new configuration, the running one is kept: …` / `pppd is not installed` | 代理进程日志。 | 按所指修复；`journalctl -u wui-l2tp`。 |
| `needs AmneziaWG, and this kernel has no amneziawg module` / `already exists and is not a tunnel this panel can manage; give the interface a different name` / `already exists and belongs to another WireGuard configuration` / `ip (install iproute2)` / `tc is not installed (install iproute2)` / `already has a … qdisc that this panel did not create; leaving it alone` | 隧道或限速无法建立。 | 安装所指的程序，或改名。 |
| `this panel's user cannot read the system journal. To allow it, run: usermod -aG systemd-journal wui && systemctl restart wui` / `this server has no journalctl` / `could not read the system journal: …` | 日志查看器。 | 运行该命令，或用 `journalctl` 看日志。 |
| `no swanctl configuration directory; is strongSwan's swanctl installed?` | 装了 strongSwan 但缺少面板用的部分。 | 重新运行安装程序。 |
| `ipam: address pool exhausted` (log) | 隧道地址已全部分出。 | 更大的子网，或另一条隧道。 |
| `required tool not installed` / `could not prepare the interface` | 缺少 WireGuard 工具，或内核拒绝了设备。 | 重新运行安装程序；该行其余部分说明是哪个。 |

## `wui` 命令 {#the-wui-command}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `setting: unknown subcommand …, want "show" or "set"` / `token: want "issue --name NAME"` / `admin: unknown subcommand, want "reset"` / `backup: want "create", "list" or "restore"` / `backup: unknown subcommand …` | 命令输错。 | `wui help`。 |
| `setting set: nothing to change; see wui help` / `setting set: --cert and --key go together` / `setting set: --sub-cert and --sub-key go together` / `setting set: --sub-enable and --sub-disable contradict` / `setting set: --sub-port is not a port` | `wui setting set` 的参数。 | 改正。 |
| `admin reset: use --password or --password-stdin, not both` / `admin reset: --password-stdin was given nothing to read` / `admin reset: password must be at least 8 characters` | `wui admin reset`。 | 按消息处理。 |
| `the installed panel's settings (…) are root's to read; run this with sudo` | 运行 `wui` 命令的用户无权读取面板设置。 | 用 `sudo` 运行。 |
| `backup check: give the archive's path` / `backup restore: give the archive's path` | 未指定文件。 | 加上路径。 |
| `firewall-sync takes the panel's data directory` / `firewall-sync runs as root: the firewall is root's` / `l2tp-agent runs as root: pppd and xl2tpd will not start otherwise` / `pptpd runs as root: GRE and pppd need it` | 手动运行了服务命令。 | 由系统运行；请用 `systemctl`。 |
| `xray-agent takes the panel's data directory` / `xray-agent runs only on Linux` / `xray-agent runs as root: xray and systemd need it` | 手动运行了 xray 代理进程。 | `systemctl status wui-xray-agent.path`。 |
| `singbox-agent takes the panel's data directory` / `singbox-agent runs only on Linux` / `singbox-agent runs as root: sing-box and systemd need it` | 手动运行了 sing-box 代理进程。 | `systemctl status wui-singbox-agent.path`。 |
| `masque-agent takes the panel's data directory` / `masque-agent runs only on Linux` / `masque-agent runs as root: the tunnel device and NAT need it` | 手动运行了 MASQUE 代理进程。 | `systemctl status wui-masque.path`。 |
| `keygen takes no arguments` / `sign takes one file: wui sign <binary>` / `verify: want a binary and its .sig` / `set WUI_SIGNING_KEY to the private half from …` | 给自己的发布版签名。 | 按消息处理。 |
| `installed …, but restarting the panel failed: …: …` | 更新已就位但未运行。 | `systemctl restart wui`。 |

## 安装程序 {#the-installer}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `run as root (sudo bash …)` | 安装程序需要 root。 | `sudo`。 |
| `unsupported distribution: …` / `unsupported architecture: …` / `cannot read /etc/os-release; unsupported system` | 仅支持 amd64 或 arm64 上的 Debian/Ubuntu/RHEL 系。 | 用受支持的系统。 |
| `unknown option: …` | 脚本没有该参数。 | `bash install.sh --help`。 |
| `--db must be sqlite or postgres, not …` | 数据库参数错误。 | `--db sqlite` 或 `--db postgres`。 |
| `port … is already served by …; pass --port with a free one` | 面板端口被占用。 | `--port N`，或让它自选。 |
| `could not install base packages` / `wireguard-tools did not install; the panel cannot serve WireGuard without it` / `nft missing; quota enforcement cannot run without nftables` | apt/dnf 失败。 | 检查网络和软件源；手动运行所示命令看原因。 |
| `download failed` / `checksum mismatch for …: the download is not the file that was released` | 下载中断或内容被改。 | 重试；持续不匹配说明镜像被篡改，不要安装。 |
| `--from-source needs Go on PATH` / `could not install Go; use --local <path> with a prebuilt binary` / `build failed` / `could not fetch the source` / `could not unpack the source` / `the source archive does not look like this project` | 从源码构建。 | 用发布版，或用自己构建的二进制配 `--local`。 |
| `no such file: …` / `installed binary is not executable` | `--local` 指向不可用的东西。 | 给出为本服务器构建的面板二进制路径。 |
| `could not install PostgreSQL` / `could not initialise PostgreSQL` / `PostgreSQL did not come up; see: journalctl -u postgresql` / `could not create the database role` / `could not create the database` / `could not set the database password` | PostgreSQL 步骤。 | 看所指日志；一个参数即可改用 SQLite（`--db sqlite`）。 |
| `service failed to start — see: journalctl -u wui -n 50 --no-pager` | 面板没起来。 | 日志末尾几行是上文 *启动面板* 的消息之一。 |
| `no answer — the terminal closed before the questions were finished` | 问题问到一半标准输入结束。 | 在终端运行，或传 `-y` 和参数。 |
| `cancelled — nothing was changed` / `nothing was deleted` | 您选了否。 | 若本意如此请再运行。 |
| `cannot read randomness from /dev/urandom` | 系统没有随机源。 | 容器损坏；不要装在那里。 |
| `port 80 is already served by …` + `no terminal to ask for another port — skipping the certificate` | Let's Encrypt 需要端口 80 而它被占用；无人值守时安装不带 TLS 继续。 | 之后：`w-ui` → 20，它会要求另一个端口。 |
| `the install mode is manual or auto, not …` | 安装模式错误。 | `manual` 或 `auto`。 |
| `--owner-port is a number from 1 to 65535` / `the owner's port must differ from the panel port (…)` | 所有者端口无效，或与面板端口相同。 | 另一个空闲端口。 |
| `… is not a Linux … program; build it for this server (GOARCH=…)` | `--local` 给了为别的系统构建的二进制。 | 按本服务器架构构建。 |
| `Go is still not on PATH after installing it` | 从源码构建时 Go 无法使用。 | 开新 shell 重跑，或装发布版。 |

## `update.sh` {#update-sh}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `W-UI is not installed on this machine; run install.sh instead` | 没有可更新的面板。 | 运行 `install.sh`。 |
| `no release … with a build for … was found` | 标签不存在，或没有本架构的二进制。 | 检查标签名；滚动构建用 `dev-latest`。 |
| `download failed` / `checksum mismatch for …` | 下载中断或内容被改。 | 重试。 |
| `signature check failed: the download is not a build this project signed` | 二进制签名与项目密钥不符。未安装任何东西。 | 不要安装。若自建发布版，用自己的密钥签名。 |
| `the installed panel cannot check signatures; the checksum is what was verified` (warning) | 已装面板构建时未带公钥。 | 无害；本次更新之后下一次会做签名检查。 |
| `the panel did not come back — see: journalctl -u wui -n 50 --no-pager` | 新面板没有启动。 | 看 *启动面板* 消息。 |

## `w-ui` 菜单 {#the-w-ui-menu}

| 消息 | 含义 | 处理办法 |
|---|---|---|
| `Please install the panel first` / `Panel installed, Please do not reinstall` | 该选项需要面板，或您已经有了。 | 先安装，或用更新选项。 |
| `Please enter the correct number [0-28]` | 不是菜单编号。 | 输入列表中的数字。 |
| `get current settings error, please check logs` | `wui setting show` 失败：数据库无法打开。 | `journalctl -u wui`；PostgreSQL 在运行吗？ |
| `panel Failed to start, Probably because it takes longer than two seconds to start, Please check the log information later` / `Panel restart failed, …` / `Panel stop failed, …` | 两秒内状态未改变。 | 稍后 `w-ui status`；再看日志。 |
| `w-ui Failed to set Autostart` / `w-ui Failed to cancel autostart` | `systemctl enable/disable` 失败。 | 单元文件缺失：重新运行安装程序。 |
| `Failed to download script, Please check whether the machine can connect Github` / `could not fetch the installer` | 无法访问 GitHub。 | 检查到 GitHub 的网络。 |
| `Could not download … from GitHub. Nothing was changed; check the server's connection and try again.` | 更新或安装脚本下载不完整。 | 检查连接后重试。 |
| `The update did not finish; the reason is above.` / `The dev update did not finish; the reason is above.` | 更新失败；不声称任何事已完成。 | 修复其上打印的原因。 |
| `Domain name cannot be empty. Please try again.` / `Invalid domain format: …` / `No domain given; cancelled` | 输入的域名为空或格式错误。 | 输入域名，如 `vpn.example.com`。 |
| `Port … is busy; cannot proceed with issuance.` / `Invalid port provided.` | ACME 验证端口。 | 另一个空闲端口；须能从互联网访问。 |
| `Certificate issuance failed, script exiting...` / `Issuing certificate failed, please check logs` / `Failed to issue certificate for IP: …` / `IP certificate setup failed.` | Let's Encrypt 拒绝或无法到达服务器。 | 端口 80（或您指定的）对互联网开放；DNS 指向本机；未被限速（每名称每周 5 次）。acme.sh 日志在 `/root/.acme.sh/`。 |
| `Certificate installation failed, script exiting...` / `Installing certificate failed, exiting.` / `Certificate files not found after installation` / `Error: Certificate or private key file not found for …` | 文件未落到 `/etc/wui/certs/<name>/`。 | 检查权限；重新运行该选项。 |
| `Failed to install acme.sh` / `Install acme failed, please check logs.` / `Installation of acme.sh failed.` / `install socat failed, please check logs` | 无法安装 acme.sh 或 socat。 | 网络；手动 `curl https://get.acme.sh`。 |
| `Auto renew failed, certificate details:` / `Auto update setup failed, script exiting...` | acme.sh 的续期或升级钩子。 | 看其下打印的详情。 |
| `Backup failed: …` / `backup failed: …` / `Restore failed: …` / `restore failed: …` | 来自 `wui backup`；冒号后是面板自己的消息，列在 *备份与恢复* 下。 | 在[备份与恢复](#backup-and-restore)中查冒号后的消息。 |
| `The panel did not come back; see: journalctl -u … -n 50` | 恢复之后。 | 看日志；之前的状态已保留。 |
| `the backup does not check out, so nothing was moved: …` / `restore failed, so nothing was moved: …` | 引擎间迁移，改动之前。 | 冒号后的文字；面板保持原样。 |
| `the panel could not load the data into …` / `the panel stopped while loading the data into …` | 引擎间迁移。面板已放回原引擎和原数据。 | 其下打印的行，以及 `journalctl -u wui`。 |
| `the panel has not finished loading after 30 minutes; it is left running on …` | 超大面板迁移，或数据库服务器太慢。 | `journalctl -u wui`；下一行说明如何回退。 |
| `PostgreSQL is not installed` / `PostgreSQL is not set up for the panel yet; choose 1 first` / `PostgreSQL install failed` | PostgreSQL 步骤缺失或失败。 | 先选 25 → 1。 |
| `No such file` | 恢复路径不存在。 | 检查路径。 |
| `ERROR: You must be root to run this script!` | 菜单需要 root。 | `sudo w-ui`。 |
