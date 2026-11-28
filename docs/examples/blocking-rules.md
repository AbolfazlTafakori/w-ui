---
description: "Block BitTorrent, private ranges, ad domains, ports or whole countries for every customer, in the kernel, or for one customer with a rule."
---

# Block ads and BitTorrent

This walkthrough blocks unwanted traffic: BitTorrent, your private networks, ad domains, a port, or a whole country. Blocks on **Basic Routing** apply to every customer and are enforced in the kernel (by nftables), so dropped traffic is never counted against anyone. A rule blocks for one customer or group only.

## For everyone

1. Go to **Routing → Basic Routing**.
2. Set what you need:

   | Field | Default | What it does |
   |---|---|---|
   | **Block BitTorrent Protocol** | on | Drops the ports BitTorrent clients use by default, before any counting, so nothing dropped is billed. A client moved off those ports is not caught. |
   | **Block IPs** | `geoip:private` | Addresses, ranges (`10.0.0.0/8`) or `geoip:xx` for a whole country. The default keeps customers away from your LAN and the server's private networks. |
   | **Block Domains** | empty | Names to drop; an ad list's domains paste straight in. The panel resolves them and refreshes them every 15 minutes. It is the addresses that are blocked, so write each name you mean (`www.example.com` as well as `example.com`). |
   | **Block Ports** | empty | Stops a port for everyone. `25` keeps customers' spam from being reported against your address. |

3. Press **Save**. It is applied at once.

## Check it worked

See what the kernel holds:

```bash
nft list chain inet wui_policy wui_block
```

Your addresses and ports appear in it. From a connected device, a blocked domain no longer opens.

## For one customer or group

1. **Routing → Routing Rules → Add rule**.
2. Set **User** or **Group** to the ones to block, **Domain** or **IP** to the destinations, and **Outbound tag** to `blocked`.
3. **Save**, and drag the rule above any rule that would match the same traffic first.

Check it with **Routing → Route Tester**. See [Routing](/panel/routing) for every field.
