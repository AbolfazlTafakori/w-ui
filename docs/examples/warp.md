---
description: "A Cloudflare WARP outbound in a few clicks, for destinations that block your server's address, as the default or for chosen sites only."
---

# A Cloudflare WARP outbound

This walkthrough adds Cloudflare WARP as an outbound, so customers' traffic (all of it, or only to chosen sites) leaves with a Cloudflare address instead of your server's. It helps when a site blocks your hosting provider's addresses.

**WARP** is Cloudflare's free WireGuard-based service. The panel registers a WARP device with Cloudflare for you and turns it into a WireGuard outbound.

## Steps

1. Go to **Outbounds**, open **more**, and choose **WARP**.
2. Press **Create WARP account**. The panel registers a device with Cloudflare and shows its account info.
3. Optional: if you have a WARP+ key (26 characters), enter it in **WARP / WARP+ license key**.
4. Press **Add outbound**. A WireGuard outbound for WARP appears in the list.
5. **Check** it with **HTTP**: the egress country becomes Cloudflare's.

## Use it

Choose one:

- **For everything:** row menu → **Move to top**, then **Save**. All customers' traffic now leaves through WARP.
- **For chosen sites only:** **Routing → Routing Rules → Add rule**, put the names in **Domain** (for example `example.com`), set **Outbound tag** to the WARP outbound, and **Save**. Everything else keeps its route.

## Check it worked

**Routing → Route Tester** with one of the chosen domains should name the WARP outbound. From a connected device, that site should now open.

**Change IP** asks Cloudflare for another address when the current one is blocked too.

::: warning
WARP's free tier is meant for a person, not a server. For heavy use, run a paid hop of your own ([All traffic through a clean server](/examples/hop-all-traffic)).
:::
