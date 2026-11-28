---
description: "Which traffic goes where: the default outbound, what is blocked or sent direct, ordered rules by customer, group, interface, address, domain and port, balancers over several hops, and a tester that tells you where a connection would go."
---

# Routing

Routing decides which [outbound](/panel/outbounds) each customer connection leaves through. It is done in the kernel, by address. The panel turns everything on this page, domains, countries and customers alike, into addresses and marks, so routing costs nothing per connection and needs no proxy in the way.

This page covers each tab: the default outbound and the simple block and direct lists, ordered rules, balancers, and the tester. An **outbound** is a way out of the server, such as this server's own address or a hop to another server ([Outbounds](/panel/outbounds)). A **rule** says "traffic that looks like this leaves through that outbound".

### Example: send one country's sites direct, everything else through a hop

1. On [Outbounds](/panel/outbounds), put the hop at the top so it is the default.
2. On **Basic Routing**, add `geoip:ir` to **Direct IPs** and press **Save**.
3. On **Route Tester**, test an address in that country: the answer is **direct**. Test any other address: the answer is the hop.

### Example: block a port for everyone

On **Basic Routing**, add `25` to **Block Ports** and press **Save**. Customers can no longer send mail from your server's address.

The page has four tabs: **Basic Routing**, **Routing Rules**, **Balancers** and **Route Tester**.

**Saving.** Basic Routing is stored and applied when you press **Save** at the top; the button is enabled once something has changed. Rules and balancers are stored when their own form is saved, and applied within seconds. No restart is needed.

When routing cannot be applied on this server, for instance because nftables is missing, a notice at the top says *Routing is stored but not applied*, and why.

## Basic Routing

| Setting | What it does |
|---------|--------------|
| **Default Outbound** | Where traffic that matches no rule goes. Choosing one here moves it to the top of the outbound list. A balancer cannot be the default; point a rule at it instead. |
| **Block traffic while the default outbound is down** | On by default. While the default is a hop that is down, unmatched traffic is dropped rather than sent from this server's own address. When it is off, the traffic falls back to **direct**. |
| **Block BitTorrent Protocol** | Blocks the ports BitTorrent clients use by default: 6881 to 6889, 6969, 51413 and 1337. A client moved off those ports is not caught, because the panel does not inspect what is inside the traffic. |
| **Block IPs** | Addresses, ranges, countries (`geoip:ir`) or named groups that customers cannot reach. |
| **Block Domains** | Domains customers cannot reach. |
| **Block Ports** | Ports or ranges customers cannot reach, such as `25` or `6881-6889`. Port 25 is a common choice: it stops spam sent by customers from being reported against your address. |
| **Direct IPs** | Addresses, ranges, countries or named groups that are always sent from this server's own address, whatever the default. |
| **Direct Domains** | Domains that are always sent direct. |
| **IPv4 Routing** | Domains resolved over IPv4 only and sent direct, for services that misbehave over IPv6. |

**What a list entry can be:**

- an address (`203.0.113.7`) or a range (`10.0.0.0/8`, `fc00::/7`);
- a country: `geoip:` and its two-letter code, such as `geoip:ir` or `geoip:cn`. The country's ranges are fetched from the regional registries' published lists, kept on disk, and refreshed weekly (checked daily);
- a named group: `private`, `loopback`, `link-local`, `cgnat`, `multicast` or `bogon`.

**Domains** are looked up by the panel and matched by the addresses they resolve to, refreshed every 15 minutes. Under the lists, the panel says how many names resolved to how many addresses. A subdomain is matched by its own addresses, not by its name: block `example.com`, and `www.example.com` is caught only if it resolves to the same addresses. Write out each name you mean.

## Routing Rules

Rules are evaluated from top to bottom, and **the first match decides**. Traffic that matches no rule goes to the default outbound.

| Column | What it shows |
|--------|---------------|
| **#** | The position. Drag the ☰ handle to reorder. |
| **Actions** | ✎ edits; ⋮ opens the menu: edit, move up, move down, delete. |
| **Enabled** | A switch. A switched-off rule is kept but skipped. |
| **Source** | The customers, groups, source addresses and ports it matches. |
| **Comment** | The rule's note. |
| **Network** | TCP, UDP, ICMP, or any. |
| **Destination** | The addresses, countries, domains and ports it matches. |
| **Interfaces** | The interfaces it applies to. |
| **Outbounds** / **Balancers** | Where matching traffic goes. |

**More** has **Import Rules** and **Export Rules**, as JSON, for moving rules between panels. On a phone each rule is a card showing its interfaces and outbound, with its criteria as chips.

Removing a rule sends what it matched on to the rules below it.

### The rule form

Every field narrows the rule, and a field left empty matches anything. Lists are comma-separated.

| Field | Matches |
|-------|---------|
| **Source IPs** | The customer's address inside the tunnel, ranges or named groups. |
| **Source Port** | Source ports, such as `53,443,1000-2000`. |
| **Network** | TCP, UDP, ICMP, or any. |
| **IP** | Destination addresses, ranges, `geoip:` countries and named groups, such as `0.0.0.0/8, fc00::/7, geoip:ir`. |
| **Domain** | Destination domains, matched by the addresses they resolve to. |
| **User** | These customers, wherever they are going. |
| **Group** | Everyone in these groups. |
| **Port** | Destination ports and ranges. |
| **Interfaces** | Traffic arriving on these interfaces. |
| **Outbound tag** / **Balancer** | Where matching traffic goes: one outbound, or a balancer. A switched-off outbound or balancer cannot be chosen. |
| **Note** | What the rule is for, for whoever reads it later. |
| **Enabled** | Off keeps the rule and skips it. |

A rule pointing at an outbound or balancer that is switched off or gone is skipped, so its traffic goes on to the next rule; it is not dropped.

## Balancers

A balancer is one tag over several outbounds. Point a rule at it to spread traffic over them.

| Column / field | What it is |
|----------------|------------|
| **Tag** | The name rules point at. |
| **Strategy** | **random**: each connection goes to one member, chosen by a hash of the connection, so the load spreads evenly and a connection stays on the exit it started on. Members that are down are left out. **leastPing**: every connection goes to the member that answered the last check fastest. While a leastPing balancer exists, its members are checked at the Probe Interval set under Engine, once a minute by default. |
| **Outbounds** | The members; at least one, and each must be a hop. |
| **Note**, **Enabled** | As for rules. |

A balancer can also have a **Fallback** outbound, used while every member is down, and can be pinned to one member with **Override**. Both are on [Engine → Balancers](/panel/engine#balancers). The fallback has to be a hop, not a balancer or `direct`. A balancer that rules point at cannot be removed until those rules are changed.

## Route Tester

Asks the routing which outbound would carry a connection, without sending anything. Give a **Domain or IP**, and optionally a **Port**, a **Network** and the **Interface** the connection arrives on, then press **Test Route**. The answer names the outbound, and the balancer when it went through one; **Show me that rule** jumps to the rule that decided. When no rule matched, it says so and names the default outbound.

## What can go wrong

- **The top of the page says *Routing is stored but not applied*.** The kernel cannot program routing here, usually because `nftables` is missing. The notice names the reason; install nftables, then Save again.
- **A rule has no effect.** An earlier rule already matched the traffic (first match wins), or the rule points at a switched-off outbound or balancer and is skipped. Reorder it, or re-enable the target.
- **A balancer or outbound will not save or delete.** A member or fallback must be a real hop: `… is not a strategy; use random or leastPing`, `… has no device; the fallback has to be a hop`. The default cannot be a balancer: `… is a balancer; the default has to be an outbound. Point a rule at the balancer instead`.
- **A blocked domain still loads a subdomain.** Domains match by resolved address, not by name; add each subdomain you mean.
