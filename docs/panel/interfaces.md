---
description: "The tunnels this server offers. One interface is one protocol on one port with one address range; every customer reaches the server through one or more of them."
---

# Interfaces

An interface is a tunnel the server listens on: one protocol on one port, handing out addresses from one range. The protocols are WireGuard (plain or AmneziaWG), OpenVPN, OpenConnect, IKEv2, L2TP/IPsec and PPTP. The panel also serves [proxy inbounds](/panel/proxies): VLESS, VMess, Trojan, Shadowsocks, Hysteria2, TUIC, AnyTLS, ShadowTLS and MASQUE. Other panels call all of these an *inbound*. A customer can be on several interfaces at once and has one allowance across all of them.

Nothing can be sold until at least one interface exists, because a customer always lives on an interface.

This page covers the Interfaces screen from top to bottom: the summary, the table and its menus, the form with every field, default and limit for each protocol, the stealth transports, AmneziaWG's obfuscation, how to size the MTU, and how to remove a tunnel together with its customers.

A few words used below:

- A **tunnel** is an encrypted connection between a customer's device and this server; everything the device sends travels inside it. On this panel, *tunnel* and *interface* mean the same thing.
- A **port** is a numbered door on the server. Each tunnel listens on one, such as UDP 51820, and two programs cannot hold the same port on the same transport.
- **UDP** and **TCP** are the two ways packets travel. UDP is faster; TCP gets through more networks.
- A **subnet** is the range of private addresses the tunnel hands out, one per device, such as `10.66.0.0/16`.
- The **MTU** (maximum transmission unit) is the largest packet, in bytes, the tunnel sends in one piece. See [Sizing the MTU](#sizing-the-mtu).

## Create your first interface

1. Open **Interfaces** in the sidebar and press **Add Interface**.
2. Leave **Protocol** on **WireGuard** unless your customers need something else (see [Which protocol](#which-protocol)).
3. In **Endpoint**, type the server's public IP address or a domain that points at it. This is what customers' apps dial.
4. Keep the suggested name, port and subnet. The form already picks ones no other tunnel here uses.
5. If WireGuard is filtered where your customers are, set **Mode** to **AmneziaWG** and leave **How the profile is set** on **Auto**.
6. Save. The row appears with its switch on, and you can add customers on the [Clients](/panel/clients) page.

If the save is refused, the reason is shown in red under the field it concerns, for example a port something else on the server already holds.

## Which protocol

| Protocol | Best for | Customer's app |
|---|---|---|
| **WireGuard** | Speed and battery life; the first choice wherever it is not blocked. | Any WireGuard app. |
| **WireGuard, AmneziaWG mode** | Networks that recognise and block WireGuard. | An AmneziaWG or AmneziaVPN app. |
| **WireGuard + a stealth transport** | Networks that block everything VPN-like. | W-UI's own app. |
| **OpenVPN** | Wide device support; TCP on 443 passes many filters. | Any OpenVPN client. |
| **OpenConnect** | Cisco Secure Client and `openconnect`; looks like a website. | Cisco Secure Client, `openconnect`. |
| **IKEv2** | The VPN built into iPhone, Mac, Windows and Android 12+, with nothing to install. | Built-in VPN settings. |
| **L2TP/IPsec** | Built-in VPN of older devices, and many routers and modems. | Built-in VPN settings. |
| **PPTP** | Only old routers and modems that have nothing else. Not secure. | Built-in VPN settings. |
| **Xray** (VLESS, VMess, Trojan, Shadowsocks) | Filtered networks, for customers who use proxy apps; see [Proxy protocols](/panel/proxies). | v2rayNG, v2rayN, Hiddify and similar. |
| **Sing-box** (Hysteria2, TUIC, AnyTLS, ShadowTLS, MASQUE) | Lossy links and QUIC or TLS disguises; see [Proxy protocols](/panel/proxies#which-to-choose). | An app for that protocol. |

The protocol list offers only what is installed on the chosen server.

## The summary card

At the top of the page:

| Figure | What it is |
|--------|------------|
| **Total Sent/Received** | Everything every interface has carried, up ↑ and down ↓. |
| **Total Usage** | The two added together. |
| **Total Interfaces** | How many interfaces exist, switched on or off. |

The figures, the table and the speeds refresh by themselves every 5 seconds. The refresh pauses while a form, a dialog or a confirmation is open, so nothing moves under your cursor.

A yellow banner above the card says when quota enforcement or another part of the server's engine is not running on this machine, for example *"Quota enforcement is not active. Limits are recorded but not applied."*. Limits are then stored but not applied until the cause is fixed. See [Troubleshooting](/help/troubleshooting).

## The toolbar

| Control | What it does |
|---------|--------------|
| **Add Interface** | Opens the [form](#the-form) to create a new interface. |
| **General Actions** | A menu of actions on every interface at once; see the next table. |
| **Search** | Filters the table as you type, on the name, the port or the protocol. |
| *n* selected + **Delete** | Shown once rows are ticked. The × clears the selection, and **Delete** deletes every selected interface (see [Deleting an interface](#deleting-an-interface)). |

**General Actions:**

| Item | What it does |
|------|--------------|
| **Import an Interface** | Paste the JSON that **Export Interface** or **Export All Interfaces** produced, or use **Choose a file** for the file it was saved to, and the interface, or each one in a list, is created again: the same name, protocol, port, range, endpoint, MTU, DNS, egress interface, mode and, for OpenVPN, transport. An export from 2.6.6 or earlier imports too. New keys are made, so configurations from the old interface do not carry over. One the panel refuses, because a name or port is already taken here for example, is named with the reason, and the rest are still created. |
| **Export All URLs** | The subscription link of every customer on every interface, one per line, in a window you can copy from or **Download** as a file. A customer on two interfaces is listed once. Every customer is included, however many there are. |
| **Export All Interfaces** | Every interface's settings as JSON, to copy or **Download**, for **Import an Interface** on this panel or another. Keys and customers are not included. |
| **Reset Traffic for All Interfaces** | Sets the used traffic of every customer on every interface back to zero, after a confirmation. Allowances, end dates and states are not touched. A customer who was stopped for running out of traffic is connected again at once. |

## The table

| Column | What it shows |
|--------|---------------|
| ☐ | Tick to select. The box in the header selects every row. |
| **ID** | The interface's number. Sortable. |
| **Menu** | ✎ opens the edit form, and ⋮ opens the [row menu](#the-row-menu). |
| **Enabled** | A switch. Off takes every customer of this interface out of the kernel without deleting anything: their devices stop connecting through it until it is switched on again. The switch shows a spinner until the server confirms; if the server refuses, it moves back and says why. |
| **Remark** | The interface's name. Sortable. |
| **Node** | Shown only when [nodes](/panel/nodes) exist. *Local panel* for this server, otherwise the node's name, blue while the node answers and red while it does not. Sortable. |
| **Port** | The port it listens on. Sortable. |
| **Protocol** | The protocol, its transport (`UDP`, `TCP`, or both for OpenConnect), and **AmneziaWG** when that mode is on. A proxy inbound is named by its own protocol (`vless`, `vmess`, `trojan`, `shadowsocks`, `hysteria2`, `tuic`, `anytls`, `shadowtls`, `masque`) with `TCP` or `UDP`; an Xray one shows its transport and security, such as `TCP · reality`. An inbound on a 3x-ui or Pasarguard node shows its own kind, such as `vless` with its network and security. Sortable. |
| **Clients** | Badges: 👥 every customer on it, green active, grey switched off, red out of traffic or time, blue online now. A customer counts as online when one of their devices has spoken to the server within the online window (*Engine → Online Window*, 3 minutes unless changed). Sortable by the total. |
| **Traffic** | What crossed *this* interface, from its own counters; hover for up ↑ and down ↓. A customer on two interfaces spends one allowance, but each interface is charged only with its own bytes, on this server and on nodes alike. The limit column always reads ∞, also for a proxy inbound that has a [cap of its own](/panel/proxies#allowance-and-lifetime). Sortable. |
| **Speed** | What the customers on this interface are moving right now, ↑ up / ↓ down per second, averaged over the last few collections. "—" while nothing moves. For an interface on a node it comes from that node's reports, about every 20 seconds. Sortable. |
| **Duration** | Always ∞ in the table. VPN tunnels do not expire; a proxy inbound can have an [expiry](/panel/proxies#allowance-and-lifetime), shown in its form. |

The table is paged by *Settings → Pagination Size*; 0 shows everything on one page.

### On a phone

The table becomes a list of cards. Each card shows the ID, the name, the switch and ⋮. Tap the card, or ⓘ, to unfold the protocol, port, customer badges, traffic and, while something moves, the speed. **Select all** at the top selects every card.

## The row menu

| Item | When | What it does |
|------|------|--------------|
| **Export All URLs** | Always | The subscription link of every customer on this interface, one per line, to copy or download. |
| **Export Interface** | Always | This interface's settings as JSON, for **Import an Interface**. |
| **Download the .ovpn for this tunnel** | OpenVPN only | The one `.ovpn` profile every customer on this tunnel uses. It holds no personal key: each customer signs in with their own username and password, so the same file can be given to everyone, and removing a customer is enough to lock them out. |
| **Reset Traffic** | Always | Sets the used traffic of every customer with a device on this interface back to zero. A customer also on other interfaces has one total, so this clears all of it for them. Anyone cut off for running out of traffic is connected again at once. Allowances and dates are unchanged. |
| **Clone** | Always | A copy with its own name, port, address range and keys, and no customers. The protocol, MTU, DNS and mode are copied, and an AmneziaWG copy gets a fresh obfuscation profile, so one blocking rule cannot take both down. The form suggests the next free name (`wg0` → `wg1`), the next port and the next range (`10.66.0.0/24` → `10.67.0.0/24`); change them freely. A copy of a proxy inbound keeps all its settings and draws its own keys and passwords. |
| **Restart** | Always | Takes the tunnel down and brings it up again. Use it for a tunnel that would not come up when the panel started, because its port was taken or a tool was missing for example. If it still will not come up, the error says why. Customers on it are disconnected for a moment and reconnect by themselves. |
| **Attach Existing Clients…** | Always | Pick customers who are not on this interface yet, searching by name, and add it to them. Each gets a new device configuration for it, and their subscription link picks it up by itself. |
| **Attach Clients To…** | The interface has customers | Adds another interface, chosen in the dialog, to every customer on this one. |
| **Detach Clients From…** | The interface has customers | Removes another interface, chosen in the dialog, from every customer on this one. A customer who would be left with no interface at all is refused and named. |
| **Add Clients To Group…** | The interface has customers | Puts every customer on this interface into a [group](/panel/groups); type a new name or pick an existing one. |
| **Take All Clients Off** | The interface has customers | Removes this interface from every customer on it. They keep their other interfaces. A customer who would be left with none is refused and named. This is what has to happen before the interface can be deleted. |
| **Delete** | Always | See below. |

## Deleting an interface

Deleting destroys the interface's keys, and there is no undo: an interface made again with the same settings has new keys, and no configuration from the old one connects.

An interface with customers on it is removed with them, in one step. The **Remove tunnel** dialog first says what will happen:

- *Nobody is on it.* when the tunnel is empty.
- **Customers who have another server** keep it and only lose this one.
- **Customers on this tunnel and no other** are named (the first few, then *and n more*), and you choose: **Move them to** another tunnel of this panel, or remove them. Nobody is left with no server.
- Then the tunnel itself is deleted, and its port is free when the dialog closes.

### Removing a tunnel, step by step

1. Open the row menu ⋮ and choose **Delete**.
2. Read who is affected.
3. If customers are on this tunnel alone, choose **Move them to** and pick the tunnel, or choose **Remove these n customers** and type the tunnel's name where the dialog asks for it.
4. Press **Remove tunnel**. The panel reports how many customers were moved or removed, then that the tunnel was removed.

The tunnel they move to must be one of this panel's own: not the one being removed, and not an inbound of a 3x-ui or Pasarguard node. If there is none, the dialog says *There is no other tunnel to move them to.* and only removal is offered. The panel checks again as it runs, since the tunnel may have changed since the dialog opened.

Ticking several rows and pressing **Delete** removes only empty tunnels; one that still has customers is named, and you are told to delete it from its own row, where they are moved or removed in the same step. **Take All Clients Off** is still in the row menu, to empty a tunnel without deleting it.

An inbound of a 3x-ui or Pasarguard node cannot be removed this way: it is that panel's. Remove it on that panel, or remove the node.

## The form

**Add Interface** and ✎ open the same form. Choosing **Xray** or **Sing-box** turns it into a tabbed form, described under [Proxy protocols](/panel/proxies); the table below is for the VPN tunnels. A field marked * is required. A value the server refuses is shown in red under its own field.

| Field | Default | What it is | Limits |
|-------|---------|------------|--------|
| **Enabled** | On | Off creates the interface, or keeps it, without serving anyone. | |
| **Server** | This server | Shown only when [nodes](/panel/nodes) exist: which server runs it. On a 3x-ui or Pasarguard node, the form becomes that panel's own inbound form instead; see [Nodes](/panel/nodes). | A switched-off node is refused. It cannot change after creation, since every customer on it would be stranded. |
| **Protocol** * | WireGuard | WireGuard, OpenVPN, OpenConnect, IKEv2, L2TP/IPsec, PPTP, Xray or Sing-box; only the protocols the server has installed are offered. Changing it resets the name, port, range and MTU to that protocol's defaults. | It cannot change after creation. |
| **Interface** (name) * | [by protocol](#defaults-by-protocol) | Its name, which is also the network device's name on the server. | Up to 15 characters, no spaces or slashes; unique on its server. |
| **Endpoint** * | | The hostname or IP address customers connect to, written into every configuration. | Up to 253 characters. A hostname or an IP; an IPv6 address goes in brackets, `[2001:db8::1]`. |
| **Port** * | [by protocol](#defaults-by-protocol) | The port it listens on. | 1 to 65535. Refused when something on this server already listens on it, checked for the right transport. Not checked for a tunnel on a node. |
| **Transport** | UDP | **OpenVPN:** **UDP** is faster; **TCP** gets through networks that block UDP, and on port 443 looks like an ordinary HTTPS connection. **Standard WireGuard:** **UDP** is WireGuard as it is; veil, anchor, mirror, drift, relay, mold and bare add a [stealth transport](#stealth-transports-wireguard) beside it. | AmneziaWG is always UDP. |
| **Subnet** * | [by protocol](#defaults-by-protocol) | The range customer addresses come from. A /16 holds about 65,000 devices, and freed addresses are reused. | IPv4, from /10 (about 4 million) to /30. It cannot overlap another interface on the same server, or a network another program uses there, such as Docker, another VPN or the server's own. |
| **MTU** | [by protocol](#defaults-by-protocol) | The largest packet. See [Sizing the MTU](#sizing-the-mtu). | WireGuard and OpenVPN 576 to 9000; L2TP, PPTP and IKEv2 576 to 1500; OpenConnect 1200 to 1460. |
| **DNS** | `1.1.1.1` | The DNS servers handed to customers. | One or more IP addresses, separated by commas. |
| **Egress interface** | `eth0` | The server's network card that customer traffic leaves through to the internet. | A device name, up to 15 characters. |
| **Mode** | Standard | WireGuard only. **AmneziaWG** pads and disguises the handshake so it does not look like WireGuard to a filter; its obfuscation values are generated for you (see [below](#amneziawg-obfuscation)). Customers need an AmneziaWG app (see [Client apps](/guide/client-apps)). | Needs AmneziaWG installed on the server. |
| **Pre-shared key (IPsec)** | Generated | L2TP/IPsec only. Every device types it in beside its own username and password. | 1 to 64 printable characters, with no spaces, quotes, `#` or backslash; a key under 8 characters is marked **Weak**. Left empty, a strong key is generated. Some routers take at most 32 characters, such as the TP-Link Archer AX23's VPN client. Changing it later means every device needs the new key, and every session on the tunnel ends. |

### Defaults by protocol

Choosing a protocol fills these in. When a value is already taken by another tunnel, the form suggests the next free one (`wg0` → `wg1`, `10.66.0.0/16` → `10.67.0.0/16`, the next free port).

| Protocol | Name | Port | Subnet | MTU |
|---|---|---|---|---|
| WireGuard / AmneziaWG | `wg0` | UDP 51820 | `10.66.0.0/16` | 1420; AmneziaWG fitted to the server |
| OpenVPN | `ovpn0` | 1194 | `10.8.0.0/16` | 1500 |
| OpenConnect | `oc0` | 443 | `10.81.0.0/16` | 1400 |
| IKEv2 | `ike0` | UDP 500 and 4500 | `10.79.0.0/16` | 1400 |
| L2TP/IPsec | `l2tp0` | UDP 1701 | `10.77.0.0/16` | 1400 |
| PPTP | `pptp0` | TCP 1723 | `10.78.0.0/16` | 1400 |
| Xray | `xray0` | 443 | chosen by the panel | 1420 |
| Hysteria2 / TUIC | `hy0` / `tuic0` | UDP 443 | chosen by the panel | 1420 |
| AnyTLS / ShadowTLS | `anytls0` / `stls0` | TCP 443 | chosen by the panel | 1420 |
| MASQUE | `masque0` | UDP 443 | `10.95.0.0/16` | 1280 |

**DNS** defaults to `1.1.1.1` and **Egress interface** to `eth0`. A subnet is at most a /10; the subnet of an OpenConnect, IKEv2, L2TP or PPTP tunnel must also be IPv4 and a /30 or larger.

## Sizing the MTU

Every packet a customer sends is wrapped in the tunnel's own headers before it crosses the internet. If the wrapped packet is bigger than the path can carry, it is split or dropped, and the symptom is odd: pages that start and then hang, apps that connect but never load, large downloads that stall, while small things such as chat messages still work.

The rule is **tunnel MTU = what the path carries − the tunnel's overhead.** Most internet links carry 1500 bytes. WireGuard adds 60 bytes over IPv4 and 80 over IPv6, which is why its default is 1420: it fits a 1500-byte link either way. The PPP-based tunnels (L2TP/IPsec, PPTP) and IKEv2 add more headers, and OpenConnect adds DTLS, so they start at 1400.

Lower the MTU when:

- **some sites hang for some customers**, usually on mobile data, PPPoE home internet, or behind another VPN. Try 1380, then 1280. 1280 is the smallest IPv6 allows and works almost everywhere;
- **the server's own link carries less than 1500**, as some cloud networks do (1450 or 1400): subtract the overhead from that number instead. For AmneziaWG on this server the panel does this for you;
- **the tunnel runs inside another tunnel**: subtract both overheads.

To measure a path, from a computer on the customer's network run `ping -M do -s 1472 SERVER-IP` on Linux or `ping -f -l 1472 SERVER-IP` on Windows, and lower the number until the ping passes. The largest size that passes, plus 28, is what the path carries.

It does not have to be perfect: every TCP connection through a tunnel has its MSS clamped to the tunnel's MTU (see [Engine](/panel/engine#servers)), so most web traffic adapts by itself. A WireGuard tunnel can also give devices a different value with **Client MTU** under [Advanced (WireGuard)](#advanced-wireguard). Changing the MTU applies in place and disconnects nobody.

Each protocol's own settings follow.

### Stealth transports (WireGuard)

Where WireGuard itself is blocked, a standard WireGuard tunnel can carry a stealth transport. Plain WireGuard stays on the tunnel's port for every stock app, and every `.conf` already handed out keeps working. Beside it, a gateway carries the **same tunnel** in a form a filter does not take for a VPN, and answers nobody who cannot prove a device's secret. Only W-UI's own app ([Android and Windows](/guide/client-apps#the-w-ui-app)) speaks them; it reads them from the subscription's profile at `?format=wui`, so the customer changes nothing.

| Transport | What the network sees | In front of it | Its port |
|---|---|---|---|
| **veil** | UDP packets that show nothing of WireGuard: no fixed byte, size or rhythm | nothing | a UDP port of its own, opened in the firewall |
| **anchor** | a web server with TLS of its own, WebSocket inside | nothing; no domain needed | a TCP port of its own (443 looks most like a web server), opened |
| **mirror** | a real site's TLS: a device's proof hides in the TLS 1.3 hello, everyone else is relayed to the borrowed site and gets its real certificate | nothing | a TCP port of its own, opened |
| **drift** | a visit to your site: WebSocket | your web server (nginx) or a CDN, which ends TLS | the gateway's port, on 127.0.0.1 alone unless a front is elsewhere |
| **relay** | a visit to your site: ordinary POST requests, one at a time, for a CDN that will not carry WebSocket | your web server or a CDN | as drift |
| **mold** | HTTP in a shape you choose: `get-poll`, `put-poll`, `get-stream` or `post-stream` (SSE) | your web server or a CDN | as drift |
| **bare** | WebSocket over plain HTTP, for a network that cuts TLS itself; the session is still sealed end to end | your web server, over HTTP | as drift |

What the form asks for each:

- **veil:** the veil port only. The panel gives each WireGuard device a transport secret of its own with its keys, and a new one when they are rotated.
- **drift, relay, mold, bare:** the front's name and port (what devices connect to), the **path** the front sends to the gateway (drawn when left empty; shown once saved, for your web server's config), the **decoy site** that whoever proves nothing is handed to as they came, and the fronts trusted to name the visitor with their header. mold also takes the **request shape**. bare's token travels in a cookie of a name the panel draws, and needs a site of yours, since its answers cross the network in the clear.
- **anchor:** the server name or address devices connect to, your own site (an `http://` address) that strangers are handed to byte for byte, and the certificate: the tunnel's own (an ECDSA key drawn once and kept, so the pin in devices' profiles never changes, renewed before it runs out) or, on the panel's own server, **Use the panel's certificate**, which devices check as a browser does. **PROXY protocol to the decoy** adds a PROXY v2 header naming the visitor, for a site set up to expect it.
- **mirror:** the **borrowed site**, a real site's `host:port` such as `www.wikipedia.org:443`. Pick a busy site that is normal to reach from the network and not blocked.

The transport's own key is drawn by the panel, turned over on a schedule with the one before still accepted, never shown by the API, and handed to a remote node with the tunnel. Each transport is specified, with test vectors, in [Stealth transports](/reference/stealth). The sharing report sees each device at its own address behind any of them.

### Advanced (WireGuard)

The **Advanced (WireGuard)** section of a WireGuard or AmneziaWG tunnel's form sets defaults every device on it inherits. Blank keeps what devices have always had.

| Field | What it is |
|---|---|
| **Persistent keepalive** | Seconds between keepalive packets, written into each device. Blank is 25. |
| **Client AllowedIPs** | What each device routes into the tunnel. Blank sends everything: `0.0.0.0/0, ::/0`. |
| **Client MTU** | The MTU written into devices' files, apart from the interface's own. Blank inherits the interface MTU. |
| **PostUp** | Shell commands the server runs when the tunnel first comes up, one per line; `%i` is the interface's name. For NAT, forwarding or routing you keep outside the panel. |
| **PostDown** | Commands run when the tunnel is removed, usually the ones that undo PostUp. |

### L2TP/IPsec and PPTP

An L2TP/IPsec tunnel is the VPN built into Windows, macOS, iPhone and many routers. Devices sign in with their own username and password, plus the tunnel's pre-shared key. A PPTP tunnel is for routers and modems that have nothing else. It requires MS-CHAPv2 with 128-bit MPPE and refuses a device without encryption.

**Also accept routers without IPsec** (L2TP only, off by default) lets in routers and modems whose L2TP client has no IPsec at all, such as the Irancell TF-i60 and GP-2101, Huawei 4G/5G, TP-Link, D-Link, Tenda, Xiaomi, ASUS and OpenWrt. Phones and computers keep using IPsec either way, and a modem that asks for a tunnel password is given the pre-shared key. The form warns that these sessions are not encrypted and their sign-in can be cracked from a recording; changing the switch restarts the tunnel. Customers' pages then list devices under **With IPsec — encrypted** and **Without IPsec — not encrypted**.

The form warns about PPTP, and the warning stands: PPTP's encryption has been broken for years, and a recording of a session can be read. Offer it only to a device that has nothing better, and prefer WireGuard, OpenVPN or L2TP/IPsec wherever a device has one.

A server carries one tunnel of each of these kinds, because the devices' built-in clients use fixed ports. The panel runs both through its own agent: strongSwan and `xl2tpd` for L2TP, and a PPTP server of the panel's own with `pppd`, started when a tunnel is made and stopped when it goes.

### OpenConnect (Cisco AnyConnect)

An OpenConnect tunnel is what Cisco Secure Client (formerly AnyConnect) dials, and the `openconnect` client on Linux and OpenWrt. It is a VPN inside TLS on TCP, and once a device is in, DTLS on UDP on the same port, which is faster. 443 is the default, where it looks like any website; any free port works. A server carries one, on this server or on a node running 3.0 or later.

- **Sign-in:** a username and password per device, as on OpenVPN and L2TP. The server checks each sign-in with the panel's agent. The agent knows each device's password and address, and ends a device's other session before it lets the new one in, so a second device on one sign-in takes the connection over. A device that was cut off cannot come back on its old session either.
- **DTLS:** on by default. Off sends everything over TLS on TCP.
- **Camouflage:** on by default. Its secret is 8 to 64 letters and digits; left empty, one is drawn. The server answers like an ordinary website unless the address carries its secret, so a scanner or a filter that probes it sees nothing to block. Customers dial the address with `/?secret` on it, and their page gives it whole. It needs ocserv 1.2 or later (Ubuntu 24.04, Debian 13). On an older one the tunnel runs without camouflage, and the panel says so in its log.
- **Certificate:** with **Use the panel's certificate**, a tunnel whose address the panel has a certificate for uses it, and devices trust it as it is. Otherwise the tunnel makes one of its own and renews it. In that case Cisco Secure Client has to be told to accept it (*Block Untrusted Servers* off), and the customer's page says how.

The installer installs ocserv, and the panel installs it when the first tunnel is made if it is missing. The panel's agent runs it from its own files and leaves it running across the panel's updates.

### AmneziaWG obfuscation

Choosing AmneziaWG opens the obfuscation values in the form, already filled in. The panel draws them for the server the tunnel is on: valid as AmneziaWG checks them, fitted to the tunnel's MTU, and unlike every other AmneziaWG tunnel on that server, with no shared identifier, no shared handshake padding and, while there are kinds left, a different packet before the handshake. They are kept small enough to cost a busy tunnel little: a few junk packets of at most 250 bytes, and data padding of at most 20. Change any of them before creating, or later with **Edit**.

They are fitted to the server, too. On this server the panel reads what its way out to the internet carries (the MTU of the device its default route leaves by) and sets the tunnel's MTU to what fits it, as WireGuard's 1420 fits a 1500-byte link; the form says the number under the MTU field. On a cloud network that carries 1450 or 1400 the tunnel gets a smaller MTU, so no packet, padding included, is split on the way. Type an MTU of your own and the values are fitted to that instead. A node's link is taken to be 1500.

**How the profile is set** has two modes:

- **Auto:** the panel fills every value, fitted to this server, with nothing left blank (all five I-slots and a header-protection key included). Pick a strength: **AmneziaWG 2**, lighter, read by every AmneziaWG app and easy on a weak server; or **AmneziaWG 3**, stronger, with identifier ranges and a disguised packet before each handshake, read by the current AmneziaWG and AmneziaVPN apps. A server too old for AmneziaWG 3 gets AmneziaWG 2, and the form says so. A node running W-UI before 3.0 always gets AmneziaWG 2.
- **Manual:** every field is yours to write. Each is still checked against AmneziaWG's rules, and choosing AmneziaWG 2 drops the fields it does not have, so what is saved is a real AmneziaWG 2 profile.

The values:

- **Jc, Jmin, Jmax:** the junk packets sent before each handshake.
- **S1 to S4:** the padding on each message type. S2 must not be S1 + 56, and S4 has to fit the link: at most 1440 minus the MTU on a 1500-byte link.
- **H1 to H4:** the value each message type is marked with, above 4. Give a second value to make it a range (AmneziaWG 2.0), and each packet then carries a value of its own from it. The four must not overlap.
- **HeaderProtectionKey:** AmneziaWG 3 header protection, a key in base64. It needs S1 to S4 of at least 12.
- **I1 to I5:** packets sent before each handshake to look like another protocol. Pick a ready one (QUIC, a DNS query, STUN), or write your own from the tags `<b 0x…>`, `<r N>`, `<rc N>`, `<rd N>` and `<t>`, which both the kernel module and the phone apps read.

Every value is checked as AmneziaWG checks it, and a refusal names the field. **Draw new values** replaces the numbers and keeps I1 to I5. After any change, every customer on the tunnel needs their file again. Ranges and I1 to I5 need AmneziaWG 1.5 or later on the device, and W-UI 3.0 or later on a node.

A customer's page also offers each AmneziaWG file as an **AmneziaVPN** key, to copy or scan into the AmneziaVPN app. It is the same file.

The installer keeps the AmneziaWG kernel module working across kernel upgrades. Each new kernel gets its headers, so DKMS rebuilds the module as the kernel installs, and `wui-amnezia-kmod` builds it at boot if that did not happen. `amneziawg-go` is installed besides, so a kernel the module cannot be built for still carries the tunnels.

### IKEv2

An IKEv2 tunnel is the VPN built into Android 12 and newer, iPhone, Mac and Windows. It is on UDP 500 and 4500, and on a port of its own if given one (see below). A server carries one, on this server or on a node running 3.0 or later, and it shares strongSwan with an L2TP tunnel on the same server. Every session runs through the tunnel's own device, so speed limits apply to it as to every other tunnel.

Choose the ways a device may sign in; all four are on by default:

| Way | Devices | What the device needs |
|---|---|---|
| Username and password (MSCHAPv2) | Android, iPhone, Mac, Windows | Its sign-in, and the server's certificate installed once |
| Key (PSK) | Android, iPhone, Mac | Its username as the identity, and its password as the key |
| Certificate (RSA) | Android, iPhone, Mac | Its own `.p12` file |
| Certificate in EAP (EAP-TLS) | Android | Its own `.p12` file |

The panel makes the tunnel's certificate authority and the server's certificate, issues each device its own, and renews them, for a tunnel on a node as for one here. The customer's page offers the server's certificate and the device's `.p12`, which opens only with the device's password.

### Ports of their own: L2TP, PPTP and IKEv2

These three have standard ports: UDP 1701 inside IPsec for L2TP, TCP 1723 for PPTP, and UDP 500 and 4500 for IKEv2. The VPN built into Windows, iPhone, macOS and Android has nowhere to type another, so the standard port always stays open.

A tunnel can still be given a port of its own, for places where the standard one is blocked. The panel redirects it to the standard one, so both work. Only clients that take a port use it: the strongSwan app for IKEv2, Linux, and routers with a port setting. The form says so when the port is not the standard one, and the customer's page shows it as **Port (apps with a port setting)**. Another tunnel on the server cannot take that port.

### L2TP/IPsec: two devices behind one address

L2TP/IPsec cannot carry two devices that reach the server from the same public address at once, such as two phones on one home Wi-Fi or on one mobile carrier's shared address. Both run IPsec in transport mode on the same port, and the Linux kernel cannot tell them apart, so only one of them works. This holds for every Linux L2TP server, not only this panel. Where it matters, give those customers IKEv2, WireGuard or OpenConnect, which have no such limit.

### The server's firewall

With ufw or firewalld on, a tunnel's port is dropped there whatever the panel's own rules say. So the panel lets each tunnel's ports through: every change of the tunnels is written for `wui-firewall.service`, which opens what is new and closes what it opened before and no tunnel uses now. A rule that was there before, yours, is never closed. With neither firewall on, nothing is changed. PPTP's GRE and IPsec's ESP are let through as well. The ports of [proxy inbounds](/panel/proxies#what-every-proxy-inbound-shares) are let through the same way. So is what a VPN tunnel's customers send on to the internet, which ufw drops by default, and their questions to the panel's DNS.

### Changing an interface later

Everything except the protocol and the server can be changed after creation.

- **Endpoint, DNS, MTU and egress interface** apply in place and disconnect nobody. Customers' subscription links carry the new values; a configuration already imported into an app keeps the old ones until it is fetched again.
- **A stealth transport** added, changed or removed leaves plain WireGuard and every customer's `.conf` as they are; W-UI's app picks the change up from the subscription.
- **Name, port, subnet, mode and OpenVPN's transport** take the tunnel down and bring it up again as new. Every customer on it needs their configuration again. The subscription link already carries the new one, so a customer who uses the link only has to refresh it.
- **A new subnet** also gives every device a new address, and is refused when it is too small for the devices already on it.

## Good to know

- **Several interfaces, one customer.** A customer on WireGuard and OpenVPN gets a configuration for each, and spends one allowance and one number of users across both.
- **A second interface as a fallback.** An AmneziaWG clone, OpenVPN over TCP 443, or OpenConnect on 443 keeps customers connected where plain WireGuard is filtered.
- **A stealth transport instead of a second tunnel.** For customers on W-UI's app, a transport on the tunnel they already have does the same without a second address, file or allowance.
- **Interfaces on nodes** are run by the node's own panel; this panel sends it the interface and the customers. See [Nodes](/panel/nodes).
