---
description: "The page a customer sees when they open their subscription link in a browser. It is rendered on the server, so it works without JavaScript and loads fast on a bad connection."
---

# Subscription page

This page covers the **subscription link** and the page behind it: what a customer sees, how sign-ins are protected, the twenty-one templates, the settings that shape the link, each user's own link, and the formats apps receive.

A **subscription link** is one web address per customer, such as `https://vpn.example.com/subscribe/abc123…`. Opened in a browser it shows the customer's usage and every file they need. Added to a VPN app that reads subscriptions, it lets the app fetch the files itself and fetch them again when anything changes, so you never have to resend a file.

The page is rendered on the server, so it works without JavaScript and loads fast on a bad connection.

## Give a customer their link, step by step

1. On **Clients**, press **QR Code** on the customer's row. The subscription link is first in the window.
1. Copy the link and send it, or let the customer scan its QR code.
1. The customer opens it in a browser, picks their device in the setup card, and follows the steps there; or pastes the link into an app such as v2rayNG or Hiddify.

::: tip If the link does not open
Check that **Subscription Service** is on under *Settings → Subscription*, and that the port in the link is open in the server's firewall.
:::

## What is on it

- How much of the plan is used, how much is left, when it ends, and when the customer was last online.
- **Usage by user and tunnel**, a fold-out table: one row per user, one column per tunnel, what each user spent on each tunnel, and a total at the end of every row and under every column. Every figure is counted by the kernel on that device's own tunnel address, so the rows add up to the usage above, to the byte. A plan shared by several people, and paid for together, can be settled from it. For a plan whose current period began before 2.6.6, the table counts from the update and says so (**Split by user since …**); what came before was an estimate and was not kept.
- For WireGuard and OpenVPN, one block per device **per host**: the configuration text, a copy button, a download, and a QR code that opens centred over the page.
- For an L2TP/IPsec, PPTP, IKEv2 or OpenConnect user, the row is its sign-in and its setup. The customer opens the device list, whose search at the top works in English or Persian, by name, brand or model; picks their phone, computer or router; and the page shows that device's own fields, filled in with the user's sign-in. An IKEv2 row also offers its certificates to download and, where it differs from the server's address, the Remote ID. An OpenConnect row gives the server address whole, since the camouflage secret is part of it. A second choice of connection, L2TP without IPsec, appears only where the tunnel has one. WireGuard and OpenVPN files have the same setup card of their own, below them.
- For a [proxy inbound](/panel/proxies#links-and-apps), its link, or the file for ShadowTLS and MASQUE.
- The subscription link itself as a QR code, for apps that read subscriptions.
- A language switch with every language the panel has (English, Persian, Russian, Turkish and Chinese) and a theme switch. The page opens in the language the customer's browser asks for, when it has it, and in English otherwise; a language picked from the menu is remembered on that browser.
- On a plan for several users, **Total Quota** and **Remaining** are marked **shared**; hovering over or tapping the mark says that the volume and what is left belong to all its users together, so what one spends comes off everyone's remaining. On a user's own page, **Downloaded**, **Uploaded** and **Usage** are that user's own; on the plan's page they are everyone's together. The bar and **Remaining** are always the plan's.
- The support link, the announcement and the profile title from Settings → Subscription.

## Sign-ins are masked

An L2TP, PPTP, IKEv2 or OpenConnect sign-in is typed into the device, so it has to be on the page; and it is also all a stranger needs to use the customer's plan. So the page never carries the **username, password or pre-shared key** in what it sends. Each is shown as `••••••••`, and its copy button fetches the value when it is pressed and puts it straight on the clipboard, without ever writing it into the page. The same goes for a router command that has the sign-in in it, such as MikroTik's: it is shown masked, and copied whole.

What that stops:

- **Anything that reads the page** finds only the mask: a script or bot fetching the link, a crawler, a link preview, a saved copy, an extension that copies or summarises pages. The page is also sent with `no-store`, `no-referrer` and `noindex`.
- **Another site** cannot ask for a value. The request has to be a POST from the page's own origin, which the browser's `Sec-Fetch-Site` and `Origin` headers confirm; it has to carry a header no other site can send without a preflight, which the panel never answers; and it has to carry a mark the page was issued, which expires after 30 minutes. After that, reload the page.
- **Drawing the values out** one request after another. The limit is 30 a minute per link and 60 per address, and every value handed over is written to the log with the customer, the device, which value it was, and the address.
- **Reading them from the link itself.** What an app, a script or a download gets from the link (`?view=raw`, `?format=zip`, the one-file download) has the same text with the sign-in masked, and says to open the link in a browser.

What no page can stop, said plainly: a browser extension the customer has allowed to *read and change* the site runs inside the page and sees what the page sees, the moment it sees it; and anything on the clipboard can be read by any program on the device. The protection is that nothing is there until the customer presses copy. It is not a promise about a device the customer has handed over to something else.

A WireGuard or OpenVPN file is its own sign-in, through its key or the login inside it, and is shown and offered as a QR code for its app as before.

## Templates

Settings → Subscription → **Template** picks one of twenty-one looks. **Preview** opens a sample page in the chosen template through a one-time link, so you see it before customers do.

| Template | Look |
| --- | --- |
| `classic` | the classic panel layout |
| `aurora` | red, blue and teal light drifting over dark navy |
| `waves` | slow gradient waves under a glass card |
| `network` | an animated canvas of connected points |
| `minimal` | white, flat, no decoration |
| `midnight` | pure black with a red glow |
| `ember` | charcoal with a warm fire glowing up from below |
| `ocean` | deep water, a slow cyan surface, a glass card |
| `forest` | dark moss with emerald light through the canopy |
| `sunset` | violet to amber across the sky, a sun on the horizon |
| `neon` | black with magenta and cyan edges that glow |
| `glass` | frosted white over a colourful blur (light) |
| `paper` | warm cream, serif headings, ruled lines (light) |
| `terminal` | green phosphor on black, scanlines, a prompt |
| `carbon` | woven carbon under brushed steel |
| `royal` | navy and gold, a gilded card edge |
| `sakura` | white and blossom pink, petals drifting down (light) |
| `frost` | ice blue and white (light) |
| `graphite` | flat grey surfaces, one blue, big radii |
| `mesh` | a slow multicolour mesh behind dark glass |
| `retro` | synthwave: a striped sun and a grid running to the horizon |

While it is open, the page refreshes itself every few seconds: usage, remaining data, the bar and the rings, downloaded and uploaded, last online, and the dot in the header. The dot reads **Online** while a device has a fresh handshake, **Idle** when the plan is active but nothing is connected, and **Off** when the plan is not active.

Every look keeps the same content and the same controls: the theme toggle, the language, and the download and copy buttons. Only the dress changes.

## The settings

Under *Settings → Subscription*:

| Setting | What it does |
|---|---|
| **Subscription Service** | Switches the whole service on or off. Off, no link answers. |
| **Listen IP** | The address the service listens on. Blank listens on all. |
| **Listen Port** | A port of its own for the service, which must be unused. |
| **Certificate file** / **Private key file** | The certificate served on that port, as paths beginning with `/`. Empty uses the panel's own certificate. |
| **URI Path** | The path in the link; it begins and ends with `/`. Choose your own: a path anybody could guess is a path somebody will. |
| **Listen Domain** | The one host name the service answers to; see [below](#the-link). |
| **Reverse Proxy URI** | The full base address, `scheme://domain[:port]/path/`, used for the link and QR code when the service is reached through a proxy or another domain or port. |
| **Old addresses still answered** | When the port, certificate or path changes, the old address is added here and keeps answering, so links already handed out keep working. Remove one once no customer uses it. |
| **Encode** | Text subscriptions are returned in Base64. Files are not affected. |
| **Update Intervals** | How often, in hours, the customer's app is told to fetch again. |
| **Subscription Title**, **Support URL**, **Profile URL**, **Announce** | What the VPN app shows: a title, a support link, a link to your site, and an announcement. Each may carry the tokens `{{EMAIL}}`, `{{ID}}`, `{{SHORT_ID}}`, `{{SUB_ID}}` and `{{TELEGRAM_ID}}`, filled in per customer. |
| **Template** and **Preview** | The look of the page; see [Templates](#templates). |

The full settings page is described on [Settings](/panel/settings).

## The link

The link is `https://host:port/subscribe/TOKEN`, where the path is *Settings → Subscription → URI Path*. The token is the customer's **Subscription ID**. Change it in the client form, or replace it with **New keys and link** on the customer's row, and the old link stops working at once.

When the subscription service sits on its own port, the link carries that port and scheme, and **only that port answers**. The panel's port stops serving subscriptions, as the classic panel's does, so a customer's app never touches the panel's listener.

**Listen Domain**, when set, is the only host the service answers to, and any other name gets a 404; it is also the host the link is built with. Leave it blank to answer on every name and IP. **Reverse Proxy URI** overrides both for the link, when the service is reached through a proxy.

## Each user's own link

A plan for several users has one more link per user, beside the customer's own. A user's link carries that user's files and nobody else's: opened in a browser it is their own page, with only their files and only their row of the usage table; fetched by an app, including W-UI's own, it is only their configurations. The plan's quota and expiry are shared, so their app shows what is left of the plan.

The customer's own link does not change and still carries every user's files. Its page lists the users' links under it, each with a copy button and a QR code, for whoever holds the plan to hand out. A user's page lists no other link.

In the panel, **Client Information** shows the same list: each user, the tunnels they are on, what they used, when they were last online, and their link to copy, show as a QR code, or replace. **New link** gives that one user a new link and stops their old one at once; the customer's link and the other users' keep working. The API is `GET /api/clients/{id}/subscription/users` and `POST /api/clients/{id}/subscription/users/{user}/rotate`, and a reseller reaches only their own customers' users.

A user's link belongs to that user's files, not to a place in the list. A user taken off the plan, by lowering its users or deleting their files, takes their link with them, and a user added later gets a new one, never the old one. Deleting the customer removes every user's link with it.

### Hand a shared plan's users their own links, step by step

1. On **Clients**, open the customer and go to **Client Information**.
1. Each user is a row with their tunnels, usage, last-online time, and their own link.
1. Copy a user's link, or show its QR code, and send it to that one person. They add it to their app exactly as the customer would.
1. If a user's link leaks, press **New link** on that row. Only that user's link changes; the customer's link and the other users' keep working.

The first user is always **user 1**, whatever their file is named, so the file a customer had while on a plan of one stays user 1 when the plan grows. Links are issued the first time you open **Client Information** — you never have to ask for them.

## Always current

Nothing is stored for the link. Every fetch renders the configurations from the records at that moment. Whatever changed in the panel, whether an endpoint or port, the DNS, a host added, a device renamed, an OpenVPN username or password, or a customer moved to another server, is in the next fetch. The answer is sent with `Cache-Control: no-store`, so nothing in between keeps an old copy.

The customer's page keeps itself current while it is open. It holds a stream open to the panel. The instant anything changes on the panel, through the API or because the reconciler ended or started a plan, the panel writes into that stream, and the page asks for its figures and a fingerprint of the files it was made from. The moment the fingerprint differs, the page loads itself again. It also asks on its own every three seconds, for a network that will not hold a stream open. So a device renamed, an address moved, a server added or a username changed is in front of the customer within seconds, without a tap.

Usage and the online dot update without a reload. An app fetches the subscription again on the interval it is told (`Profile-Update-Interval`, **1 hour** by default, set under Settings → Subscription), so a change reaches every app within the hour without anyone being sent a new file.

## Formats

The same token serves apps too. What the link answers depends on what asks:

| Who asks | What they get |
|---|---|
| A browser | The customer's page. |
| A proxy app (v2rayNG, Hiddify, Streisand, NekoBox and the like) | Its links, in base64: `wireguard://` for WireGuard, and the Xray links of this panel and of a 3x-ui or Pasarguard node. The Hysteria2, TUIC and AnyTLS links are listed too; ShadowTLS and MASQUE, which are files, are not. |
| Anything else, or `?format=conf` | The file, when the customer has one. With several, a **zip**: one file per device, since a configuration file holds one tunnel and several in one text is a file no app imports. |
| `?format=zip` | Every file in a zip, always: the WireGuard and OpenVPN files, the instructions for L2TP, PPTP, IKEv2 and OpenConnect, and for IKEv2 the tunnel's authority and the device's certificate. |
| `?format=base64` | The file in base64; with several, the links. |
| `?format=links` | The links, as a proxy app gets them. |
| `?format=wui` | W-UI's own profile, in JSON: every WireGuard file, and beside each the [stealth transport](/reference/stealth) of its tunnel, veil, anchor, drift, relay or bare, when it has one. For W-UI's own app; stock apps keep their `.conf`. |

Any other format is refused with the list above. The page links to each device's file, and to each host's.

## When a link will not work

| What you see | Why, and the fix |
|---|---|
| The link does not open at all | **Subscription Service** is off, or its port is closed in the firewall. Turn the service on under *Settings → Subscription*, and open the port the link carries. In the panel the link's own card shows *The subscription service is switched off, so this link will not answer.* when the service is off. |
| The app says the subscription is empty, or the update fails | A proxy app (v2rayNG and the like) asked for a customer none of whose files has a link form — all their tunnels are OpenVPN, L2TP, PPTP, IKEv2, OpenConnect, AmneziaWG, ShadowTLS or MASQUE. The panel answers with an error rather than an empty list, so the app keeps the servers it had instead of dropping them. Give that customer a WireGuard or Xray tunnel, or send the files from the browser page. |
| The old link stopped working | Someone pressed **New keys and link** on the customer's row, or changed the **Subscription ID**: the old token is dead at once. Send the customer their current link. |
| A device's copy button shows only dots | That is the masked **username**, **password** or **pre-shared key**. Press copy; the real value goes straight to the clipboard and is never written into the page. If copy is refused, the page's 30-minute token has expired — reload the page and try again. |
| Links handed out before a move stopped working | After the port, certificate or path changes, add the old address under **Old addresses still answered** so the old links keep answering until every customer has moved. |

Every WireGuard and AmneziaWG file is named as the apps take a tunnel's name: Latin letters, digits and `_ = + . -`, at most fifteen. A customer named in Persian gets files named after the tunnel, and a customer on several tunnels, or with several devices, gets each file named apart, so the second import is not refused as a tunnel that already exists.
