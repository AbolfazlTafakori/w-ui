---
description: "A fresh panel is empty on purpose. Three steps get a customer connected: create an interface, create a client, and give them their configuration."
---

# First tunnel, first customer

A fresh panel is empty on purpose: no interfaces, no customers, one administrator. This page takes you through the three steps that get a first customer connected: create an **interface** (the tunnel on your server), create a **client** (the customer and their plan), and give the customer their configuration. It ends with what the statuses mean and how OpenVPN customers differ.

Two words first:

- An **interface** is one tunnel on your server: a protocol (WireGuard, for example) listening on a port, handing out private addresses from a range to the devices that connect.
- A **client** is one customer and their plan: how much data, for how long, on how many devices, on which interfaces.

## 1. Create an interface

1. Open **Interfaces** and press **Add Interface**.
2. Choose the **Server** and the **Protocol**. For a first tunnel, WireGuard is the simplest.
3. Check the **Endpoint**: the address customers' devices connect to. It is usually your server's public IP address or domain.
4. Leave the rest at the defaults and save.

| Field | What it is |
|-------|------------|
| Server | This server, or one of your nodes. On a 3x-ui or Pasarguard node, the form makes that panel's own inbounds instead. |
| Protocol | WireGuard, OpenVPN, OpenConnect, IKEv2, L2TP/IPsec, PPTP, Xray or Sing-box (see [Proxy protocols](/panel/proxies)). The protocols installed on the server are offered. |
| Interface | The tunnel's name, which is also the network device's name (`wg0`) |
| Endpoint | The hostname or IP address written into customers' files |
| Port | UDP for WireGuard. OpenVPN can use TCP instead, and on 443 it gets through where little else does. Open this port in your provider's firewall. |
| Subnet | The private address range for customers' devices. `10.66.0.0/16` gives about 65,000 addresses; the first becomes the gateway. |
| MTU | The largest packet the tunnel sends. `1420` suits most networks; lower it if some sites load and others hang. |
| DNS | Given to customers, unless the panel's own resolver is on, which it is by default |
| Egress interface | Your server's public network card, usually `eth0`: where customers' traffic leaves for the internet |
| Mode | For WireGuard: Standard, or AmneziaWG, an obfuscated WireGuard for networks that block the plain one |

The keys are generated for you, and the private key never appears in anything you can copy out of the panel. For OpenVPN, a certificate authority, a server certificate and a `tls-crypt` key are generated and stored with the interface, so a backup of the database is a complete backup. Every field, and each protocol's own settings: [Interfaces](/panel/interfaces).

## 2. Create a client

1. Open **Clients** and press **Add Clients**.
2. Type a **Name**, or press one of the **Presets** to fill in a typical plan.
3. Under **Servers this customer can use**, tick the interface you just made.
4. Save.

| Field | What it is |
|-------|------------|
| Name | What you will search for; the customer's files are named after it |
| Data allowance | Empty or `0` is unlimited. The kernel enforces it. |
| Users | How many people the plan is for: one file each, each on one device at a time |
| Valid for | How long from now. Or turn on **On hold** with a number of days, counted from the first connection. |
| Speed limit | Download speed in Mbit/s; `0` is no limit |
| Renews | Never, daily, weekly or monthly: the traffic comes back each period |
| Telegram ID | Lets the customer ask the bot about their own plan |
| Servers this customer can use | The interfaces they are on, one or several |

**more → Add Bulk** makes up to 200 customers at once from a name prefix and a count. Every field: [Clients](/panel/clients).

## 3. Give the customer their configuration

On the customer's row:

- **QR Code:** one per user, per interface and per host. The customer scans it with the app for that tunnel, such as WireGuard or AmneziaWG.
- **Client Information:** every file and link, to copy or download.
- **Subscription link:** one address the customer keeps. Opened in a browser, it is a page listing every file with its QR code and setup steps for their device, in the customer's language. Apps that read subscriptions fetch it again on their own, so a change you make later reaches them without a new file.

Which app on which device: [Client apps](/guide/client-apps).

## Check that it works

1. Import the configuration on a phone and connect.
2. In the panel, the customer's row shows them online and their traffic starts counting.
3. If the app connects but no site opens, see [Troubleshooting → A customer cannot connect](/help/troubleshooting#a-customer-cannot-connect). The most common cause is the tunnel's port closed in the provider's firewall.

## What the statuses mean

| Status | Meaning |
|--------|---------|
| **Active** | Working |
| **Disabled** | Switched off by you |
| **Out of data** | Used the whole data allowance |
| **Expired** | Past the end date |
| **On hold** | Waiting for the first connection to start the clock |

A customer who is not active or on hold has their files taken out of the kernel, so their traffic stops. More data, more time, a reset or a renewal brings them straight back, with no restart and no new file.

## How OpenVPN customers differ

WireGuard recognises a customer's file by its key. OpenVPN customers get a username and password instead, and there is **no certificate per customer**: making a customer adds a sign-in, not a certificate to issue and later revoke. Three things follow:

- **One sign-in serves one person.** A second connection with it ends the first.
- **Addresses stay fixed,** so the kernel keeps counting for the right person across reconnects.
- **Cutting someone off is immediate.** The sign-in is removed *and* the live session is ended.

Adding or removing a customer never restarts the server, and restarting or updating the panel disconnects nobody.
