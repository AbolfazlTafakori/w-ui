---
description: "Send every customer's traffic out through another server, so their egress address is that server's, and drop it rather than leak it when the hop is down."
---

# All traffic through a clean server

This walkthrough sends every customer's traffic out through a second server, so websites see that server's address instead of this one's. It is the usual setup when customers can reach this server but the open internet is better reached from another (a "hop").

An **outbound** is a way out of this server for customers' traffic. `direct` (straight out from this server) always exists; here you add a WireGuard outbound that leads to the far server, and make it the default.

## What you need

- A second server (the **far server**) that can run WireGuard. Another W-UI is easiest.
- This server able to reach the far server's WireGuard port over UDP.

## Steps

1. **On the far server, make a WireGuard peer for this one.** On a W-UI far server: create a WireGuard interface, add a customer with one user, and download that user's `.conf` file. Any other WireGuard server works too, as long as you have a client `.conf` for it.

2. **On this panel, add the outbound.** Go to **Outbounds** and press **+** to add one. Choose protocol **wireguard**, then press **Upload .conf** and pick the file. The private key, address, the peer's public key and **Endpoint** are filled in. Give it a tag you recognise, such as `hop-de`, and press **Save**.

3. **Check it.** On the new row press **Check**, with **HTTP** chosen under **How to measure**. The result shows the egress address and country: they should be the far server's. If the check fails, the far server's port is not reachable from here; see [If it fails](#if-it-fails).

4. **Make it the default.** Open the row's menu and choose **Move to top**, then **Save**. The outbound at the top is the default: every customer's traffic now leaves through it.

5. **Decide what happens when the hop is down.** **Routing → Basic Routing → Block traffic while the default outbound is down** is on by default: if the hop fails, customers' traffic is dropped rather than sent from this server's own address. Turn it off only if you would rather they fall back to this server.

## Check it worked

From a customer's device connected to any tunnel, open a "what is my IP" page. It should show the far server's address and country. On this panel, **Routing → Route Tester** with any foreign address should name the hop outbound.

## If it fails

- **Check fails or times out**: from this server, `nc -vzu <far-ip> <port>` and confirm the far server's firewall allows the WireGuard port (UDP).
- **Customers lose the internet after step 4**: the hop is down and fail-closed is doing its job. Fix the hop, or move `direct` back to the top.

::: tip
Keep local traffic off the detour with a rule: see [Local traffic direct, the rest through the hop](/examples/split-routing).
:::
