---
description: "隐蔽传输：veil 把 WireGuard 装进看起来像随机字节的 UDP 数据包；drift 把 WireGuard 做成 Web 服务器或 CDN 后面的 WebSocket；relay 用 HTTP 请求实现同样功能，适用于不支持 WebSocket 的 CDN；anchor 让网关本身就是 Web 服务器；bare 在 TLS 本身被切断时走明文 HTTP；以及密钥、数据包、服务器规则和客户端必须做的事。"
---

# 隐蔽传输 {#stealth-transports}

本页是 W-UI 七种隐蔽传输的精确规范：每种在网络上是什么样子、面板如何配置、密钥和数据包格式、服务器对每个数据报或请求做什么，以及客户端必须怎么做才能与之通信。其详细程度足以让人仅凭本页就构建出兼容的客户端。

## 通俗解释 {#in-plain-words}

有些网络靠识别来封锁 VPN。例如 WireGuard 的握手大小固定、开头字节固定，审查设备能认出并丢弃它。**传输**是隧道流量在网络上传送时的外层包装。**隐蔽传输**把 WireGuard 包起来，使流量看起来像别的东西或什么都不像，而内部的 WireGuard 保持不变并沿用自己的加密。**CDN**（内容分发网络，如 Cloudflare）是位于网站前面的大型 Web 服务器网络；经它发送的流量看起来就像普通访问网站。

| 传输 | 看起来像 | 何时使用 |
|---|---|---|
| **veil** | 随机字节的 UDP 数据包，没有固定大小或节奏。 | UDP 可用但 WireGuard 本身被封。 |
| **drift** | Web 服务器或 CDN 后面的 WebSocket。 | 只有 Web 流量能通过，且有支持 WebSocket 的 CDN。 |
| **relay** | 经 CDN 的普通 HTTP 请求，不用 WebSocket。 | CDN 不支持 WebSocket。 |
| **mold** | relay，但每个请求的形态由您选择。 | 固定的请求形式本身正被识别。 |
| **anchor** | 独占端口的网站，网关自己终结 TLS；访问者看到您自己的网站。 | 前面没有 CDN 或 Web 服务器；无需域名。 |
| **bare** | 经您自己 Web 服务器的明文 HTTP 上的 WebSocket。 | TLS 本身导致连接被切断。最弱：最后手段。 |
| **mirror** | 借用真实网站的 TLS：探测者看到的就是那个网站。 | 您希望服务器看起来与某个知名网站一模一样。 |

每种传输在下文各有一部分。每部分先说在面板中设置什么（**面板上**），再给出客户端收到的配置档，然后是完整协议。

# 隐蔽传输：veil {#stealth-transport-veil}

veil 在 UDP 上承载 WireGuard 隧道，数据包中没有任何网络可以指认的东西：没有固定字节、没有固定大小、没有固定节奏。服务器不回应任何不持有设备密钥的人，因此探测者什么也得不到，连有东西在监听都不知道。

WireGuard 本身没有改动。它的握手、密钥和重放保护保持原样；外层包装只增加隐蔽性，绝不提供信任。服务器上网关解开每个数据报，按设备和来源各用一个自己的套接字交给隧道自身的 WireGuard，因此 WireGuard 看到每个设备有自己的端点，漫游行为与在裸 UDP 上完全一样。

本页即规范。格式在 `internal/stealth`，服务器和参考客户端在 `internal/stealthgw`，面板侧在协调器中。`internal/stealth/testdata/udp.json` 是测试向量，`scripts/stealth/udp_vectors.py` 用独立实现对照本页检验它。

## 面板上 {#on-the-panel}

标准 WireGuard 隧道在表单中选择 **传输方式**，就像 OpenVPN 隧道选择 UDP 或 TCP：**UDP** 是原样的 WireGuard，**veil** 是隧道端口上原样的 WireGuard 外加旁边另一个 UDP 端口上的 veil。在 API 中是 `transport`（`udp` 或 `veil`）和 `transportPort`。该端口不能与该服务器上其他隧道的端口相同，并像隧道自身端口一样在防火墙中放行。AmneziaWG 隧道只有 UDP：它们的数据报不是 WireGuard 的。**drift**（Web 服务器或 CDN 后的 WebSocket）、**relay**（面向无 WebSocket 的 CDN、用 HTTP 请求实现）、**anchor**（网关本身即 Web 服务器）和 **bare**（明文 HTTP 上的 WebSocket）是其他几种，各在下文独立成节。

隧道本身不变。它的对端、端口和已下发的每个 `.conf` 保持原样；面板只是在旁边启动一个网关，每轮把隧道承载的设备交给它，隧道不再需要时停止它。从隧道移除、超额或停用的设备，会同时失去其对端和网关会话。在线指示和共享报告看到的是设备自己的地址，而不是网关的。

每个 WireGuard 设备有一个传输密钥，与其密钥对一起生成，轮换时一起更换；veil 出现之前创建的设备在下一轮获得。远程节点随隧道一起拿到设置和密钥。

### 配置档 {#the-profile}

W-UI 自己的应用用 `?format=wui` 读取客户订阅：

```json
{
  "version": 1,
  "title": "the subscription's title",
  "serverTime": 1700000000,
  "tunnels": [
    {
      "name": "wg0",
      "device": "phone",
      "wireguard": "[Interface]\nPrivateKey = ...",
      "transports": [
        {"type": "veil", "endpoints": ["vpn.example.com:2096"], "secret": "base64", "mtu": 1420}
      ]
    }
  ]
}
```

`wireguard` 是原版应用拿到的文件，其中 `[Peer]` 的公钥即锚点 `A`。`endpoints` 是客户连接的所有地址，最优者在前，使用 veil 端口。`serverTime` 是生成配置档时面板的时钟，供客户端保存偏移量。应用拒绝它不认识的 `version`。

## 记号 {#notation}

`|` 表示字节串拼接。HKDF 和 HMAC 基于 SHA-256。`Seal(k, n, a, p)` 是以密钥 `k`、随机数 `n`、附加数据 `a`、明文 `p` 的 ChaCha20-Poly1305；它增加 16 字节。`L` 是 ASCII 字符串 `w-ui stealth v1 `（十六字节，末尾是空格）。`be64` 是大端 64 位整数。

## 密钥 {#keys}

每个设备有一个**传输密钥** `S`：面板在创建设备时抽取的 32 个随机字节，只交给该设备。它不从设备的 WireGuard 密钥派生：后者向隧道证明设备身份，前者只让其数据包通过外层包装，任一泄漏对另一个毫无信息。

每个密钥都绑定到隧道的**锚点** `A`，即隧道的 WireGuard 公钥，每个配置档本就携带它。

```
prk     = HKDF-Extract(salt = L | "device", ikm = S)
k_tag   = HKDF-Expand(prk, "tag" | 0x00 | A, 32)
k_udp   = HKDF-Expand(prk, "udp" | 0x00 | A, 32)
k_mask  = HKDF(salt = L | "mask", ikm = A, info = "", 32)

epoch(t)    = floor(unix seconds of t / 120)
epoch_tag(e) = HMAC(k_tag, "epoch" | be64(e))[0..16]
```

`k_mask` 是公开的：任何持有该隧道配置档的人都能算出。它的存在只是为了让线路上的标签在每个数据包中都不同。

## 数据块 {#the-chunk}

每种隐蔽传输搬运的是数据块：若干 WireGuard 数据报，每个前面带长度，之后是零填充。

```
[len u16 big-endian][datagram] ... [0x00 ...]
```

数据报长 32 到 1600 字节，因此零长度永远不会是某个数据报的开头：第一个零长度处即填充开始，其后每个字节必须为零。数据块明文最多 16 000 字节。违反任一条的数据块整体拒绝。veil 上，开启包中的数据块恰含一个数据报，数据包中含一个或零个；含两个数据报的数据块被拒绝。

### 填充 {#padding}

每个会话的每个方向，发送方抽取一次下限 `base`，范围 0..63。当数据块处于该方向前 16 个数据包之内，或携带 WireGuard 握手消息（类型 1、2 或 3）时做**宽**填充 `U(base..wide)`；否则做**常规**填充 `U(min(base, normal)..normal)`。`wide` 为 512..1023，`normal` 为 64..255，默认都取最大值。`U` 为均匀分布，含两端。填充会调低以便数据包装得下，因此满尺寸内层包不带填充。

## 数据包 {#packets}

```
opening = masked_tag (16) | salt (32) | Seal(k_open, 0^12, masked_tag | salt,
                                             0x01 | 0x00 0x00 0x00 | be64(timestamp) | chunk)
data    = nonce (12, random) | Seal(k, nonce, "", chunk)

masked_tag = epoch_tag(epoch(timestamp)) XOR HMAC(k_mask, salt)[0..16]

prk_s  = HKDF-Extract(salt = salt, ikm = k_udp)
k_open = HKDF-Expand(prk_s, L | "udp open", 32)
k_up   = HKDF-Expand(prk_s, L | "udp up", 32)     client to server
k_down = HKDF-Expand(prk_s, L | "udp down", 32)   server to client
```

每个开启包的 salt 都是新的，因此 `k_open` 只封装一条消息，其固定的全零 nonce 只用一次。时间戳是客户端以 Unix 秒计的时钟，标签的时代（epoch）取自同一值。

| 尺寸 | 字节 |
|---|---|
| 最短数据包 | 28 |
| 最短开启包 | 76 |
| 客户端发送的最短开启包（`FIRST_ANSWER`） | 122 |
| 最大数据包 | 隧道 MTU + 62 |

开启包做宽填充，独立抽取（不计入那 16 个），且绝不小于 122 字节：服务器的首个应答不大于它所应答的开启包，因此没有人能让服务器发出多于它收到的数据，而数据包中 92 字节的握手响应是 122 字节。

一个密钥最多封装 2³¹ 个数据包。客户端在发送或接收达到 2³⁰ 时开启新会话；服务器在密钥达到 2³¹ 时结束会话。

## 服务器如何处理数据报 {#what-the-server-does-with-a-datagram}

凡不是发给本服务器的数据包一律沉默：什么都不发，计数器记录原因。

1. 短于 28 字节：丢弃。
1. 若源地址和端口已有会话，依次尝试把数据报当作各会话的数据包解开：在用的、待定的，以及最近 10 秒内被新会话取代的。能解开的按下文处理，到此为止。
1. 用 `HMAC(k_mask, salt)` 去掩码得到标签并在标签表中查找，表中含每个设备在前一、当前和下一时代的标签，时代变化时重建。查不到：丢弃。陌生人的数据报只耗费一次 HMAC 和一次查找。
1. 用设备的 `k_open` 解开开启包，检查版本字节、三个零字节和数据块。任一失败：丢弃。
1. 重放规则（下文）。拒绝：丢弃。
1. 数据报必须是该设备本身的握手发起（见“会话上的 WireGuard”）或 keepalive。其他一律丢弃。
1. 限额须有余量：每个源地址和端口最多 4 个设备，每设备 2 个待定会话，每设备 8 个源地址，每个网关 4096 个会话，以及下述配额。无余量：丢弃。
1. 记录 salt，为该来源和设备建立待定会话（替换同一对的已有待定会话），并把数据报交给隧道。

通过了重放规则、之后被丢弃的开启包，只要其设备在这方面的配额尚存，salt 也会记录：不记录则看到它的人之后能用，无限记录则一个设备可能填满所有人的缓存。

数据包不带序号，因此录下的数据包能再次解开。这无害：里面是 WireGuard 数据报，WireGuard 会拒绝重复。副本从不算作活动（见下文）。

### 会话 {#sessions}

会话在 WireGuard 于其上发言之前处于**待定**状态，待定会话上不发送任何东西。隧道只在某端点发来可信内容后才向它说话，因此它在某会话套接字上的首句话使会话**转为在用**。在网关转发的握手响应中隧道给设备分配的索引下收到传输消息，也会立即使会话转为在用，因为 WireGuard 对 keepalive 不作任何回应。

会话转为在用时发送一个数据包：隧道说的话，若装不进开启包的尺寸则只发填充。被它取代的在用会话仍读取 10 秒；再前一个结束。

| 定时器 | |
|---|---|
| 没有 WireGuard 发言的待定会话 | 10 秒后结束 |
| 被取代的会话 | 读取 10 秒 |
| 无活动的在用会话 | 180 秒后结束 |
| keepalive 回声 | U(0..3 s) 之后 |
| 来自隧道的单独 keepalive | 暂扣 U(0..3 s) |

**活动**指隧道在会话上的发言、设备的一次发起，或计数器高于该会话在其索引下见过的任何值的传输消息：重发的录制数据包带旧计数器，不能保活任何东西。

对于只含一个新鲜 WireGuard keepalive 的数据块，服务器在回声延迟后回一个纯填充包，除非其间已发过别的，每会话最多四个排队。WireGuard 不回应 keepalive，而什么都听不到的客户端无法区分活会话和死会话。

### 会话上的 WireGuard {#wireguard-on-a-session}

会话属于用密钥封装其开启包的那个设备，其 WireGuard 流量必须是该设备的，否则一个客户的密钥就能承载另一个客户的隧道。到达服务器的每个握手发起（无论在开启包还是数据包中）都用隧道私钥走完 WireGuard 握手响应方的前两步：MAC1 须正确，加密的静态公钥须是该会话的设备，加密的时间戳须能在与该设备的静态-静态密钥下解开，而这只有该设备的私钥能给出。任一失败即丢弃。一个会话最多一次接受 3 个发起，之后每秒 1 个。

握手响应（92 字节）、cookie 回复（64）和传输消息（32 或以上）传给隧道，由它像往常一样认证。其他一律丢弃。

### 重放规则 {#the-replay-rule}

开启包的时间戳须与服务器时钟相差不超过 60 秒（两个方向），高于下限（floor），不超过上限（limit），且其 salt 不在缓存中。缓存保存窗口仍接受的 salt，最多 262 144 个；满时拒绝所有开启包直到有条目离开。

**上限**保存在文件中，服务器不接受高于它的时间戳。时钟每当距上限 10 秒以内，就写入高于时钟 20 秒的新上限。来自时钟偏快的客户端、高于上限的开启包会被丢弃、记录其 salt，并写入高于其时间戳 20 秒的上限（但绝不超过时钟加窗口再加一步）；客户端的下一个开启包会发现上限已提高。上限只有在其写入已同步并重命名覆盖旧文件后才生效。

启动后，**下限**即文件中的上限，等于或低于它的一概不接受。上次运行接受过的任何内容时间戳都不高于其上限，因此重启、崩溃或被杀都不能让它再次被接受，缓存也无需保留。没有可用文件时，下限为时钟加窗口。代价是重启后短暂停顿：诚实的客户端要等时钟越过下限。

```
"WUIRPLY1" | be64(limit) | SHA-256 of the 16 bytes before
```

### 配额 {#allowances}

每项都是令牌桶（突发量和每秒速率），只有设备封装且通过重放规则的开启包才消耗。

| 配额 | 突发 | 每秒 |
|---|---|---|
| 一个设备开启的会话 | 16 | 1 |
| 设备超出配额发送、salt 已消耗的开启包 | 32 | 2 |
| 同一地址开启的会话 | 32 | 4 |
| 一个会话上的发起 | 3 | 1 |

## 客户端做什么 {#what-a-client-does}

- 用 WireGuard 握手发起开启会话，隧道已起时用 keepalive。绝不用用户数据开启。
- 无应答的开启包在 1、2、4 秒后重发，每次都是带新 salt 的新开启包，因为服务器一个 salt 只接受一次。最后一次之后本次尝试失败。
- 在从新会话听到回应前同时监听旧会话和新会话，之后只在新会话上发送。
- 当发送或接收达 2³⁰ 个数据包，或它发过数据的会话 10 秒没有任何回应时，开启新会话。
- 时间戳是其时钟加上与服务器的偏移（若已知）。偏差超过一分钟的时钟会像其他一切一样被静默拒绝。

`internal/stealthgw` 中的参考客户端为向本地端口发送的原版 WireGuard 做这些事。

# 隐蔽传输：drift {#stealth-transport-drift}

drift 把 WireGuard 隧道做成运营者自己的 Web 服务器或 CDN 后面的 WebSocket。前端终结 TLS，因此在网络看来设备是在访问某网站；其后的网关接收明文 HTTP，且不回应任何无法证明持有设备密钥的人。什么都证明不了的请求原样转给运营者自己的网站（伪装站点）：网关从不为陌生人自造应答，因此探测者只看到该网站。

密钥、数据块及其填充与上面的 veil 相同。格式在 `internal/stealth`（`proof.go`、`stream.go`、`websocket.go`），服务器和参考客户端在 `internal/stealthgw`（`stream.go`、`streamclient.go`）。`internal/stealth/testdata/ws.json` 是测试向量，`scripts/stealth/ws_vectors.py` 用独立实现（含 HPKE）对照本页检验。

## 面板上 {#on-the-panel-1}

在标准 WireGuard 隧道的 **传输方式** 中选 **drift**。与 veil 一样，原样 WireGuard 保留在隧道端口上。

| 字段 | API | |
|---|---|---|
| drift 端口 | `transportPort` | 前端把传输路径以明文 HTTP 转发到的 TCP 端口。 |
| 前端主机 | `transportWs.host` | 设备连接且 TLS 使用的名称：Web 服务器域名或 CDN 域名。必填。 |
| 前端端口 | `transportWs.frontPort` | 前端的 HTTPS 端口；留空为 443。 |
| 路径 | `transportWs.path` | 前端转给网关的路径：12 到 256 个字符，由字母、数字和 `/ - . _ ~` 组成。留空则抽取一个 20 字符的路径，之后再以空值保存时保留。 |
| 伪装站点 | `transportWs.origin` | 运营者的网站，`http://` 或 `https://`，不带路径。凡非设备请求都原样转到那里。留空时，此类请求返回 404，由前端按自己的样式包装。 |
| 受信任的前端 | `transportWs.proxies` | 除本机外可发送传输并指明访问者的地址或网段，逗号或空格分隔：如 CDN 的网段。 |
| 访问者报头 | `transportWs.clientHeader` | 前端用来指明访问者的报头；留空为 `X-Forwarded-For`。 |

未列出任何受信任前端时，网关只监听 127.0.0.1（供同机 Web 服务器使用），其端口在防火墙中保持关闭。列出后监听所有地址并开放端口；来自既非受信任前端又非回环地址的请求，无论携带什么都算陌生人的。访问者是访问者报头中最后一个非受信任前端的地址，在线指示和共享报告在该处看到设备。

传输有自己的密钥对，选择 drift 时生成。面板每 30 天抽取下一对并保留前一对（网关仍接受），因此至少以此频率拉取配置档的应用不会遇到不认识的密钥。私钥绝不经 API 离开面板；远程节点随隧道拿到它们，因为其网关需要。

同机的 nginx 在前，传输在端口 28081，网站保持原处：

```nginx
location /41yg3dsw2u5h97g50uvl {
    proxy_pass http://127.0.0.1:28081;
    proxy_http_version 1.1;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_read_timeout 300s;
}
```

其他每个 location 仍归网站。伪装站点设为网站自身地址时，对该路径的无证明请求由网站像任何未知路径一样回应。在 CDN 后面时，CDN 必须承载 WebSocket 和查询串。客户端从不让会话静默超过 40 秒，远低于前端给静默连接的一分钟。

### 配置档 {#the-profile-1}

```json
{"type": "drift", "endpoints": ["cdn.example.com:443"], "url": "wss://cdn.example.com/41yg3dsw2u5h97g50uvl",
 "key": "base64", "secret": "base64", "mtu": 1420}
```

`url` 是 TLS 和请求使用的名称加路径；`endpoints` 是应用实际连接的地方，应用可以改连 CDN 地址而 TLS 仍用 `url` 的名称。`key` 是传输当前公钥。密钥和锚点与 veil 相同。

## 证明 {#the-proof}

会话以一个请求开启：带 WebSocket 升级（RFC 6455，版本 13）的 GET，目标是路径加令牌 `<path>?<token>`。令牌是发给传输公钥的 HPKE 消息（RFC 9180），base 模式，使用 DHKEM(X25519, HKDF-SHA256)、HKDF-SHA256 和 ChaCha20-Poly1305：

```
token  = base64url without padding (enc (32) | HPKE-Seal(key, info, aad = "", hello))
info   = L | "proof" | 0x00 | "drift" | 0x00 | A
hello  = 0x01 | 0x00 0x00 0x00 | be64(timestamp) | tag (16) | binder (32) | zero padding (0..96)
binder = HMAC(k_bind, Export(L | "binder", 32) | hello[0..28])

tag      = HMAC(k_tag, "device")[0..16]
k_bind   = HKDF-Expand(prk, "bind" | 0x00 | A, 32)
k_stream = HKDF-Expand(prk, "stream" | 0x00 | A, 32)
```

令牌 108 到 204 字节，即 144 到 272 个字符。只有传输私钥持有者能读 hello，因此设备标签从不出现在线路上。binder 证明持有密钥：它以密钥为键并绑定到本次 HPKE 上下文的导出值，因此把标签抄进别人做的令牌不构成证明。传输名称和锚点在 `info` 中，故某传输或某隧道的令牌在别处打不开。路径不绑定，因为前端可能改写它。

会话密钥同时需要证明的临时密钥和设备密钥：

```
prk    = HKDF-Extract(salt = Export(L | "stream", 32), ikm = k_stream)
k_up   = HKDF-Expand(prk, L | "stream up", 32)     client to server
k_down = HKDF-Expand(prk, L | "stream down", 32)   server to client
```

## 会话 {#the-session}

每个二进制 WebSocket 消息是一个封装的数据块，单帧发送；客户端给帧加掩码，服务器不加。数据块用本方向密钥在 nonce `0x00000000 | le64(n)` 下封装，`n` 为本方向从 0 起的数据块编号，无附加数据。一个数据块装下等待中且能容纳的全部数据报，或一个也没有：纯填充是一方在不说任何话的情况下作出回应的方式。填充与 veil 相同，方向上前 16 个数据块和携带握手消息的数据块用宽填充。

文本消息、分片消息、长于 16 016 字节的消息、带保留位的帧、掩码方向错误的帧或打不开的数据块会结束会话。ping 得到回应，pong 忽略。无论会话如何结束，服务器发送不带原因的 1000 关闭帧，最多等客户端关闭 5 秒，然后放开连接，使原因无法从外部读出。

对证明的应答是 `101 Switching Protocols`，带 `Upgrade`、`Connection`、`Sec-WebSocket-Accept`、`Date`，以及一个 cookie，名称由传输密钥决定，值为新抽取的 16 到 96 个字符，使任意两个应答长度不同。

## 服务器如何处理请求 {#what-the-server-does-with-a-request}

凡非证明的一律原样转给伪装站点，计数器记录原因。

1. 来自既非受信任前端又非回环的地址：伪装站点。
1. 路径不是传输的路径（常数时间比较），或没有 WebSocket 升级：伪装站点。
1. 用网关持有的每个传输密钥（当前和前一个）尝试解开令牌，无论更早的是否已成功，并检查版本字节、三个零字节和填充。任一失败：伪装站点。
1. 按标签找设备并检查 binder。没有设备匹配的标签对照一个替身检查，使已知和未知标签耗时相同。失败：伪装站点。
1. 对 `enc` 应用 veil 的重放规则，使用自己的文件。高于已写上限的证明请求提高上限并最多等 2 秒，因为被拒的流让客户端损失一个连接。
1. 限额：每设备最多 8 个会话，每设备 2 个待定，每网关 4096，以及 veil 对设备和访问者地址的配额。无余量：伪装站点，在设备配额尚存时记录该证明。
1. 证明在同一把锁下只被接受一次：携带同一证明的两个连接只有一个能通过这里。
1. 回应升级，为该会话单独打开一个到隧道的套接字，承载会话。

### 会话 {#sessions-1}

会话在 WireGuard 于其套接字发言，或在网关转发的响应中隧道给设备的索引下来了传输消息之前处于**待定**，待定会话上不发送任何东西。转为在用时发送隧道说的话，或一个纯填充数据块。

会话的首个数据块必须含该设备本身的握手发起或 keepalive；绝不能是用户数据。其他内容结束会话。每个发起都像 veil 一样对照会话设备、其静态公钥和时间戳检查，一次最多 3 个，之后每秒 1 个。握手响应须为 92 字节、cookie 回复 64、传输消息 32 或以上，其他类型的数据报结束会话。

流无法被重放：其数据块只能按顺序、在本会话专属的密钥下打开。因此每个能打开的数据块都算活动，不同于 veil 的数据包。

| 定时器 | |
|---|---|
| 没有 WireGuard 发言的待定会话 | 10 秒后结束 |
| 无活动的在用会话 | 300 秒后结束 |
| 仅含填充或 keepalive 的数据块回声 | U(0..3 s) 之后，最多四个排队 |
| 来自隧道的单独 keepalive | 暂扣 U(0..3 s) |
| 关闭 | 等客户端关闭 5 秒 |

## 客户端做什么 {#what-a-client-does-1}

- 用 WireGuard 握手发起开启会话，隧道已起时用 keepalive。绝不用用户数据：没有会话时到来的数据被丢弃。
- 失败的连接 250 毫秒后重试，等待时间翻倍直至 8 秒。
- 自己静默 U(20..40 s) 后发送一个纯填充数据块；发过数据而 20 秒没听到任何东西时认为会话已死：单向流上 WireGuard 自己的 keepalive 十秒后才来，网关还会扣一会儿。
- 时间戳是其时钟加上与服务器的偏移（若已知）。

`internal/stealthgw` 中的参考客户端为向本地端口发送的原版 WireGuard 做这些事，支持 `ws://` 或 `wss://`，拨号地址与所给名称分开。

# 隐蔽传输：relay {#stealth-transport-relay}

relay 是面向不承载 WebSocket 的 CDN 的 drift。在同样的前端之后，隧道数据报放在发往传输路径的普通 POST 请求体及其应答体中传送：设备逐个请求地询问，网关用等待中的数据回答。在网络和 CDN 看来，是一个页面从自己的网站拉取数据。什么都证明不了的请求连同请求体原样转给伪装站点，与 drift 完全一致。

密钥、数据块、填充和证明与上面的 drift 相同，只是名称用 relay 自己的。格式在 `internal/stealth/poll.go`，服务器和参考客户端在 `internal/stealthgw`（`poll.go`、`pollclient.go`）。`internal/stealth/testdata/poll.json` 是测试向量，`scripts/stealth/ws_vectors.py` 用独立实现对照本页检验。

## 面板上 {#on-the-panel-2}

在标准 WireGuard 隧道的 **传输方式** 中选 **relay**。字段与 drift 相同：relay 端口、前端主机和端口、路径、伪装站点、受信任的前端及其访问者报头，规则和默认值一致。没有受信任前端时网关只监听 127.0.0.1，端口在防火墙中保持关闭。传输密钥对是它自己的，选择 relay 时生成，每 30 天轮换，前一对仍接受。隧道切换到或切离 relay 时不沿用路径或密钥，bare 前端绝不与 relay 前端共享名称或路径。

同机的 nginx 在前，传输在端口 28082：

```nginx
location /41yg3dsw2u5h97g50uvl {
    proxy_pass http://127.0.0.1:28082;
    proxy_http_version 1.1;
    proxy_set_header Connection "";
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_request_buffering off;
    proxy_buffering off;
    proxy_read_timeout 30s;
}
```

每个方向请求体最多 64 KiB，在 nginx 默认 `client_max_body_size` 之内。在 CDN 后面时，CDN 必须透传 POST 体和查询串，不得缓存该路径，不得改动请求体；对 POST 大多数 CDN 这些都不做。关闭缓冲只是缩短等待：带缓冲的前端也能工作。

### 配置档 {#the-profile-2}

```json
{"type": "relay", "endpoints": ["cdn.example.com:443"], "url": "https://cdn.example.com/41yg3dsw2u5h97g50uvl",
 "key": "base64", "secret": "base64", "mtu": 1420}
```

与 drift 相同，但用 `https://`。

## 请求 {#the-requests}

会话的首个请求是证明：`POST <path>?<token>`，令牌同 drift，`info` 中用 `relay`。其会话除密钥外还多一个值：

```
id = HKDF-Expand(prk, L | "stream id", 16)
```

之后每个请求以其 id 和自身序号指明会话：

```
POST <path>?<base64url(id)>.<n>
```

id 是 22 个字符的无填充 base64url，即表示这 16 字节的唯一文本；`n` 为十进制，1 到 4 294 967 295，无前导零：证明后首个请求为 1，网关每接受一个请求加一。id 不是密钥：知道它打不开任何东西。

每个请求（含证明）都有请求体，恰有一个 `Content-Length`，取值 18 到 65 536，且无 `Transfer-Encoding`。网关的每个应答都是 `200`、`Content-Type: application/octet-stream`、带 `Content-Length` 和应答体。两个方向的体都是会话的封装数据块，每个前带长度，且永不为空：

```
body = [be16(len) | sealed chunk] ...      1 or more, 18 to 65 536 bytes in all
```

数据块同 drift：用本方向密钥在 nonce `0x00000000 | le64(n)` 下封装，`n` 在每个方向上跨体连续，从 0 起。无话可说的一方发一个纯填充数据块。填充同 drift。

体要么整体接受，要么完全不接受。其中任何内容使用之前，每个数据块都须按下一个编号打开，只有整个体被接受编号才前进。任一数据块打不开的体什么都不改变。每个数据块都能打开而其中一个解析不了，只可能是对端自己的问题，结束会话。

## 服务器如何处理请求 {#what-the-server-does-with-a-request-1}

凡非设备的一律连请求体原样转给伪装站点，计数器记录原因。

1. 来自既非受信任前端又非回环的地址、路径不是传输路径（常数时间比较）、不是 POST，或请求体格式不符合上述：伪装站点。
1. 查询串形如 `<id>.<n>`：id 须是本网关的会话，该会话不能有正在处理的请求，且 `n` 须比上次接受的请求大一，或与之相同。否则转伪装站点，且不触碰会话。同一 id 下最多同时读取 4 个请求体。
1. 其他查询串视为证明，按 drift 的第 3 到 7 步判断，每设备最多 2 个 relay 会话。被接受的证明开启一个待定会话，无论之后发生什么。
1. 请求体须在 10 秒内完整到达。迟到的转伪装站点，到达多少给多少。
1. 与上次接受请求体逐字节相同的重复请求得到网关保存的应答：前端可能把请求发两次。体不同的重复归伪装站点。
1. 按会话下一编号打开请求体。打不开：伪装站点，会话保持原样，因此知道 id 的人在其下随意发送也改变不了任何东西。能打开但含解析不了的数据块：结束会话，请求转伪装站点。
1. 在证明请求上，首个数据报须是该会话设备的握手发起或 keepalive，同 drift。每个数据报都检查后交给隧道，同 drift。
1. 应答。证明请求挂起直到会话转为在用，因为待定会话上不发送任何东西；始终未转为在用的会话 10 秒后结束，其请求转伪装站点。其他请求一有数据等待设备就应答，否则挂起 250 毫秒后以纯填充数据块应答。应答装下所有等待且能容纳的内容，装不下的排在下一个应答之首。写出前先保存，以备重复请求。

60 秒内没有接受任何请求的会话结束。没有回声：客户端的轮询就是活动，其应答就是存活迹象。来自隧道的单独 keepalive 暂扣 U(0..3 s)，同 drift。

## 客户端做什么 {#what-a-client-does-2}

- 同时只有一个请求在途。有数据要发且无在途请求时立即发送。无数据时轮询，等待从 100 毫秒起，每次双向都无数据的往返后增加一半直到 5 秒，有数据的往返后重新开始，并乘以 0.75 到 1.25 间抽取的数打散；永不超过一分钟。
- 用 WireGuard 握手发起或 keepalive 开启会话，放在证明请求体中，证明只发一次：前端的重复是已用过的证明。非 `200` 或体打不开即本次尝试失败；失败后 250 毫秒重试，等待时间翻倍直至 8 秒。
- 后续请求若连接在应答完整前中断，在新连接上用相同字节重发，最多 3 次。10 秒无应答，或应答不是体可打开的 `200`，会话结束。
- 连接在请求间保持，除非应答带 `Connection: close` 或前端在两个应答之间主动发了东西。
- 在 `n` 超过 4 294 967 295 之前开启新会话。
- 其请求是同站页面中浏览器的 fetch：`Content-Type: application/octet-stream`，以及该 fetch 的 `Origin`、`Referer` 和 `Sec-Fetch-*` 字段。应用按其平台浏览器的字段和顺序发送。带 `Content-Encoding` 的应答被拒绝。

`internal/stealthgw` 中的参考客户端为向本地端口发送的原版 WireGuard 做这些事，走 `https://`（测试时 `http://`），拨号地址与所给名称分开。

# 隐蔽传输：anchor {#stealth-transport-anchor}

anchor 是没有前端的 drift：网关就是 Web 服务器，独占端口，自己终结 TLS。前面没人替它区分设备和访问者，它只凭字节在到达时判断，凡不是设备者都交给运营者自己的网站——他们发的每个字节原样转发，此后双向转发，网关既不读也不生成任何内容。设备靠固定指纹（pin）信任网关证书，因此无需域名或证书机构。

证明、会话和数据块与上面的 drift 相同，名称为 `anchor`；只有证明之前发生的事不同。请求行在 `internal/stealth/request.go` 中读取，证书在 `internal/stealth/certificate.go` 中生成，服务器和客户端的 TLS 在 `internal/stealthgw`（`tls.go`、`tlsclient.go`）。`internal/stealth/testdata/tls.json` 是测试向量，与 drift 的一起由 `scripts/stealth/ws_vectors.py` 检验。

## 面板上 {#on-the-panel-3}

在标准 WireGuard 隧道的 **传输方式** 中选 **anchor**。与 veil 一样，原样 WireGuard 保留在隧道端口上。

| 字段 | API | |
|---|---|---|
| anchor 端口 | `transportPort` | 设备连接的 TCP 端口，监听所有地址并在防火墙中放行。443 最像 Web 服务器。 |
| 服务器名称或地址 | `transportWs.host` | 设备连接的目标：指向本服务器的域名，或其地址。必填。域名同时是证书命名和设备发送的服务器名称；用地址时不发送名称。 |
| 路径 | `transportWs.path` | 同 drift：留空时抽取，之后以空值保存时保留。 |
| 伪装站点 | `transportWs.origin` | 运营者的网站，`http://`，不带路径。必填：网关在自己的 TLS 之后把每个陌生人原样交给它，因此与它用明文 HTTP 通信。 |
| 使用面板的证书 | `transportWs.usePanelCert` | 当面板自己签发的证书对该名称有效期内时使用它，限面板本机服务器上的隧道。 |
| 向伪装站点发送 PROXY 协议 | `transportWs.proxyProtocol` | 每个到伪装站点的连接以标明访问者的 PROXY protocol v2 头开启，供要求它的网站使用。 |

传输密钥同 drift：选择 anchor 时生成，每 30 天抽取下一个，前一个仍接受，API 从不显示，远程节点随隧道拿到。从其他传输切换到 anchor 时不沿用路径或密钥，切走时亦然。

### 证书 {#the-certificate}

隧道有自己的、无人签发的证书。面板在选择 anchor 时为它抽取一次 ECDSA P-256 密钥，并在隧道使用 anchor 期间一直保留：设备仅凭该密钥的指纹信任证书，因此新密钥就意味着新指纹，每个应用都要重新获取配置档才能连到隧道。证书在距到期 20 天、声称的起始时间在一天以后之后，或命名与隧道名称不符时用同一密钥重新生成——设备对这些都毫无察觉。

其中没有任何内容表明是 W-UI。它命名隧道的域名；若用地址，则命名一个抽取一次、形似私有网络主机名的名称（`kemo-tiz.lan`、`rufa42.corp`）并在续期中保持。序列号为 16 个随机字节，有效期 80 天再加最多 20 天，起始时间为生成前一周内的随机时刻，因此任何两台服务器的证书都不会对齐。它带服务器证书常见的扩展：digital signature 密钥用途、服务器认证扩展密钥用途、非 CA、名称作为备用名称，以及密钥标识符。

开启 **使用面板的证书** 时，只要面板自己的证书对隧道名称仍在有效期内且隧道在面板本机服务器上，就改用面板证书；节点的隧道永远不用它，因为其私钥须发给节点。设备此时像浏览器一样检查。当它不再覆盖该名称时，重新使用隧道自己的证书，配置档会说明。协调器的每轮保持两者最新，运行中的网关从下一个连接起使用新证书，因此续期不会结束任何会话。证书密钥绝不经 API 离开面板；远程节点随隧道拿到隧道自己的。

### 配置档 {#the-profile-3}

```json
{"type": "anchor", "endpoints": ["edge.example.com:443"], "url": "wss://edge.example.com/41yg3dsw2u5h97g50uvl",
 "pins": ["base64"], "selfSigned": true, "key": "base64", "secret": "base64", "mtu": 1420}
```

`url` 是 TLS 和请求使用的名称，带路径，端口非 443 时带端口；其中为地址时不发送名称。`pins` 是所用证书 SubjectPublicKeyInfo 的 SHA-256，标准 base64。`selfSigned` 时服务器仅凭指纹信任；否则（面板证书）`pins` 为空，证书按浏览器方式检查。`key` 是传输当前公钥。

## 服务器如何处理连接 {#what-the-server-does-with-a-connection}

1. **TLS**，在接受后 10 秒内完成。TLS 1.2 仅在 ECDHE 加 AEAD 时提供；ALPN 只有 `http/1.1`。握手失败或过慢按系统方式关闭。
1. **立即连接伪装站点。** 在读任何字节之前就打开到伪装站点的连接，使伪装站点自己的定时器从它们对直接访问者开始计时的那一刻运行；开启 PROXY 协议时，以标明访问者及其到达端口的 v2 头开启。
1. **请求行**，边到达边读。只要仍可能成为 `GET /<target> HTTP/1.1` CR LF（target 由 RFC 3986 允许路径和查询中不转义的字符组成），就仍是候选。第一个不可能属于该行的字节、4096 字节无行尾、10 秒内没有完整行、对端关闭，或伪装站点先说话或先关闭，都判定对端为陌生人。整个过程不使用任何密钥，因此判定对每个人代价相同。
1. **完整的行**只有在路径是传输路径（常数时间比较）、查询是成立的证明（drift 第 3 到 7 步，名称为 `anchor`）且使用了 TLS 1.3（每个客户端都强制）时才算设备的。无论路径和 TLS 版本如何都打开令牌，使一行的代价不透露哪项出错。完整的行无论伪装站点其间做了什么都要衡量。
1. **设备的请求头**读取，总计最多 16 KiB、10 秒，到伪装站点的连接不用就关闭。只看 `Upgrade: websocket`、`Connection: Upgrade`、`Sec-WebSocket-Version: 13` 和 `Sec-WebSocket-Key`；缺少它们的头不作回应直接关闭（先 TLS 关闭，再连接关闭），其证明作废。应答与 drift 相同，带伪装站点自己应答所带的头字段（`Server`），这是网关像访问者一样请求其首页得知的，每小时一次，失败时每分钟一次。之后会话按 drift 运行。
1. **陌生人的字节**（目前读到的全部）原样发给伪装站点，之后网关双向转发、什么都不读。半关闭原样传递，伪装站点的重置会重置访问者，伪装站点关闭时网关像 Web 服务器一样对访问者的最后字节延迟关闭最多 5 秒，以免访问者未读完应答就被重置。网关绝不向陌生人写任何自己的字节：没有状态行，没有错误页。伪装站点不可达时陌生人被直接关闭，这会暴露网关，日志每分钟记一次。

| 限额 | |
|---|---|
| 尚未判定的连接 | 512；单个地址 64。任一超出时，该地址（或全部）中最旧的立即按陌生人处理：陌生人只能挤掉陌生人。 |
| 同时转发的陌生人 | 1024。超出时空闲最久者让位（须空闲满一分钟），否则最旧者。 |
| 所有名额占满时 | 不再接受连接直到有空位；它们在系统队列中等待，如同繁忙的服务器。 |

## 链路上的人能看到什么 {#what-someone-on-the-path-can-see}

- 网关端口上的 TLS 握手及其中的证书，它是网关的而非伪装站点的。在比较二者的探测中 anchor 会暴露。像 drift 那样放在前端之后则不会。
- 被转发的应答比伪装站点自身应答晚一跳。
- 设备连接的外观就是设备 TLS 的外观。参考客户端是 Go 的，不是浏览器的；W-UI 自己的应用应像浏览器那样说话。

## 客户端做什么 {#what-a-client-does-3}

- 按配置档指定的方式检查服务器证书，绝不按服务器期望的方式：`selfSigned` 时，叶证书公钥须是指纹之一且须用 TLS 1.3，不看链、名称和日期。TLS 1.3 要求服务器用该密钥对握手签名，签名照常检查，因此展示指纹证书而不持有其私钥的服务器会失败。非 `selfSigned` 时，链须以设备信任的根结束、名称匹配 URL、按设备自身时间有效；同时带指纹时，公钥须为其一且用 TLS 1.3，指纹是第二个条件，绝不是绕过第一个条件的途径。
- 接受 TLS 1.2 时必须最终为 ECDHE 加 AEAD。任何失败都不以更弱方式重试。
- 其余同 drift 客户端：证明、会话、重试和定时器。

# 隐蔽传输：bare {#stealth-transport-bare}

bare 是面向 TLS 本身导致连接被切断的网络的 drift：设备以明文 HTTP 与运营者自己的 Web 服务器通信，后者像 drift 前端一样原样把请求交给网关。会话毫不更弱：证明、密钥、封装数据块、填充和对 WireGuard 的检查都与 drift 相同，陌生人仍只看到运营者的网站。更弱的是网络能看到的东西：没有 TLS，设备与前端之间的一切可被链路上的人读取和改写，他们能读到一个带随机文本 cookie 的请求被升级为 WebSocket。它是最弱的传输。应用最后才使用它，仅在任何加密方式都过不去且用户同意时。

格式同 drift，在 `internal/stealth`，cookie 在 `cookie.go`；服务器是 `internal/stealthgw/plain.go`，参考客户端是 drift 的。`internal/stealth/testdata/plain.json` 是测试向量，`scripts/stealth/ws_vectors.py` 用独立实现（含 cookie 规则）对照本页检验。

## 面板上 {#on-the-panel-4}

在标准 WireGuard 隧道的 **传输方式** 中选 **bare**。与其他几种一样，原样 WireGuard 保留在隧道端口上。

| 字段 | API | |
|---|---|---|
| bare 端口 | `transportPort` | Web 服务器把传输路径转发到的 TCP 端口。 |
| 前端主机 | `transportWs.host` | 设备以明文 HTTP 连接的名称。必填，且绝不能是 drift 传输使用的名称（见下文）。 |
| 前端端口 | `transportWs.frontPort` | 前端的 HTTP 端口；留空为 80。 |
| 路径 | `transportWs.path` | 同 drift：12 到 256 个字符，留空时抽取，且绝不能是 drift 传输的路径（见下文）。 |
| 伪装站点 | `transportWs.origin` | 运营者的网站，`http://` 或 `https://`，不带路径。**必填**：陌生人的应答在网络上明文传输，因此必须是网站自己的，绝不能是网关造的。 |
| 受信任的前端 | `transportWs.proxies` | 同 drift。 |
| 访问者报头 | `transportWs.clientHeader` | 同 drift。 |
| Cookie 名称 | `transportWs.cookie` | 承载设备令牌的 cookie：1 到 32 个 `A-Z a-z 0-9 - _` 字符。留空则抽取 8 到 16 个字符（首位为字母），形似网站会话 cookie 名称，之后以空值保存及密钥轮换时保留。 |

监听规则同 drift：无外部前端时只监听 127.0.0.1 且防火墙关闭，有则监听所有地址并开放。

传输有自己的密钥对，选择 bare 时生成，每 **7 天**轮换、前一对仍接受，而加密传输的为 30 天：bare 打开的每个证明都以明文穿过网络，泄漏的密钥能打开其下录制的 hello。从一种传输切换到另一种时抽取新密钥、路径和 cookie，绝不沿用旧传输的路径，即便切回来也如此：bare 明文暴露过的任何东西都不会带到加密传输，反之亦然。私钥绝不经 API 离开面板；远程节点随隧道拿到。cookie 名称不是秘密，表单会显示。

bare 前端的名称和路径是明文可读的，因此面板拒绝任一服务器任一隧道上其主机或路径属于加密传输（anchor、drift 或 relay）的 bare，也拒绝其主机或路径属于某 bare 的加密传输：共享会把加密传输与暴露的传输绑在一起。两个 bare 传输可以在各自路径上共享一个前端。

同机 80 端口上的 nginx，传输在端口 28082，网站保持原处：

```nginx
server {
    listen 80;
    server_name plain.example.com;

    location = /gu7qym3a1quw18halvk7 {
        proxy_pass http://127.0.0.1:28082;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_read_timeout 300s;
    }

    location / {
        proxy_pass http://127.0.0.1:8080;  # the site, which is also the decoy
    }
}
```

nginx 原样传递 `Cookie` 字段，网关只需要这个。不要在访问日志格式中加入 `$http_cookie`：令牌只能用一次，但也没有保留的理由。

### 配置档 {#the-profile-4}

```json
{"type": "bare", "endpoints": ["plain.example.com:80"], "url": "ws://plain.example.com/gu7qym3a1quw18halvk7",
 "cookie": "psgouzg_t", "key": "base64", "secret": "base64", "mtu": 1420}
```

`url` 总是 `ws://`，端口非 80 时带端口。`cookie` 是承载令牌的名称。`key` 是传输当前公钥，为 bare 自己的。密钥和锚点与 veil 相同。

## 证明 {#the-proof-1}

bare 的证明即 drift 的，但按自己的名称生成：

```
info = L | "proof" | 0x00 | "bare" | 0x00 | A
```

因此明文路径上看到的令牌在任何加密传输上打不开，它们的令牌在此也打不开，即使同一密钥下亦然。hello、binder 和会话密钥同 drift。

令牌不在请求目标中。会话以仅含路径的、带 WebSocket 升级的 GET 开启，令牌放在 cookie 中：

```
GET /gu7qym3a1quw18halvk7 HTTP/1.1
Host: plain.example.com
...
Cookie: psgouzg_t=<token>
Sec-WebSocket-Key: ...
```

cookie 严格读取，使一个请求只有一种读法：

- 请求恰有一个 `Cookie` 字段。
- 字段是以 `; `（分号加一个空格）连接的 `name=value` 对，两端无分隔符；每个名称是 HTTP token（RFC 9110）。
- 传输的 cookie 按其拼写原样恰好出现一次。
- 其值为 1 个或多个 `A-Z a-z 0-9 - _` 字符，即令牌本身的字符集：无引号、无空格、无 `=`。

其他任何情况都是陌生人的请求。目标带任何查询串（含空的 `?`）的请求也是陌生人的。

## 会话 {#the-session-1}

会话与 drift 逐字节相同：一个二进制消息一个封装数据块，相同 nonce、相同填充、相同的拒绝帧、相同关闭方式。对证明的应答是 `101 Switching Protocols`，带 `Upgrade`、`Connection`、`Sec-WebSocket-Accept` 和 `Date`，别无其他：没有 cookie（明文路径上客户端从不回传的 cookie 只是又一个可读之物），也没有任何扩展，无论请求提供了什么。

## 服务器如何处理请求 {#what-the-server-does-with-a-request-2}

同 drift 步骤，有两处不同：

1. 来自既非受信任前端又非回环的地址：伪装站点。
1. 路径不是传输路径（常数时间比较）、无 WebSocket 升级、带查询串，或没有按上述规则可读的 cookie：伪装站点。
1. 像 drift 打开查询串令牌一样，用网关持有的每个传输密钥打开 cookie 中的令牌。
1. 其余同 drift：按标签和 binder 找设备、对 `enc` 应用独立文件中的重放规则、限额、同一锁下只接受一次证明，然后应答。

## 链路上的人能做什么 {#what-someone-on-the-path-can-do}

他们能读、能改设备与前端间的每个字节。他们因此得到：

- **设备身份：什么也没有。** 标签在 HPKE 消息内，只有传输私钥能打开。cookie 是长度随机的随机文本。
- **令牌：没有可用之处。** 令牌只接受一次。抢在设备请求之前发送会得到应答，但会话密钥还需要设备密钥，因此他们发的首个数据块打不开，会话以 1000 关闭。设备随后到达的请求被视为陌生人的，它用新令牌重试。
- **帧：到不了任何人。** 改动、添加或截掉的帧打不开或被拒，会话结束；没有任何内容到达 WireGuard，而它本身也拒绝任何非自己封装的东西。
- **探测：看到网站。** 凡非证明的由伪装站点应答，网关不为陌生人写任何自己的字节。
- **泄漏的传输密钥**能打开其下录制的 hello，从而知道哪些录制会话属于同一设备，但拿不到会话密钥（需要设备密钥），也拿不到隧道（那是 WireGuard 的）。密钥每 7 天轮换，前一个再过 7 天作废。

他们能看到的是使用了 WebSocket、填充后帧的大小和时间，以及前端名称。

## 客户端做什么 {#what-a-client-does-4}

drift 的规则，外加：

- 把 bare 排在配置档中所有其他传输之下，且仅在用户同意使用网络可见的传输后才用。
- 其请求是浏览器从 `http://` 页面发起的升级，字段按浏览器顺序，令牌只在 cookie 中；参考客户端发送桌面版 Chrome 的。
- 明文路径上没有任何东西为应答担保，因此 101 不等于会话：应答带扩展，或首帧在 `k_down` 下打不开，即失败；只有其某个数据块打开后会话才算网关的。
- 同一令牌绝不发两次。

`internal/stealthgw` 中的参考客户端在 `Transport` 设为 `bare` 时经 `ws://` 做这些事。

# 隐蔽传输：mold {#stealth-transport-mold}

mold 是不必看起来像 relay 的 relay。运营者挑选请求的**形态**，即该传输每个请求采用的唯一形式：用哪个方法、隧道数据放在请求何处（请求体、查询串、路径或某个头字段），以及网关是用等待中的数据回应每个请求（**poll**），还是把全部写入一条长流（**sse**，Server-Sent Events）。形态之下的一切（密钥、数据块、填充和证明）都是 relay 的，名称用 mold 自己的；什么都证明不了的请求原样转给伪装站点，同 drift 和 relay。

形态在 `internal/stealth/shape.go`，请求和应答在 `shaped.go`，流在 `sse.go`，服务器和参考客户端在 `internal/stealthgw`。

## 面板上 {#on-the-panel-5}

在标准 WireGuard 隧道的 **传输方式** 中选 **mold**。字段同 relay（mold 端口、前端主机和端口、路径、伪装站点、受信任的前端及其报头），外加一个 **请求形态**：

| 形态 | 方法 | 数据位置 | 下行 |
|---|---|---|---|
| `get-poll` | GET | 查询串 | 每个请求用等待中的数据回应 |
| `put-poll` | PUT | 请求体 | 每个请求用等待中的数据回应 |
| `get-stream` | GET | 查询串 | 一条长的 `text/event-stream` 应答 |
| `post-stream` | POST | 请求体 | 一条长的 `text/event-stream` 应答 |

没有受信任前端时网关只监听 127.0.0.1，端口在防火墙中保持关闭。nginx 配置块同 relay；流形态保持 `proxy_buffering off`，且 `proxy_read_timeout` 大于一小时（流的最长运行时间）。

### 形态 {#the-shape}

违反规则的形态整体拒绝：不修补，也不猜测缺失成员。

- **方法：** 3 到 16 个大写字母；绝不用 CONNECT、TRACE、HEAD 或 OPTIONS，前端对它们特殊处理。只有 POST、PUT、PATCH 和自定义方法带请求体。
- **位置：** `body`、`query`、`path`（文本按 `/` 切成 8 到 64 字符的段）或 `header`。头名称为 1 到 32 个字母、数字或 `-`，绝不能是客户端必写或前端会改写的头（`Host`、`Cookie`、`User-Agent`、`Content-Type`、`X-Forwarded-For` 等，或任何 `Sec-`、`Proxy-` 名称）。
- **上限：** 单个请求最多携带：请求体 1024 到 65536 字节（默认 65536），请求目标 1024 到 8000（4000），或头值 1024 到 4096（3000）。
- **在途数：** 一个会话同时读取多少请求：poll 恒为 1；流旁边 1 到 4，默认 2。
- **聚合时间：** 一方等待多久把数据报聚进一个请求（默认 10 到 60 毫秒）或一个事件（0 到 20 毫秒），最多 250 毫秒。
- **流寿命：** 每条流在 30 到 3600 秒间抽取，默认 120 到 900；流无法保持时客户端可回退到轮询（默认开启）。这三个流成员在 poll 形态上被拒绝。

查询串、路径或头中的数据是无填充 base64url；请求体中是原始字节。每个数据块的编号与承载它的请求绑定（`n × 4096 + i`），因此重放的请求无法在网关已越过的编号下塞入数据块，前端对同一请求的重试也不会使编号错位。流中每个数据块是一个事件 `data: <base64>`，其间有心跳；会话的其他每个请求立即以一个纯填充数据块应答。

### 配置档 {#the-profile-5}

```json
{"type": "mold", "endpoints": ["cdn.example.com:443"], "url": "https://cdn.example.com/41yg3dsw2u5h97g50uvl",
 "key": "base64", "secret": "base64", "mtu": 1420,
 "shape": {"up": {"method": "POST", "place": "body", "limit": 65536, "inflight": 2, "gather": [10, 60]},
           "down": {"mode": "sse", "gather": [0, 20], "life": [120, 900], "fallback": true}}}
```

同 relay，但形态完整写出。

# 隐蔽传输：mirror {#stealth-transport-mirror}

mirror 借用真实网站。网关是独占 TCP 端口上的服务器。设备以一个看起来真实的 TLS 1.3 ClientHello 开场，请求借用站点的名称，并把证明藏在 hello 花在随机数和旧版会话 id 上的 64 字节中。什么都证明不了的连接（普通访问者或探测者）逐字节转发给借用站点，因此得到站点自己的证书和页面，网关的一丝内容都没有。证明持有设备密钥的连接由网关自己的 TLS 1.3 握手应答，握手是手写的，使用只有两端能算出私钥的一次性证书，记录形态仿照该站点。

证明在 `internal/stealth/faketls.go`，握手在 `fakeflight.go` 和 `tls13.go`，会话帧在 `fakesession.go`，网关在 `internal/stealthgw`。

## 面板上 {#on-the-panel-6}

在标准 WireGuard 隧道的 **传输方式** 中选 **mirror**，然后：

- **mirror 端口：** 网关作为服务器监听的 TCP 端口，在防火墙中放行。设备经隧道的主机访问它。
- **借用站点：** 真实网站的 `host:port`，如 `www.wikipedia.org:443`。设备的 hello 请求它的名称，非设备者被转发到它。请选一个访问量大、从您客户的网络访问属常态且未被封锁的网站。

无需自己的域名、证书或 Web 服务器。

## 证明 {#the-proof-2}

```
carrier    = ChaCha20-Poly1305(k_seal, plaintext, nonce 0, aad = label | hello with the carrier zeroed)
plaintext  = 0x01 | 0 0 0 | timestamp(8) | hour tag(16) | binder(16) | 0 0 0 0      (48 bytes)
binder     = HMAC-SHA-256(k_bind, b | plaintext[0:28])[0:16],  b = Expand(prk_f, "faketls binder" | X)
k_seal     = Expand(prk_f, "faketls seal" | X | T_pub | inbound_pub)
prk_f      = HKDF-Extract(salt "w-ui stealth v1 faketls", ikm = X25519(x, T))
node seed  = Expand(prk_f, "faketls node" | X | carrier),  the throwaway leaf's key
```

X 是 hello 中的 X25519 密钥份额（或其 X25519MLKEM768 混合中的 X25519 部分），x 是其背后的临时密钥，T 是传输密钥。64 字节载体即 hello 的随机数（32）和旧版会话 id（32）。小时标签在一小时内指明设备，因此证明只在那一小时有效。非证明的 hello 让网关花费与证明相同的工作量。

### 配置档 {#the-profile-6}

```json
{"type": "mirror", "endpoints": ["203.0.113.5:8443"], "site": "www.wikipedia.org",
 "key": "base64", "secret": "base64", "mtu": 1420}
```

`endpoints` 是网关可达处；`site` 是 hello 请求的名称。节点上的隧道若面板尚无其密钥，则在有之前不出现在配置档中。
