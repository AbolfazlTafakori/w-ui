---
description: "Local destinations straight out of this server, everything else through the hop: the rule most operators in a filtered country want."
---

# Local traffic direct, the rest through the hop

This walkthrough adds one routing rule so that sites in your own country leave straight from this server, while everything else keeps going through the hop. With a hop at the top of Outbounds ([All traffic through a clean server](/examples/hop-all-traffic)), local sites take the detour too: that is slower, and some local sites refuse foreign addresses.

A **routing rule** says "traffic to these destinations (or from these customers) goes out through this outbound". `geoip:ir` means "every address registered in Iran"; use your own country's two-letter code.

## Steps

1. Go to **Routing → Routing Rules** and press **Add rule**.
2. Fill in:

   | Field | Value |
   |-------|-------|
   | **IP** | `geoip:ir` (your country's code) |
   | **Outbound tag** | `direct` |

3. Press **Save**. It is applied at once.
4. **Order matters.** Rules are tried top to bottom, and the first match wins. Drag the new rule above any rule that would catch the same traffic first.

## Check it worked

Open **Routing → Route Tester** and test two addresses:

- a local site's address: the result should be `direct`;
- a foreign one, such as `1.1.1.1`: the result should be the hop.

From a connected device, a local "what is my IP" site should show this server's address, and a foreign one the hop's.

## Domains as well as addresses

For a site whose addresses move, such as a local bank behind a CDN, put its names in the rule's **Domain** field instead, as a comma-separated list. The panel resolves them and keeps the addresses fresh.

::: tip
Country lists come from geo files. To refresh them: `w-ui` → **27. Update geo files**.
:::
