---
description: "Every endpoint of the W-UI HTTP API: how to sign in or use a token, who may call what, the shape of requests, answers and errors, and the full route table."
---

# API

This page is the complete reference for the panel's HTTP API: how a program signs in, which kind of caller may reach each endpoint, what a request and an answer look like, how errors come back, and every one of the 202 routes the panel registers, grouped by what they act on.

## What an API is, and why you would use it

An **API** (application programming interface) is a way for a program, rather than a person, to use the panel. Your script sends an HTTP request, for example "create a customer called Ali with 10 GB", and the panel answers with JSON, a plain text format programs read easily. You would use it to sell from your own shop or bot, to create customers in bulk, or to watch the panel from a monitoring system.

The panel's own web interface uses exactly this API. There is no private path the interface uses and callers cannot, so anything you can click, a program can do.

## The address

Every endpoint is under the panel's secret path (the **base path**, `WUI_BASE_PATH` or **Settings → General**), then `/api/`. If the panel is at `https://vpn.example.com:2053/k3x9/`, customers are listed at:

```
https://vpn.example.com:2053/k3x9/api/clients
```

Customers' subscription links are the exception: they are served outside the base path, on the subscription path (default `/subscribe/`, so `/subscribe/<token>`), so that the panel's secret path is never handed to customers. See [Subscriptions](#subscription-links-outside-api).

::: tip The panel documents itself
**API** in the panel's sidebar lists every endpoint, grouped, with an example body and a `curl` command carrying the address you reached the panel on. `GET /api/docs` (signed in) returns the same as JSON: `baseUrl`, `groups` (each with `name` and `routes`) and `auth`. It is built from the same table the routes are registered from, so it can only describe endpoints that exist. This page is generated from that table too and checked against `internal/api/testdata/routes.golden`.
:::

## Signing in

There are two ways to prove who you are.

### 1. An API token (for scripts)

A **token** is a long random secret that stands in for a password. Send it on every request in the `Authorization` header:

```
Authorization: Bearer wui_…
```

There are two kinds:

| Prefix | Issued by | Reaches |
|---|---|---|
| `wui_` | The owner: the installer prints one (and writes it to `/etc/wui/install-result.env`), **Settings → Authentication → API Token**, `POST /api/tokens`, or `wui token issue --name NAME`. | What the owner reaches, except the routes marked as needing a signed-in person (see below). This is also the token one panel uses to manage another as a [node](/panel/nodes). Not accepted on the operators' port when the owner has a port of their own. |
| `wuo_` | An operator: `POST /api/operator/tokens`. An admin issues for themselves or their resellers, out of the admin's token capacity; the owner for anyone; a reseller cannot issue one. | What that operator reaches, as they are at each request: paused, the token stops at once. Never an account, the operators, the settings or other tokens. Valid for `days` (absent: 90; `0`: never expires; at most 365). |

The secret is shown once and stored only as a hash, so it cannot be shown again. Lost, revoke it and issue another.

::: warning What a token cannot do
A token is a machine's. A route marked **operator** in the code answers `403 this needs a signed-in administrator, not an API token`: your own account and two-factor, issuing or revoking tokens, backups, registering nodes and their trust, the panel's settings and template, a restart, and making, changing, restarting or deleting a tunnel — a WireGuard tunnel's PostUp runs a shell on the server. Customers, devices, hosts, outbounds and routing are open to an owner token; that is what it is for.
:::

### 2. A session (for a browser)

`POST /api/auth/login` with a username and password returns `{"token":"…","expiresAt":"…","admin":{…}}` and, at the same time, sets an `HttpOnly` cookie (`wui_bind`; `wui_bind_owner` or `wui_bind_op` when the owner has a port of their own). **Both halves are required** on every later request: the token in `Authorization: Bearer …`, and the cookie. A script that only keeps the token is refused. For scripts, use an API token instead; if you must use a session, keep a cookie jar:

```bash
curl -c jar -X POST 'https://vpn.example.com:2053/k3x9/api/auth/login' \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"…"}'
# then: curl -b jar -H "Authorization: Bearer <token>" …
```

With two-factor on, a sign-in without `code` answers `{"needCode":true}` and creates no session; send it again with `"code":"123456"`. A session lasts **Settings → Session duration** (default 720 minutes). Changing your password ends every session, this one included.

### Too many wrong passwords

After 5 failed sign-ins from one address, the next is refused with `429` for 30 seconds, and the wait doubles with each further failure up to 15 minutes. An address that stops failing is forgotten after an hour. The message says how long to wait.

## Who may call what

The panel has three kinds of people, plus machines:

- the **owner**, who installed the panel and controls the machine;
- an **admin**, a second pair of hands over customers, with no reach into the server's settings;
- a **reseller**, who sees and sells only their own customers, within the limits the owner set;
- a **token**: a `wui_` owner token in the tables below. An operator's `wuo_` token reaches what its operator reaches.

In the **Who** column: **O** owner, **A** admin, **R** reseller, **T** owner API token, **anyone** no sign-in at all. Anyone not listed is answered `401` (not signed in) or `403` (refused).

Further rules applied on top:

- A reseller and an admin reach only their own customers (and, for an admin, their resellers' customers); the database itself narrows every list.
- An admin whose owner unticked a page in their menu is refused that page's routes: **Customers** gates the customer, client and `GET /api/operator/servers` routes, **Groups** the group routes, **Resellers** the operator routes.
- `GET /api/operator/sharing`, `GET /api/operator/sharing/history` and `GET /api/operator/activity` need the owner to have granted that page to the admin or reseller.
- When the owner has a port of their own (`WUI_OWNER_LISTEN`, **Owner port**), every owner-only route answers `404` on the operators' port, signed in or not.

## Requests and answers

- Bodies are JSON (`Content-Type: application/json`), except `POST /api/backups/upload`, which is `multipart/form-data` with the archive in a field named `archive`.
- A body may be at most 1 MiB; larger is `413 that request is too large`.
- An unknown field is refused, not ignored: `this request carried a field this server does not know: …. The panel and its interface are probably different versions`. (The node routes accept unknown fields, so panels of different versions can talk.)
- Sizes are in bytes (`quotaBytes`: 10 GiB is `10737418240`), speeds in bits per second, times in RFC 3339 (`2026-01-01T00:00:00Z`).
- A list endpoint takes `page` and `perPage`; `GET /api/clients/ids` returns every id the same filter matches, across pages.
- Many bulk actions take `"dryRun": true`, which reports what would happen and changes nothing.

## Errors

A failed request answers with a status that means what it says and a JSON body:

```json
{"error": "This customer already has a device called \"Phone\"", "field": "name", "code": "invalid"}
```

`field` is there only when the error belongs to one input, so a form can show it under that input.

| Status | Meaning |
|---|---|
| `400` | The request is wrong; the sentence says how. |
| `401` | Not signed in, or the token or session is not valid. |
| `403` | Signed in, but not allowed this. |
| `404` | Not there, or not yours to see. Also every owner-only route on the operators' port. |
| `413` | The body is larger than 1 MiB. |
| `429` | Too many failed sign-ins; wait as the message says. |
| `503` | `database.busy`: another change held the database; nothing was changed. The answer carries `Retry-After: 5`. |
| `500` | The panel's own fault. The answer gives a reference; the full error is in the log under it (`journalctl -u wui`, the line `request failed` with `ref=`). |

The `code` values are fixed, so a script can match on them while the sentence may change: `invalid`, `notFound`, `capacity.insufficient`, `tokens.none`, `tokens.insufficient`, `tokens.resellerCannotIssue`, `operator.paused`, `client.deviceLimit`, `interface.addressesExhausted`, `database.busy`, `internal`. Every message is listed in [Errors](/reference/errors).

## Walkthrough: create a customer and fetch their link

1. Get an owner token: `wui token issue --name shop` on the server, or **Settings → Authentication → API Token**. Copy the `wui_…` value.
1. Find the tunnel ids:
   ```bash
   curl -s -H "Authorization: Bearer $TOKEN" https://vpn.example.com:2053/k3x9/api/interfaces
   ```
1. Create the customer on tunnels 1 and 2 with 10 GiB and two devices:
   ```bash
   curl -s -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
     -d '{"name":"Ali","interfaceIds":[1,2],"quotaBytes":10737418240,"deviceLimit":2,"resetCycle":"none","deviceNames":["Phone","Laptop"]}' \
     https://vpn.example.com:2053/k3x9/api/clients
   ```
   The answer holds the new customer, with their `id`.
1. Get the subscription link to send them: `GET /api/clients/{id}/subscription`.
1. Later, add 30 days: `POST /api/clients/extend` with `{"ids":[ID],"kind":"time","days":30}`.

## Every route

The tables below are every route the panel registers, as of this version. Text in **What it does** is the panel's own description of the route, followed by an example body where it takes one.

### Authentication

| Endpoint | Who | What it does |
|---|---|---|
| `POST /api/auth/login` | anyone | Exchange a username and password for a token. The code is only needed when two-factor is on. Without it the reply is {"needCode":true} and no session is created. Body: `{"username":"admin","password":"…","code":"123456"}` |
| `GET /api/meta` | anyone | What this server supports, for the sign-in page. |
| `GET /api/i18n/{locale}` | anyone | Interface strings for a language. |
| `GET /api/auth/me` | O A R | The signed-in administrator. |
| `PATCH /api/auth/me` | O A R | Change your own preferences. Body: `{"locale":"fa"}` |
| `POST /api/auth/password` | O A R | Change your username, your password, or both. Every session ends, including this one. Body: `{"currentPassword":"…","newUsername":"…","newPassword":"…"}` |
| `POST /api/auth/totp/start` | O A R | Begin enrolling a second factor. Returns a secret and an otpauth URI. Nothing is stored until the code is confirmed. |
| `POST /api/auth/totp/confirm` | O A R | Prove the code works and store the secret. Body: `{"secret":"…","code":"123456"}` |
| `POST /api/auth/totp/disable` | O A R | Turn the second factor off. The password is required again, so a borrowed session cannot remove it. Body: `{"password":"…"}` |
| `GET /api/operator/tokens` | O A R | Your own API tokens; for the owner every operator's, for an admin theirs and their resellers'. No secret is kept, so none is listed: only a prefix to tell them apart, when each ends and when it was last used. |
| `POST /api/operator/tokens` | O A R | Issue an API token: an admin for themselves or one of their resellers, out of the admin's token capacity; the owner for anyone. A reseller cannot issue one: 403. Each token issued spends one of the admin's tokens, and revoking it gives nothing back. It reaches what its operator does, as they are at each request, paused, it stops at once, and never an account, the operators, the settings or other tokens. days: absent is 90, 0 is never, at most 365. The secret is returned once and stored only as a hash. Body: `{"name":"shop","days":90,"forAdminId":0}` |
| `DELETE /api/operator/tokens/{id}` | O A R | Revoke an API token: your own, or as the owner anyone's, as an admin your resellers'. |

### Customers

| Endpoint | Who | What it does |
|---|---|---|
| `GET /api/clients` | O A R T | List customers. Takes page, perPage, search, status, group and sort. |
| `POST /api/clients` | O A R T | Create a customer and their devices. interfaceIds is every server this customer may use; their allowance, expiry and device limit are shared across all of them, so one being blocked leaves the rest working on the same purchase. interfaceId still works for one server. Set startOnFirstUse with durationDays to begin the clock on first connection. Body: `{"name":"Ali","interfaceIds":[1,2],"quotaBytes":10737418240,"deviceLimit":2,"resetCycle":"none","deviceNames":["Phone","Laptop"]}` |
| `GET /api/clients/{id}` | O A R T | One customer with their devices. |
| `GET /api/clients/{id}/profiles` | O A R T | Every configuration of every device a customer holds, in one answer. What GET /api/devices/{id}/profiles gives for each device, all at once: the customer, each tunnel and its hosts read once rather than once a device. |
| `PATCH /api/clients/{id}` | O A R T | Change a customer's plan, status, or which servers they reach. Sending interfaceIds replaces the set of servers: one added issues credentials there for every device they hold, one removed deletes those credentials. Their usage and expiry are untouched. Body: `{"quotaBytes":21474836480,"status":"active","interfaceIds":[1,3]}` |
| `DELETE /api/clients/{id}` | O A R T | Delete a customer and release their addresses. |
| `POST /api/clients/{id}/devices` | O A R T | Issue another device, on every server this customer reaches. Returns one account per server. The device limit counts devices, not accounts. Body: `{"name":"Tablet"}` |
| `POST /api/clients/{id}/rotate-keys` | O A R T | Issue fresh credentials for this customer's files: a new WireGuard key pair and preshared key, a new OpenVPN password. Everything handed out before stops working within seconds. Addresses, usernames and usage are kept. An empty body rotates every file; user narrows it to one user's files, protocol to one kind, accountIds to named files, and subToken rotates the subscription link with them. Body: `{"accountIds":[],"user":0,"protocol":"","subToken":false}` |
| `POST /api/clients/{id}/reset` | O A R T | Set one customer's usage back to zero. |
| `GET /api/clients/{id}/configs` | O A R T | Every device's configuration, as a zip. Add ?format=base64 or ?format=plain for the subscription formats instead. |
| `POST /api/clients/bulk` | O A R T | Enable, disable, reset or delete many at once. Body: `{"action":"disable","ids":[1,2,3]}` |
| `POST /api/clients/servers/attach` | O A R T | Give the selected customers these servers, keeping the ones they have. Adds rather than replaces: a customer keeps every server they had, because the reason for having several is that one being blocked leaves the rest. Body: `{"ids":[1,2,3],"interfaceIds":[2]}` |
| `POST /api/clients/servers/detach` | O A R T | Take these servers away from the selected customers. A customer who would be left with no server at all is refused and named. Body: `{"ids":[1,2,3],"interfaceIds":[1]}` |
| `POST /api/clients/adjust` | O A R T | Extend or change the plan of many at once. addDays on an expired customer counts from now, not from their old date. Body: `{"ids":[1,2],"addDays":30,"quotaBytes":53687091200}` |
| `POST /api/clients/extend` | O A R T | Add time or traffic to the selected customers, or take it back. A month is 30 days; traffic counts in 1024s. Customers without a limit are passed over. Time moves each customer's own end date; a plan that starts on first connection and has not started is passed over unless includeWaiting is set. Traffic taken back stops at what the customer has used. dryRun says what would happen. Body: `{"ids":[1,2],"kind":"time","months":0,"days":3,"hours":12} or {"ids":[1,2],"kind":"traffic","gb":10,"subtract":false}` |
| `POST /api/clients/transfer` | O A R T | Hand customers to another operator, or back to the owner. The owner hands any customer to anyone; an admin, between themselves and their own resellers; a reseller, nothing. The receiver's users are taken as for a sale, refused if they have not got them, and the customers must fit their rules of sale. They are put on exactly the receiver's servers, kept, added, or taken off, unless the receiver is the owner or an admin on every tunnel, who keep what they have. Traffic counts to the receiver from the move on; carryUsage counts what was used before as well. Links and credentials are untouched. dryRun says what would happen. Body: `{"ids":[1,2],"to":7,"carryUsage":false}` |
| `GET /api/clients/ids` | O A R T | Every customer the list's filter matches, across every page. Takes the same query as GET /api/clients; what "select all" selects. |
| `POST /api/clients/reset-all` | O A R T | Set every customer's usage back to zero. |
| `POST /api/clients/purge` | O A R T | Delete every customer with a given status. Body: `{"status":"expired"}` |
| `POST /api/clients/batch` | O A R T | Create many customers from one template. Body: `{"prefix":"user","count":25,"interfaceId":1,"quotaBytes":10737418240}` |
| `GET /api/clients/export` | O A R T | Download the customer list. Carries no keys or usage counters: it records who was sold what. |
| `POST /api/clients/import` | O A R T | Load a customer list back. onConflict is skip, rename or replace. Skip is the default and never overwrites. Body: `{"interfaceId":1,"onConflict":"skip","clients":[…]}` |

### Devices

| Endpoint | Who | What it does |
|---|---|---|
| `GET /api/devices/{id}/profile` | O A R T | The configuration for one device. Add ?download=1 for the file itself. |
| `GET /api/devices/{id}/profiles` | O A R T | Every configuration a device is handed: one per host on its interface, named after the host. |
| `DELETE /api/devices/{id}` | O A R T | Remove a device and free its address. |
| `GET /api/l2tp/devices` | O A R T | Every system, router and modem there is an L2TP guide for, and which list it is in. group is device, router (with IPsec) or plain (without IPsec, listed only on a tunnel that accepts it). A device's own fields, filled in, are the guides of its profiles. |

### Groups

| Endpoint | Who | What it does |
|---|---|---|
| `GET /api/groups` | O A R T | Groups with their totals. |
| `GET /api/groups/names` | O A R T | Just the names, for a picker. |
| `POST /api/groups` | O A R T | Create a group, with or without anybody in it. Body: `{"name":"reseller-a","note":"north region"}` |
| `POST /api/groups/delete` | O A R T | Delete a group. Its customers are ungrouped, not deleted. Deleting the customers as well is a separate action on the clients page. Body: `{"name":"reseller-a"}` |
| `POST /api/groups/rename` | O A R T | Rename a group. Body: `{"from":"reseller-a","to":"reseller-north"}` |
| `POST /api/groups/assign` | O A R T | Add customers to a group, or with remove take them out of it; their other groups stay. Body: `{"group":"reseller-a","ids":[1,2],"remove":false}` |
| `POST /api/groups/action` | O A R T | Act on every member of a group. Body: `{"group":"reseller-a","action":"disable"}` |

### Interfaces (tunnels)

| Endpoint | Who | What it does |
|---|---|---|
| `GET /api/interfaces` | O A R T | List the tunnels on this server. |
| `POST /api/interfaces` | O | Create a tunnel. Keys and certificates are generated here. Body: `{"name":"wg0","protocol":"wireguard","listenPort":51820,"subnet":"10.66.0.0/16","endpointHost":"vpn.example.com","natInterface":"eth0"}` For a [proxy inbound](/panel/proxies), `protocol` is `xray-native`, `hysteria2`, `tuic`, `anytls`, `shadowtls` or `masque`, with its settings in `xrayNative`, `hysteria2`, `tuic`, `anytls`, `shadowtls` or `masque`; `dataLimitBytes`, `resetCycle`, `expiresAtMs` and `preserveClientTraffic` set its allowance. |
| `GET /api/interfaces/awg-draw` | O T | Draw an AmneziaWG obfuscation profile for a tunnel on a server, unlike its other tunnels. Query: nodeId (0 = this server), mtu (0 = the one that fits the server), level (modern or classic), except (the tunnel it is for, when it exists). Sized for the server's way out: the answer carries linkMtu, what that link carries, and mtu, the tunnel MTU that fits it; neither is part of the profile. Nothing is stored: the form shows it, and it is sent back with the tunnel. |
| `PATCH /api/interfaces/{id}` | O | Change a tunnel. transport is OpenVPN only and moves every customer on it, who then need their configuration again. Body: `{"dns":"1.1.1.1","mtu":1420,"transport":"tcp"}` |
| `GET /api/interfaces/{id}/profile` | O T | The one OpenVPN file for this tunnel, the same for every customer on it. OpenVPN only. Hand it out once; sell access by creating credentials. A WireGuard profile is per device and comes from /api/devices/{id}/profile. |
| `POST /api/interfaces/{id}/restart` | O | Reopen a tunnel's driver without restarting the panel. For a tunnel that failed to come up — a taken port, a missing tool. Restarting the panel instead would disconnect every customer on every other interface to fix one. |
| `DELETE /api/interfaces/{id}` | O | Delete a tunnel and everything on it. |
| `POST /api/interfaces/{id}/reset-usage` | O T | Set the usage of everyone on this tunnel back to zero. The customers are untouched otherwise. A customer on several tunnels has one total, so this clears all of it for them. |
| `POST /api/interfaces/{id}/clear` | O T | Take every customer off this tunnel. What has to happen before a tunnel can be removed. Anyone who would be left with no server at all is refused and named. |
| `POST /api/interfaces/{id}/remove` | O T | Remove a tunnel with its customers in one step. Customers with another server keep it and only lose this one. Those on this tunnel and no other are moved to moveTo (alone "move") or removed (alone "delete"); nobody is left without a server. dryRun says who is affected and changes nothing. Body: `{"alone":"move","moveTo":2,"dryRun":true}` |
| `POST /api/interfaces/{id}/clone` | O T | Make another tunnel with the same settings. Its own name, port, subnet and keys. Customers are not copied, and an AmneziaWG copy gets a fresh obfuscation profile — sharing one would mean both tunnels blocked by the same rule. Body: `{"name":"wg1","listenPort":51821,"subnet":"10.67.0.0/16"}` |

### Hosts

| Endpoint | Who | What it does |
|---|---|---|
| `GET /api/hosts` | O T | The public addresses customers are handed, by interface. |
| `POST /api/hosts` | O T | Add a public address for an interface. With no hosts configured an interface keeps using its own endpoint, as before. Body: `{"interfaceId":1,"name":"cdn","address":"edge.example.com","port":443,"priority":10}` |
| `PATCH /api/hosts/{id}` | O T | Change a host. Body: `{"name":"cdn","address":"edge.example.com","port":443,"enabled":true}` |
| `DELETE /api/hosts/{id}` | O T | Remove a host. |
| `POST /api/hosts/{id}/check` | O T | Try to reach a host the way a customer would. |
| `GET /api/hosts/groups` | O T | The hosts page: each entry is one name over several addresses and interfaces. |
| `POST /api/hosts/groups` | O T | Add a host: a name, its addresses, and the interfaces it applies to. One row is stored per address per interface. A WireGuard customer on those interfaces is then handed one config per host, named after it; the interface's own address is no longer handed out on its own. Leave the addresses empty for a host that inherits the interface's address and only renames it. Body: `{"remark":"cdn-front","description":"","interfaceIds":[1,2],"hosts":["cdn.example.com","cdn2.example.com:443"],"port":0,"tags":["EU"],"enabled":true,"excludeFormats":[],"shuffle":false}` |
| `PUT /api/hosts/groups/{gid}` | O T | Replace a host with what the form now says. Body: `{"remark":"cdn-front","interfaceIds":[1],"hosts":["cdn.example.com"],"port":0,"enabled":true}` |
| `DELETE /api/hosts/groups/{gid}` | O T | Remove a host and every row behind it. |
| `POST /api/hosts/groups/bulk` | O T | Enable, disable or delete several hosts at once. Body: `{"action":"disable","groupIds":["a1b2","fallback_3"]}` |
| `POST /api/hosts/groups/reorder` | O T | Set the order hosts are handed out in: the whole list, first first. Body: `{"groupIds":["a1b2","c3d4"]}` |
| `GET /api/hosts/tags` | O T | Every tag in use on a host. |
| `POST /api/hosts/bulk` | O T | Enable, disable or delete several addresses at once. Body: `{"action":"disable","ids":[1,2,3]}` |
| `POST /api/hosts/reorder` | O T | Set which address a customer is handed first. The whole order is sent, not a single move: two requests that each nudge one row race into an order neither operator asked for. Body: `{"ids":[3,1,2]}` |

### Outbounds, providers and outbound subscriptions

| Endpoint | Who | What it does |
|---|---|---|
| `GET /api/outbounds` | O T | Every way out of this server, in the order they are tried. |
| `POST /api/outbounds` | O T | Add a way out: another WireGuard server, or a SOCKS or HTTP proxy. The two built-in outbounds, direct and blocked, cannot be created or removed. Body: `{"tag":"frankfurt","kind":"wireguard","address":"de.example.com:51820","privateKey":"…","peerPubKey":"…","hopAddress":"10.9.0.2/32"}` |
| `PATCH /api/outbounds/{id}` | O T | Change an outbound. Renaming it moves every rule that points at it. Blank secrets leave the stored ones alone. Body: `{"tag":"frankfurt","kind":"wireguard","address":"de.example.com:51820","enabled":true}` |
| `DELETE /api/outbounds/{id}` | O T | Remove an outbound. Refused while routing rules still point at it. |
| `POST /api/outbounds/order` | O T | Set the order outbounds are listed in. Body: `{"ids":[1,4,2,3]}` |
| `POST /api/outbounds/{id}/check` | O T | Measure how long one outbound takes to answer. A WireGuard endpoint is UDP; what is measured is whether the host is reachable, not whether the tunnel is up. |
| `POST /api/outbounds/check` | O T | Measure every outbound at once. |
| `POST /api/outbounds/{id}/reset` | O T | Zero one outbound's traffic counters. |
| `POST /api/outbounds/reset` | O T | Zero every outbound's traffic counters. |
| `POST /api/routing/apply` | O T | Push the outbounds and routing rules into the kernel now. The panel does this on its own every few seconds; this is the same job, done at once. |
| `POST /api/outbounds/parse` | O T | Read a share link, a WireGuard .conf, an OpenVPN profile or an Xray outbound JSON into an outbound. Body: `{"text":"vless://..."}` |
| `GET /api/outbounds/{id}/config` | O T | The profile or Xray outbound object an outbound runs from. |
| `POST /api/wgkey` | O T | Make a WireGuard key pair, or derive the public key of a private one. Body: `{"privateKey":""}` |
| `GET /api/outbound-subs` | O T | List the outbound subscriptions. |
| `POST /api/outbound-subs` | O T | Add a subscription and fetch it. Body: `{"remark":"HK nodes","url":"https://example.com/list","tagPrefix":"hk-","intervalMin":10,"enabled":true,"allowPrivate":false,"prepend":false}` |
| `PATCH /api/outbound-subs/{id}` | O T | Change a subscription. Body: `{"remark":"HK nodes","url":"https://example.com/list","tagPrefix":"hk-","intervalMin":10,"enabled":true}` |
| `DELETE /api/outbound-subs/{id}` | O T | Remove a subscription and the outbounds it produced. |
| `POST /api/outbound-subs/order` | O T | Set the order subscriptions are listed in. Body: `{"ids":[2,1]}` |
| `POST /api/outbound-subs/preview` | O T | Fetch a URL and show what it would produce, without saving. Body: `{"url":"https://example.com/list","tagPrefix":"hk-"}` |
| `POST /api/outbound-subs/{id}/refresh` | O T | Fetch one subscription now. |
| `POST /api/outbound-subs/refresh` | O T | Fetch every enabled subscription now. |
| `GET /api/providers/warp` | O T | The WARP device, its record at Cloudflare, and the outbound made from it. |
| `POST /api/providers/warp/register` | O T | Register a new WARP device. |
| `POST /api/providers/warp/license` | O T | Attach a WARP+ licence key to the device. Body: `{"license":"xxxxxxxx-xxxxxxxx-xxxxxxxx"}` |
| `POST /api/providers/warp/change-ip` | O T | Register a fresh key so WARP hands out a new address. |
| `POST /api/providers/warp/outbound` | O T | Make, or renew, the WireGuard hop that leaves through WARP. |
| `DELETE /api/providers/warp` | O T | Forget the WARP device. |
| `GET /api/providers/nord` | O T | The NordVPN account and the outbounds made from it. |
| `POST /api/providers/nord/login` | O T | Fetch the NordLynx key with an access token. Body: `{"token":"..."}` |
| `POST /api/providers/nord/key` | O T | Store a NordLynx private key typed in by hand. Body: `{"privateKey":"..."}` |
| `POST /api/providers/nord/countries` | O T | Countries with WireGuard servers. |
| `POST /api/providers/nord/servers` | O T | One country's WireGuard servers. Body: `{"countryId":81}` |
| `POST /api/providers/nord/outbound` | O T | Make, or renew, the hop to one NordVPN server. Body: `{"hostname":"de1234.nordvpn.com","publicKey":"..."}` |
| `DELETE /api/providers/nord` | O T | Forget the NordVPN account. |
| `GET /api/providers/pia` | O T | The PIA account and the outbounds made from it. |
| `POST /api/providers/pia/login` | O T | Trade a PIA username and password for a token. Body: `{"username":"p1234567","password":"..."}` |
| `POST /api/providers/pia/regions` | O T | PIA's regions and their WireGuard servers. |
| `POST /api/providers/pia/outbound` | O T | Register a key with one PIA server and make, or renew, the hop to it. Body: `{"regionId":"de_frankfurt","hostname":"frankfurt401"}` |
| `DELETE /api/providers/pia` | O T | Forget the PIA account. |

### Routing and balancers

| Endpoint | Who | What it does |
|---|---|---|
| `GET /api/routing` | O T | The whole policy: the switches, the lists, and the rules in evaluation order. |
| `PUT /api/routing` | O T | Save the switch-and-list routing. Addresses accept a CIDR, a bare address, or a named group such as private or bogon. Body: `{"blockBitTorrent":true,"blockIps":["private"],"blockDomains":["ads.example.com"],"directIps":["1.1.1.1"],"defaultOutbound":"direct"}` |
| `POST /api/routing/rules` | O T | Add a rule. Rules are evaluated in order and the first match decides. Criteria: sourceIps, sourcePorts, network, destIps, domains, ports, clients, groups, interfaces. Every one given has to match. Body: `{"name":"stream via de","domains":"netflix.com","network":"tcp","outboundTag":"frankfurt"}` |
| `PATCH /api/routing/rules/{id}` | O T | Change a rule. Body: `{"name":"stream via de","domains":"netflix.com","outboundTag":"frankfurt","enabled":true}` |
| `DELETE /api/routing/rules/{id}` | O T | Remove a rule. |
| `POST /api/routing/rules/order` | O T | Set evaluation order. First match wins, so this changes behaviour. Body: `{"ids":[3,1,2]}` |
| `GET /api/balancers` | O T | List the balancers: tags that spread traffic over several outbounds. |
| `POST /api/balancers` | O T | Add a balancer. Strategy is random (a flow to one member, by hash) or leastPing. Body: `{"tag":"eu","strategy":"random","members":["frankfurt","paris"]}` |
| `PATCH /api/balancers/{id}` | O T | Change a balancer. Renaming it moves every rule that points at it. Body: `{"tag":"eu","strategy":"leastPing","members":["frankfurt","paris"],"enabled":true}` |
| `DELETE /api/balancers/{id}` | O T | Remove a balancer. Refused while routing rules still point at it. |
| `POST /api/balancers/{id}/override` | O T | Pin a balancer to one member, or clear the pin with an empty target. Body: `{"target":"de-1"}` |
| `POST /api/routing/test` | O T | Ask which outbound would carry a connection, and why. Nothing is sent. Body: `{"target":"netflix.com","port":443,"protocol":"tcp"}` |

### The engine and the configuration template

| Endpoint | Who | What it does |
|---|---|---|
| `GET /api/engine` | O T | The engine settings, the defaults, and where the resolver answers. |
| `PUT /api/engine` | O T | Save the engine settings. Most apply at once; the collection interval and log format at the next restart. Body: `{"domainStrategy":"AsIs","outboundTestUrl":"https://www.cloudflare.com/cdn-cgi/trace","dns":{"enabled":true,"servers":[{"address":"1.1.1.1"}]}}` |
| `POST /api/engine/reset` | O T | Put the engine settings back to their defaults. |
| `GET /api/template` | O | The whole configuration as one JSON document: inbounds, outbounds, routing, balancers, DNS. |
| `PUT /api/template` | O | Apply a configuration document. Takes section=complete&#124;inbounds&#124;outbounds&#124;routing. Rows are matched by name or tag: known ones are updated, new ones created. Nothing is deleted. Body: `{"inbounds":[…],"outbounds":[…],"routing":{"basic":{…},"rules":[…]},"balancers":[…],"dns":{…}}` |

### Subscriptions

| Endpoint | Who | What it does |
|---|---|---|
| `GET /api/subscription` | O T | Whether the subscription service is on, and where it answers. |
| `PUT /api/subscription` | O T | Turn the subscription service on and choose its path. The path takes effect on the next request; no restart is needed. Body: `{"enabled":true,"path":"/subscribe/","title":"My VPN","updateHours":12}` |
| `POST /api/subscription/preview` | O T | A one-time link that shows a template on sample figures. The link is good for a minute and for one opening; the page it shows is made up, not a customer's. Body: `{"template":"aurora"}` |
| `GET /api/clients/{id}/subscription` | O A R T | The link for one customer, creating its token if it has none. |
| `POST /api/clients/{id}/subscription/rotate` | O A R T | Issue a new link. Every copy of the old one stops working at once. |
| `GET /api/clients/{id}/subscription/users` | O A R T | Each user's own link in a plan for several, issuing the ones not issued yet. A user's link carries that user's files alone, as a page in a browser and as configurations in an app. The customer's own link still carries every user's. |
| `POST /api/clients/{id}/subscription/users/{user}/rotate` | O A R T | Issue one user a new link. Their old one stops working at once; the customer's and the other users' do not change. |

### Operators (admins and resellers)

| Endpoint | Who | What it does |
|---|---|---|
| `GET /api/admins` | O A | Every operator who can sign in, with their ceiling and how much of it is spent. |
| `POST /api/admins` | O A | Add an operator. A reseller sees only the customers they create, on the servers named here, and is stopped when any of the three ceilings is reached. Their customers are filed under a group of the owner's that the reseller is never shown. Role "admin" is a second pair of hands over every customer, with no ceiling and no reach into the machine. Body: `{"username":"reza","password":"…","role":"reseller","clientLimit":50,"quotaBytes":1099511627776,"expiresAt":"2026-01-01T00:00:00Z","interfaceIds":[1,2]}` |
| `GET /api/admins/{id}` | O A | One operator. |
| `PATCH /api/admins/{id}` | O A | Change an operator: their ceiling, their servers, their password, or switch them off. Switching one off stops every customer they hold, at once, without touching those customers' own switches, so switching them back on restores the service they had rather than reviving plans that were stopped deliberately. A new password ends their open sessions. Body: `{"enabled":false}` |
| `DELETE /api/admins/{id}` | O A | Remove an operator. Add ?clients=keep to take their customers over yourself, or ?clients=delete to remove them too. Refused without one when they still hold any, because both answers are expensive to get wrong. |
| `POST /api/admins/bulk` | O A | Change a selection of resellers at once. action is enable, disable, resetUsage, extend (days), setQuota (quotaBytes), setClientLimit (clientLimit), addServers or removeServers (interfaceIds), or delete (mode: keep or delete). Every reseller goes through the same rules as when changed alone; the answer counts the changed and names each failure. Body: `{"action":"extend","ids":[2,3],"days":30}` |
| `POST /api/admins/{id}/reset-usage` | O A | Start a reseller's allowance again, for the next month they have paid for. |
| `POST /api/admins/{id}/move` | O | Move a reseller, with all their customers, under another admin. The owner's alone. to is an admin's id, or 0 for directly under the owner. The customers, their links and their servers stay as they are. The users the reseller was given are taken from the new admin, who must have them free, and go back to the old one (only the unspent ones when consumable). A paused admin is refused. carryUsage counts the reseller's past traffic to the new admin too. dryRun says what would happen. Body: `{"to":4,"carryUsage":false,"dryRun":true}` |

### Nodes and machine tokens

| Endpoint | Who | What it does |
|---|---|---|
| `POST /api/node/sync` | O T | Take the desired state for one tunnel and make this panel match it. The whole state every time, never a command, so a node that was unreachable catches up on its next successful call and a sync that arrives twice does nothing the second time. Carries no allowance, expiry or customer name: enabled is the only enforcement a node needs. Body: `{"interface":{"originId":1,"name":"wg0","protocol":"wireguard","listenPort":51820,"subnet":"10.66.0.0/16","endpointHost":"de.example.com"},"clients":[{"originId":7,"enabled":true,"accounts":[…]}]}` |
| `POST /api/node/usage` | O T | Report what each customer spent here, and reset the counters. A read that resets, in one transaction. The panel asking adds these to a total spanning every node, so a figure returned twice would bill a customer for traffic they never sent. |
| `POST /api/node/sessions` | O T | Report which managed credentials are live here right now. A few bytes per live session, asked every few seconds, so the panel can hold a customer to their connections at once across every server. Each entry names the account by its id on the panel, how many devices it is carrying, and how long it has been live. |
| `POST /api/node/hold` | O T | Hold devices off until a time, on the panel's decision. The panel that owns a customer has counted more connections than their plan allows and named the newest. Its session here is ended and its peer kept off until then. Body: `{"holds":[{"originId":12,"until":"2026-01-01T12:00:00Z"}]}` |
| `POST /api/node/handover` | O T | This panel's own tunnels and customers, in full, for the managing panel to bring in. Keys, passwords and plans included: the managing panel makes the same records, so nothing a customer holds changes. Only tunnels this panel made itself; none it was handed. |
| `POST /api/node/handover/claim` | O T | Mark the tunnels, customers and files the managing panel took over as managed, under its ids. All of it or none: a tunnel goes with every customer on it, since the next sync removes whoever it does not carry. The counters handed over are taken off this panel's, so they are not charged twice. Body: `{"tunnels":[{"localId":3,"originId":41}],"clients":[{"localId":9,"originId":120,"used":1048576}],"accounts":[{"localId":15,"originId":388}]}` |
| `GET /api/nodes` | O T | Every server this panel watches, with what the last probe found. |
| `POST /api/nodes` | O | Register another W-UI panel as a node. The token is issued on that panel, under Settings. It is probed immediately. Body: `{"name":"frankfurt","address":"https://vpn2.example.com:2096","token":"wui_…"}` |
| `PATCH /api/nodes/{id}` | O | Change a node. An empty token leaves the stored one alone. Body: `{"name":"frankfurt","address":"https://…","enabled":true}` |
| `POST /api/nodes/{id}/remove` | O | Remove a server with its tunnels and customers in one step. The rules of removing a tunnel, over all of its tunnels: customers on none outside this server are moved to moveTo, on another server, or removed. A W-UI node is then told to take down what this panel gave it. dryRun says who is affected and changes nothing. Body: `{"alone":"move","moveTo":2,"dryRun":true}` |
| `DELETE /api/nodes/{id}` | O | Remove a node. Refused while it still carries interfaces. |
| `GET /api/nodes/{id}/inbound-kinds` | O T | The kinds of inbound a 3x-ui or Pasarguard node can be given, for its version, and which take customers. |
| `GET /api/nodes/{id}/users` | O | The users a W-UI, 3x-ui or Pasarguard node has of its own, as customers that can be brought in; those already brought in are marked. |
| `POST /api/nodes/{id}/users/import` | O | Bring a W-UI, 3x-ui or Pasarguard node's own users in as customers, keeping their credentials and links. No keys brings in every user not yet brought in. Each user's allowance, usage and expiry come with it and are this panel's from then; its own limits there are cleared. From a W-UI node a tunnel comes with every customer on it, made here as it is there, and the node hands it over; every customer brought in is in the answer. Body: `{"keys":["alice","bob"]}` |
| `POST /api/xray/keys` | O T | Draw a key for an inbound's form: reality, wireguard, shadowsocks (with method), uuid, mtproto (with domain). Body: `{"kind":"reality"}` |
| `POST /api/nodes/{id}/probe` | O T | Ask one node right now instead of waiting for the schedule. |
| `GET /api/tokens` | O | Access tokens issued for machine use. |
| `POST /api/tokens` | O | Issue a token another panel can use against this one. The secret is returned once and stored only as a hash. Body: `{"name":"frankfurt panel"}` |
| `DELETE /api/tokens/{id}` | O | Revoke a token. |
| `PATCH /api/tokens/{id}` | O | Pause or resume a token without reissuing it. Body: `{"enabled":false}` |
| `POST /api/nodes/{id}/update` | O T | Ask a node to update its own panel. No binary travels from here: the node fetches the release itself and checks the signature, so taking this panel does not mean running code of your choosing on every node. |
| `GET /api/nodes/mtls/authority` | O T | This panel's node authority, to paste into a node. The public half only; the key stays here, which is why a certificate is worth more than a token. Minted the first time it is asked for. |
| `POST /api/nodes/mtls/trust` | O | Require the panel managing this one to present a client certificate. Paste the authority from the managing panel. An empty value turns the requirement off and leaves the token as the only check. Body: `{"caCert":"-----BEGIN CERTIFICATE----- …"}` |
| `POST /api/nodes/fetch-pin` | O T | Read the certificate fingerprint an address is presenting. Nothing is verified while reading it, so it records whoever answers right now. Do it from a network you trust, and check the fingerprint against the node itself if you can. Body: `{"address":"https://vpn2.example.com:2096"}` |

### The server

| Endpoint | Who | What it does |
|---|---|---|
| `GET /api/security/warnings` | O T | What an attacker would notice about this installation. Read-only. Nothing here changes anything; each warning says where to fix it. |
| `GET /api/overview` | O A R T | Host telemetry. |
| `GET /api/overview/full` | O T | Telemetry, panel state and inventory in one call. One request so the page cannot show three readings from three moments. |
| `GET /api/health` | anyone | Whether the panel is doing its job: 200 with {"ok":true}, or 503. For an uptime checker. Under the panel's own path, and a stranger is told only ok or not; someone signed in is also told why. |
| `GET /api/metrics` | O T | Tunnels, the loop, usage writes, nodes and backups, in Prometheus's text format. |
| `GET /api/system` | O T | Versions, configuration and whether limits are being enforced. |
| `GET /api/configs` | O T | The programs this panel is asking the kernel to run, as text. Read-only. The reconciler rewrites these from the database every tick. |
| `GET /api/logs` | O T | Recent log lines. Takes limit and level. |
| `GET /api/operator/servers` | O A R T | The servers you sell on: each one's name, protocol and whether it is up, with how many of your customers are on it and online. For a reseller or an admin: only the tunnels the owner gave you, and only your own customers counted. status is up, off (switched off by the owner) or down (on, but not running). |
| `GET /api/operator/sharing` | O A T | Your own customers' devices seen from several places at once, by network. For an admin or a reseller the owner granted the sharing page. Addresses are given as their network (a /24, or a /48 for IPv6) with how many were in it, never in full. |
| `GET /api/operator/sharing/history` | O A T | The sharing record of your own customers, deleted ones included, newest first. Takes limit. As /api/operator/sharing: by network, never the address in full. |
| `GET /api/operator/activity` | O A T | What admins and resellers changed: an admin's own and their resellers', a reseller's own, every operator's for the owner. Takes limit. For an operator the owner granted the activity page. The action as routed and how it ended, never what was sent or answered. Kept 90 days. The owner's own changes are in the panel's log. |
| `GET /api/problems` | O A R T | What is going wrong now, each with a fixed code: the loop, the firewall table, usage not written, a held device not disconnected, nodes unreachable or not counted, tunnels down. Codes: loop.failed, enforce.failed, usage.notWritten, limit.disconnectFailed, node.unreachable, node.limitPartial, tunnel.down. The owner is told what failed (detail); an admin or a reseller only what is about their own customers and the servers they sell on, without the detail. |
| `GET /api/operator/ledger` | O A R T | Your capacity ledger, newest first: every movement of users or tokens, made, extended, ended, charged, handed down, with who did it and for which customer or token. An admin sees their own account's and their resellers', a reseller their own, the owner every account's. Takes kind (users or tokens), limit (at most 500) and before (an entry id, to page back). The sum of an account's lines is its balance. |
| `GET /api/sharing` | O T | Credentials seen from several places at once. Evidence, not proof. Nothing is disconnected automatically. |
| `GET /api/sharing/history` | O T | Every time a device was seen in several places at once, or held off for going over its plan. Kept after the live report moves on and after the customer is deleted. Takes limit. The time before this release is read back from the server's log once. |
| `POST /api/sharing/history/import` | O | Read the server's log back into the sharing record again. For a server whose log could not be read the first time. Nothing is added twice. |
| `GET /api/system/history` | O T | This server's readings over time, at decreasing resolution. Takes range: 5m, 1h, 6h, 24h, 48h or 7d. Kept across restarts, exactly for the last hour and averaged beyond it. |
| `POST /api/tunnels/restart` | O T | Reopen every tunnel on this server. Touches no records: allowances, dates and standing are unchanged, and a customer allowed on before is allowed on after. |
| `POST /api/tunnels/stop` | O T | Switch every tunnel on this server off. Nobody can connect until they are turned back on, and they stay off across a restart. This is a decision about service, not a fault. |
| `POST /api/tunnels/start` | O T | Switch every tunnel that is off back on. |
| `GET /api/system/update` | O T | What release is available, and whether this build can install one. A build with no release-signing key cannot install anything, and says so here rather than when the button is pressed. |
| `POST /api/system/update` | O T | Fetch the newest release, check its signature, install it and restart. Answers 202 at once and installs in the background; follow it at /api/system/update/progress. The panel downloads the release itself and verifies it against a key built into this binary. Nothing unsigned is ever written to disk. |
| `GET /api/system/update/progress` | O T | How far an update has got, and the version running. stage is downloading, verifying, installing, restarting or failed; empty when nothing has been installed since the panel started. A different current is the panel back on the new build. |

### Settings and backups

| Endpoint | Who | What it does |
|---|---|---|
| `GET /api/settings` | O A R T | Panel settings and the shipped defaults. The bot token comes back as a placeholder and is never returned in full. |
| `PUT /api/settings` | O | Save panel settings. Sending the token placeholder back leaves the stored token alone. Body: `{"sessionMaxAge":720,"defaultLocale":"en","defaultDeviceLimit":1,"defaultResetCycle":"none"}` |
| `POST /api/panel/restart` | O | Restart the panel so saved listen, path and certificate settings apply. The process exits and the service manager starts it again; expect a few seconds away. |
| `POST /api/settings/notify/test` | O T | Send one test notification and report what happened. |
| `POST /api/settings/bale/test` | O T | Send one test message from the Bale bot and report what happened. Uses the saved settings, so save before testing. |
| `POST /api/settings/mail/test` | O T | Send one test email and report what happened. Uses the saved settings, so save before testing. A wrong password is reported here rather than the night the server has a problem. |
| `GET /api/backups` | O | Backups on disk, newest first. |
| `POST /api/backups` | O | Take a backup now. |
| `GET /api/backups/{name}` | O | Download an archive. It holds every key and credential. Treat it like a password file. |
| `DELETE /api/backups/{name}` | O | Delete an archive. |
| `GET /api/backups/password` | O | Whether archives are sealed with a backup password. |
| `PUT /api/backups/password` | O | Seal every archive from now on with a password, or stop with an empty one. Kept on the server, never in the database or a backup. An archive sealed with it restores only where the same password is set: write it down. Body: `{"password":"at least ten characters"}` |
| `POST /api/backups/upload` | O | Upload an archive taken on another server. Sent as multipart/form-data with the archive in a field named "archive", not as JSON. Checked before it is kept, and not restored until you ask. |
| `POST /api/backups/{name}/restore` | O | Replace everything with the contents of an archive. The current state is saved first, so this can be undone. The panel restarts itself; under systemd it comes straight back. |


## Subscription links (outside `/api/`) {#subscription-links-outside-api}

The subscription service answers `GET` and `HEAD` on its own path (**Subscriptions** settings, default `/subscribe/`), followed by the customer's or one user's token, outside the panel's base path and, when set, on a port and domain of its own. It needs no sign-in: the token is the secret. With a listen domain set, any other host name is answered `404`.

| Query | Answer |
|---|---|
| (none, in a browser) | The customer's page: usage, expiry, and every configuration with QR codes. |
| (none, from a proxy app) | `links`, chosen from the app's `User-Agent`. |
| `?format=conf` | The configuration file. |
| `?format=base64` | The share links, base64-encoded, one per line. |
| `?format=links` | The share links as plain text. |
| `?format=zip` | Every file, zipped. |
| `?format=wui` | The JSON profile W-UI's own app reads (see [Stealth transports](/reference/stealth)). |

Any other value is `400 unknown format; it is conf, base64, links, zip or wui`. A subscription made only of files has no links: without a format it answers `404 this subscription has several files and no links; open this link in a browser, or add ?format=zip`. The one `POST` is `?view=reveal`, sent by the page's own copy button; no other method is answered.

## Problem codes

`GET /api/problems` lists what is going wrong right now, each with a fixed `code`. The owner also gets `detail`; an admin or reseller sees only problems about their own customers and servers, without detail.

| Code | What is wrong |
|---|---|
| `loop.failed` | The enforcement loop's last pass failed. |
| `enforce.failed` | The firewall table could not be written. |
| `usage.notWritten` | Usage could not be written to the database. |
| `limit.disconnectFailed` | A device held off for too many connections could not be disconnected. |
| `node.unreachable` | A node did not answer. |
| `node.limitPartial` | A node's sessions could not be counted, so connection limits were counted without it. |
| `tunnel.down` | A tunnel that is switched on is not running. |

## Health and metrics

- `GET /api/health` needs no sign-in, for an uptime checker: `200 {"ok":true}`, or `503`. Someone signed in is also told why it is not ok. It is under the base path, so the checker needs the secret path.
- `GET /api/metrics` (owner or owner token) is Prometheus text: each tunnel up or down, the loop's last run, usage writes failing, nodes reachable, and the backups kept.

## Related pages

- [Errors](/reference/errors): every message an endpoint can return.
- [Configuration](/reference/configuration): the settings `PUT /api/settings` changes and the environment beneath them.
- [The `wui` binary](/reference/wui): `wui token issue` and the other commands.
