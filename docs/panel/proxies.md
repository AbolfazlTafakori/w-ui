---
description: "The proxy protocols: VLESS, VMess, Trojan and Shadowsocks on xray, Hysteria2, TUIC, AnyTLS and ShadowTLS on sing-box, and MASQUE. Every field, the links, the services and the limits."
---

# Proxy protocols

Besides the VPN tunnels of [Interfaces](/panel/interfaces), the panel serves proxy inbounds. A proxy inbound is created on the same **Interfaces** screen with **Add Interface**, customers are put on it the same way, and it counts against the same allowance.

| Menu entry in **Protocol** | Variants | Program on the server |
| --- | --- | --- |
| **Xray** | VLESS, VMess, Trojan, Shadowsocks | xray |
| **Sing-box** | Hysteria2, TUIC, AnyTLS, ShadowTLS | sing-box |
| **Sing-box** | MASQUE (listed with the family, but served by W-UI's own engine) | none |

An inbound of a 3x-ui or Pasarguard node is a different thing: see [Nodes](/panel/nodes).

## Which to choose

| Choose | Port | When | What the customer needs |
| --- | --- | --- | --- |
| VLESS with Reality | TCP | The first choice on a filtered network. No domain and no certificate. | v2rayNG, v2rayN, Hiddify, NekoBox, Streisand and other xray apps |
| VLESS, VMess or Trojan over WebSocket, gRPC, HTTPUpgrade or XHTTP | TCP | The traffic must pass a CDN or a reverse proxy. Needs a domain and a certificate. | the same apps |
| Shadowsocks | TCP (and UDP) | A simple app or router that speaks Shadowsocks 2022 and nothing else. | an app with Shadowsocks 2022 |
| Hysteria2 | UDP | Lossy or slow long links. Fast, when UDP gets through. | a Hysteria2 app |
| TUIC | UDP | Like Hysteria2, a lighter QUIC proxy. | a TUIC v5 app |
| AnyTLS | TCP | TCP with TLS, with padding that shapes packet sizes. | an AnyTLS app |
| ShadowTLS | TCP | The handshake on the wire must be that of a real, well-known site. | a sing-box based app |
| MASQUE | UDP | A full IP tunnel that looks like HTTP/3. | a MASQUE (CONNECT-IP) client; see [Links and apps](#links-and-apps) |

UDP protocols are blocked or slowed on some networks. Offer one TCP and one UDP protocol, and let the customer use whichever connects.

## Create a VLESS Reality inbound

1. Open **Interfaces** and press **Add Interface**.
2. In **Protocol** choose **Xray**. Keep **Variant** on VLESS and **Transport** on TCP.
3. Fill **Remark** (the inbound's name, `xray0` by default) and **Endpoint**: the domain or IP customers dial.
4. Keep **Port** on 443, or choose another free one. On **Security**, keep **Reality**.
5. In **Reality site** keep `www.speedtest.net` or enter a site that serves TLS 1.3 and is reachable for your customers.
6. Save. The panel draws the key pair and the short id.
7. With `ufw` or firewalld on, the panel opens the port there by itself. In your provider's firewall open it yourself: TCP 443.
8. Add a client on this inbound (see [Clients](/panel/clients)) and give them their link or subscription page.

## Create a Hysteria2 inbound

1. Open **Interfaces** and press **Add Interface**.
2. In **Protocol** choose **Sing-box**, then **Variant** Hysteria2.
3. Fill **Interface** (the name) and **Endpoint**. Keep port 443 (UDP).
4. On **Security**, leave **Certificate** on **Self-signed (drawn)**. The links then tell the app not to verify it. Use your own certificate if you want it verified.
5. Optional: set **Obfuscation** to **Salamander** if plain QUIC is filtered. Leave the password blank; the panel draws one.
6. Save. With `ufw` or firewalld on, the panel opens the port there; in your provider's firewall open UDP 443 yourself.
7. Add a client on this inbound and give them their subscription page.

## What every proxy inbound shares

- **Server**: this server or a W-UI node. It cannot be changed later.
- The name and **Endpoint** are required. The variant cannot be changed after creation.
- **Port** 1-65535, default 443. If another tunnel uses it, the form suggests the next number. The panel checks the port on the network the inbound really uses: TCP for Xray, AnyTLS and ShadowTLS; UDP for Hysteria2, TUIC, MASQUE, mKCP, and XHTTP with `h3` as its only ALPN; both for Shadowsocks. So a TCP and a UDP inbound can share one number, such as VLESS and Hysteria2 on 443.
- **With `ufw` or firewalld on, the panel opens the inbound's port there**, and closes it when the inbound goes, as for any tunnel. An Xray inbound whose **Address** is a loopback one, such as `127.0.0.1`, is left closed: it stands behind a web server on this machine. Your provider's firewall is always yours to open.
- Keys, passwords and self-signed certificates are drawn by the panel and kept when you edit the inbound.

### Allowance and lifetime

| Field | Default | Meaning |
| --- | --- | --- |
| **Total flow** (GB) | blank (no limit) | A cap on everything this inbound transfers. At the cap the inbound is taken down until the counter resets or you raise the cap. |
| **Traffic reset** | Never | Never, Hourly, Daily, Weekly or Monthly, counted from creation or the last reset. |
| **Expiry** | empty (never) | The day after which the inbound stops. |
| **Keep device usage on reset** | off | On a reset, the figures of each device are not zeroed. |

## Xray inbounds

The form has the tabs **Basics**, **Transport**, **Security**, **Sniffing**, **Routing** and **Advanced**. Shadowsocks has no Security tab.

### Basics

| Field | Default | Meaning and limits |
| --- | --- | --- |
| **Address** | blank | The one IP xray listens on. Blank listens on all. Must be an IP address. |
| **Variant** | VLESS | VLESS (the modern default), VMess (older clients), Trojan (looks like HTTPS; choosing it sets Security to TLS, and you can pick Reality again) or Shadowsocks. |
| **Transport** | TCP | See [Transport](#transport). Not offered for Shadowsocks. |
| Shadowsocks cipher | `2022-blake3-aes-128-gcm` | Or `2022-blake3-aes-256-gcm`. Do not change it once devices exist: their keys have the old length. |
| Shadowsocks **Network** | TCP + UDP | TCP + UDP, TCP or UDP. |
| **Reject replayed nonce** | off | Shadowsocks: drop a connection whose IV was seen before. |
| **VLESS Encryption (post-quantum)** | off | VLESS only. A quantum-safe layer inside VLESS, instead of TLS or Reality. The panel draws the keys; the app must support it. |
| **Disable XTLS flow** | off | VLESS over TCP with TLS or Reality uses the flow `xtls-rprx-vision`. Turn it off for an app that cannot. |

**Fallbacks** (VLESS or Trojan over TCP): a visitor or probe that is not a customer is handed to a web server, so the port can be shared with a real site. Rows are matched from the top. Each row has **SNI**, **ALPN** (`h2`, `http/1.1` or `h3`), **Path**, **Destination** (a port, host and port, or socket path) and **xver** (0, 1 or 2). A row without a destination is dropped.

**Subscription** (how the link is made):

| Field | Default | Meaning |
| --- | --- | --- |
| **Share address strategy** | Node address | Which address the links carry: the endpoint host, **Inbound listen** (the Address above) or **Custom**. A blank listen or custom address falls back to the endpoint host. |
| **Custom share address** | blank | A host only: no scheme, port or path. Required with Custom. |
| **Subscription sort order** | 0 | Lower comes first in the subscription. Not negative. |
| **Exclude from subscriptions** | off | Leave this inbound out of subscriptions. Links already given out keep working. |

The [allowance and lifetime](#allowance-and-lifetime) fields are on this tab too.

### Transport

| Transport | What it is | Fields |
| --- | --- | --- |
| TCP | Plain; pairs with Reality or a fallback. | **HTTP masquerade** with **Masquerade hosts** and **Masquerade paths** (comma separated; empty path is `/`). |
| WebSocket | Passes a CDN or reverse proxy. | **Path**, **Host**, **Extra request headers** (one `Header: value` per line), **Heartbeat (seconds)** (0 sends none). |
| gRPC | Multiplexed HTTP/2. | **Service name**, **Multi-mode**, **Authority**. |
| HTTPUpgrade | A lighter WebSocket-like carrier. | **Path**, **Host**, **Extra request headers**. |
| XHTTP | HTTP based. | **Path**, **Host**, **XHTTP mode** (`auto`, `packet-up`, `stream-up`, `stream-one`), **XHTTP extra** (on the Advanced tab). |
| mKCP | UDP; spends bandwidth for lower delay. | **Camouflage (mKCP)** (`none`, `srtp`, `utp`, `wechat-video`, `dtls`, `wireguard`), **Seed**, **MTU**, **TTI (ms)**, **Uplink (MB/s)**, **Downlink (MB/s)**, **Congestion control**. Blank numbers leave xray's defaults. |

**Accept PROXY protocol** (TCP, WebSocket, HTTPUpgrade): read the client's real address from the header a CDN or load balancer adds. Turn it on only behind one that sends it.

**Socket options** are off until **Tune the listener socket** is on. Every blank value is xray's default. Change them only for a specific reason.

| Option | Values |
| --- | --- |
| **Accept PROXY protocol**, **TCP Fast Open**, **Multipath TCP**, **IPv6 only** | on or off |
| **Transparent proxy** | `off`, `redirect`, `tproxy` |
| **Domain strategy** | `AsIs`, `UseIP`, `UseIPv4`, `UseIPv6`, `UseIPv6v4`, `UseIPv4v6`, `ForceIP`, `ForceIPv4`, `ForceIPv6`, `ForceIPv6v4`, `ForceIPv4v6` |
| **Congestion algorithm** | `bbr`, `cubic`, `reno` |
| **SO_MARK**, **Bind interface**, **Dialer proxy** | a mark number, a network device, an outbound tag |
| **Keep-alive idle (s)**, **Keep-alive interval (s)**, **User timeout (ms)**, **TCP max segment** | numbers |

With Shadowsocks only the socket options apply.

### Security

**Security** is **Reality**, **TLS** or **None**. Reality is offered for VLESS and Trojan and works over TCP, gRPC and XHTTP; with another transport the form switches to TLS. **Fingerprint** (TLS and Reality) is the browser the app imitates: `chrome` (default), `firefox`, `safari`, `ios`, `android`, `edge`, `360`, `qq`, `random`, `randomized`.

#### Reality

| Field | Default | Meaning |
| --- | --- | --- |
| **Reality site** | `www.speedtest.net` | The site whose handshake is borrowed. Several names may be listed with commas; the first is the destination (port 443) and the one in links. At least one is required. |
| **SpiderX path** | blank | The path the app crawls on the site. |
| **PROXY version** | 0 | Send the PROXY header to the destination: 0 (off), 1 or 2. |
| **Min client version** / **Max client version** | blank | Refuse xray clients outside this range. |
| **Max time difference (ms)** | 0 | Allowed clock difference; 0 is xray's default. |
| **Handshake log** | off | Log the handshake while debugging. |
| **Post-quantum (ML-DSA-65)** | off | The server also signs the handshake with an ML-DSA-65 key, against future quantum computers. The panel draws the pair, links carry the public half as `pqv`, and the app must be recent enough. Turning it off discards the pair. The site's certificate chain has to be longer than about 3500 bytes, as `dl.google.com`'s is; the form puts it in place of the default site. |

#### TLS

::: tip The panel's certificate
**Use the panel's certificate** (on by default) serves the inbound with the certificate the panel itself uses, and follows its renewals. It must be in date and issued for the **Server name (SNI)**; if there is none, the inbound is not saved and the message says for which name.

An inbound on a [node](/panel/nodes) cannot take it, since the key would have to leave this server: give that one its own certificate.
:::

| Field | Default | Meaning and limits |
| --- | --- | --- |
| **Server name (SNI)** | blank | The name the certificate is for and the links ask for. Blank uses the transport's **Host**, or else the endpoint host. |
| **Certificate source** | Paste PEM | **Paste PEM** (**Certificate (PEM)**, **Private key (PEM)**) or **File paths on the server** (**Certificate file**, **Private key file**). |
| **OCSP stapling (seconds)** | 0 (off) | Refresh interval of stapled OCSP. |
| **Build certificate chain** | off | xray assembles the full chain. |
| **ALPN** | blank | `h2`, `http/1.1`, `h3`. |
| **Min TLS version** / **Max TLS version** | blank | `1.0`, `1.1`, `1.2`, `1.3`. |
| **Reject unknown SNI** | off | Refuse a handshake for another name. |
| **Cipher suites** | blank | Colon separated, TLS 1.2 only. |
| **ECH (Encrypted Client Hello)** | off | Hides the real server name. **Public (cover) name** is then required. TLS only; the panel draws the keys. |

### Sniffing

**Sniffing** (off by default) reads the real destination. Domain rules in Routing and the BitTorrent block need it. **Inspect** chooses `http`, `tls`, `quic` and `fakedns` (the first three are preselected). **Metadata only** does not read the payload, **Route only** routes by the sniffed name but keeps the original address, **Excluded domains** and **Excluded IPs** (comma separated) are left alone.

### Routing

| Choice | Effect |
| --- | --- |
| **Off — send everything out directly** | No rules. |
| **Panel-wide (recommended)** | The default in the form. Follows the [Outbounds](/panel/outbounds) and [Routing](/panel/routing) pages. |
| **This inbound's own** | The rules, outbounds and DNS set in the editor below. |

Panel-wide routing on xray has limits: OpenVPN and Hysteria outbounds are left out, together with their rules; a rule for a network other than TCP and UDP is left out; split tunnelling and the panel's own DNS resolver are not applied. A left-out item is written to the panel log.

The custom editor has:

- **Domain strategy**: `AsIs` (default), `IPIfNonMatch` or `IPOnDemand`.
- **Rules**, applied from the top: **Send to** (an outbound, **Direct** or **Block**), **Network** (any, `tcp`, `udp`, `tcp,udp`), **Domains**, **IPs**, **Source IPs**, **Port**, **Source port**, **Protocol** (`http`, `tls`, `quic`, `bittorrent`; needs Sniffing).
- **Outbounds**: a unique **Tag** (not `api`, `direct` or `block`), a protocol (`freedom`, `blackhole`, `dns`, `vless`, `vmess`, `trojan`, `shadowsocks`, `socks`, `http`, `wireguard`, `loopback`) and two boxes of xray's own JSON, **Settings (JSON)** and **Stream settings (JSON)**.
- **DNS**: **Servers**, **Query strategy** (default, `UseIP`, `UseIPv4`, `UseIPv6`) and **Static hosts**, one `name address` per line.

**Geo data** (shown unless routing is off) provides `geoip.dat` and `geosite.dat` for `geoip:` and `geosite:` rules, in `/usr/local/share/wui-xray`.

- **Manual — I place the files** (default): copy both files there yourself. If a rule needs a missing file, the change is not applied, xray keeps its previous configuration and the error says which file is missing. `geoip:private`, the panel's default block, needs no file.
- **Automatic — download for me**: a missing file, or one older than 7 days, is downloaded when xray is started or restarted. **Download source (optional)** is an `http` or `https` base URL; blank uses the latest release of `Loyalsoldier/v2ray-rules-dat` on GitHub. A download is limited to 2 minutes and 100 MiB.

### Advanced

- **Raw overrides**: **Protocol settings override**, **Stream settings override** and **Sniffing override**. Each is a JSON object merged onto the generated inbound; where a key overlaps, yours wins. The panel does not check what is inside, so a wrong value can stop xray for all Xray inbounds.
- **XHTTP extra**: a JSON object merged into the XHTTP settings.
- **Port allocation**: **Single port (default)**, `always` (the same, stated) or `random`, which listens on a changing span of ports. **Refresh (minutes)** defaults to 5 and **Port count** to 3; neither may be negative. Your firewall must allow the ports used.
- **External proxies**: extra links for a CDN edge, reverse proxy or tunnel that forwards to this inbound. Each front has **Address** (required), **Port** (blank is the inbound's), **Security** (**security: same**, `none` or `tls`), **Remark**, **SNI**, **Fingerprint** and **ALPN**. The inbound's own link stays.

## Sing-box inbounds

The form has the tabs **Basics**, **Security** and **Advanced**. ShadowTLS has no Advanced tab.

### TLS of Hysteria2, TUIC and AnyTLS

| Field | Default | Meaning |
| --- | --- | --- |
| **Server name (SNI)** | blank | The name in the certificate and the link. Blank uses the endpoint host. Changing it later does not redraw the self-signed certificate. |
| **Certificate** | Self-signed (drawn) | Or **Files on the server** (**Certificate path**, **Key path**) or **Paste PEM** (**Certificate (PEM)**, **Private key (PEM)**). Only with files do the links ask the app to verify the certificate. |
| **ALPN** (Advanced TLS) | `h3` for Hysteria2 and TUIC, none for AnyTLS | Comma or space separated. |
| **Min TLS version** / **Max TLS version** | Default | `1.0` to `1.3`. |
| **Cipher suites** | blank | TLS 1.2 only. |

### Hysteria2

| Field | Default | Meaning |
| --- | --- | --- |
| **Obfuscation** | None | **Salamander** scrambles the QUIC packets with a shared password. **Gecko** also shapes packet sizes. The link names either one; for Gecko the app must support it. |
| **Obfuscation password** | drawn | Shared by every device on the inbound. |
| **Min packet size** / **Max packet size** | 512 / 1200 | Gecko only. The minimum may not exceed the maximum. |
| **Masquerade** | None (a plain 404) | What a browser sees: **Reverse-proxy a site** (**Site URL**, required), **Serve a directory** (**Directory**, required) or **Fixed response** (**Status code** 100-599, **Response body**, **Response headers** as `Name: value` lines). |
| **Ignore client bandwidth** | off | The server uses its own congestion control (BBR). The two limits below are then not sent. |
| **Upload (Mbps)** / **Download (Mbps)** | 0 | The server's view of each client's bandwidth; 0 leaves it to the app. |
| **BBR profile** | Default | `conservative`, `standard` or `aggressive`. |

### TUIC

| Field | Default | Meaning |
| --- | --- | --- |
| **Congestion control** | Default (cubic) | `cubic`, `new_reno` or `bbr`; stated in the link. |
| **UDP relay mode** | Default | `native` or `quic`; carried in the link only. |
| **Heartbeat (s)** | 0 (default) | Keepalive through NAT. |
| **Auth timeout (s)** | 0 (3 s) | How long a new connection may take to sign in. Raise it for very slow links. |
| **0-RTT handshake** | off | One round trip faster; the first data can be replayed by an attacker. |

Each device is a UUID and a password derived from it.

### AnyTLS

**Padding scheme**: one rule per line that shapes packet sizes. Blank keeps sing-box's built-in scheme. sing-box, not the panel, checks the rules.

### ShadowTLS

ShadowTLS version 3 shows a real site's handshake and carries a Shadowsocks 2022 proxy inside. It has no certificate of its own. The panel draws the cover password and the inner key.

| Field | Default | Meaning |
| --- | --- | --- |
| **Handshake site** / **Port** | `www.microsoft.com` / 443 | The real TLS site. Choose one that is always up and reachable from this server. |
| **Wildcard SNI** | Off | `authed` relays a signed-in client's own server name to that site; `all` does so for every connection. |
| **Cipher** | `2022-blake3-aes-128-gcm` | Or `2022-blake3-aes-256-gcm`, `2022-blake3-chacha20-poly1305`. Do not change it once devices exist: their keys no longer fit. |
| **Relax strict mode** | off | Accept clients without the strict version 3 handshake. Less safe. |
| **Per-name handshakes** | none | Rows of **Requested name**, **Handshake server** and port (443): that name is relayed to its own site. A row without a name is dropped. |

## MASQUE

MASQUE is an IP tunnel inside HTTP/3 (CONNECT-IP). Choose **Sing-box**, then MASQUE. It has no Advanced tab.

| Field | Default | Meaning |
| --- | --- | --- |
| **Subnet** | `10.95.0.0/16` | One address per device; the first is the server's. |
| **Egress interface** | `eth0` | The server network card the traffic leaves by. |
| **Server name (SNI)** | endpoint host | As above. |
| **Certificate** | Self-signed (drawn) | Self-signed, files or PEM, as above. No advanced TLS. |

The MTU is 1280 and the DNS `1.1.1.1` unless set through the API. The request path is `/connect-ip`, and a device signs in with HTTP Basic: the user name `acct-…` and its password.

## Links and apps

| Protocol | What the customer gets |
| --- | --- |
| VLESS | a `vless://` link |
| VMess | a `vmess://` link |
| Trojan | a `trojan://` link |
| Shadowsocks | an `ss://` link |
| Hysteria2 | a `hysteria2://` link |
| TUIC | a `tuic://` link |
| AnyTLS | an `anytls://` link |
| ShadowTLS | a `.json` file: two sing-box outbounds, for sing-box based apps |
| MASQUE | a `.json` file with server, port, path, user name, password, server name, address, DNS and MTU. Treat it as a secret |

Links are on the customer's [subscription page](/panel/subscription), with QR codes where they fit. [Hosts](/panel/hosts) apply to them.

::: info In version 3.4.4 and earlier
- The panel did not open these ports in `ufw` or firewalld, and its own certificate did not reach an Xray inbound.
- The QR and information windows failed for customers with a sing-box or MASQUE device, and proxy apps did not receive the sing-box links.
- The MASQUE file had no password, and a proxy inbound on a W-UI node arrived without its settings. Update both the panel and its nodes.
- More than half of what proxy customers transferred was not counted, mKCP inbounds stopped xray for everyone, and an edited inbound kept its old settings until the panel restarted.
:::

## Metering and limits

- Each engine counts bytes per device. Allowance, expiry and pausing work as for any tunnel: the device is removed from the inbound.
- **Xray**: devices are added and removed without a restart. Changing an inbound, adding or removing one, restarts xray and drops the sessions of all Xray inbounds. Cutting a device off ends its open connections within seconds; a customer behind the same address reconnects by itself. Where the kernel cannot end them (mKCP, or a CDN or relay in front), xray is restarted, at most once in ten minutes.
- **One bad inbound costs only itself.** An inbound the engine refuses, or whose port another program holds, is left out and shown as not running with the reason; the others go on, and it is tried again every minute. Updating the panel does not end xray or sing-box sessions.
- **Customers are kept off the server itself.** Through a proxy nobody reaches `127.0.0.1`, link-local addresses or the server's local services. Sing-box inbounds also follow the blocked IPs, blocked ports and BitTorrent block of the [Routing](/panel/routing) page; an Xray inbound follows them with **Panel-wide** routing.
- **Sing-box**: every change, including adding or removing one device, restarts sing-box and drops the sessions of all sing-box inbounds for a moment. Apps reconnect.
- **MASQUE**: devices are added and removed without ending anybody else's session. A change to the inbound's own settings restarts only that inbound.
- **Speed limits** need a tunnel device, so they do not slow Xray or Sing-box inbounds. MASQUE has one.
- **Online state and [sharing detection](/panel/sharing)**: Xray and MASQUE report who is online and from which addresses. Hysteria2, TUIC, AnyTLS and ShadowTLS report bytes only, so their devices do not show as online and address-based limits cannot see them.

## On the server

`install.sh` installs xray `v26.3.27` (from XTLS's GitHub release) and sing-box `1.14.7` (W-UI's own build of the same source with `with_v2ray_api`, which counts per user; the stock build cannot). Both are checked by SHA-256. Only amd64 and arm64 are supported. `--no-proxy-cores` skips them; MASQUE needs no extra program.

| Engine | Agent unit (started by) | Engine unit | Files |
| --- | --- | --- | --- |
| xray | `wui-xray-agent.service` (`wui-xray-agent.path`) | `wui-xray.service` | `/var/lib/wui/xray/`, `/usr/local/etc/wui-xray/config.json` |
| sing-box | `wui-singbox-agent.service` (`wui-singbox-agent.path`) | `wui-singbox.service` | `/var/lib/wui/singbox/`, `/usr/local/etc/wui-singbox/config.json` |
| MASQUE | `wui-masque.service` (`wui-masque.path`) | none: the agent is the server | `/var/lib/wui/masque/` |

The panel writes `state.json` in the folder above; the agent (`wui xray-agent`, `wui singbox-agent`, `wui masque-agent`, run as root) carries it out and writes `report.json`. Nothing runs while there is no inbound. Restarting an xray or sing-box agent leaves the engine and its sessions running; restarting the MASQUE agent drops its sessions. The engines' control ports listen on the server itself only: `127.0.0.1:10085` (xray) and `127.0.0.1:18639` (sing-box).

```bash
journalctl -u wui-xray-agent -u wui-xray -n 100
journalctl -u wui-singbox-agent -u wui-singbox -n 100
journalctl -u wui-masque -n 100
```

## Troubleshooting

| What you see | What to check |
| --- | --- |
| The app times out | The port in `ufw`, firewalld and the provider's firewall, on the right protocol (TCP or UDP). Then whether the network blocks UDP. |
| The engine service is not answering | The agent's log above. A report older than 20 seconds counts as stale. |
| `xray is not installed; put the xray binary on this server` or `sing-box is not installed; put the sing-box binary on this server` | Run the installer again without `--no-proxy-cores`. |
| Certificate error in the app | A self-signed certificate must be accepted by the app. For a real one, use files and set the server name it was issued for. |
| Reality connects nowhere | The Reality site must be reachable from the server and serve TLS 1.3. Check the server's clock and the app's. |
| Xray inbound with TLS fails the handshake | The certificate must be for the **Server name (SNI)** and in date, see [TLS](#tls). |
| No configuration on the customer's page | The inbound is off, over its cap or expired, or the engine never started. |

Every message is explained under [Errors](/reference/errors#proxy-protocols).
