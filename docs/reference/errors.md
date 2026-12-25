---
description: "Every message the panel, the installer, the update script and the w-ui menu can show, what each one means, and what to do about it."
---

# Errors

Every error W-UI shows is a sentence that names what is wrong. This page lists them all, by where you meet them, with what each means and what to do. Messages are quoted exactly; `…` stands for a value that changes (a name, a number, a path).

## Where errors appear

| Where | How |
|---|---|
| **The panel** | A red toast, or, for a field you typed, the message under that input. |
| **The API** | JSON: `{"error": "…", "code": "…"}`; for one input, `"field": "name"` too. Status `400` bad input, `401` not signed in, `403` refused, `404` not there, `413` too large, `429` locked out, `503` the database was busy (try again), `500` the panel's own fault (details are in the log, never in the answer). |
| **The panel's log** | `journalctl -u wui`. `level=ERROR` is something that failed; `level=WARN` is something worth knowing; both carry `error=` with the underlying cause. |
| **The installer** | `error: …` in red, and the install stops. Everything before it was done; nothing after it. |
| **`update.sh`** | The same; a failed update leaves the old panel running. |
| **The `w-ui` menu** | `[ERR] …` in red. |

### Error codes

The `code` beside a refusal is fixed: a script can tell the cases apart by it, while the sentence may change.

| Code | Meaning |
|---|---|
| `invalid` | The input is wrong; the sentence (and `field`, when there is one) says which. |
| `notFound` | The thing named is not there, or is not one the caller may see. |
| `capacity.insufficient` | Not enough users left for this change. |
| `tokens.none` / `tokens.insufficient` | No API tokens, or none left to issue. |
| `tokens.resellerCannotIssue` | A reseller's tokens are issued by their admin. |
| `operator.paused` | The operator, or one above them, is paused. |
| `client.deviceLimit` | The device limit is out of range. |
| `interface.addressesExhausted` | The tunnel has no address left. |
| `database.busy` | Another change held the database; nothing was changed. Try again in a few seconds. |
| `internal` | The panel's own fault, logged under the reference the sentence gives. |

An error that says **internal error** is a bug or a broken server, not bad input: read `journalctl -u wui -n 50` for the line that starts with `request failed`, and report it with that line.

### Problem codes

Some faults are not the answer to a request but a state of the server. **Overview** shows them, and `GET /api/problems` lists them, each with a fixed code:

| Code | Meaning | What to do |
|---|---|---|
| `loop.failed` | The enforcement loop's last pass failed. | `journalctl -u wui -n 50`; see [The enforcement engine](#the-enforcement-engine). |
| `enforce.failed` | The firewall table could not be written. | Check that `nft` works and the kernel modules are loaded. |
| `usage.notWritten` | Usage could not be written to the database. | Disk space; on PostgreSQL, that the server is up. |
| `limit.disconnectFailed` | A device held off for too many connections could not be disconnected. | The detail says which tunnel; restart it. |
| `node.unreachable` | A node did not answer. | Check the node is up and reachable from this server. |
| `node.limitPartial` | A node's sessions could not be counted, so connection limits were counted without it. | As above; it clears when the node answers. |
| `tunnel.down` | A tunnel that is switched on is not running. | **Restart** the tunnel; its error says why it stopped. |

## Signing in and sessions

| Message | Meaning | What to do |
|---|---|---|
| `incorrect username or password` | One of them is wrong. The same answer for both, on purpose, so a name cannot be guessed on its own. | Check both. Reset with `w-ui` → 7, or `wui admin reset --username NAME`. |
| `that code is not right` / `that code is not right. Check your phone's clock is correct and try the next one.` | The two-factor code did not match. Codes are 30 seconds wide; a phone whose clock drifts produces codes the server rejects. | Wait for the next code. Set the phone's clock to automatic. Lost the authenticator: `w-ui` → 7 and answer **y** to disabling two-factor. |
| `that password or code is not right` | Turning two-factor on or off needs your current password (and code, when on). | Retype it. |
| `too many attempts from this address; try again in … ` (429) | Sign-in is throttled per address and per account after repeated failures. | Wait the time shown. If it was not you, `w-ui` → 22 shows who is knocking. |
| `your session has ended; sign in again` | No token was sent, or the token's cookie is missing; a token copied out of one browser into another does not work on its own. | Sign in again in this browser. |
| `this needs a signed-in administrator, not an API token` (403) | An API token, a machine's, tried something only an administrator may do: the administrator's own account or two-factor, issuing tokens, backups, registering nodes, the panel's settings, a restart. | Do it signed in to the panel. A token is for automation and for another panel using this one as a node. |
| `too many requests` (429, subscription link) | This address asked for many subscription links that do not exist: a scan. Real links are still served; only the guessing is slowed. | Wait the time in `Retry-After`. |
| `session expired, sign in again` | The token is past its life (Settings → General → Session Duration) or is not one this panel issued. | Sign in again. |
| `you were signed out everywhere; sign in again` | The password was changed or **Sign out everywhere** was used since this token was issued. | Sign in again. |
| `that access token is not valid` | A `wui_…` API token that was revoked or never existed. | Issue one on the API page, or `wui token issue --name NAME`. |
| `not signed in` | `/api/auth/me` was called without a session. | Sign in. |
| `the current password is incorrect` (403) | Changing the password needs the old one. | Retype it; forgotten: `w-ui` → 7. |
| `the new password must be at least 8 characters` | The new password is too short. | Choose a longer one. |
| `a username of at least 3 characters` / `that username is too long` / `a username uses letters, digits, and - _ . only` / `"…" is taken` | The same rules as a new operator, case-insensitively. | Another name. |
| `give a new username, a new password, or both` | The change form was submitted empty. | Fill in what should change. |

## Requests the panel cannot read

| Message | Meaning | What to do |
|---|---|---|
| `the request body could not be read as JSON` | The body is not valid JSON. | From a script: check quoting; send `Content-Type: application/json`. From the panel: reload the page; it is a version mismatch. |
| `the request had no body` | A POST/PUT arrived with nothing. | Send the document. |
| `that request is too large` (413) | Bodies are capped at 1 MB; uploads (backups, profiles) have their own, larger caps. | For a backup, use the upload endpoint; for anything else, the request is wrong. |
| `this request carried a field this server does not know: …. The panel and its interface are probably different versions` | The JSON has a key the server has no use for. | Reload the panel after an update; from a script, drop the field. |
| `unsupported language "…"; available: …` | `/api/i18n/xx` for a locale that is not shipped. | Use `en`, `fa`, `ru`, `tr` or `zh`. |
| `that is not a range this panel keeps. Ask for 5m, 1h, 6h, 24h, 48h or 7d` | History was asked for a window the store does not have. | Use one of those. |
| `action must be enable, disable or delete` | A bulk action with an unknown verb. | One of the three. |
| `no file was sent` / `that file could not be read: it did not arrive whole, or was not sent as a file` | An upload with no file part, or one cut off on the way. | Attach the file and send it again. |
| `that file is larger than %d MB, the largest backup this panel accepts` (413) | An upload past the largest archive a panel reads. | A file that large is not a W-UI backup; check it is the right file. |
| `this panel runs without permission to replace its own binary, and the update helper is not installed on this server. …` (412) | The panel runs unprivileged and this server has no `wui-update.path` yet: every server installed before 2.3.2. | Run the command the message gives, once, as root: `bash <(curl -fsSL https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/update.sh)`. |
| `this build carries no release-signing key, so it will not install an update` / `the downloaded panel is not signed by this project` / `that release has no signature beside its build` / `that release has no build for …` / `could not reach the release list: …` / `this project has published no releases yet` / `the release list answered …` / `already on the newest release` | Updating from the panel. Nothing was changed. | Try again later, or update with `update.sh`. |
| `the update helper did not answer. Check it on the server: systemctl status wui-update.path wui-update.service` / `could not ask the helper: …` / `the new panel did not start: …` | The helper failed; the old panel keeps running. | Run the command shown. |
| `the update helper did not answer. Check it on the server: …` | The release was left for the helper and nothing answered within two minutes. | `systemctl status wui-update.path wui-update.service`; `journalctl -u wui-update -n 30`. |
| `… is not newer than the installed …; nothing was installed` | The helper refuses a step back, even a signed one. | Nothing to do; the panel keeps its version. |
| `an update is already being installed` (409) | *Install* was pressed while an install is under way, in another tab, or before a reload. | Wait: the dialog shows the one in progress, and the page reloads when it is done. |
| `the download stopped at … of … bytes` | The connection to GitHub closed before the release arrived whole. Nothing was installed. | Press *Try again*; on a server whose route to GitHub is unreliable, try at a quieter hour. |
| `the panel's database was busy writing another change and did not free up in time, so nothing was changed. Try again in a few seconds` | Another large change held the database (503, code `database.busy`). | Wait a few seconds and repeat it. |

## Customers (clients)

| Message | Meaning | What to do |
|---|---|---|
| `name is required` | The name is empty. | Give the customer a name. |
| `at most … characters` / `no line breaks or control characters` | A customer or device name, or a note, is longer than its column (name 128, device 64, note 512) or carries a line break. | Shorten it; keep it on one line. |
| `choose at least one server for this customer` | No interface was ticked. | Tick the tunnel(s) the customer may use. |
| `Not found: …` | An interface id that does not exist, usually a stale page after a deletion. | Reload; pick an existing tunnel. |
| `one of those interfaces does not exist` / `choose at least one interface` | The same, on bulk creation. | Tick at least one interface; reload if one was deleted. |
| `device limit must be between 0 and 50` | **Users**: connections at once; 0 is unlimited. | A number in that range. |
| `… devices requested; at most … per customer` | Device files are capped at 64. | Fewer devices for this customer. |
| `expiry is in the past` | The expiry date has already passed. | Pick a future date, or leave it empty for no expiry. |
| `unknown reset cycle "…"` | The traffic reset cycle is not one the panel knows. | `none`, `daily`, `weekly` or `monthly`. |
| `the duration cannot be negative` | Start-on-first-use days below zero. | Zero or more. |
| `this customer already has a device called "…"` | Device names are unique per customer. | Another name. |
| `there is no group called "…"` | A rule or a bulk action named a group that does not exist. | Create the group first, or fix the name. |
| `a group called "…" already exists` / `a group needs a name` / `that name is too long` | A group name is taken, empty or too long. | Choose another name; at most 64 characters. |
| `a tag prefix can only contain letters, digits, - and _` / `a tag cannot contain a comma or a space` | A bulk creation prefix or a tag has a character that is not allowed. | Use letters, digits, `-` and `_`. |
| `a username and password only apply when the customer is on an OpenVPN or L2TP tunnel` | Credentials were typed for a customer with no OpenVPN or L2TP tunnel ticked. | Tick an OpenVPN or L2TP tunnel, or leave the fields empty. |
| `an OpenVPN username is 3 to 48 characters` / `an OpenVPN username can only contain letters, digits, - _ . and @ (found "…")` | The username breaks the rules. | Something like `roya` or `roya.k`. |
| `two users were given the same username "…"; each logs in as themselves` | Two rows on the Credentials tab carry one username. | A different one per user. |
| `the username "…" is already used on …` | Usernames are unique per OpenVPN tunnel. | Another name. |
| `an OpenVPN password is 6 to 64 characters` / `an OpenVPN password cannot contain spaces` | The password breaks the rules. |  |
| `a subscription id is 8 to 64 characters` / `a subscription id can only contain letters, digits, - and _ (found "…")` | The subscription id typed on the Credentials tab. | Something like `roya-2024-link`, or leave it empty to have one drawn. |
| `that subscription id cannot be used; choose another, or leave it empty for one to be drawn` | Each link is unique across the whole panel; whose it is is not said. | Another id, or none. |
| `too many subscription ids refused; wait a while, or leave it empty for one to be drawn` | Five taken ids in an hour from one reseller: a way of asking which links exist. | Leave it empty. |
| `device limit reached` (400) | The customer already holds 64 device files, the most one can. | Remove a device. |
| `address pool exhausted` (400) | The tunnel's subnet has no free address. | A larger subnet on the interface, or another interface. |
| `no interfaces configured; create one before adding customers` (log) | A customer was created before any tunnel. | Create an interface first. |
| `every address on … is in use. Give it a wider subnet, or remove devices that are no longer needed` | No address is left for a new device. | What it says. |
| `this customer already has … devices (…), which is the most one can hold` | The device limit of one customer. | Remove a device. |
| `customers cannot be added to a … inbound (…) of a 3x-ui panel` / `the inbound … was removed on its 3x-ui panel` | That inbound of a node takes no customers. | Choose another tunnel. |
| `no clients selected` / `… clients selected, limit is 1000` / `nothing to change` / `unknown action …` | A bulk action with no selection, too many, or nothing to do. | Select up to 1000 and choose a change. |
| `refusing to bulk delete … clients` | That group of customers cannot be deleted in one step. | Select them and delete. |
| `how many is between 1 and 200` / `a name prefix is required for this naming` / `the prefix and postfix together are at most 48 characters` | Bulk creation. | Correct the field named. |
| `created … of … before failing: …` | Bulk creation stopped part way. The customers already made stay. | Read the cause after the colon; make the rest. |
| `an L2TP password is printable characters with no spaces, quotes, # or backslash` | The password would break the server's secrets file. | Remove those characters. |
| `no customer called …` | The bot or a request named a customer who does not exist. | Check the name. |
| `no devices to configure` / `no configuration could be produced for …: its interfaces are not running` | The customer has no devices, or no tunnel of theirs is running. | Add a device, or start the tunnel. |
| `no key of kind …` | The API was asked to generate a key kind that does not exist. | Use a kind the request offers. |
| `the traffic allowance can be at most 1 PiB` / `the duration can be at most … days` / `that is more than a hundred years` / `that is more than a pebibyte` / `kind is time or traffic` | Adding time or traffic with an impossible value. | A smaller value. |
| `days must not be zero` / `no group named` / `the new name cannot be empty` / `group names are limited to 64 characters` / `that name is not available` / `which group?` | A group action. | Correct the value. |
| `the file contains no clients` / `unknown conflict policy …` | An import. | A file with customers, and a policy the form offers. |
| `one of those files does not belong to this customer` / `this customer has no files to rotate` / `this customer holds no … file to rotate` / `a protocol is …, …, …, …, … or …` | Making new keys for chosen files. | Choose files of this customer. |
| `this customer has no user …` | A request named a user of a plan that does not have it. | Reload the customer. |
| `each sale of yours is held to … days, so a customer needs an end date` / `each sale of yours is held to … days; this gives …` / `each sale of yours is held to … of traffic, so a customer needs a traffic limit` / `each sale of yours is held to … of traffic; this gives …` | The owner or your admin set the longest and largest sale. | Stay inside it, or ask for it to be raised. |
| `no users left` / `new credentials hand this plan on, and cost …; you have … left` | Your users are used up. | Ask for more. |

### Handing customers to another operator

| Message | Meaning | What to do |
|---|---|---|
| `no customers selected` | Nothing was ticked. | Tick customers first. |
| `only the owner and an admin hand customers to another operator` / `an admin hands customers to themselves or their own resellers` / `customers go to an admin or a reseller` | Who may hand customers, and to whom. | Choose an allowed operator. |
| `no operator …` / `… of the customers selected` | The operator or some customers are gone, or not yours. | Reload and select again. |
| `the operator receiving them has no servers to sell; give them one first` | The receiver could not serve them. | Give them a server. |

## Resellers and operators

What a reseller is told, and what the owner is told on the Resellers page.

### A reseller's own account

| Message | Meaning | What to do |
|---|---|---|
| `your account has been switched off` | At sign-in: the owner switched this account off. Every customer on it is off too. | Ask the owner to switch it back on. |
| `your account has been switched off` / `your account's term has ended` / `your data allowance is used up` | On any change: a new customer, an edit, a reset, a new device. The account is paused, so its customers are off and nothing about them can change until it is renewed. Reading them still works. | Ask the owner to switch it back on, extend the date, or start the allowance again. |
| `that server is not one of yours` | The server chosen is not one the owner gave this reseller, or was taken back. Customers already on it keep working and can still be edited or moved off it. | Pick a server from the list offered. |
| `this needs … at once and … of your … are free; remove or let a customer end, or ask for more` | Your users are counted as seats at once, and none are free for this customer, its revival or its extra users. A customer for four users takes four seats. | Delete a customer, let one end, lower a customer's users, or ask for more users. |
| `this needs … and you have … left; ask for more to be added` | Your users are counted as units spent: making a customer, extending one and adding users each spend units, and none come back. | Ask your admin or the owner to add more users. |
| `your customers are counted in users, so each is for a number of users: give 1 or more` | A customer was given any number of users at once, which a user ceiling cannot count. | Give the customer a number of users. |
| `too many subscription ids refused; wait a while, or leave it empty for one to be drawn` | Five subscription ids already in use were chosen within an hour. | Leave the id empty; one is drawn for the customer. |
| `this part of the panel is the owner's` | A page or request that only the owner may use. On a node of v2.0.0 to v2.6.0, also every request from its managing panel, which then shows the node as unreachable. | On such a node: `w-ui update` on the node server, once. |

### The Resellers page

| Message | Meaning | What to do |
|---|---|---|
| `only the panel's owner manages operators` | Only the owner may add, change or remove a reseller. | Sign in as the owner. |
| `a username of at least 3 characters` / `a username uses letters, digits, and - _ . only` / `"…" is taken` | The username breaks the rules, or another operator has it; in any capitalisation. | Choose another; the generate button draws one that fits. |
| `a password of at least 8 characters` | The password is too short. | Use the generate button. |
| `a term of 1 to … days` | *On hold* was given a number of days outside the range. | Enter 1 to 3650, or turn *On hold* off and pick a date. |
| `another reseller's customers are already filed under "…"` | Two resellers under one group could not be told apart on the customer list. | Choose another group name. |
| `"…" is one of this reseller's own groups` | The group would be hidden from the reseller along with the owner's, and their own group would vanish from their page. | Choose another name. |
| `a reseller's customers have to be filed under something` | The group was cleared. | Enter a group name. |
| `one of those servers no longer exists` | A server was deleted while the dialog was open. | Reopen the dialog. |
| `one of those servers is on a machine reserved for another operator` | The node running it is reserved for a different reseller. | Choose a server on another node, or change the node's owner. |
| `the panel has one owner and it cannot be handed over from here` / `the owner's role cannot be changed` / `the owner cannot be switched off` / `the panel's owner cannot be deleted` | The owner is the one account that cannot be demoted, paused or removed. | — |
| `change your own account from the security settings, not from here` / `you cannot delete the account you are signed in with` | The owner's own row is not edited from this page. | Settings → Security. |
| `… has … customers: say whether to keep them under your own account or delete them with the operator` | Removing a reseller who has customers needs a decision about them. | Choose *Keep them, under me* or *Delete them too*. |
| `only the owner grants pages` / `only the owner and admins manage resellers` / `this page is not one of yours` / `could not check your pages` | An operator used a page or action they were not given. | Ask the owner for the page. |
| `you have no API tokens: an admin is given them by the owner, a reseller is issued one by their admin` / `a reseller's API tokens are issued by their admin: ask your admin for one` / `you have no tokens left to issue; ask the owner for more` | Tokens are handed down. | Ask the one above you. |
| `this needs you signed in, not an API token` | The action is only for a signed-in person. | Do it in the panel. |
| `give the token a name of up to 64 characters, so you know what it is for` / `a token lasts up to 365 days, or 0 for no end` / `tokens are given as a number from 0 to …` / `token capacity is an admin's; a reseller's tokens are issued by their admin` | A token form. | Correct the value. |
| `users are given as a number from 0 to …` / `a reseller under an admin with a user ceiling is given a number of users` / `that is … more users than you have free (…)` / `only users the reseller has not used can be taken back: …` | Handing out users. | A number inside what you have. |
| `that server is not one of yours to hand down` / `that is more traffic than you have left to hand down` | An admin gave a reseller more than their own. | Give only what you hold. |
| `only an admin can be let see every customer or every server` / `only the owner lets an admin see past their own customers and servers` / `an admin may create resellers only` / `an admin cannot change a reseller's role` / `only the owner sets how many tokens an admin has` / `… is not a role this panel has` / `… is not a page that can be granted` | A permission only the owner has, or an unknown value. | Ask the owner. |
| `the longest sale is 0 (no rule) to … days` / `the most traffic one sale gives is at most a petabyte` / `your own sales are held to … days, so your reseller's are too: 1 to …` / `your own sales are held to a traffic limit, so your reseller's are too, no larger than yours` / `a new link or password costs you users, so it costs your reseller too` | Sale rules of a reseller cannot be looser than yours. | Set them inside your own. |

### Moving a reseller

The owner moves a reseller, with every customer, under another admin. See [Resellers](/panel/operators). `POST /api/admins/{id}/move` with `dryRun` says what would happen.

| Message | Meaning | What to do |
|---|---|---|
| `only the panel's owner moves a reseller to another admin` | An admin or reseller tried. | Sign in as the owner. |
| `only a reseller is moved under an admin` / `no operator …` | The account moved is not a reseller, or is gone. | Pick a reseller. |
| `the reseller is already there` | The target is where they are now. | Choose another. |
| `that admin no longer exists` / `a reseller goes under an admin, or back to you` | The target is gone, or is not an admin. | Choose an admin, or directly under you. |
| `that admin is paused, and every customer of … would go off with them` | Moving under a paused admin would cut everyone off. | Resume the admin first. |
| `counting the past usage would use up the traffic of … and pause them` | **Count past traffic** would exhaust the admin's allowance. | Leave it off, or raise the allowance. |
| `that admin has a user ceiling and … has none; give the reseller a number of users first` | The admin counts users and the reseller has no number. | Give the reseller users, then move. |
| `that admin has … users free, and … was given …` | Not enough free users on the new admin. | Give the admin more, or lower the reseller's number. |
| `the reseller was moved by someone else just now; try again` | Two moves at once. | Reload and try again. |

### Time and traffic for many at once

| Message | Meaning | What to do |
|---|---|---|
| `select the customers first` | Nothing was selected; nothing is changed without a selection. | Tick customers, or tick the header and *Select all*. |
| `enter an amount of time` / `enter an amount of traffic` | Every field was empty or 0. | Enter months, days or hours, or TB, GB or MB. |
| `… is a number of zero or more; choose add or take back for the direction` | A negative or non-numeric value. | Enter the amount as it is, and choose *Take back* to subtract. |
| `… customers selected; at most … at once` / `more than … customers match; narrow the filter` | A selection larger than one request takes. | Filter to fewer, by group, status or search. |

### Many resellers at once

| Message | Meaning | What to do |
|---|---|---|
| `no resellers selected` / `… resellers selected; at most … at once` | A selection that is empty, or larger than one request takes. | Select again; split a very large selection. |
| `the panel's owner is not changed from a selection` / `your own account cannot be part of a selection; change it from the security settings` | The owner's row is never changed in bulk. | Change it from Settings → Security. |
| `a panel administrator has no ceiling to change` | Extending, setting a ceiling or servers only applies to resellers. | Leave administrators out of the selection. |
| `give the traffic allowance, or 0 for no limit` / `give the customer limit, or 0 for no limit` / `choose at least one server` | The value the action needs was not given. | Fill it in the dialog. |
| `say whether to keep their customers under your own account or delete them too` | Deleting resellers in bulk needs the same decision as deleting one. | Choose *Keep them, under me* or *Delete them too*. |

## Interfaces (tunnels)

| Message | Meaning | What to do |
|---|---|---|
| `the endpoint host can only contain letters, digits, . and - (found "…")` / `the endpoint host is too long` / `an IPv6 endpoint goes in brackets, as in [2001:db8::1]` | What goes on the Endpoint line of every customer's file: a hostname or an address, nothing else. | `vpn.example.com`, `203.0.113.5` or `[2001:db8::1]`. |
| `DNS "…" is not an IP address; give one or more, separated by commas` | The DNS field carries resolver addresses. | `1.1.1.1` or `1.1.1.1, 8.8.8.8`. |
| `a device name is at most 15 characters` / `a device name can only contain letters, digits, . - and _ (found "…")` | The NAT interface is a kernel device name. | `eth0`, `ens3`. |
| `a tunnel needs a name` / `name is required` | The name is empty. | Give the tunnel a name. |
| `a tunnel called "…" already exists on …` / `a tunnel called "…" already exists on this server` | Names are unique per server. | Another name. |
| `a tunnel name is at most 15 characters; "…" is …` / `a tunnel name can only contain letters, digits, - and _ (found "…"); it names a network device, not a host` | The name becomes the kernel device (`wg0`); a domain typed here would fail at bring-up. | Something like `wg0` or `ir443`; the domain goes in **Endpoint**. |
| `… overlaps …, the subnet of tunnel "…"; every tunnel on a server needs its own range` | Two tunnels on one range give the kernel two routes to the same addresses. | A different range, like `10.67.0.0/16`. |
| `… overlaps … on …, a network already on this server — another program's, such as Docker or another VPN, or the server's own; pick a range nothing here uses` | The range is already on one of the machine's own network devices: Docker's bridge, another VPN's interface, the server's own network. A tunnel on it would take that traffic into the tunnel. | A range nothing on the server uses; `ip -brief address` lists what is there. |
| `"…" is too small for the … devices on this tunnel` | The new subnet cannot hold the devices already issued. | A larger range. |
| `unknown protocol "…"` | The API was given a protocol the panel does not serve, or a node does not have. | `wireguard` or `openvpn`. |
| `no driver available for "…" on this server` | The kernel or the binary for that protocol is missing here (`wg`/`awg`/`openvpn`). | Install it: re-run the installer. |
| `listen port … is out of range` | The port is outside the range. | 1–65535. |
| `port … is already in use on this server (…).` `Something else is listening there — another VPN, or another program.` `Choose a different port` | The UDP/TCP port could not be bound. | Another port, or stop what holds it (`ss -lunp`). |
| `the panel is not allowed to bind port … (…). ` | Below 1024 without the capability. | The installer's unit grants `CAP_NET_BIND_SERVICE`; a hand-written unit needs it too. |
| `subnet "…": …` | Not a CIDR, or too small. | Like `10.9.0.0/24`. |
| `endpoint host is required` / `endpoint host is required; it is what clients dial` | The address customers connect to. | The server's public name or address. |
| `"…" needs a port, as in vpn.example.com:51820` / `"…" has no host part` / `"…" is not an address the panel can read` | A malformed endpoint or host. | Write a host name or address; add the port only where the field asks for it. |
| `MTU … is out of range (576-9000)` | The packet size is outside what the tunnel allows. | Enter a number in the range; see [Interfaces](/panel/interfaces#sizing-the-mtu). |
| `AmneziaWG mode applies to WireGuard only` / `unknown mode "…"` | AmneziaWG was asked for another protocol, or the mode is unknown. | Use `standard`, or WireGuard for AmneziaWG. |
| `a tunnel called … already exists on …` | Names are unique on a server. | Another name. |
| `endpoint host is required; it is what clients dial` | **Endpoint** is empty. | A host name or IP. |
| `port … is already in use on this server (…). Something else is listening there — another VPN, or another program. Choose a different port` | Something else holds the port. | Another port, or stop it (`ss -ltnup`). |
| `the panel is not allowed to bind port … (…). Ports below 1024 need CAP_NET_BIND_SERVICE` | A hand-made unit lacks the capability. | Add it, or choose a port above 1024. |
| `… … is already the … port of the tunnel … on this server` / `… … is already the port of the tunnel … on this server` / `… … is held by IPsec, L2TP or PPTP themselves; choose another port, or … for the standard one` | Another tunnel takes it. | Another port. |
| `OpenConnect's DTLS needs UDP … too, or turn DTLS off` / `L2TP needs UDP 1701 and nothing else can hold it` / `PPTP needs TCP 1723 and nothing else can hold it` | The protocol needs that port too. | Free it, or what the message says. |
| `transport must be udp or tcp, not …` / `only OpenVPN and WireGuard have a choice of transport` | The transport field. | `udp` or `tcp`, or leave it out. |
| `advanced WireGuard options apply to WireGuard tunnels only` / `obfuscation settings apply to AmneziaWG tunnels only` / `a pre-shared key applies to L2TP tunnels only` / `L2TP without IPsec applies to L2TP tunnels only` / `these settings apply to OpenConnect tunnels only` / `ways of signing in apply to IKEv2 tunnels only` | A setting of another protocol was sent. | Remove it from the request. |
| `the pre-shared key is … to … printable characters, with no spaces, quotes, # or backslash` | L2TP's key. | Correct it. |
| `an OpenConnect MTU is … to …; … leaves room for DTLS on most links` / `an … MTU is … to …; … leaves room for its headers` / `with S4 = … an MTU of … makes every data packet too big for the link; at most …, or lower S4 first` | The MTU. | A value in the range. |
| `… already has an … tunnel; a server carries one, because the clients use fixed ports` | L2TP, PPTP and IKEv2 are one to a server. | Use the existing one. |
| `… runs …; … needs W-UI 3.0 or later on the node. Update it first` / `… runs …; identifier ranges and I1-I5 need W-UI 3.0 or later on the node. Update it first` | The node is too old. | Update the node. |
| `… is switched off; turn it on before putting a tunnel on it` | The node is off. | Switch it on. |
| `unknown traffic reset cycle …` | The API's reset cycle of a tunnel. | `none`, `hourly`, `daily`, `weekly` or `monthly`. |
| `a command may not contain a null byte` / `the hook is … characters; keep it under 4000` | WireGuard's PostUp or PostDown. | Shorten or clean it. |
| `an L2TP subnet is IPv4 with room for at least two devices` | The subnet is too small. | A /30 or larger. |
| `an inbound of a 3x-ui or Pasarguard node; change it on that panel` / `an inbound of a 3x-ui or Pasarguard node; remove it on that panel` | It belongs to the other panel. | Do it there. |
| `choose the tunnel to move them to` / `there is no tunnel … to move them to` / `the tunnel … is on the server being removed; choose a tunnel on another` / `the tunnel … is an inbound of another panel; choose one of this panel's tunnels` / `customer(s) are on … and no other server: move them to another tunnel, or remove them` | Removing a tunnel or node with customers. | Choose another tunnel, or remove the customers. |
| `no free internal subnet for the inbound` | No address range is left for a proxy inbound. | Remove unused tunnels. |
| `this panel's own server cannot be removed` | The local server is permanent. | — |
| `… belongs to another panel and cannot be copied here` | Cloning a node's inbound. | Make it on that panel. |
| `… needs AmneziaWG, and this kernel has no …` | The obfuscated mode needs the `amneziawg` module or `amneziawg-go`. | Re-run the installer (it installs both); or plain WireGuard. |
| `… already exists and belongs to another WireGuard …` / `… already exists and is not a tunnel this panel …` | A kernel interface of that name exists and is not ours. | Another name, or remove the stray interface (`ip link del`). |
| `… did not come up within …` / `interface did not start` (log) | The driver could not bring the link up. | The log line's `error=`: usually a port, a module or a permission. |
| `… still carries … interface(s); remove the server with its tunnels and customers, which does it in one step` | Deleting a node that still has tunnels. | Use **Remove server** on the node, which moves or removes its customers and its tunnels in one step (`POST /api/nodes/{id}/remove`). |
| `… device(s) still use "…"; remove it with its customers, which moves or removes them in the same step` | Deleting an interface that has customers. | Use **Remove tunnel**, which keeps customers' other servers and moves or removes those on it alone (`POST /api/interfaces/{id}/remove`). |
| `an L2TP subnet is IPv4 with room for at least two devices (a /30 or larger)` | The range is IPv6 or too small. | An IPv4 range of /30 or larger, like `10.77.0.0/16`. |
| `udp … is this tunnel's … port` | The second port chosen for this tunnel is one it already uses. | Choose another port. |
| `… is an inbound of a 3x-ui or Pasarguard node; change it on that panel, and it is read here within a minute` / `… is an inbound of a 3x-ui or Pasarguard node; remove it on that panel` | The inbound belongs to the other panel. | Change or remove it there. |
| `a WireGuard profile is per device, because it carries that device's own key` | The API was asked for one WireGuard file for a whole tunnel. | Ask for the file of a device. |
| `… customer(s) are on … and no other server: move them to a tunnel on another, or remove them` | The server being removed is the only one these customers have. | Choose where they go, or remove them with it. |

### Stealth transports

| Message | Meaning | What to do |
|---|---|---|
| `a WireGuard tunnel's transport is udp, veil, anchor, drift, relay, mold, bare or mirror, not …` | The transport is unknown. | One of those. |
| `plain UDP is on the tunnel's own port and takes no other` / `a port of its own is needed for …, beside the tunnel's` / `port … is the tunnel's own; … needs one beside it` | The transport's port. | Give a second port; none for `udp`. |
| `only a standard WireGuard tunnel takes …; AmneziaWG's packets are its own` / `only a WireGuard tunnel's stealth transport takes a port of its own` | The protocol does not take it. | Use standard WireGuard. |
| `… is not an address or a range` | A proxy list entry. | An IP or CIDR. |

## Proxy protocols

The panel refuses a value with the field it belongs to. See [Proxy protocols](/panel/proxies).

### Any proxy inbound

| Message | Meaning | What to do |
|---|---|---|
| `native xray settings apply to an xray tunnel only` / `Hysteria2 settings apply to a Hysteria2 tunnel only` / `TUIC settings apply to a TUIC tunnel only` / `AnyTLS settings apply to an AnyTLS tunnel only` / `ShadowTLS settings apply to a ShadowTLS tunnel only` / `MASQUE settings apply to a MASQUE tunnel only` | The API sent one protocol's block to another. | Send only its own. |
| `only a native xray inbound carries xray settings` / `only a Hysteria2 inbound carries Hysteria2 settings` / `only a TUIC inbound carries TUIC settings` / `only an AnyTLS inbound carries AnyTLS settings` / `only a ShadowTLS inbound carries ShadowTLS settings` / `only a MASQUE inbound carries MASQUE settings` | The same, on an edit. | Send only its own. |

### Xray inbounds

Messages from the form or API start with `xray:`.

| Message | Meaning | What to do |
|---|---|---|
| `xray: unknown variant …` / `xray: unknown transport …` / `xray: unknown security …` / `xray: unknown flow …` / `xray: unknown fingerprint …` / `xray: unknown alpn …` / `xray: unknown tls version …` / `xray: unknown mkcp header …` / `xray: unknown xhttp mode …` / `xray: unknown routing mode …` | A value the API does not offer. | One the form offers. |
| `xray: reality is for vless or trojan, not …` / `xray: reality cannot wrap the … transport` | Reality needs VLESS or Trojan over TCP, gRPC or XHTTP. | Change the variant or transport, or use TLS. |
| `xray: reality needs a dest to borrow a handshake from` / `xray: reality needs at least one server name` / `xray: reality xver is 0, 1 or 2, not …` | **Reality site** is empty, or the PROXY version is wrong. | Fill in a site. |
| `xray: reality needs its key pair` / `xray: reality post-quantum needs its ml-dsa-65 pair` / `xray: shadowsocks needs its server key` / `xray: VLESS Encryption needs its key pair` / `xray: ECH needs its key pair` | A key the panel draws is missing. | Turn the option off and on again, or recreate the inbound. |
| `xray: VLESS Encryption is for vless, not …` / `xray: ECH is a TLS feature, not for …` / `xray: ECH needs a public (cover) name` | An option does not fit. | Change the variant or security; give the name. |
| `xray: a fallback is for vless or trojan, not …` / `xray: a fallback needs the tcp transport` / `xray: unknown fallback alpn …` / `xray: fallback xver is 0, 1 or 2, not …` | **Fallbacks**. | VLESS or Trojan over TCP. |
| `xray: shadowsocks needs one of its AES 2022 ciphers, not …` / `xray: shadowsocks takes no transport security` / `xray: shadowsocks is served over tcp` / `xray: unknown shadowsocks network …` | Shadowsocks settings. | A 2022 AES cipher, no security, TCP. |
| `xray: a flow is for vless over tls or reality, not …/…` | The flow does not fit. | Leave the flow to the panel. |
| `xray: tls needs a certificate, or the panel's own` | TLS without a certificate. | Paste one or give its paths. |
| `the panel has no certificate in date for "…". Issue one for that name, set the server name to the one it has, or turn the panel's certificate off and give the inbound its own` / `the panel has no certificate in date for a TLS xray inbound; issue one, or give the inbound its own` (log) | **Use the panel's certificate** is on and the panel has none for that name. | Issue one from the `w-ui` menu, correct **Server name (SNI)**, or paste a certificate. |
| `only an inbound on the panel's own server takes the panel's certificate: its key would have to go to the node with it. Give this one a certificate of its own` | The inbound is on a node. | Turn the panel's certificate off and give it its own. |
| `xray: listen address … is not an IP` | **Address**. | An IP, or blank. |
| `xray: unknown share address strategy …` / `xray: a custom share address needs an address` / `xray: a share address is a host only, no scheme, port or path` / `xray: subscription sort order cannot be negative` | **Subscription** fields. | What it says. |
| `xray: raw settings: …` / `xray: raw streamSettings: …` / `xray: raw sniffing: …` / `xray: xhttp extra: …` / `not a JSON object: …` | A raw box is not a JSON object. | Fix the JSON, or empty it. |
| `xray: unknown sockopt tproxy …` / `xray: unknown sockopt tcpcongestion …` / `xray: unknown sockopt domainStrategy …` / `xray: unknown sniffing target …` | Socket or sniffing values. | One the form offers. |
| `xray: unknown allocate strategy …` / `xray: allocate refresh cannot be negative` / `xray: allocate concurrency cannot be negative` | **Port allocation**. | Correct the value. |
| `xray: external proxy …: …` / `a front needs a destination to dial` / `port … is out of range` / `unknown forceTls …` / `unknown fingerprint …` / `unknown alpn …` | A row of **External proxies**; the number names it. | Correct the row. |
| `xray: unknown geo mode …` / `xray: geo source must be an http or https URL` | **Geo data**. | Correct it. |
| `xray: unknown routing domainStrategy …` / `xray: unknown dns queryStrategy …` / `xray: an outbound has no tag` / `xray: outbound tag … is reserved` / `xray: duplicate outbound tag …` / `xray: outbound … has unknown protocol …` / `xray: outbound … settings: …` / `xray: outbound … streamSettings: …` / `xray: routing rule … has no outbound` / `xray: routing rule … names unknown outbound …` / `xray: routing rule … has unknown network …` / `xray: routing rule … names unknown protocol …` | The inbound's own routing. | Correct the rule or outbound named. |

### Hysteria2, TUIC, AnyTLS, ShadowTLS and MASQUE

The message starts with the protocol, as in `hysteria2: …`.

| Message | Meaning | What to do |
|---|---|---|
| `tls: unknown certificate mode …` / `tls: unknown min version …` / `tls: unknown max version …` / `tls: the file mode needs a certificate and a key path` / `tls: the inline mode needs a certificate and a key` | The TLS block. | Fill in both, or choose self-signed. |
| `hysteria2: unknown obfs type …` / `hysteria2: obfs packet size cannot be negative` / `hysteria2: obfs min packet size cannot exceed max` / `hysteria2: obfs packet size is only for the gecko obfuscator` | Obfuscation. | Correct the value. |
| `hysteria2: unknown masquerade type …` / `hysteria2: the proxy masquerade needs a URL` / `hysteria2: the file masquerade needs a directory` | Masquerade. | Fill in what it needs. |
| `hysteria2: unknown bbr profile …` / `hysteria2: bandwidth cannot be negative` / `hysteria2: ignore-client-bandwidth and the up/down caps cannot both be set` | Bandwidth. | Set one or the other. |
| `tuic: unknown congestion control …` / `tuic: unknown udp relay mode …` / `tuic: heartbeat cannot be negative` / `tuic: auth timeout cannot be negative` | TUIC tuning. | Correct the value. |
| `shadowtls: unknown inner shadowsocks method …` / `shadowtls: handshake port out of range` / `shadowtls: unknown wildcard sni mode …` / `shadowtls: a per-SNI handshake needs a server name` / `shadowtls: per-SNI handshake port out of range for …` | ShadowTLS. | Correct the value. |

### Engines and agents

The panel shows these on the tunnel and writes them in its log; the agents' own lines are in `journalctl` for their [units](/panel/proxies#on-the-server).

| Message | Meaning | What to do |
|---|---|---|
| `the xray engine service is not answering` / `the sing-box engine service is not answering` / `the MASQUE engine service is not answering` / `its report is stale` | The agent is not running or has stopped reporting. `yet; it is starting` means wait. | Check the agent's unit and log. |
| `installing xray` / `installing the sing-box engine` / `installing the MASQUE engine` | The first start. | Wait. |
| `xray is not installed; put the xray binary on this server` / `sing-box is not installed; put the sing-box binary on this server` | The program is missing. | Run the installer without `--no-proxy-cores`. |
| `xray refused the config: …` / `sing-box refused the config: …` | The engine will not read this inbound's settings. It is left out and the others are served. | The text after the colon names the setting; a raw override is the usual one. |
| `… port … cannot be taken: …` | Another program holds the inbound's port. Only this inbound is down. | Stop that program (`ss -lntup`) or change the port. It is tried again every minute. |
| `xray did not stay up: …` / `sing-box did not stay up: …` / `xray stopped; starting it again` / `sing-box stopped; starting it again` | The engine ended after it was started. The panel goes back to what worked and tries again after a minute. | `journalctl -u wui-xray -n 50` or `journalctl -u wui-singbox -n 50`. |
| `sing-box refused the config: …` | sing-box rejected the settings; the running one keeps going. | The text names the field; often a certificate path or padding rule. |
| `starting xray: …` / `starting sing-box: …` / `writing the xray config: …` / `writing the sing-box config: …` / `writing the xray unit: …` / `writing the sing-box unit: …` | The agent could not start the engine. | `journalctl` of the engine unit. |
| `preparing geo data: …` / `a geosite/geoip rule is set but … is not in …; place it there or set geo data to automatic` / `fetching …: …` / `the download was empty` / `the file is larger than the …-byte ceiling` | The geo files. | Place them, or check the source. |
| `adding devices: …` / `removing devices: …` / `building the devices to add: …` | xray refused a live change; it is restarted on the next pass. | Look at the xray log if it repeats. |
| `a device cut off is still connected and nothing else ends it; restarting xray` | A customer cut off went on using an open connection the kernel could not end. | Nothing: everybody on xray reconnects in a moment. |
| `could not end the connections of devices cut off` / `this server's kernel cannot end a connection` | A cut-off customer may stay on an open connection until xray is restarted. | Nothing; if the kernel is the cause, a newer one ends them at once. |
| `an xray device was left out: it has no identity` (log) / `an xray device was left out: its identity is not unique` (log) | A damaged device. | Delete and add it again. |
| `could not read the panel's routing for native xray; this inbound keeps its own` (log) | The database was not readable. | Check the panel's database. |
| `reading the panel's state: …` / `the panel's state was refused: …` / `state version …, this build reads …` | The agent and panel do not match. | Restart the agent after an update. |
| `could not read xray's usage` (log) / `could not read sing-box usage` (log) / `could not read MASQUE usage` (log) / `could not write the report` (log) | Counting failed for a pass. | Check the engine and the disk. |
| `reconciling the MASQUE server: …` / `opening the tunnel device: …` / `listening on udp …: …` / `the inbound carries no certificate` / `loading the certificate: …` / `enabling ip forwarding: …` / `has no host address` | A MASQUE inbound did not start. | The UDP port, `/dev/net/tun`, the certificate or the subnet. |
| `a device has no valid overlay address; skipped` (log) / `could not proxy a device` (log) / `could not assign an address` (log) / `could not advertise the route` (log) / `the MASQUE listener stopped` (log) | MASQUE sessions. | `error=` names the cause. |
| `protocol "…"` | The QR or information window of a customer with a sing-box or MASQUE device; a 3.4.4 limit. | Use the customer's subscription page. |

## Hosts and host groups

| Message | Meaning | What to do |
|---|---|---|
| `a host has to belong to an interface` / `there is no interface …` | The host names no tunnel, or one that is gone. | Pick the tunnel. |
| `give the host a name so the list can be read later` / `give the host a name; it is what the config is called` | The host has no name. | Give it one. |
| `a host needs the address customers will dial` / `"…" is not a host name or address` / `"…" is not an address` | The address field is empty or not a host. | A hostname or IP. |
| `… is not a port number` | The port is out of range. | 1–65535, or 0 to inherit the tunnel's. |
| `… already has a host called "…"` | Host names are unique on an interface. | Another name. |
| `the name is longer than 256 characters` / `the description is longer than 64 characters` | A host field is too long. | Shorten it. |
| `"…" is not a format; the formats are …` | Excluding a config format that does not exist. | One of the listed formats. |
| `… should be just a hostname or address; the port goes in its own field` | The address was typed with a port or a scheme. | Put only the name or address there, and the port in **Port**. |

### AmneziaWG values

| Message | Meaning | What to do |
|---|---|---|
| `no line breaks or #` / `text outside a tag; every part is a tag such as <b 0x01ff> or <r 16>` / `a tag is not closed with >` / `an empty or malformed tag` / `<b> takes bytes in hex, as <b 0x01ff>` / `<t> takes nothing` / `is not a tag both AmneziaWG implementations know; use b, r, rc, rd or t` / `an empty packet` / `the packet is … bytes; at most … fits the link` | An I1-I5 packet is written wrong. | Correct the tag, or draw a new profile. |
| `no AmneziaWG profile fits MTU … beside this server's other tunnels` / `a profile is … or …` | Drawing a profile. | A lower MTU. |
| `… is not whole bytes in hex` / `… takes a length, as …` / `the length is 1 to …` / `is not a tag both AmneziaWG implementations know; use b, r, rc, rd or t` | A signature packet (I1 to I5) is written wrongly. | Correct the tag named, as in `<b 0xf6ab>` or `<r 16>`. |

## Outbounds, balancers and routing

| Message | Meaning | What to do |
|---|---|---|
| `an outbound needs a tag; routing rules refer to it by that name` | The outbound has no tag. | Give it one. |
| `a tag can only contain letters, digits, - and _ (found "…")` / `that tag is too long` | The tag breaks the rules. | Letters, digits, `-` and `_`, shorter. |
| `"…" is the name of a built-in outbound` | `direct` and `block` are reserved. | Another tag. |
| `an outbound called "…" already exists` / `an outbound is already called "…"` | Tags are unique. | Another tag. |
| `"…" is not an outbound kind this panel serves` | The kind is not one the panel runs. | A kind the form offers. |
| `an outbound of this kind needs an address to reach` / `"…" is not a URL. It should look like https://vpn2.example.com:2096` | The address is missing or malformed. | Enter the full address, port included. |
| `a WireGuard hop needs the upstream peer's public key` / `that is not a WireGuard key` | Keys are 44-character base64. | Paste the key from the upstream's config. |
| `an OpenVPN outbound needs the client profile (.ovpn)` / `the OpenVPN profile has no remote line` | The OpenVPN profile is missing or has no server. | Paste the whole profile. |
| `a … outbound needs its outbound object; paste the JSON or a share link` | The outbound has no configuration. | Paste it, or a share link. |
| `not a share link, a WireGuard configuration, an OpenVPN profile or an Xray outbound` / `nothing to import` | The import box did not recognise the text. | One of those, whole. |
| `that … link is malformed` / `that vmess link is not base64` / `that vmess link does not carry JSON` / `that ss link has no host and port` / `that is not valid JSON: …` | A share link that does not parse. | Copy it again from where it came from. |
| `"…" links are not something this panel can run` / `protocol "…" is not one this panel can run` | A scheme the panel has no engine for. | Use a protocol the form offers. |
| `an MTU of … is outside the usable range of 576 to 1500` / `a keepalive of … seconds is outside 0 to 65535` / `"…" is not a range; it should look like 0.0.0.0/0` | A WireGuard outbound value is out of range or malformed. | Correct the value named. |
| `"…" does not resolve, so there is nothing to test` / `give a domain or address to test` / `"…" is not a member of …` | The test dialog. | Check the name and the member list. |
| `could not bring up an outbound hop` (log) / `outbound hop process died; restarting` (log) | The hop's process failed. | `error=` names it: a bad key, an unreachable upstream, a missing binary. |
| `a balancer needs a tag; rules refer to it by that name` / `a balancer called "…" already exists` | The balancer has no tag, or it is taken. | Another tag. |
| `a balancer needs at least one outbound to send traffic to` / `there is no outbound called "…"` / `"…" has no device to balance over; a balancer's members are hops` | Members must be hop outbounds that exist. | Add an existing hop outbound as a member. |
| `"…" is not a strategy; use random or leastPing` | The strategy is unknown. | `random` or `leastPing`. |
| `"…" has no device; the fallback has to be a hop` | The fallback is not a hop. | Choose a hop outbound. |
| `balancer "…" still includes "…"; remove it from the balancer first` / `… routing rule(s) still send traffic to "…"; change or remove them first` | Deleting something still referenced. | Remove the references first. |
| `"…" is built in and cannot be removed` | A built-in outbound was to be deleted. | It stays; switch rules elsewhere. |
| `give the rule a comment so the list can be read later` | Rules need a name. | Fill in the comment. |
| `the outbound JSON is not valid: …` / `the JSON says protocol … but the outbound is …` | The pasted outbound. | Correct it. |
| `that wireguard link is malformed` / `the WireGuard file needs PrivateKey, a peer PublicKey and an Endpoint` | A WireGuard import. | Paste the whole file or link. |
| `a WireGuard hop needs the private key this server presents to the upstream peer` / `a WireGuard hop needs the address the upstream issued this server, such as 10.2.0.2/32` / `it should look like 10.2.0.2/32` / `a password was given with no username` | Outbound fields. | Fill them in. |
| `already exists as a built-in outbound and cannot be created again` / `is built in and cannot be switched off; rules would have nowhere to point` | Built-in outbounds stay. | Use another tag. |
| `is not a split-tunnel mode; use …` / `is not a domain name or an address` / `the tunnel cannot be the blocked outbound; pick an exit traffic can leave through` / `is switched off, so the split tunnel would route nothing` / `is switched off; everything not matched by a rule would stop working` / `does not look like a domain name; enter just the name, as in example.com` | Routing page. | Choose an exit that is on and a plain name. |
| `is not one the router matches` / `icmp has no ports to match` / `ends before it starts` / `or one of the named groups (…)` / `country lists are not available on this panel` / `is not a country code` / `no list is published for …` | A routing rule's values. | Correct the value. |
| `the test URL answered …` / `this hop has no routing mark yet` / `nothing to send through a … outbound` / `the trace did not say where the request came from` / `a WireGuard hop can only be probed on Linux` / `probing is not available` | Testing an outbound. | The hop is down or cannot be tested; check the test URL. |
| `the longest interval is a week` / `is a private address; turn on "Allow private address" to use it` / `the URL answered …` / `no outbounds found at this URL` / `expected a JSON array of outbounds` / `still carry routing rules and were kept` | Outbound subscriptions. | Check the URL and interval; remove rules first. |
| `log in to NordVPN first` / `log in to PIA first` / `enter the PIA username and password` / `pick a country` / `PIA did not return a token` / `the PIA token has expired; log in again` / `PIA rejected the token; log in again` / `that server is not in PIA's list` / `the PIA server could not be reached: …` / `the selected server does not advertise a NordLynx public key` / `NordVPN did not return a NordLynx private key` | NordVPN and PIA outbounds. | Log in again, or pick another server. |
| `a WARP+ key is 26 characters` / `no WARP device is registered` / `register a WARP device first` / `WARP answered without a device id and token` | WARP. | Register a device; check the key. |
| `is OpenVPN, which xray cannot carry; its customers on this node leave from the node itself` / `an outbound is left out of native xray routing; xray cannot carry it` (log) / `a routing rule is left out of native xray; its outbound is gone or disabled` (log) | xray cannot use that outbound or rule. | Use another outbound kind. |
| `the kernel does not support policy routing here (…)` / `packet marking and policy routing are Linux-only, and this panel is running on …` / `customers cannot reach anything outside the tunnel until this is applied: …` (log) | The kernel cannot route by rule. | A stock Linux kernel; `error=` names it. |
| `the rule matches nothing as written; fill in at least one criterion` | Every match field is empty. | At least one of source, destination, domain, port, client, group, interface. |
| `"…" is not a network the router matches; use tcp, udp or icmp` / `icmp has no ports; drop the ports or pick tcp or udp` | The network or ports do not fit the rule. | `tcp`, `udp` or `icmp`; no ports with `icmp`. |
| `there is no outbound or balancer called "…"` | The rule names a target that does not exist. | Pick one from the list. |
| `a client is named by id here, and "…" is not one` / `an interface is named by id here, and "…" is not one` / `there is no interface with id …` | Rules refer to customers and tunnels by number. | The id from the list. |
| `"…" is a balancer; the default has to be an outbound. Point a rule at the balancer instead` | A balancer was chosen as the default. | Choose an outbound. |
| `"…" has no dot in it, so it is not a domain name` / `"…" is too long to be a domain name` | The text is not a domain name. | Like `example.com`. |
| `unknown domain strategy "…"` / `unknown query strategy "…"` | The DNS strategy is unknown. | One the form offers. |
| `DNS needs at least one server to forward to` / `DNS server …: port … is out of range` | The DNS settings are incomplete. | Add a server; ports are 1-65535. |
| `traffic routing inactive: outbounds and routing rules are stored but not applied` (log) | The routing engine could not start (needs `nftables` and `CAP_NET_ADMIN`). | Fix what the `error=` names; until then traffic goes out directly. |
| `that vless link is malformed` / `that trojan link is malformed` / `that ss link is malformed` / `that hysteria2 link is malformed` / `that proxy link is malformed` | The pasted link is cut short or damaged. | Copy the whole link again from where it came. |
| `… is not an address or range; it should look like 10.2.0.2/32` | The tunnel address of a WireGuard outbound is malformed. | The address the provider gave, with its `/32`. |
| `port range … is not usable` | The ports of a routing rule are malformed. | Like `443`, `80,443` or `1000-2000`. |

## Subscription settings

| Message | Meaning | What to do |
|---|---|---|
| `"…" is already used by the panel itself` / `the path cannot start with /api/, which the panel serves` | The subscription path would shadow the panel. | Another path, like `/subscribe/`. |
| `a path can only contain letters, digits, - and _ (found "…")` / `that path is too short to be worth having` | The path breaks the rules. | At least two characters. |
| `an update interval of … hours is outside the useful range of 1 to 168` | The interval is out of range. | 1 to 168. |
| `"…" is not a template; choose one of …` | The template does not exist. | One of the listed templates. |
| `that notice is too long` / `that title is too long` | A subscription text is too long. | Shorten it. |
| `a certificate and its key go together` | One path without the other. | Both, or neither. |
| `"…" is not an IP address` | The listen address. | An address, or empty for all. |
| `… is not a port number` | The port is out of range. | 1-65535. |
| `a subscription needs a URL to fetch` / `that is not an http or https URL` / `too many redirects` / `outbound subscription fetch failed` (log) | Outbound subscriptions. | Check the URL in a browser. |
| `subscription certificate is unusable; serving it plain` (log) | The subscription listener's certificate files could not be read. | Fix the paths or permissions (`chown wui`). |
| `subscription listener failed` (log) | Its port could not be bound. | Another port, or free it. |
| `this should be the full public address, beginning with http:// or https://` / `this should be a full address, beginning with http:// or https://` / `is not a path the service can answer on` | A subscription address or path. | Correct it. |
| `unknown format; it is conf, base64, links, zip or wui` (400) | `?format=` on a subscription link. | One of those. |
| `this subscription has several files and no links; open this link in a browser, or add ?format=zip` | A proxy app asked, and none of the files has a link it can read; the sing-box protocols are not listed to apps. | Copy the links from the customer's page. |
| `no such subscription` / `no subscription token` / `no such device on this subscription` | The link is wrong or was rotated. | Send the customer the current link. |

## Panel settings

| Message | Meaning | What to do |
|---|---|---|
| `panel port … is out of range` | The port is out of range. | 1–65535. |
| `owner port … is out of range` / `the owner's port must differ from the panel's port` | **Owner port**: a port for the owner alone. | 1–65535, and not the panel's own port; 0 turns it off. |
| `listen IP "…" is not an address` | The listen address is not an IP. | An address, or empty. |
| `the URI path is one segment, like /panel/` | The base path has a slash in the middle. | One segment. |
| `session duration must be between 1 and … minutes` / `page size must be between 0 and 1000` | The number is out of range. | Enter one in the range. |
| `unknown language "…"` / `unknown time zone "…"` / `unknown calendar "…"` / `unknown log level "…"` / `unknown log format "…"` | The value is not one the panel knows. | One the form offers. |
| `trusted proxy "…" is not an address or a CIDR` | The entry is not an address or range. | Like `10.0.0.5` or `10.0.0.0/8`. |
| `the collection interval is 0 to 3600 seconds` / `the online window is 10 to 86400 seconds` / `the probe interval is 10 to 86400 seconds` / `the stale TTL cannot be negative` | An engine interval is out of range. | Enter a value in the range. |
| `expiry must be between 0 and … days` / `device limit must be between 1 and …` | Defaults for new customers. | A number in the range. |
| `backup interval must be between 0 and … hours` / `keep between 0 and 365 backups` | A backup number is out of range. | Enter one in the range. |
| `notifications need a chat id` / `unknown bot language "…"` / `notification thresholds cannot be negative` / `a threshold is a percentage, 0 to 100` / `notification time: …` | Telegram settings. | Correct the field named; `en` or `fa` for the bot language. |
| `backup time: …` / `… is more often than a backup may be taken, once every … minutes` / `… does not come round within a year` / `choose when the automatic backup is sent` | Settings → Telegram Bot → Backup: a time the bot cannot keep, or none with it switched on. | Choose one of the offered times, or a crontab line no more often than every 10 minutes. |
| `could not take the automatic backup` / `could not send the automatic backup` (log, and said in the chat) | The archive could not be made, or Telegram refused it: past 50 MB it is not sent at all. | `error=`; a large database is downloaded from the panel instead. The next goes at the next time. |
| `could not read when the last automatic backup went` / `could not record when the automatic backup went` (log) | The database could not be read or written. | Check the database: disk space, permissions. |
| `the Bale bot needs a chat id` / `unknown Bale bot language "…"` / `Bale report time: …` / `Bale backup time: …` | Settings → Bale bot: switched on without a chat, or a language or time it cannot use. | Fill in the chat id; `en` or `fa`; a time the form offers. |
| `the Telegram API server must begin with http:// or https://` / `the external traffic URI must begin with http:// or https://` / `the test URL must begin with http:// or https://` | The address lacks its scheme. | Start it with `http://` or `https://`. |
| `a mail server is required to send email` / `a from address is required to send email` / `at least one recipient is required to send email` / `mail port … is out of range` / `unknown mail encryption "…"` | The mail settings are incomplete. | Fill in the field named. |
| `could not deliver a notification` / `telegram bot could not send` / `telegram bot could not poll` (log) | Telegram was unreachable, or the token is wrong. | `error=`: a 401 is a bad token; a timeout is the network. |
| `notifications are not available` / `backups are not available` / `the Bale bot is not available` | The panel was started without that part. | Check the log at start. |
| `is not an interval like 30m or 6h` / `a crontab line has 5 or 6 fields, … has …` / `bad step in …` / `bad range in …` / `is out of range in …` | A schedule. | Correct the crontab line. |

## Nodes

| Message | Meaning | What to do |
|---|---|---|
| `a node needs a name` / `a node called "…" already exists` | The name is missing or taken. | Another name. |
| `a node needs an address` / `"…" is not a URL. It should look like https://vpn2.example.com:2096` | The node address is missing or malformed. | The other panel's full URL, port included. |
| `"…" is a private address; turn on …` | A loopback or private address was refused as a node. | Use the public address, or enable private nodes in Settings. |
| `a node needs an access token. Create one on that …` / `an access token is needed` | The node has no token. | On the other panel: API → new token. |
| `pinning needs a certificate to pin. Fetch it from the node, or paste a sha256/… fingerprint` | Pinning was chosen without a certificate. | Fetch it, or paste the fingerprint. |
| `there is no server with id …` / `this panel's own entry cannot be removed` | The server is gone, or is this panel itself. | Reload the page; this panel cannot be removed. |
| `this node only accepts a managing panel that presents a client certificate` (401) / `that client certificate was not signed by the authority this node trusts` | The node requires mTLS and this panel did not present, or presented the wrong, certificate. | Settings → Nodes on both sides: exchange the certificate again. |
| `node became unreachable` / `node is not in step with this panel` (log) | The node stopped answering, or its data diverged. | Check the node's own panel; a sync runs on the next poll. |
| `node address is plain HTTP; its token travels unencrypted` (log) | The node is reached without TLS. | Give the node a certificate and use `https://`. |
| `the TLS name is a host name: letters, digits, dots and hyphens, up to 253` / `the address must start with http:// or https://` / `a node is a W-UI, 3x-ui or Pasarguard panel` / `a node's certificate is either verified, pinned, or not checked at all` / `the allowance can start again on day 1 to 28 of the month, or 0 to never reset` / `a coefficient of … would charge nothing for traffic through this server` / `a coefficient of … charges a hundred times what the customer used` | A node form value. | Correct it. |
| `a 3x-ui node needs an API token. Make one on that panel under Settings, API tokens, then paste it here` / `a Pasarguard node needs an API key. Make one on that panel under API keys, then paste it here` / `give it an API token, or a username and password` / `3x-ui before 2.8 has no API token: give it the panel's username and password` / `3x-ui 3.1 and later is reached by API token: make one under Settings, API tokens` | The sign-in of the other panel. | What it says. |
| `customer file(s) are on …; take them off it first, so their clients there are removed` / `this panel's own entry cannot be edited` / `give the token a name so you know what it is for` | Removing or editing a node, or a token. | What it says. |
| `that address is inside this server's own network` / `no usable address for …` / `is not an address this panel can dial` | The node address is private or unresolvable. | A public address, or allow private nodes. |
| `could not reach it: …` / `it answered …` / `the token was refused; issue a new one on that panel` / `it answered, but not like a W-UI panel` / `it refused: …` / `that panel is older than this one` / `it has no node endpoint` / `it answered, but not like a 3x-ui panel` / `it answered, but not like a Pasarguard panel` / `the API key was refused; make a new one on that Pasarguard panel under API keys` / `the API token was refused; make a new one on that 3x-ui panel under Settings, API tokens` / `the username or password was refused` / `nothing answered there; the address needs that panel's secret path, as in its access URL` / `it refused the sign-in itself (403)` | Testing or syncing a node. | Check the URL, the token and that the other panel is up and updated. |
| `the node presented no certificate at all` / `the node's certificate is not the one pinned for it: expected …, it presented …` / `this node is set to accept one certificate, but no fingerprint is stored for it` / `there is no certificate to read: … is not an https address` / `that does not look like a certificate: paste the whole block, from BEGIN CERTIFICATE to END CERTIFICATE` / `this panel has no client certificate yet; open the node's settings and copy the authority once, which mints it` | The node's TLS. | Fetch the certificate again, or fix the setting. |
| `this panel updates itself from its own page, not as a node` | An update was asked of this server as a node. | Update from **Overview**. |
| `this panel cannot read another panel's users` / `users are brought in only from a 3x-ui or Pasarguard node` / `users are brought in only from a W-UI, 3x-ui or Pasarguard node` / `did not hand its customers over` / `cannot hand its customers over until its panel is updated to this version` / `nothing to hand over` / `a tunnel without both ids` / `may have been handed over already` | Bringing users in from a node. | Update the node; follow the message before retrying. |
| `inbounds are made here only on 3x-ui and Pasarguard nodes` / `this panel cannot make inbounds on …` / `an inbound needs a name` / `is a … panel: choose one of its protocols` / `a port is from 1 to 65535` / `port … is already an inbound's on …` / `an inbound tagged … is already on that Pasarguard panel` / `the Pasarguard panel has no core to put the inbound in` / `the Pasarguard panel refused the inbound: …` / `the 3x-ui panel refused the inbound: …` / `has no … inbound` | Making an inbound on another panel. | Correct the value, or look at that panel. |
| `its xray did not run with this inbound` / `its xray did not run with the outbound … (…); its settings were put back as they were` / `its xray is not running: …` / `it refused the xray settings: …` / `its subscription service is off; turn it on under Settings, Subscription, where its links come from` / `before 3.1 a client's links come from the panel's settings, read signed in: give it the panel's username and password too` / `before 3.3 its xray settings are reached signed in: give it the panel's username and password too, for the outbound` / `it gave no subscription link` / `none of its nodes is connected` / `it has no node of its own to carry anything` | Something on the other panel. | Fix it there. |
| `a node needs an access token. Create one on that panel under Settings, then paste it here` | The token field is empty. | Create an API token on the node's panel and paste it. |
| `the username or password was refused by the Pasarguard panel` / `the username or password was refused (a panel with two-factor sign-in needs an API token instead)` | The node's panel did not accept the sign-in. | Correct them; with two-factor on that panel, use an API token. |
| `it refused the sign-in itself (403); check the address and that this panel's address may sign in there` | The 3x-ui panel blocks the request before the password is looked at. | Check the address and its base path, and any IP restriction on that panel. |
| `… answered but presented no certificate` | The address answers without TLS, so there is no certificate to pin. | Use the HTTPS port, or an `http://` address. |
| `port … is already an inbound's on that Pasarguard panel` | Two inbounds cannot share a port there. | Another port. |
| `this panel cannot hold another panel's inbounds` | A 3x-ui or Pasarguard inbound was sent to a panel that is itself a node. | Create it from the main panel. |
| `it has no subscription id there, so that panel gives it no links` | The client on the 3x-ui panel has no subscription ID. | Give it one on that panel. |
| `the outbound … could not be read for xray` / `its xray settings could not be read` | The outbound used for a node's traffic is damaged. | Open it under **Outbounds**, correct it and save. |
| `a tunnel named is not one of this panel's own; it may have been handed over already` / `the handover leaves out …; a tunnel goes with every customer on it` | A handover of tunnels to a node no longer matches what is on this panel. | Reload the page and start the handover again. |
| `…, brought in from that panel, is no longer there` | What was imported from the node has since been deleted there. | Run the import again. |

## Backup and restore

| Message | Meaning | What to do |
|---|---|---|
| `"…" is not a backup file` / `"…" not found` | The name is not one of ours, or is gone. | Pick from the list. |
| `"…" is not a gzip archive` / `"…" is damaged: …` | Truncated download or wrong file. | Download it again. |
| `"…" holds no database, so it is not a W-UI backup` | The archive has neither a `wui.db` nor a portable dump. | It is not a W-UI archive. |
| `"…" contains a file far too large to be one of ours` / `"…" expands to more than this can restore` | Size guards against a crafted archive. | Check the file is a W-UI backup. |
| `"…" tries to write outside the data directory` | A path traversal in the archive. | It is not a W-UI archive. |
| `the uploaded file is empty` | Nothing arrived. | Send the file again. |
| `could not save the current state before restoring: …` | The safety copy failed, so nothing was restored. | Disk space, or permissions on the backup directory. |
| `this backup was written by a newer panel (format …); update first` | The portable dump is newer than this panel understands. | `w-ui update`, then restore. |
| `not a portable backup: …` | `wui-export.json` is not readable. | Use a backup made by this panel. |
| `the restored backup could not be loaded into the database; the panel is running on the data it had` (log) | The dump did not import; kept as `.restore-import.json.failed`. | The `error=` names the table and column; report it. |
| `the archive holds neither a database file for this engine nor a portable dump; only the other files are restored` (log) | An old archive restored into the other engine. | Restore it into a SQLite panel, take a new backup there, restore that. |
| `restored, but this server's own addresses could not be put back` (log) | The archive's addresses stayed. | Check each interface's endpoint. |
| `scheduled backup failed` / `could not snapshot the database; archiving the live file instead` (log) | The automatic backup, or its database copy, failed. | Disk space or permissions; the second is only a warning. |
| `backup: the database could not be copied, so no backup was written; see the log for why` | Neither SQLite's consistent snapshot nor the portable dump could be taken. The backup is not written rather than kept without its database, which a restore would refuse. The Telegram report says so too. | Read the log lines just before it; usually a full disk (`df -h /var/backups`) or a database the panel cannot read. |
| `a backup password is at least … characters` / `this archive is encrypted; set its backup password under Settings → Backup first` / `the backup password does not open this archive, or the file was changed` / `not an encrypted archive` / `the archive is too short to be one: …` | The backup password. | Set the password the archive was made with. |
| `holds no files` / `cannot be restored: …` / `the archive contains an entry with no name` / `the archive contains an absolute path (…); it was not written by this panel` / `the uploaded file is larger than … MB, the largest backup this panel reads` | The archive is not one of ours, or too large. | Use an archive this panel wrote. |
| `the backup's database copy is damaged or incomplete` / `not a W-UI database dump` / `it ends before it is complete` / `it ends inside table …` / `the backup's database file is damaged: …` / `the backup's database file cannot be opened: …` / `the backup's database file cannot be read: …` / `the database did not take the backup exactly` | The database inside is damaged. | Use another backup. |
| `this backup was written by a newer panel (dump format …); update the panel first` / `with changes to the database this panel does not know; update this panel first` | A newer backup. | `w-ui update`, then restore. |
| `holds a NUL character, which PostgreSQL cannot store; remove it on the panel the backup came from` | Moving to PostgreSQL. | Edit that text on the source panel. |
| `its database copy is out of order at …` | A damaged archive. | Use another backup. |
| `larger than the 50 MB Telegram accepts from a bot` | The backup is too big to be sent to Telegram. | Take it from **Backup** in the panel or from `/var/backups/wui`. |

## Starting the panel

These end the process; `journalctl -u wui -n 30` shows them.

| Message | Meaning | What to do |
|---|---|---|
| `another W-UI panel is already running here: …` `Two panels on one machine overwrite each other's firewall rules, and neither notices, so this one will not start` | A second copy was started. | Stop the other, or use it. Running `wui` by hand while the service runs does this. |
| `config: WUI_LISTEN must not be empty` / `config: WUI_OWNER_LISTEN is the same address as WUI_LISTEN; …` / `config: unknown database driver "…", want sqlite or postgres` / `config: WUI_DB_SOURCE is required for driver "…"` / `config: unsupported locale "…", want one of en, fa, zh, ru, tr` | Environment in `/etc/systemd/system/wui.service` or `/etc/wui/*.env`. | Fix the variable. |
| `config: WUI_BASE_PATH "…" must be a single path segment` / `config: WUI_BASE_PATH "…" may only contain letters, digits, and - _ . ~` / `config: WUI_BASE_PATH may not be "…"; it collides with the API` | The base path is not usable. | One segment of letters, digits, `-`, `_`, `.`, `~`, not `api`. |
| `config: WUI_TLS_CERT is set without WUI_TLS_KEY` / `config: WUI_TLS_KEY is set without WUI_TLS_CERT` / `config: the certificate and key do not form a usable pair: …` | The TLS files are not a usable pair. | Both files, matching. |
| `config: WUI_COLLECT_INTERVAL is …, minimum is 1s` | The interval is too short. | `1s` or more. |
| `database: open …: …` | The database could not be opened. | SQLite: permissions on `/var/lib/wui`; PostgreSQL: the server is down or `db.env` is wrong. Check with `w-ui` → 25 → 3. |
| `database: migrate: …` | The schema could not be brought up to date. | Report it with the line; a restore of the last backup is the way back. |
| `http server: …` | The panel's port could not be bound. | Another port, or free it (`ss -ltnp`). |
| `config: WUI_OWNER_LISTEN is the same address as WUI_LISTEN; give the owner a port of their own or leave it empty` | The owner's port equals the panel's. | Change one. |
| `keyfile: … is … bytes, not the … of a key this panel made` | A key file in the data directory is damaged. | Restore it from a backup. |
| `SQLite is in … mode, not WAL` | The database could not be switched. | Check the disk and permissions. |
| `logger: unknown level …` / `logger: unknown format …, want text or json` | `WUI_LOG_LEVEL` or format. | Correct it. |
| `frontend placeholder embedded; run npm run build in web/ and rebuild` (log) | A binary built without the web interface. | Use a release build. |
| `created first admin account; this password is shown once` (log) | Not an error: a fresh database made an administrator. | Note the password. |

## The enforcement engine

| Message | Meaning | What to do |
|---|---|---|
| `this kernel has no nft_quota support` / `quota enforcement inactive: limits are recorded but not applied` | The kernel lacks `nft_quota`, so data limits fall back to polling and overshoot. | A stock distribution kernel; `modprobe nft_quota`. The Overview page shows the mode. |
| `…: nft not found on PATH; install nftables` / `…: cannot read the ruleset (needs CAP_NET_ADMIN): …` | The firewall tool is missing or not permitted. | The installer installs nftables and grants the capability; a hand-made unit needs both. |
| `…: nftables is Linux-only and this panel is running on …` | The server is not Linux. | Run the panel on Linux. |
| `rate limiting inactive: speed limits are recorded but not applied` / `this kernel has no HTB scheduler` | No HTB in the kernel. | A kernel with `sch_htb`; speed limits are simply not applied until then. |
| `something cleared our ruleset; rewriting it` / `the shaping hierarchy disappeared; rebuilding` (log) | Another program flushed nftables or tc. | The panel rebuilt it; find what flushes (`ufw`, another VPN panel) and stop it. |
| `enforce: reduced enforcement` | Part of the ruleset could not be applied. | The `error=` line. |
| `this server has no journalctl, so only the panel's own buffer is available` / `this panel's user cannot read the system journal` | The log window cannot read the system's journal. | It still shows the panel's recent lines. To allow the rest, run the `usermod` command the message gives; it also lets the panel read other services' logs. |

## Tunnels at run time

| Message | Meaning | What to do |
|---|---|---|
| `wgdriver: WireGuard is only available on Linux` / `ovpndriver: OpenVPN is only available on Linux` | The server is not Linux. | Run the panel on Linux. |
| `ovpndriver: openvpn is not installed` / `ovpndriver: /dev/net/tun is missing; load the tun module` | A program or device the tunnel needs is missing. | Re-run the installer, or `modprobe tun`. |
| `ovpndriver: interface … has no certificates; recreate it` | The tunnel's PKI is gone (restored from an archive without it, or deleted). | Delete and recreate the tunnel; customers get new profiles. |
| `ovpndriver: the server process would not start` / `ovpndriver: the server process is not running (last pid …)` | OpenVPN did not start, or stopped. | `journalctl -u wui` has OpenVPN's own output beside it. |
| `wgdriver: awg syncconf …` / `wgdriver: configure …` | The kernel refused the configuration. | Usually a duplicate address or an invalid key in a peer; the `error=` says which. |
| `some peers were skipped because their keys could not be parsed` (log) | A customer's account has a bad key. | Delete and re-add that device. |
| `openvpn transport changed; every customer needs their configuration again` (log) | The tunnel moved between UDP and TCP. | Hand out new profiles. |
| `this server has used its whole transfer allowance; customers are off it` (log) | The node's own allowance (Settings → Nodes) ran out. | Raise it or wait for the reset. |
| `a PPTP tunnel was made; its encryption has been broken for years` (log) | A warning. | Prefer another protocol. |
| `tunnel has used its whole allowance; it is off until the allowance resets` (log) / `tunnel has reached its expiry; it is off` (log) | A tunnel's own cap or expiry. | Raise the cap, reset it or move the date. |
| `the root agent that runs L2TP, PPTP, IKEv2 and OpenConnect tunnels (wui-l2tp) is not answering` / `the PPP and IKEv2 service (wui-l2tp) is not answering` / `the tunnel service (wui-l2tp) is not answering` | The service is not running. | `systemctl status wui-l2tp.path wui-l2tp.service`. |
| `the tunnel lets no device in; turn on a way of signing in` / `the tunnel has no certificates; recreate it` / `the tunnel has no pre-shared key; recreate it` / `the tunnel has no certificate; recreate it` | The tunnel is incomplete. | What it says. |
| `installing strongSwan and its EAP plugins` / `installing strongSwan, xl2tpd and pppd` / `installing pptpd and pppd` / `installing ocserv` / `engine is starting` | The first tunnel of a kind installs its programs. | Wait a few minutes. |
| `apt-get install: …: …` / `install … yourself: this distribution (…) is not one the agent knows how to install for` / `still missing after installing: …` / `ocserv refused its configuration: …` / `ocserv did not come up; is the port free? …` / `ocserv refused its new configuration, the running one is kept: …` / `pppd is not installed` | The agent's log. | Fix what is named; `journalctl -u wui-l2tp`. |
| `needs AmneziaWG, and this kernel has no amneziawg module` / `already exists and is not a tunnel this panel can manage; give the interface a different name` / `already exists and belongs to another WireGuard configuration` / `ip (install iproute2)` / `tc is not installed (install iproute2)` / `already has a … qdisc that this panel did not create; leaving it alone` | A tunnel or speed limit cannot be set up. | Install what is named, or rename. |
| `this panel's user cannot read the system journal. To allow it, run: usermod -aG systemd-journal wui && systemctl restart wui` / `this server has no journalctl` / `could not read the system journal: …` | The log viewer. | Run the command, or read logs with `journalctl`. |
| `no swanctl configuration directory; is strongSwan's swanctl installed?` | strongSwan is there without the part the panel uses. | Re-run the installer. |
| `ipam: address pool exhausted` (log) | Every address of the tunnel is given out. | A larger subnet, or another tunnel. |
| `required tool not installed` / `could not prepare the interface` | The WireGuard tools are missing, or the kernel refused the device. | Re-run the installer; the rest of the line says which. |

## The `wui` command

| Message | Meaning | What to do |
|---|---|---|
| `setting: unknown subcommand …, want "show" or "set"` / `token: want "issue --name NAME"` / `admin: unknown subcommand, want "reset"` / `backup: want "create", "list" or "restore"` / `backup: unknown subcommand …` | The command was typed wrong. | `wui help`. |
| `setting set: nothing to change; see wui help` / `setting set: --cert and --key go together` / `setting set: --sub-cert and --sub-key go together` / `setting set: --sub-enable and --sub-disable contradict` / `setting set: --sub-port is not a port` | `wui setting set` flags. | Correct them. |
| `admin reset: use --password or --password-stdin, not both` / `admin reset: --password-stdin was given nothing to read` / `admin reset: password must be at least 8 characters` | `wui admin reset`. | What it says. |
| `the installed panel's settings (…) are root's to read; run this with sudo` | A `wui` command was run by a user who cannot read the panel's settings. | Run it with `sudo`. |
| `backup check: give the archive's path` / `backup restore: give the archive's path` | No file named. | Add the path. |
| `firewall-sync takes the panel's data directory` / `firewall-sync runs as root: the firewall is root's` / `l2tp-agent runs as root: pppd and xl2tpd will not start otherwise` / `pptpd runs as root: GRE and pppd need it` | A service command run by hand. | The system runs these; use `systemctl`. |
| `xray-agent takes the panel's data directory` / `xray-agent runs only on Linux` / `xray-agent runs as root: xray and systemd need it` | The xray agent, run by hand. | `systemctl status wui-xray-agent.path`. |
| `singbox-agent takes the panel's data directory` / `singbox-agent runs only on Linux` / `singbox-agent runs as root: sing-box and systemd need it` | The sing-box agent, run by hand. | `systemctl status wui-singbox-agent.path`. |
| `masque-agent takes the panel's data directory` / `masque-agent runs only on Linux` / `masque-agent runs as root: the tunnel device and NAT need it` | The MASQUE agent, run by hand. | `systemctl status wui-masque.path`. |
| `keygen takes no arguments` / `sign takes one file: wui sign <binary>` / `verify: want a binary and its .sig` / `set WUI_SIGNING_KEY to the private half from …` | Signing your own releases. | What it says. |
| `installed …, but restarting the panel failed: …: …` | The update is in place but not running. | `systemctl restart wui`. |

## The installer

| Message | Meaning | What to do |
|---|---|---|
| `run as root (sudo bash …)` | The installer needs root. | `sudo`. |
| `unsupported distribution: …` / `unsupported architecture: …` / `cannot read /etc/os-release; unsupported system` | Debian/Ubuntu/RHEL family on amd64 or arm64 only. | Use a supported system. |
| `unknown option: …` | A flag the script does not have. | `bash install.sh --help`. |
| `--db must be sqlite or postgres, not …` | The database flag is wrong. | `--db sqlite` or `--db postgres`. |
| `port … is already served by …; pass --port with a free one` | The panel port is taken by something else. | `--port N`, or let it pick one. |
| `could not install base packages` / `wireguard-tools did not install; the panel cannot serve WireGuard without it` / `nft missing; quota enforcement cannot run without nftables` | apt/dnf failed. | Check the network and the package sources; run the shown command by hand to see why. |
| `download failed` / `checksum mismatch for …: the download is not the file that was released` | A download broke or was altered. | Try again; a persistent mismatch is a tampered mirror, so do not install it. |
| `--from-source needs Go on PATH` / `could not install Go; use --local <path> with a prebuilt binary` / `build failed` / `could not fetch the source` / `could not unpack the source` / `the source archive does not look like this project` | Building from source. | Use a release, or `--local` with a binary you built. |
| `no such file: …` / `installed binary is not executable` | `--local` pointed at nothing usable. | Give the path of a panel binary built for this server. |
| `could not install PostgreSQL` / `could not initialise PostgreSQL` / `PostgreSQL did not come up; see: journalctl -u postgresql` / `could not create the database role` / `could not create the database` / `could not set the database password` | The PostgreSQL step. | The named log; SQLite is one flag away (`--db sqlite`). |
| `service failed to start — see: journalctl -u wui -n 50 --no-pager` | The panel did not come up. | The log's last lines are one of the *Starting the panel* messages above. |
| `no answer — the terminal closed before the questions were finished` | Stdin ended mid-question. | Run it in a terminal, or pass `-y` and flags. |
| `cancelled — nothing was changed` / `nothing was deleted` | You said no. | Run again if you meant it. |
| `cannot read randomness from /dev/urandom` | The system has no random source. | A broken container; do not install there. |
| `port 80 is already served by …` + `no terminal to ask for another port — skipping the certificate` | Let's Encrypt needs port 80 and it is taken; unattended, the install goes on without TLS. | Afterwards: `w-ui` → 20, which asks for an alternative port. |
| `the install mode is manual or auto, not …` | A wrong install mode. | `manual` or `auto`. |
| `--owner-port is a number from 1 to 65535` / `the owner's port must differ from the panel port (…)` | The owner's port is invalid, or is the panel's own. | Another free port. |
| `… is not a Linux … program; build it for this server (GOARCH=…)` | `--local` was given a binary for another system. | Build it for this server's architecture. |
| `Go is still not on PATH after installing it` | Building from source, and Go could not be used. | Open a new shell and run it again, or install a release. |

## `update.sh`

| Message | Meaning | What to do |
|---|---|---|
| `W-UI is not installed on this machine; run install.sh instead` | There is no panel to update. | Run `install.sh`. |
| `no release … with a build for … was found` | The tag does not exist, or has no binary for this architecture. | Check the tag name; `dev-latest` for the rolling build. |
| `download failed` / `checksum mismatch for …` | A download broke or was altered. | Try again. |
| `signature check failed: the download is not a build this project signed` | The binary's signature does not match the project's key. Nothing was installed. | Do not install it. If you build your own releases, sign them with your key. |
| `the installed panel cannot check signatures; the checksum is what was verified` (warning) | The panel that is installed was built without the public key. | Harmless; after this update the next one is signed-checked. |
| `the panel did not come back — see: journalctl -u wui -n 50 --no-pager` | The new panel did not start. | The *Starting the panel* messages. |

## The `w-ui` menu

| Message | Meaning | What to do |
|---|---|---|
| `Please install the panel first` / `Panel installed, Please do not reinstall` | The option needs a panel, or you already have one. | Install first, or use the update option. |
| `Please enter the correct number [0-28]` | Not a menu number. | Type a number from the list. |
| `get current settings error, please check logs` | `wui setting show` failed: the database could not be opened. | `journalctl -u wui`; on PostgreSQL, is it running? |
| `panel Failed to start, Probably because it takes longer than two seconds to start, Please check the log information later` / `Panel restart failed, …` / `Panel stop failed, …` | The state did not change within two seconds. | `w-ui status` a moment later; then the log. |
| `w-ui Failed to set Autostart` / `w-ui Failed to cancel autostart` | `systemctl enable/disable` failed. | The unit file is missing: re-run the installer. |
| `Failed to download script, Please check whether the machine can connect Github` / `could not fetch the installer` | GitHub was not reachable. | Network to GitHub. |
| `Could not download … from GitHub. Nothing was changed; check the server's connection and try again.` | The update or install script did not arrive whole. | Check the connection and repeat. |
| `The update did not finish; the reason is above.` / `The dev update did not finish; the reason is above.` | The update failed; nothing is claimed done. | Fix the reason printed above it. |
| `Domain name cannot be empty. Please try again.` / `Invalid domain format: …` / `No domain given; cancelled` | The domain entered is empty or malformed. | Enter a domain such as `vpn.example.com`. |
| `Port … is busy; cannot proceed with issuance.` / `Invalid port provided.` | The port for the ACME challenge. | Another free port; it must be reachable from the internet. |
| `Certificate issuance failed, script exiting...` / `Issuing certificate failed, please check logs` / `Failed to issue certificate for IP: …` / `IP certificate setup failed.` | Let's Encrypt refused or could not reach the server. | Port 80 (or the one you gave) open from the internet; DNS pointing here; not rate-limited (5 per week per name). acme.sh's log is in `/root/.acme.sh/`. |
| `Certificate installation failed, script exiting...` / `Installing certificate failed, exiting.` / `Certificate files not found after installation` / `Error: Certificate or private key file not found for …` | The files did not land in `/etc/wui/certs/<name>/`. | Permissions; run the option again. |
| `Failed to install acme.sh` / `Install acme failed, please check logs.` / `Installation of acme.sh failed.` / `install socat failed, please check logs` | acme.sh or socat could not be installed. | Network; `curl https://get.acme.sh` by hand. |
| `Auto renew failed, certificate details:` / `Auto update setup failed, script exiting...` | acme.sh's renewal or upgrade hook. | The details printed under it. |
| `Backup failed: …` / `backup failed: …` / `Restore failed: …` / `restore failed: …` | From `wui backup`; the text after the colon is the panel's own message, listed under *Backup and restore*. | Read the message after the colon under [Backup and restore](#backup-and-restore). |
| `The panel did not come back; see: journalctl -u … -n 50` | After a restore. | The log; the previous state was kept. |
| `the backup does not check out, so nothing was moved: …` / `restore failed, so nothing was moved: …` | A move between engines, before anything changed. | The text after the colon; the panel is as it was. |
| `the panel could not load the data into …` / `the panel stopped while loading the data into …` | A move between engines. The panel has already been put back on the engine and data it had. | The lines printed under it, and `journalctl -u wui`. |
| `the panel has not finished loading after 30 minutes; it is left running on …` | A move of a very large panel, or a database server that is too slow. | `journalctl -u wui`; the next line says how to go back. |
| `PostgreSQL is not installed` / `PostgreSQL is not set up for the panel yet; choose 1 first` / `PostgreSQL install failed` | The PostgreSQL step is missing or failed. | Option 25 → 1 first. |
| `No such file` | The restore path does not exist. | Check the path. |
| `ERROR: You must be root to run this script!` | The menu needs root. | `sudo w-ui`. |
