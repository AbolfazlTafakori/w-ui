---
description: "Selling the panel on. A reseller signs in with their own username and password and sees only the customers they created, on the servers you allow, within a ceiling of customers, traffic and time."
---

# Resellers

This page covers selling the panel on: the three roles (owner, admin, reseller), adding and editing an admin or a reseller field by field, how their users are counted, sales rules, the **Capacity & balance** page, what happens when one is switched off or runs out, acting on many at once, and removing one.

**Resellers** is in the main menu for the owner, and for an admin who has been given that page. **Admins** is the owner's alone.

::: tip Terms used on this page
- The **owner** is the panel's first administrator, the one made at install.
- An **operator** is anyone who signs in to sell: the owner, an admin or a reseller.
- A **ceiling** is what an operator may sell in all: how many users, how much traffic between their customers, and until when.
- A **user** is one person on a customer's plan; a three-user plan counts as three users against a ceiling.
:::

A panel with more capacity than customers gets sold on, and a reseller is how. The person you sell to signs in here with their own username and password, manages their own customers, and never reaches the machine underneath.

## The three roles

Owner → Admin → Reseller.

| | Owner | Admin | Reseller |
|---|---|---|---|
| Interfaces, nodes, hosts, outbounds, routing, engine, settings, backups | ✅ | | |
| Admins page | ✅ | | |
| Resellers | every one | the ones they created, if given the page | |
| Customers and Groups | every one | their own and their resellers', or every one with *See every customer* | their own only |
| Servers they sell | all | the ones chosen for them, or all with *Sell every server* | the ones chosen for them |
| Ceiling on customers, traffic and time | | ✅ | ✅ |

There is exactly one owner. It cannot be deleted, switched off or handed over, and it is listed on neither page.

An **admin** is a second pair of hands: they sell, and can create resellers of their own. Their resellers' customers and traffic count against the admin's own ceiling, and switching an admin off switches their resellers off with them. A **reseller** is a customer of yours who sells on. Admins are managed on the **Admins** page, the owner's alone; resellers on **Resellers**, which an admin reaches too, narrowed to their own.

## The page

The top of the page shows how many resellers you have; how many are active, ending soon or stopped; how many customers they hold between them; and how much traffic those customers have used.

There is a row for each reseller, in the same colours as the customer list: green while there is room, orange when it is running low, red when it has run out, purple for unlimited.

- **Users:** how many users they have sold, against their limit.
- **Traffic** and **Traffic left:** what their customers have used, and what is left of the allowance.
- **Time left:** days until their term ends, or *on hold* while it has not started.
- **Servers:** the ones they may sell.

Above the list are the Clients page's controls. Search by username, note or group; filter by status (active, on hold, ending soon, stopped) and by server; sort by name, most users, most traffic used, ending first or newest. The summary tiles filter too: press *Ending soon* to see who needs renewing. The view is kept in the address, so a reload or a shared link opens on it.

On a phone each reseller is a card with the same figures.

## Adding a reseller

The dialog has three tabs. **Account** holds who they are and their ceiling; **Access** holds how far they reach: the servers they sell and, for an admin, the switches and pages below; **Sales rules** holds what one sale may give, described [below](#sales-rules). The **Account** tab is laid out like the customer dialog.

- **Username and password** are drawn for you, and the button beside each draws another. The copy button puts the panel's address, the username and the password on the clipboard together, ready to send.
- **Users:** how many users they may sell in all. A customer counts for the users their plan is for, so a limit of 100 is a hundred one-user customers, or twenty-five customers with four users each, or any mix that adds up to 100. Raising a customer's users counts against the limit too, and lowering them frees what they held. A reseller with a limit cannot sell a customer an unlimited number of users. Empty is no limit.
- **Traffic:** what their customers may carry *between them*. It is measured in what was actually used, not what was promised, so ten unlimited plans nobody connects to cost nothing. Empty is no limit.
- **Until:** the last day their account works, picked from a calendar in the calendar the panel is set to: Gregorian, or Jalali under Settings → General → Calendar Type. *+1 month*, *+3 months* and *+1 year* count from the date already set, so extending is one click.
- **On hold:** the term is a number of days that starts the first time they sign in, not today. Sold on Friday and first signed in on Monday, they still get every day.
- **Group:** what their customers are filed under on your own customer list, so you can see whose they are. It defaults to `reseller:<username>`; type a name to use another, or pick an existing group of yours. The reseller never sees it. Two resellers cannot share one, since the list could then no longer tell them apart.
- **Servers:** the tunnels they may put a customer on. Their own customer form offers exactly these, nothing more and nothing missing. Choose nothing and they cannot sell at all. A node reserved for one reseller, through the node's `ownerId` in the API, carries nobody else's customers.

The presets fill in a typical reseller plan in one click: 30 days · 500 GB · 20 users, 30 days · 1 TB · 50 users, or 90 days · 3 TB · 100 users. Each also switches **On hold** on, so the term starts at their first sign-in.

The fields' own rules:

| Field | Rule |
|---|---|
| **Username** | 3 to 64 letters, digits, and `- _ .` only. |
| **Password** | At least 8 characters. On an edit, empty keeps the current one; a new password signs them out everywhere. |
| **Term** (with **On hold**) | 1 to 3650 days. |
| **Until** | Empty means the account never ends. A new reseller is offered a month from today. |
| **Enabled** | Off stops every customer they hold at once; see [Switching one off](#switching-one-off). |
| **Note** | Free text for yourself. |

The owner also sees **Role**, to make the account a *Reseller* or a *Panel administrator*. An admin creating accounts of their own always creates resellers.

### How users count

The owner chooses, for an admin and for a reseller directly under the owner, **How users count**:

| Mode | What it means |
|---|---|
| **Seats at once** (the default) | A ceiling on users served at once. A customer that ends or is removed frees its users; renewing a live one costs nothing. |
| **Units spent** | Each sale and each renewal spends one unit per user. Spent units never come back, whatever happens to the customer. |

A reseller under an admin counts the way their admin does. When an admin gives a reseller users, those come out of the admin's own free users, and the form says so: *This takes N from your own capacity.*

### API tokens

For an admin, the owner also sets **API tokens**: how many [API tokens](/reference/api) the admin may issue, for themselves and their resellers. Each token issued spends one; revoking it gives nothing back. A reseller's tokens are issued by their admin.

### Add a reseller, step by step

1. Open **Resellers** and press **Add reseller**.
1. Keep the drawn **Username** and **Password**, or type your own.
1. Pick a preset, or set **Users**, **Traffic** and **Until** (or **On hold** with a **Term**).
1. On **Access**, choose the **Servers** they may sell. With none, they cannot sell at all, and the form warns: *No server chosen: they will not be able to sell anything.*
1. Optionally set **Sales rules**.
1. Press **Create**, then **Copy sign-in details** and send them to the reseller.

For an **admin**, the **Access** tab also has:

- **See every customer:** off, they see only their own customers and those of the resellers they created, never another admin's. On, every customer on the panel.
- **Sell every server:** off, they sell only the servers chosen above, as a reseller does, and the backend refuses any other. On, any server.
- **Pages:** which of *Customers*, *Groups*, *Resellers*, *Sharing* and *Activity* they may open. A new admin starts with Customers, Groups and Resellers ticked. An unchecked page is hidden and refused by the backend. *Sharing* shows their own customers' devices seen from several places, by network, never the address in full; *Activity* shows what they and their resellers changed, the action and how it ended, never what was sent. Settings, routing, the engine and the Admins page are never an admin's.

Changing the group later moves all their existing customers to the new name.

## Sales rules

The **Sales rules** tab limits what one sale may give a customer. A box left empty is no rule.

- **Longest term per sale:** each customer they make or renew gets at most this many days, and must have an end date. 0 to 3650 days.
- **Most traffic per sale:** each customer they make or give more traffic gets at most this much, and must have a traffic limit.
- A reseller under an admin is held to both their own rules and the admin's, whichever is tighter.
- **A new link or password costs users:** this matters only when their users are *Units spent* rather than *Seats at once*. Then giving a running customer new credentials, a new link, new keys or a new password, or a file removed and added back, is a new sale and spends the users it changed. Turn it off to let them off it; for a reseller, the admin above must be let off too. A customer whose plan has ended changes hands for free, since the renewal that brings them back is what pays.

Only what an admin or reseller asks for is held to these rules. What the owner does, and what the panel does on its own, is not.

## Capacity & balance

**Capacity & balance** is in the menu of every admin and reseller with a ceiling. Its cards show:

- **Users:** *N of M users* in use with **Seats at once**, or *N units left* with **Units spent**, and how many were handed down to their resellers.
- **API tokens:** *N of M tokens* issued.

### Capacity history

Every customer made, extended, ended, removed or moved pays or gives back users through one ledger, in the same step as the change, so no path makes or revives a customer without paying, and two requests at once can never pass a ceiling. Below the cards, **History** lists every entry, newest first, filtered by **All**, **Users** or **Tokens**, 100 at a time with **Older** for more. Each row has the time, the account, **What** happened, the **Units** (+ for what came in, − for what went out), **For** which customer or token, and who did it, or **The panel** for what it did on its own.

The reasons: *Customer made*, *Renewed*, *Users added*, *Users removed*, *Customer removed*, *Ended*, *Back on*, *New credentials*, *Customer received*, *Customer moved away*, *Added from above*, *Taken from above*, *Handed to a reseller*, *Received from above*, *Back from a reseller*, *Taken back from above*, *Token issued*, *Mode changed* and *Carried over on upgrade*.

When a sale is refused for want of users, the panel says how many it needs: *This needs N at once, and F of your T users are free. Remove a customer or let one end, or ask for more.* with seats, or *This needs N units and you have L left. Ask whoever is above you for more.* with units.

Lowering an operator's ceiling below what they use cuts nobody off; nothing new is let in until enough is free again.

## What the reseller sees

Their Clients page opens with **Your account**: users against their limit, traffic left and time left. If their term has ended or their allowance is used up, it says so, and why.

When you take a server back, the customers already on it keep working, and the reseller can still rename them, extend them or take them off it. They cannot put anyone new there.

## Switching one off

### The rule

A customer is served only when **two switches** both allow it: **their own**, and **their reseller's standing**.

- Switching a reseller off takes every one of their customers off at once.
- Switching them back on returns each customer to what **their own** switch says.
- None of this ever writes anything to the customers. That is what keeps the second point true. Had the pause switched each customer off, switching the reseller back on could no longer tell who had been off before, and customers you had stopped on purpose would come back.

| The customer's own switch | Reseller in good standing | Reseller paused | After the reseller is back |
|---|---|---|---|
| On | served | **off** | served |
| Off, switched off before the pause | off | off | **off** |
| Switched off *during* the pause | | off | **off** |
| Switched on *during* the pause | | **off** | served |
| Expired or out of traffic | off | off | off |

Your own customers, and other resellers' customers, are never affected.

### What pauses a reseller

Three things, checked in this order:

1. **Switched off** by you.
1. **Term ended:** the date has passed. A term *on hold* has not started, so it has not ended.
1. **Traffic used up:** their customers between them used the whole allowance.

A reseller is back only when **none** of the three applies. Switching on a reseller whose term has also ended keeps their customers off until the date is extended.

### What happens, and when

The moment you save the change:

- their customers' traffic is **dropped by the kernel**;
- their devices are **taken off the tunnels**, WireGuard peers and sign-ins alike;
- **connected OpenVPN, L2TP/IPsec and PPTP sessions are ended**;
- on the Clients page each of their customers reads **Paused**, and the switch shows off and cannot be flipped. The tag's tooltip says why, and whether the customer's own switch is on, which is whether they come back with the reseller;
- their subscription page says they are **inactive**, without saying why.

The same happens by itself when the date passes or the traffic runs out. If the panel cannot read the resellers' standing for a moment, during a database hiccup for instance, it keeps the last answer rather than letting paused customers back on.

### What the reseller can do meanwhile

| | Can sign in | Can see their customers | Can change anything |
|---|---|---|---|
| Switched off | **no**: they are told *your account has been switched off*, and signed out of open sessions | | |
| Term ended, or traffic used up | yes, to see why and pay | yes | **no**: every change is refused with the reason |

"Every change" includes the ones that would store value up for when they are renewed: new customers, extending, raising a quota, resetting traffic, bulk and group actions, imports, new devices, and moving customers between servers.

## Many at once

Tick the box on each reseller, or the one in the header for everything the filters show. The toolbar then reads *n selected*, with **more** and **Delete**:

| Action | What it does |
|---|---|
| Switch on, Switch off | Switching off asks first and says how many customers go off. It signs the resellers out, exactly as switching one off does. |
| Extend term | Adds days to each running term. A term that has ended starts again from today; a term on hold gets the days added to the hold; a reseller with no end date stays without one. |
| Start their allowance again | Each reseller's traffic counts from zero again. Their customers' own usage is not touched. |
| Set traffic allowance, Set user limit | The same value for all of them. Empty is no limit. |
| Add servers, Remove servers | Added to, or taken from, what each already has. Customers on a server taken away keep working. |
| Delete | Asks, as for one reseller, whether to keep their customers under you or delete them too. |

Every reseller in a selection goes through the same checks as when changed alone. One that cannot be changed does not stop the rest: the answer says how many changed, and names each one that did not, with the reason. The owner's own account is never part of a selection, and a panel administrator has no ceiling to extend or set. Only what the filters show can be selected, and narrowing the list drops whatever it hides.

## Moving one under another admin

The owner can move a reseller, with every customer they hold, under another admin, from an admin back to directly under the owner, or the other way. Press the two arrows on the reseller's row, choose where they go, and read what the dialog says it will do before pressing **Move**. The row names the admin each reseller is under.

- **Customers:** nothing they hold changes. Links, passwords, servers and plans stay, and nobody is disconnected. The new admin sees and manages them from then on; the old one no longer does.
- **Users:** the number the reseller was given is taken from the new admin and goes back to the old one. With consumable users only the unspent ones go back. A reseller counted differently from the new admin is counted their way from then on.
- **Traffic:** what is used after the move counts to the new admin. **Count past usage too** adds what the reseller has used so far. The old admin keeps what was already counted to them.
- **Servers:** the reseller keeps theirs, even ones the new admin does not have. The dialog says how many.

The move is refused, and nothing changes, when the new admin is paused, has not got the users free, or has a user ceiling while the reseller has none. The reseller's password and API tokens stay as they are: if the old admin knew them, change the password and revoke the tokens.

## Removing one

You are asked what becomes of their customers, because both answers are expensive to get wrong:

- **Keep them, under me:** the plans stay live, and every configuration people hold keeps working. Only who administers them changes.
- **Delete them too:** what the reseller sold stops, and the customers' addresses go back to the pools.

Either way their customers leave the reseller's group. The group itself goes only if nothing else is filed under it, so a group you share with customers of your own stays. A node that was reserved for them goes back to the shared pool rather than being deleted.

## What holds this up

The separation is not the menu. Every endpoint checks for itself. A reseller's reads and writes of customers are narrowed to their own by the database, on a rule registered once rather than a condition written out per query, so a path nobody has thought of yet is narrowed too.

A device is reached through its customer. Removing one, or reading its configuration, first asks whether its customer is one the reseller can see, and answers *not found* when it is not. That is the same answer an id that does not exist gets, so counting through ids learns nothing.
