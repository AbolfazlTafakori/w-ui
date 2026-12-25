---
layout: home

hero:
  name: W-UI
  text: A VPN panel for secure, stable access — personal or organizational
  tagline: Install it on a Linux server, create tunnels and customers in a web page, and hand each customer a link. The kernel enforces every data limit to the packet.
  image:
    src: /logo.png
    alt: W-UI
  actions:
    - theme: brand
      text: Install
      link: /guide/install
    - theme: alt
      text: The panel
      link: /panel/overview
    - theme: alt
      text: GitHub
      link: https://github.com/AbolfazlTafakori/w-ui

features:
  - title: Limits the kernel enforces
    details: A customer's data allowance is an nftables quota object on their own address. The packet that crosses it is dropped in the kernel, and the panel is never in the data path.
    link: /reference/how-it-works
    linkText: How it works
  - title: VPN and proxy protocols in one panel
    details: WireGuard, and AmneziaWG where plain WireGuard is blocked; OpenVPN; IKEv2, L2TP/IPsec and PPTP for the VPN built into phones, computers and routers; and OpenConnect for the Cisco app; plus VLESS, VMess, Trojan, Shadowsocks, Hysteria2, TUIC, AnyTLS, ShadowTLS and MASQUE.
    link: /panel/interfaces
    linkText: Interfaces
  - title: WireGuard where WireGuard is blocked
    details: Seven stealth transports (veil, anchor, mirror, drift, relay, mold, bare) carry a WireGuard tunnel inside traffic that looks like something else, for the W-UI app.
    link: /reference/stealth
    linkText: Stealth transports
  - title: One link per customer
    details: The subscription link opens a page with usage, expiry and every configuration, and client apps read it to stay current by themselves.
    link: /panel/subscription
    linkText: Subscription page
  - title: Other servers from this panel
    details: Other W-UI servers, and 3x-ui and Pasarguard panels, become nodes of this one. You create a customer once and put them on the servers you choose.
    link: /panel/nodes
    linkText: Nodes
  - title: Resellers
    details: One owner, administrators, and resellers who sell within a ceiling of customers, traffic and time that you set.
    link: /panel/operators
    linkText: Resellers
  - title: HTTPS from the first minute
    details: The installer gets a Let's Encrypt certificate for your domain, or for the server's own IP address, and renews it by itself.
    link: /guide/certificates
    linkText: Certificates
  - title: Telegram and Bale bots
    details: They warn you when a customer is running out of data, deliver backups, and let customers ask about their own account.
    link: /panel/telegram
    linkText: Bots
  - title: Five languages
    details: English, Persian, Chinese, Russian and Turkish, for the panel and each customer's subscription page; the bots speak English and Persian.
---

## What W-UI is

W-UI is a free, open-source control panel for running a VPN service on your own Linux server. You install it with one command, open it in a browser, and from there you create tunnels, create customers, set how much data and how many days each customer gets, and hand each one a link. Customers connect with an app on their phone or computer, or with the VPN already built into it. When a customer's data or time runs out, the server stops carrying their traffic on its own.

A few words you will meet on every page:

| Term | What it means |
|---|---|
| **Server** | A Linux machine you rent from a hosting company (a VPS), with a public IP address. W-UI runs on it. |
| **Tunnel** (called an **interface** in the panel) | An encrypted connection between a customer's device and your server, in one protocol such as WireGuard or OpenVPN, on one port. |
| **Port** | A numbered door on the server. Each tunnel listens on its own port, and the server's firewall has to let traffic through it. |
| **Client** (customer) | A person you sell access to. Each has a data allowance, an expiry, a number of devices, and one file per device. |
| **Subscription link** | One private address per customer. Opened in a browser it shows their usage; added to an app it brings in every configuration. |
| **Reseller** | Someone you let sell from your panel, within limits you set. |
| **Node** | Another server this panel manages. |

## Why another panel?

::: tip What W-UI does differently
Most panels read a byte counter every second or two and cut a customer off once the number passes their quota. Between two readings the customer keeps downloading at full speed: about **25 MB** past the quota on a 100 Mbit line, about **250 MB** on a gigabit one.

W-UI hands the limit to the Linux kernel as a quota object in `nftables`. Whatever the line speed, the overshoot is **one packet**. See [How enforcement works](/reference/how-it-works).
:::

If you have used 3x-ui, Pasarguard or Marzban, the layout will be familiar: interfaces, clients, hosts, outbounds, routing, settings tabs, and a `w-ui` menu on the server numbered 0 to 28. The difference is what runs underneath: VPN tunnels in the kernel, with [proxy protocols](/panel/proxies) beside them on their own engines. W-UI can still manage a 3x-ui or Pasarguard panel as a node, so one customer can be sold both. See [Coming from another panel](/help/migration).

## What you need

- A server running Ubuntu 22.04, 24.04 or 26.04, Debian 12 or 13, AlmaLinux 9, Rocky Linux 9 or Fedora 41, on x86-64 (amd64) or arm64.
- Root access over SSH.
- Optionally a domain name. Without one, the installer gets a certificate for the server's IP address.

## Install with one command

Connect to the server over SSH as root and run:

```bash
bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh)
```

The installer asks whether to install manually or automatically. The automatic install asks three questions (the database, a domain, a certificate) and does the rest: the packages for every protocol, kernel forwarding, a check that the kernel supports quotas, a service account without root, a systemd unit, the certificate and the `w-ui` command. At the end it prints the panel's address, username and password.

::: info Next steps
1. [Install](/guide/install) explains every question and option.
2. [After the install](/guide/after-install) and [First login](/guide/first-login) get you into the panel.
3. [First tunnel, first customer](/guide/first-steps) takes you to a working connection.
4. If something goes wrong, [Troubleshooting](/help/troubleshooting) starts from what you see.
:::
