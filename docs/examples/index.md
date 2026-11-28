---
description: "Step-by-step recipes for the things operators do most, each ending with a working result and a way to check it."
---

# Examples

Each example is a complete walkthrough: numbered steps you can follow from a fresh panel to a working result, with commands you can copy as they are and a final step that shows how to check it worked. They assume W-UI is installed ([Install](/guide/install)) and that you can open a terminal on the server as root.

Throughout, `203.0.113.9` stands for your server's address, `panel.example.com` for your domain and `41234` for your panel port; replace them with your own (`w-ui settings` prints the port).

## Certificates

- [A certificate for a domain](/examples/ssl-domain): Let's Encrypt for `panel.example.com`, from the installer or the menu.
- [A certificate for the IP, no domain](/examples/ssl-ip): HTTPS on the bare address, with a six-day certificate that renews itself.
- [A wildcard certificate through Cloudflare](/examples/wildcard-cloudflare): one certificate for `*.example.com`, without port 80.

## Routing customers' traffic

- [All traffic through a clean server](/examples/hop-all-traffic): customers connect here, their traffic leaves from another server.
- [Local traffic direct, the rest through the hop](/examples/split-routing): your own country's sites skip the detour.
- [A Cloudflare WARP outbound](/examples/warp): a free egress address from Cloudflare, in a few clicks.
- [Block ads and BitTorrent](/examples/blocking-rules): drop unwanted traffic for everyone, or for one customer.

## Running the server

- [Backups to Telegram](/examples/backup-telegram): every backup delivered to your chat.
- [Unattended install with cloud-init](/examples/cloud-init): install with no terminal, and read the result from a file.
- [Move the panel to another server](/examples/move-server): the same panel, customers and keys on new hardware.
