---
description: "Coming to W-UI from 3x-ui, Pasarguard, Marzban or wireguard-ui: what each concept is called here, what moves automatically and what does not, and step-by-step instructions for each."
---

# Coming from another panel

This page is for you if you already run 3x-ui, Pasarguard, Marzban, wireguard-ui or another W-UI. It maps the words you know to the ones used here, says honestly what can be brought over automatically and what cannot, and gives the steps for each panel. In short: users of a **3x-ui** or **Pasarguard** panel can be brought in with their links unchanged; users of **another W-UI** move with a backup or a node handover; from **Marzban** and **wireguard-ui** there is no importer, and you create the customers again.

## The words, mapped

| 3x-ui | Pasarguard, Marzban | wireguard-ui | W-UI |
|---|---|---|---|
| Inbound | Inbound (core config) | The server's one WireGuard interface | **Interface**: one tunnel, in one protocol, on one port |
| Client (email) | User | Client | **Client**: a customer, with one file per device |
| Client's id or password | User's proxies | Client's key pair | The device's key (WireGuard, AmneziaWG) or username and password (other protocols) |
| Total GB, Expiry, IP limit | Data limit, Expire | — | Data allowance, expiry, **Users** (devices at once) |
| Subscription URL | Subscription URL | — | Subscription link, with a customer page |
| Outbounds, Routing, Balancers | Core settings | — | Outbounds, Routing, Balancers |
| Xray settings | Core settings | Global settings | **Settings → Engine** |
| Numbered menu | CLI | — | The `w-ui` menu, 0 to 28 |
| Nodes | Nodes | — | Nodes: other W-UI, 3x-ui or Pasarguard panels |
| Admins | Admins | Users | Owner, administrators and [resellers](/panel/operators) |

## What is different

- **The protocols.** W-UI runs VPN tunnels itself (WireGuard, AmneziaWG, OpenVPN, OpenConnect, IKEv2, L2TP/IPsec, PPTP) and serves [proxy protocols](/panel/proxies), VLESS with REALITY among them. You can also keep your Xray panel and add it as a [node](/panel/nodes).
- **Enforcement in the kernel.** A data limit overshoots by one packet, not by whatever passed between two readings of a counter.
- **A default outbound that fails closed.** When the hop all traffic leaves through is down, traffic can be dropped rather than leaked from the server's own address.
- **HTTPS without a domain**, with a certificate for the server's IP address.

## From 3x-ui

Your 3x-ui panel stays where it is and becomes a node of W-UI. Its users keep their credentials, their links and the subscription you already handed out; nothing changes for them. From then on their allowance, usage and expiry are kept by W-UI, and you can sell them W-UI tunnels too.

**Supported:** 3x-ui 2.0 and later.

### What you need from 3x-ui

| 3x-ui version | What to give W-UI |
|---|---|
| Before 3.0 | The panel's username and password. |
| 3.0 to 3.2 | An API token, plus the username and password for the outbound (and for links on 3.0). |
| 3.3 and later | An API token, made under **Settings → API tokens** on the 3x-ui panel. |

The sign-in must not have two-factor sign-in on.

### Steps

1. Install W-UI on its own server. Do not install it on the 3x-ui server: [Install](/guide/install).
2. On W-UI, open **Nodes** and press **Add node**.
3. **Type**: choose **3x-ui panel (2.0 and later)**.
4. **Address**: the 3x-ui panel's access URL with its secret path, exactly as 3x-ui prints it: `https://IP:port/path`.
5. Fill in the **Access token**, and the **Username** and **Password** if your version needs them (see the table).
6. **Certificate check**: **Verify normally** if the 3x-ui panel has a real certificate. With a self-signed one, use **Accept one certificate only** and press **Read it** to fetch its fingerprint, from a network you trust.
7. Save. Within twenty seconds the 3x-ui inbounds appear on W-UI as tunnels; they are read every 20 seconds.
8. On the node's row, press **Bring in users**. The list shows each user with their allowance, usage, expiry and inbounds; users already brought in are marked **already a customer here**.
9. Tick the users you want (or leave all) and press **Bring in {n}**.

What happens to each user:

- They become a customer on W-UI, with one file on every inbound they had.
- Their allowance, usage and expiry come with them. Their own limits on 3x-ui are cleared, so 3x-ui never ends them on numbers W-UI no longer keeps.
- A user switched off on 3x-ui stays off on W-UI.
- Users created on 3x-ui later are not taken over by themselves; press **Bring in users** again.

::: warning Two devices on one file
Some 3x-ui versions do not report when each address was seen. Then the panel says **This 3x-ui does not say when each address was seen, so two devices on one file here are stopped only by 3x-ui's own IP limit, which needs its fail2ban job running on that server.**
:::

## From Pasarguard

The same as 3x-ui: the Pasarguard panel becomes a node, and its users keep their links.

**Supported:** Pasarguard 1.0 and later, with a node of its own connected.

| Pasarguard version | What to give W-UI |
|---|---|
| Before 5.2 | An administrator's username and password, without two-factor sign-in. |
| 5.2 and later | An API key, made on the Pasarguard panel under **API keys**. |

### Steps

1. On W-UI, **Nodes** → **Add node**.
2. **Type**: **Pasarguard panel (1.0 and later)**.
3. **Address**: `https://IP-or-domain:port`.
4. The API key, or the username and password.
5. Save, wait for its cores' inbounds to appear as tunnels, then press **Bring in users** on its row and **Bring in {n}**.

Each of your files on a Pasarguard inbound is a user there, in a group W-UI keeps for that inbound.

## From Marzban

There is no importer for Marzban, and Marzban cannot be added as a node. W-UI runs the same Xray protocols itself (see [Proxy protocols](/panel/proxies)), but the users' existing credentials are not brought over.

1. Install W-UI on a server.
2. Create the tunnels you want to sell: [First tunnel, first customer](/guide/first-steps).
3. Create the customers. For many at once use **Clients** → **Add Bulk**, which takes a prefix and a count; set the allowance and days for all of them together. Turn on **Start when they first connect** if you do not want their time to run before they switch.
4. Hand each customer their new subscription link. Their Marzban link does not carry over.

If the existing links must keep working, move to Pasarguard (Marzban's successor) and add that as a node instead.

## From wireguard-ui

There is no importer for wireguard-ui, and W-UI does not take over another program's WireGuard interface.

1. Note the wireguard-ui server's port and subnet. Install W-UI on a **new** server, or stop and disable wireguard-ui first: two programs managing one WireGuard interface or one firewall fight each other.
2. Create a WireGuard interface on W-UI. If you reuse the same server, use a different interface name and port, or remove wireguard-ui's interface first (`ip link del wg0`).
3. Create the customers (**Add Bulk** for many) and hand out the new files or subscription links. Every customer gets new keys; their old files stop working.

::: tip A tunnel range already in use
If W-UI says `… overlaps … on …, a network already on this server`, the old interface is still up. Remove it, or choose another range.
:::

## From another W-UI

There are three ways, depending on what you want.

| You want | Use | Keys |
|---|---|---|
| To move a whole server, everything included | A [backup](/operations/backup-restore) restored on the new server | Kept |
| To manage an existing W-UI from this one, taking over its customers | Add it as a node (**Type**: **W-UI panel**), then **Bring in users** | Kept |
| To copy a customer list only | **Clients** → **Import clients**, from a file made by **Export clients** | New |

**Backup.** On the old server, Overview → **Backup & Restore** → **Download backup**. On the new one, **Choose a file** and **Restore**. Afterwards you sign in with the archive's administrator. See [Move to another server](/examples/move-server).

**Node.** The node's own tunnels and customers are made on this panel exactly as they are: the same keys, ports, addresses and passwords, so nobody needs a new file. Their subscription links become this panel's. A tunnel moves with every customer on it, so picking one customer brings in everyone they share a tunnel with.

**Import clients.** The list carries plans, not keys. Every customer it makes gets new files, on the interface you choose under **Put them on**. For a name that already exists, choose **Skip it: the customer here stays as they are**, **Import beside it, with a number added to the name**, or **Replace that customer's plan, keeping their files**.

## After moving

- Check each tunnel's **Endpoint**: it must be this server's address or domain.
- Open the firewall for each tunnel's port: [Ports and firewall](/operations/ports-firewall).
- Send customers their new links where they changed.
- Take a first backup.
