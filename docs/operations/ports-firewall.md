---
description: "Which ports W-UI uses, per protocol, what the panel and the installer open for you, and ready-made ufw, nftables and cloud-firewall rules to open only those."
---

# Ports and firewall

This page lists every port W-UI and its tunnels use, explains what the panel and the installer open by themselves, and gives ready rules for ufw, nftables and your cloud provider's firewall. The rule is simple: open only what you use.

A **port** is a numbered door on the server; each service listens on its own number, over TCP or UDP. A **firewall** decides which doors outsiders may knock on. If a tunnel's port is closed, customers' apps time out without an error message, so this is the first thing to check when "nothing connects".

## Ports

| Port | Protocol | Purpose |
|------|----------|---------|
| `22` | TCP | SSH. Keep it open, or you lock yourself out. |
| *panel port* | TCP | The panel. Random at install; `w-ui settings` prints it on the `port:` line. |
| `80` | TCP | The ACME (Let's Encrypt) challenge, at issue time and at every renewal. |
| *subscription port* | TCP | Only when the subscription service has a listener of its own (`subPort:` in `w-ui settings`). |
| *per interface* | UDP | Each WireGuard or AmneziaWG interface's listen port. |
| `443`, or as chosen | TCP or UDP | OpenVPN, per interface. |
| `443`, or as chosen | TCP and UDP | OpenConnect: TLS on TCP, and DTLS on UDP on the same number. |
| `500`, `4500` | UDP | IKEv2, and the IPsec under L2TP. |
| `1701` | UDP | L2TP, inside IPsec. |
| ESP (IP protocol 50) | | IPsec for a client not behind NAT. Behind NAT it travels inside UDP 4500. |
| `1723` | TCP | PPTP's control connection. |
| GRE (IP protocol 47) | | PPTP's data. Without it, a PPTP client connects and then carries nothing. |
| *veil port* | UDP | A WireGuard tunnel's veil transport. Opened by the panel. |
| *anchor / mirror port* | TCP | A WireGuard tunnel's anchor or mirror transport (443 looks most like a web server). Opened by the panel. |
| `443` on your web server | TCP | drift, relay, mold and bare reach their gateway through your web server or CDN. The gateway's own port listens on 127.0.0.1 and stays shut, unless the front is on another machine. |
| `443`, or as chosen | TCP | An Xray, AnyTLS or ShadowTLS inbound. mKCP uses UDP. |
| `443`, or as chosen | UDP | A Hysteria2, TUIC or MASQUE inbound. |
| `10085`, `18639` | TCP | Control ports of xray and sing-box, on 127.0.0.1 only. Open nothing. |
| *own port* | as the protocol | An L2TP, PPTP or IKEv2 tunnel given a port of its own. The standard port stays needed too; see [Interfaces](/panel/interfaces#ports-of-their-own-l2tp-pptp-and-ikev2). |

To see what is actually listening on the server:

```bash
ss -tulpn
```

## What is opened for you

- **The panel.** With ufw or firewalld on, the panel lets its tunnels' ports through by itself, GRE and ESP included: `wui-firewall.service` opens what a new tunnel needs and closes what it opened for a tunnel that is gone, and never closes a rule of yours. The ports of [proxy inbounds](/panel/proxies) are let through the same way. It also lets each VPN tunnel's customers through: what they send on to the internet, which ufw drops by default, and their questions to the panel's DNS on the tunnel's address.
- **The installer.** In a firewall that is already on, it opens the panel's port, the subscription port, and port 80 when the certificate is renewed over it. A panel bound to 127.0.0.1 gets no port opened.
- **You.** SSH is yours to keep open, and so is anything at your cloud provider.

## ufw, from the menu

`w-ui` → **23. Firewall**:

| Option | What it does |
|---|---|
| **1** Install Firewall | Installs ufw if missing. If it is not yet active, allows SSH, HTTP, HTTPS, the panel's port and every running WireGuard, AmneziaWG and OpenVPN port, then enables it. |
| **2** Port List [numbered] | `ufw status numbered`. |
| **3** Open Ports | Opens a list such as `80,443,2053` or a range `400-500` (a range opens both TCP and UDP). |
| **4** Delete Ports from List | Removes rules by rule number or by port. |
| **5** / **6** Enable / Disable Firewall | `ufw enable` / `ufw disable`. |
| **7** Firewall Status | `ufw status verbose`. |

## ufw, by hand

Open the lines for the protocols you run (replace `41234` with your panel port and `51820` with each WireGuard port):

```bash
ufw allow 22/tcp
ufw allow 41234/tcp          # the panel port
ufw allow 80/tcp             # certificate renewal
ufw allow 51820/udp          # each WireGuard interface
ufw allow 443/tcp            # OpenVPN over TCP, or OpenConnect
ufw allow 443/udp            # OpenConnect's DTLS
ufw allow 500,4500/udp       # IKEv2 and L2TP/IPsec
ufw allow 1701/udp           # L2TP
ufw allow proto esp from any # IPsec without NAT
ufw allow 1723/tcp           # PPTP
ufw allow proto gre from any # PPTP's data
ufw route allow from 10.66.0.0/16             # each VPN tunnel's subnet: its internet
ufw allow from 10.66.0.0/16 to any port 53    # and its DNS
ufw --force enable
ufw status verbose
```

::: warning
Allow SSH before enabling a default-deny policy, and test from a second SSH session before you close the first, so you do not lock yourself out.
:::

## nftables

```nft [/etc/nftables.conf]
table inet filter {
  chain input {
    type filter hook input priority 0; policy drop;
    ct state established,related accept
    iif lo accept
    tcp dport { 22, 80, 443, 1723, 41234 } accept
    udp dport { 443, 500, 1701, 4500, 51820 } accept
    meta l4proto { esp, gre } accept
    icmp type echo-request accept
  }
}
```

Load and check it:

```bash
nft -c -f /etc/nftables.conf   # syntax check only
nft -f /etc/nftables.conf
systemctl enable nftables
```

The panel keeps its own tables (`inet wui`, `inet wui_policy`) beside yours and never touches `filter`.

## Cloud firewalls

Hetzner, DigitalOcean, AWS and the rest filter *before* the packet reaches the server. Open the same ports there, and GRE and ESP where the provider lists them. The installer cannot do that for you, and says so.

## Checking a port from outside

From another machine:

```bash
nc -vz 203.0.113.9 41234      # TCP: "succeeded" means open
nc -vzu 203.0.113.9 51820     # UDP: no answer is normal; a "refused" means closed
```

For UDP tunnels, the real test is a client connecting and its handshake time updating in the panel.

## Related

- [Security](/operations/security)
- [Reverse proxy](/operations/reverse-proxy)
