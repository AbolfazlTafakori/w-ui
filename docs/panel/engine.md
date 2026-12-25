---
description: "The core's own settings: how often traffic is read, what counts as online, how hops are tested, the log, the balancers' live state, the panel's DNS resolver, and the whole configuration as one document."
---

# Engine

The engine is the part of the panel that reads traffic, enforces limits and routes. The Linux kernel does that work, not a proxy process. **Engine** in the sidebar opens **Basics**, **Balancers**, **DNS** and **Advanced**, plus two read-only pages, **Generated** and **Logs**.

This page covers every engine setting: how often traffic is counted, when a device counts as online, how balancer members are checked, the log, the balancers' live state, the DNS resolver customers use, the whole configuration as one JSON document, and the read-only views of what the kernel is really running. **The defaults suit almost every server; change them only when you have a reason.**

A few words used below. An **outbound** is a way traffic leaves the server ([Outbounds](/panel/outbounds)). A **balancer** is a group of outbounds traffic is spread over. A **DNS resolver** turns names such as `example.com` into addresses. **nftables** is the Linux kernel's firewall and packet-counting system the panel programs. A **hop** is another server you send traffic on to, so customers appear to come from there.

**Save** at the top keeps the changes. The collection interval and the log format apply at the next restart; everything else applies at once.

## Basics

### General

| Setting | What it does | Default and limits |
|---------|--------------|--------------------|
| **Overall Routing Strategy** | Which address families the names in routing lists resolve to: **AsIs** (both), **UseIPv4** or **UseIPv6**. | **AsIs**. |
| **Outbound Test URL** | What the **HTTP** checks on the [Outbounds](/panel/outbounds) page fetch through a hop. Only Cloudflare's trace, the default, reports the exit address and country; any other URL measures latency alone. | `https://www.cloudflare.com/cdn-cgi/trace`. Must start with `http://` or `https://`. Each probe times out after 10 seconds. |

### Statistics

| Setting | What it does | Default and limits |
|---------|--------------|--------------------|
| **Outbound Traffic Statistics** | Keeps a byte counter per outbound in the kernel, for the Traffic column on the Outbounds page. | On. |
| **Collection Interval** | How often, in seconds, traffic counters are read and limits enforced. A shorter interval cuts customers off closer to the byte and makes speeds livelier, at a little more work for the server. `0` keeps the value from the service's environment (the `WUI_COLLECT_INTERVAL` variable, `2s` out of the box). Applies at restart. | `0`. Range `0` to `3600`. |
| **Online Window** | How long, in seconds, a device still counts as online on the Interfaces page and in notices after its last handshake. The customer list's *Online* uses live traffic instead; see [Clients](/panel/clients#online). | `180`. Range `10` to `86400`. |

### Health Checks

How the outbounds behind [balancers](/panel/routing#balancers) are measured. Leave the defaults unless the checks themselves cause trouble.

| Setting | What it does | Default and limits |
|---------|--------------|--------------------|
| **Probe Interval** | How often, in seconds, each balancer member is measured. A value under 10 seconds falls back to once a minute. | `60`. Range `10` to `86400`. |
| **Concurrent Probing** | Measures every member at once instead of one by one. It is faster, and more visible on the network. | On. |

### Log

| Setting | What it does | Default |
|---------|--------------|---------|
| **Log Level** | The lowest level written: `debug`, `info`, `warn` or `error`. Empty keeps the default. Applies at once. | Empty (the service default is `info`). |
| **Log Format** | Plain `text`, or one `json` object per line for a log collector. Applies at restart. | Empty (the service default is `text`). |
| **Access Log** | Records every request to the panel's API. When it is off, only errors are logged. | On. |
| **Mask Address** | Writes the addresses in the log in a masked form, for logs that leave the server. | Off. |

### Reset to Default

After a confirmation, puts every setting on the engine pages back to what a fresh install has, the DNS servers and hosts included. Outbounds, balancers and rules are not touched.

## Balancers

### Balancer Settings

Lists every balancer with two things. **Live Target** is the member carrying traffic right now; ↻ reads it again. **Override** pins the balancer to one member by hand, or leaves it on *Auto (strategy)* so its strategy chooses. A disabled balancer says so.

**Add** and **Edit** open the balancer form:

- **Tag**: the balancer's name, which rules point at.
- **Strategy**: `random` or `leastPing`; see [Routing](/panel/routing#balancers).
- **Selector**: the member outbounds.
- **Fallback**: the hop that carries the traffic while no member is up. It has to be an outbound that is itself a hop; a balancer cannot fall back to another balancer, nor to `direct`.

A balancer that rules point at cannot be deleted until those rules are changed.

### Observatory

These are the checks that tell a `leastPing` balancer which member is fastest. They run by themselves once a balancer exists, and they watch exactly the balancers' members. **Probe URL** is what they fetch, the same as the Outbound Test URL. **Probe Interval** and **Concurrent Probing** are the ones under Health Checks.

## DNS

The panel runs its own resolver on every interface's gateway address, port 53, and gives it to customers as their DNS. Their lookups are answered on the tunnel and leave by the right outbound.

### General

| Setting | What it does | Default |
|---------|--------------|---------|
| **Enable DNS** | When it is off, customers' files name each interface's own DNS setting instead. | On. |
| **Answering On** | The tunnel addresses the resolver is bound to right now. It reads *not listening* until the settings are saved with at least one server. A file issued while the resolver is on names its tunnel's gateway as DNS, unless the resolver could not open port 53 there (something else holds it, or the service lacks the right to bind it): that tunnel's files then name the interface's own DNS, so customers are never handed a resolver that does not answer. | — |
| **Query Strategy** | **UseIP** (both families), **UseIPv4** or **UseIPv6**. The shipped default is IPv4 only, because the tunnels carry IPv4. A name that also came back with an IPv6 address made a phone try that first, wait for it to fail and only then load the page, or not load it at all in an app that does not fall back. | **UseIPv4**. |
| **Disable cache** | Turns caching off. | Off. |
| **Serve Expired TTL** | For how many seconds a stale cached answer may be served while a fresh one is fetched. `0` never serves a stale answer. | `0`. Must be `0` or more. |

::: tip Where privacy matters
DNS can leak through a device's old resolver, through plain UDP or TCP, or through fallback queries. Use DNS-over-HTTPS servers, host pins and **Skip Fallback** together.
:::

### Hosts

Pins a domain to the addresses you give, for a service you host or one whose answer you want to override. The domain is `example.com`, or `*.example.com` for every name under it.

### Servers

Where queries go. **Add Server** asks for:

- an **Address**: `8.8.8.8`, or a DNS-over-HTTPS URL such as `https://cloudflare-dns.com/dns-query`;
- a **Port**;
- the **Domains** it answers for. Empty means every name, so you can send some names to one resolver and the rest to another;
- **Skip Fallback**: the server is not tried when its own domains fail.

**Use Preset** adds a known set. The presets are Google DNS, Cloudflare DNS, AdGuard DNS, AdGuard Family DNS, Cloudflare Family DNS, Cloudflare DoH, Google DoH, Quad9 Secure DoH, AdGuard DoH, Control D Ads DoH and Control D Family DoH. **Delete All** empties the list. A fresh install starts with `1.1.1.1` and `8.8.8.8`.

::: warning Keep at least one server
A save is refused while **Enable DNS** is on and the list is empty. Add a server, or turn the resolver off.
:::

Two things need no setting. Upstream queries carry the default outbound's mark, so DNS leaves the same way the traffic does. And every TCP connection through a tunnel has its MSS clamped to the tunnel's MTU, so a site behind a load balancer that drops "fragmentation needed" messages does not stall on large responses.

## Advanced

**Advanced Configuration Template** shows the whole panel configuration as one JSON document: **All**, or one part, **Interfaces**, **Outbounds** or **Routing Rules**. Copy it, keep it in version control, or edit it and apply it. Applying is atomic: every part is accepted, or nothing changes. Rows are matched by name or tag, and nothing is deleted by leaving it out of the document.

**Kernel Programs** shows, read-only and as text, the programs the panel asks the kernel to run. They are rewritten from the database on every pass, so this is where you check what is really in force.

## Generated

What the panel is asking the machine to do, as text, so that a server can be debugged from what it really runs and not from the panel's own account of it. **Which program** picks one of three, each marked *active* or *not applied*:

| Program | What it is |
|---------|------------|
| **Quotas** | The nftables program that counts usage and applies limits in the kernel. |
| **Routing** | The policy-routing rules and tables (not nftables) that steer traffic to its outbound. |
| **Speed limits** | The per-customer `tc` queues. |

The panel rewrites them from the database on every pass, and nothing here can be edited. **Copy** takes the text; a browser refuses the clipboard on a plain-HTTP page, so copy by hand there.

## Logs

The panel's last 200 lines, filtered by **Level** (All, INFO, WARN, ERROR), with **Refresh**. The **Logs** window on the [Overview](/panel/overview#the-log) has more: search, the system journal and following the log live.

## What can go wrong

- **Answering On reads *not listening*.** You have not saved with at least one DNS server yet, or the resolver could not bind port 53. On bind failure the service logs `dns: cannot answer on the tunnel address` once per address; the fix is that the service needs `CAP_NET_BIND_SERVICE` and nothing else may hold port 53 there. Customers on that tunnel get the interface's own DNS until it is fixed. On Debian and Ubuntu, `dnsmasq` came with OpenConnect's package and took the port at the next boot; updating the panel turns it off when it is as the package left it. If you use it yourself, set `bind-interfaces` and its own `listen-address`.
- **A balancer member or the Outbound Test URL shows an error.** A probe that reaches the server but gets an HTTP error reports `the test URL answered <status>`. Pick a URL that returns 200, such as the Cloudflare trace.
- **Save refused on DNS.** With **Enable DNS** on, the list of servers cannot be empty.
- **A setting is rejected on Save.** Collection Interval must be `0`–`3600`, Online Window `10`–`86400`, Probe Interval `10`–`86400`, and the test URL must begin with `http://` or `https://`.
