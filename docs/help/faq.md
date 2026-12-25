---
description: "Frequently asked questions about W-UI: what it is, what it costs, what it runs on, protocols, customers and limits, resellers, nodes, updates, backups, and how it compares with 3x-ui, Pasarguard and Marzban."
---

# FAQ

Short, plain answers to the questions people ask most, grouped by topic. Each answer links to the page with the full detail. If your question is about something broken, go to [Troubleshooting](/help/troubleshooting) instead.

## The basics

### What is W-UI?

A web control panel for selling VPN access from your own Linux server. You create tunnels (the encrypted connections customers use) and customers, give each customer a data allowance and an expiry, and hand them a link. See [What W-UI is](/).

### Is W-UI free and open source?

Yes, under [AGPL-3.0](https://github.com/AbolfazlTafakori/w-ui/blob/main/LICENSE). You may use it, change it, and sell access through it. If you run a modified version as a service for others, you must offer them its source.

### Do I need to know Linux?

Only enough to connect over SSH and paste one command. Installing is one command; after that you work in the browser. The `w-ui` menu on the server handles the rest by number (restart, logs, certificate, firewall).

### What does it run on?

Ubuntu 22.04, 24.04 and 26.04, Debian 12 and 13, AlmaLinux 9, Rocky Linux 9 and Fedora 41, on x86-64 (amd64) and arm64. Each of these is installed from scratch in CI. A small VPS is enough to start.

### Do I need a domain?

No. Without a domain the installer gets a Let's Encrypt certificate for the server's own IP address and renews it automatically. A domain is easier to hand out and survives a move to another server, but it is not required. See [Certificates](/guide/certificates).

### Which database does it use?

SQLite by default, a single file under `/var/lib/wui`, which needs no setup. PostgreSQL is offered at install time and can be moved to later with `w-ui` → 25. Both hold the same data.

### Which languages does the panel speak?

English, Persian, Chinese, Russian and Turkish. Each operator picks their own; customers' subscription pages speak the customer's language. The Telegram and Bale bots speak English or Persian, as chosen in **Settings**.

## Protocols and apps

### Which protocols does it serve?

WireGuard, AmneziaWG (WireGuard with obfuscation against filtering), OpenVPN, OpenConnect (the Cisco AnyConnect protocol), IKEv2, L2TP/IPsec and PPTP, and the proxy protocols VLESS, VMess, Trojan, Shadowsocks, Hysteria2, TUIC, AnyTLS, ShadowTLS and MASQUE. You can run several tunnels of most of them on one server, each on its own port; L2TP, PPTP and IKEv2 are one to a server. See [Interfaces](/panel/interfaces) and [Proxy protocols](/panel/proxies).

### Which one should I use?

WireGuard is the fastest and simplest where it is not blocked. Where it is blocked, try AmneziaWG first, then OpenConnect or OpenVPN over TCP 443. IKEv2 and L2TP/IPsec need no app on most devices. PPTP is old and weakly encrypted; use it only for devices that support nothing else.

### What are stealth transports?

Seven ways (veil, anchor, mirror, drift, relay, mold, bare) of carrying a WireGuard tunnel inside traffic that looks like something else, for networks that block WireGuard. They work with the W-UI app; plain WireGuard files keep working beside them. See [Stealth transports](/reference/stealth).

### Does it serve VLESS, VMess, Trojan or REALITY?

Yes. Choose **Xray** when you add an interface; see [Proxy protocols](/panel/proxies). A 3x-ui or Pasarguard panel can also be added as a [node](/panel/nodes), and its inbounds appear here.

### Which client apps work?

- The [W-UI app](https://github.com/AbolfazlTafakori/w-ui-app/releases/latest) for Android and Windows: add the subscription link once and it carries every protocol and stealth transport.
- The WireGuard app, and the AmneziaWG or AmneziaVPN app for AmneziaWG tunnels.
- OpenVPN Connect for OpenVPN; Cisco Secure Client or an OpenConnect client for OpenConnect.
- The VPN built into Android, iPhone, Mac, Windows and most routers for IKEv2, L2TP/IPsec and PPTP.
- v2rayNG, v2rayN, Hiddify, NekoBox or Streisand for the [proxy protocols](/panel/proxies#links-and-apps).

See [Client apps](/guide/client-apps).

## Customers and limits

### How do I add a customer?

On **Clients**, press the add button, give a name, tick the tunnels, set the data allowance and the days, and save. Hand them the subscription link or the files. **Add Bulk** creates many at once from a prefix and a count. See [First tunnel, first customer](/guide/first-steps).

### What is a subscription link?

One private address per customer. In a browser it opens a page with their usage, remaining data, expiry and every configuration, with setup steps for their device. In an app it imports everything and keeps it current. See [Subscription page](/panel/subscription).

### How exact are the data limits?

Exact to one packet. The allowance is an `nftables` quota object in the kernel, so the packet that crosses it is dropped there, whatever the line speed. Panels that poll a counter overshoot by whatever was downloaded between two readings. See [How enforcement works](/reference/how-it-works).

### What happens when a customer runs out?

Their status becomes **Out of data** (or **Expired** when the time ends) and their devices are taken off the tunnels. Add traffic or time and they are back within seconds; their files and link stay the same.

### What does "Users" on a plan mean?

How many devices may be connected at the same time, from 0 (unlimited) to 50. A device past that limit is held off for two minutes. A customer can hold up to 64 device files.

### Can the time start when the customer first connects?

Yes. Turn on **Start when they first connect**: the plan sits unused until the customer first connects, then runs for the plan length. A file handed out on Monday does not burn its month sitting in an inbox.

### Can usage reset every month?

Yes. A customer's reset cycle can be none, daily, weekly or monthly.

### Can I limit speed?

Yes, per customer. Speed limits need the kernel's HTB scheduler, which stock distribution kernels have.

### Can customers check their own account?

Yes, on their subscription page, and through the Telegram or Bale bot if their ID is on their plan. See [Telegram bot](/panel/telegram).

## Running a business

### Can other people sell from my panel?

Yes. There is one owner, any number of administrators, and resellers. A reseller sells within a ceiling of customers, traffic and time you set, and sees only their own customers. Administrators can create resellers of their own within a ceiling. See [Resellers](/panel/operators).

### Can one panel manage several servers?

Yes. Other W-UI servers, and 3x-ui and Pasarguard panels, become [nodes](/panel/nodes). You create a customer once and choose which servers they may use. A node can carry a usage multiplier, so a gigabyte through an expensive server counts double.

### How many customers can one server carry?

The limit is the network link and the CPU, not the panel. Enforcement costs a fixed amount per customer in the kernel. Thousands of customers on one small VPS are normal.

### Are there notifications?

Yes. The Telegram and Bale bots tell you when a customer is running low or has expired, and can send you automatic backups. Email is also available under **Settings → Email**.

## Updates, backups and safety

### How do I update?

Press **Update** in the panel when it offers one, or run `w-ui update` on the server. Both install the latest release and keep every customer and setting. See [Updating and uninstalling](/guide/update).

### Does updating or restarting disconnect customers?

No. Tunnels live in the kernel and outlive the panel process. The panel only restarts a tunnel whose configuration actually changed. Updates, `systemctl restart wui` and `w-ui` → 14 all keep customers connected.

### How do I know an update is genuine?

Every release binary is signed. The panel checks the signature against a key built into it and refuses anything unsigned. `w-ui update` checks the checksum, and the signature when the installed panel can.

### How do I back up?

Overview → **Backup & Restore** → **Download backup**, or `w-ui backup` → 1. Automatic backups can be scheduled and sent to Telegram. The archive holds every key and password: keep it like a password file. See [Backup and restore](/operations/backup-restore).

### How do I move to a new server?

Back up on the old server, install W-UI on the new one, restore the archive there, and point your domain at the new address. See [Move to another server](/examples/move-server).

### Is the panel itself secure?

It runs as an unprivileged `wui` user under a hardened systemd unit, serves HTTPS, uses a secret URL path, throttles failed sign-ins, and supports two-factor sign-in. See [Security](/operations/security).

## Coming from another panel

### How is it different from 3x-ui, Pasarguard or Marzban?

Those manage Xray proxies; W-UI manages VPN tunnels and [proxy protocols](/panel/proxies) together, with pages laid out the way their users know. A VPN tunnel's limits are enforced in the kernel rather than by polling. W-UI can also sit over a 3x-ui or Pasarguard panel as a node. See [Coming from another panel](/help/migration).

### Can I bring my existing users?

From a 3x-ui or Pasarguard panel, yes: add it as a node and use **Bring in users**; they keep their links and credentials. From Marzban or wireguard-ui there is no importer; you create the customers again. See [Coming from another panel](/help/migration).

## Help and support

### Where do I get help?

Start with [Troubleshooting](/help/troubleshooting) and the [Errors reference](/reference/errors). Then open a [GitHub issue](https://github.com/AbolfazlTafakori/w-ui/issues) with `wui version`, the distribution, the protocol and the relevant lines from `journalctl -u wui`.

### Can I contribute?

Yes: code, translations and documentation. See [Contributing](/help/contributing).

### How can I support the project?

W-UI is free, and its future depends on the people who use it. See [Support W-UI](/help/donate) for the donation addresses (USDT on BEP20, and TRON).
