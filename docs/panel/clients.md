---
description: "Customers. One client is one plan, an allowance, a time and a number of users, on one or more interfaces; each user has a file of their own that works on one device at a time."
---

# Clients

A client is one customer and the plan they bought: how much traffic, for how long, for how many users, on which interfaces. Each user of a plan gets a file of their own, with its own key and address on every interface the customer is on, and each file works on one device at a time.

This page covers everything on **Clients**: the summary and filters, every column of the table, every action on one customer and on many, each field of the client form tab by tab, handing customers to another operator, the customer's own page with its device grid, and how plans end, renew and limit their devices.

The page refreshes itself every 3 seconds, and pauses while a form, a QR window or a confirmation is open.

::: tip Terms used on this page
- A **plan** is what the customer bought: an allowance of traffic, a length of time, and a number of users.
- A **user** is one person on the plan. Each user gets their own **file**: a configuration that an app (WireGuard, OpenVPN and so on) imports to connect.
- A **subscription link** is one web address per customer. Opened in a browser it shows their usage and files; added to an app it keeps the files up to date by itself. See [Subscription page](/panel/subscription).
- An **interface** (shown as a *server* in the form) is one tunnel listener on this server or a node; see [Interfaces](/panel/interfaces).
:::

## Your first customer, step by step

1. Make sure at least one interface exists. Until one does, **Add Clients** is greyed out.
1. Press **Add Clients**. The form opens on **Basics**.
1. Type a **Name**, or press ↻ for a random one.
1. Pick a preset, such as **30GB · 30d · 1**, or fill in **Data allowance**, **Users** and **Valid for** yourself.
1. Under **Servers this customer can use**, pick the interfaces they may connect to.
1. Press the save button at the foot of the form.
1. On the new row, press **QR Code** and send the customer the subscription link, or let them scan the QR code with their app.

::: tip Defaults
A new customer's form starts from the defaults set under *Settings*: data allowance, length, users, speed limit and renewal. Set them once and every new customer starts from your usual plan. Editing an existing customer never applies them.
:::

## For a reseller: Your account

A [reseller](/panel/operators) sees a strip above everything else, with what they bought and what is left of it:

| Item | What it shows |
|------|---------------|
| **Users** | Users sold against the limit; each customer counts for the users their plan is for. Orange when the limit is reached. |
| **Traffic left** | What is left of the reseller's own allowance, which their customers spend between them. Orange from 80% used, red when spent. |
| **Time left** | Days until the reseller's term ends. Orange in the last week, red when it has ended. |

When the reseller is switched off, their term has ended or their allowance is spent, a line under the strip says so and why. Their customers are paused until it is put right, and nothing can be added or changed meanwhile.

## The summary card

Six figures, each with a coloured dot, two per row on a phone:

| Figure | Counts |
|--------|--------|
| **Clients** | Every customer. |
| **Online** | Customers with traffic moving right now (see [Online](#online)). |
| **Ended** | Customers out of data plus those past their date. |
| **Depleting** | Active customers who have used 80% or more of their allowance: the moment to sell a renewal. |
| **Disabled** | Customers switched off by hand. |
| **Active** | Customers whose plan is running. |

When no interface exists yet, a yellow notice says so, with a link to create one, and **Add Clients** stays greyed out until there is one. A reseller who has not been given any interface is told to ask the owner for one.

## The toolbar

| Control | What it does |
|---------|--------------|
| **Add Clients** | Opens the [client form](#the-client-form). Once customers are ticked it is replaced by how many are selected, and its × clears the selection. |
| **more** | The [more menu](#the-more-menu). Its items depend on whether customers are selected. |
| **Delete** | Shown only with customers selected: deletes them after a confirmation. Deleting five or more asks you to type how many. |

### The filter bar

| Control | What it does |
|---------|--------------|
| **Search** | Matches the name and the note, as you type. |
| **Filter** | Opens the [filter panel](#the-filter-panel). A badge shows how many kinds of filter are on, and each shows as a chip under the bar; a chip's × removes just that filter. |
| **Sort** | Oldest first (the default, so a customer keeps their place as others are added), Newest first, Recently updated, Recently online, Name A→Z, Name Z→A, Most traffic, Highest remaining, Expiring soonest. |
| **Clear all** | Shown while anything narrows the list: clears the search, every filter and the group filter at once. |
| *shown of total* | How many customers the filters match, out of all of them. |

Clicking a group chip in the table filters the list to that group.

### Selecting across pages

Ticking the box in the table's header selects the customers on this page. When there are more, a line offers **Select all N customers**, or with a filter on, **Select all N customers that match**, which selects every one of them on every page. Changing the search or a filter afterwards clears such a selection, so an action never reaches customers you can no longer see.

## The filter panel

**Filter** opens a side panel. Every part narrows the list together with the others; inside one part, several choices mean *any of them*.

| Part | Narrows to |
|------|-----------|
| **Status** | Active, Depleting, Out of data, Expired, Disabled, Online; tick any number. |
| **Protocol** | Customers on the chosen protocols, VPN or proxy; tick any number. |
| **Interfaces** | Customers on any of the chosen interfaces. |
| **Groups** | Customers in any of the chosen groups. |
| **Expires** | An end date from … to …; either end may be left open. |
| **Traffic** | Used traffic from … to … GB. |
| **Renews** | All, renewing, or not renewing. |
| **Note** | All, has a note, or has none. |

**Clear all** in the panel clears it, and **Done** closes it.

## The table

| Column | What it shows |
|--------|---------------|
| ☐ | Tick to select. |
| **Actions** | QR Code · Client Information · **New keys and link** · Reset Traffic · Edit · Delete, each described [below](#row-actions). |
| **Enabled** | A switch to turn the customer on or off. It cannot be switched while the plan has ended, out of data or expired, because the panel switched it off and more traffic or time is what brings it back; nor while the reseller who sold it is paused. |
| **Online** | The customer's state: **Online** (green, with a dot), **Offline**, **Disabled**, **On hold** (a plan waiting for its first connection), **Depleting** (80% used or more), **Out of data**, **Expired**, or **Paused** (their reseller is switched off or ran out; hover for why, and for what happens when the reseller is back). Hover any other state for when they were last online. |
| **Client** | The name, a link to the [customer's page](#the-customer-page); then connections in use now / users allowed, red when over; then the note. |
| **Groups** | Shown when any group exists. The first group as a chip, and *+N* for the rest, named on hover. Click a chip to filter by it. |
| **Attached interfaces** | The first interface the customer is on, orange for OpenVPN, purple for L2TP/IPsec and gold for the rest, then *+N* for the others, named on hover. |
| **Traffic** | Used, a bar, and the allowance (∞ for none). Hover for upload ↑ and download ↓. The bar is green, orange from 80%, red when the allowance is used, grey while switched off, and a purple wash for an unlimited plan. |
| **Speed** | What the customer is moving right now, ↑ up / ↓ down per second, averaged over the last few seconds from the kernel's own counters. "—" while they move nothing. A customer on a node shows that node's last report, about every 20 seconds. |
| **Remaining** | Traffic left: green, orange from 80% used, red when none is left, ∞ for an unlimited plan. |
| **Duration** | Time left: green, orange in the last 3 days, red once passed, ∞ for no end date; hover for the exact date. A plan waiting for its first connection shows its length, such as **30d**, in blue. |

Below the table are the total, the pages and, past ten customers, the page size: 10, 25, 50, 100 or 200 per page, starting from *Settings → Pagination Size*.

### On a phone

The table becomes a list of cards. Each card has the tick box, a coloured status dot, the name (a link to the customer's page), **Ended** or **Depleting** when it applies, ⓘ for Client Information, the switch, and ⋮ for QR Code, New keys and link, Reset Traffic, Edit and Delete. Below are the note, the traffic bar and, while they move something, the speed.

### Online

A customer is online while one of their files has had traffic moving within the last 75 seconds, on any server. The panel looks every 2 seconds, so a device that connects shows within a few seconds. A WireGuard app with keepalive on sends something every 25 seconds, so an idle but connected phone stays online; one that has sent nothing for 75 seconds is offline.

## Row actions

| Action | What it does |
|--------|--------------|
| **QR Code** | A window with the subscription link first, then one tab per interface. Inside an interface, pick the user, as buttons while there are few and as a list past four, to see their QR code; for a tunnel that signs in with a username, their sign-in too. Each code can be copied or saved as a picture. A ShadowTLS or MASQUE file has no code: copy or download it; see [Links and apps](/panel/proxies#links-and-apps). |
| **Client Information** | Everything about the customer in one window: status, switch, traffic, remaining, duration, groups, note, Telegram ID, subscription ID, users, attached interfaces, last online, when created and updated, the subscription link, in a plan for several [each user's own link](/panel/subscription#each-user-s-own-link) with its tunnels, usage and a **New link** button, and each user's file for every tunnel, to copy, download or show as a QR code. **IP Log** lists each file with its address inside the tunnel. |
| **New keys and link** | After a confirmation, issues the customer fresh credentials for every file, a new WireGuard key pair and preshared key and a new password for each sign-in, and a new subscription link. Whatever was copied, forwarded or sold on stops working within seconds, and the customer needs the new link. The addresses, file and user names, usernames, the plan and the usage are kept. |
| **Reset Traffic** | Sets the customer's used traffic back to zero. A customer cut off for running out is back at once. |
| **Edit** | Opens the client form for this customer. |
| **Delete** | Deletes the customer after a confirmation. Every file they hold stops working at once, their addresses go back to the pool, and their usage is gone. There is no undo. |

## The more menu

**With nothing selected:**

| Item | What it does |
|------|--------------|
| **Add Bulk** | Creates many customers at once; see [Add Bulk](#add-bulk). |
| **Export clients** | Downloads every customer as a JSON file, `wui-clients-DATE.json`: names, notes, groups, allowances, usage, end dates, users, speed limits, renewal and state. It carries no keys; it records who was sold what. |
| **Import clients** | Use **Choose a file** for a file an export saved, or paste it, the whole file or just its list of customers, to create them again. Pick the interface they go on, and what to do with a name that already exists: skip it (the default, which leaves the customer here as they are), import it beside them with a number added, or replace that customer's plan while keeping their files. The result says how many were created, replaced, skipped and failed, and why for the ones that failed. Every customer it makes gets new keys, so files from the old server do not work here; give customers their new links. Usage is not carried over. |
| **Reset all client traffic** | Sets every customer's used traffic back to zero, after a confirmation. |
| **Add or remove time** / **Add or remove traffic** | Greyed out, because they work on a selection. Tick customers first. |
| **Delete depleted** | Deletes every customer who is out of data or past their date, after a confirmation that says how many. |
| **Delete unattached clients** | Deletes every customer who is on no interface at all. |

**With customers selected:**

| Item | What it does |
|------|--------------|
| **Add servers to the users** | Adds the interfaces you choose to every selected customer. Each gets a file per user on each new interface, and their link picks them up. Anyone it cannot be done for, because no addresses are left on that interface for example, is named with the reason. |
| **Remove servers from the users** | Removes the interfaces you choose from every selected customer. A customer who would be left with no interface is refused and named. |
| **Add to group** | Puts every selected customer into a group: pick one or type a new name. |
| **Ungroup** | Takes every selected customer out of all groups. |
| **Enable** / **Disable** | Switches every selected customer on or off. A plan that has ended is cut off again within a tick: it needs more traffic or time, not the switch. |
| **Add or remove time** | See [Adding or removing time and traffic](#adding-or-removing-time-and-traffic). |
| **Add or remove traffic** | The same, for traffic. |
| **Set traffic limit and reset cycle** | Sets one allowance, with its unit, and one renewal cycle on every selected customer. A field left blank is not changed. |
| **Reset Traffic** | Sets the used traffic of every selected customer back to zero, after a confirmation. Anyone out of data is back on. |
| **New keys and link** | New keys and a new link for every selected customer, one after another. Five or more ask you to type how many. A customer that fails is named, and the rest are still done. |
| **Sub links** | Every selected customer's subscription link, one per line, to copy. A customer whose link cannot be read is listed by name with a dash. |
| **Move to operator** | Hands every selected customer to another admin or reseller; see [Handing customers to another operator](#handing-customers-to-another-operator). |

## Adding or removing time and traffic

**more → Add or remove time** and **more → Add or remove traffic** change every selected customer at once. With nothing selected, nothing happens.

The window has **Add / Take back** and three fields: **months, days, hours** for time, where a month is 30 days and a day 24 hours, and **TB, GB, MB** for traffic, in 1024s as the panel shows sizes. As you type, the panel works out what will happen to exactly this selection and shows it before anything is applied: how many change, how many come back on, how many stop, and how many are left alone and why. Taking back from five or more asks you to type how many.

| Customer | Time | Traffic |
|---|---|---|
| No end date / no traffic limit | Left as they are | Left as they are |
| Running | Their own end date moves | Their allowance moves; what they used stays |
| Ended by date | Their own end date moves: ended 5 days ago and given 2, still ended; ended a day ago and given 2, one more day | The allowance moves; still ended by date |
| Out of traffic | The date moves; still out of traffic | Back on when the new allowance is above what they used |
| Switched off | Gets it, stays off | Gets it, stays off |
| Starts on first connection, not connected yet | Left alone, unless **Also customers who have not connected yet** is ticked: then the plan gets longer, to the hour, and still starts on first connection | The allowance moves |
| Taken back | Can end a plan | Stops at what the customer has used, never below it, and never at no limit |

A reseller's selection reaches only their own customers.

## The client form

**Add Clients** and ✎ open the same form, titled **Add client** or **Edit client**. It has three tabs, **Basics**, **Credentials** and **Links**, and for the owner and an admin a fourth, **Transfer**. A value the server refuses is shown under its field, and the form switches to the tab that field is on. The **?** beside a label explains it on hover.

The form checks a few things itself before sending anything:

| Message | Why |
|---|---|
| *Give the customer a name.* | **Name** is empty. |
| *Choose at least one server.* | No interface is picked. |
| *A plan on hold needs a number of days.* | **On hold** is on but the length is empty or 0. |
| *8 to 64 characters: letters, digits, - and _.* | The **Subscription ID** is malformed. |

For an operator with a user ceiling, a line beside the save button says what saving costs before you press it: *This takes N of your users.* with **Seats at once**, or *This spends N units.* with **Units spent**; see [Resellers](/panel/operators#how-users-count).

### Basics

For a new customer, **Presets** fill in the plan in one click: 30 GB · 30 days · 1 user, 50 GB · 30 days · 2 users, 100 GB · 30 days · 3 users, or 200 GB · 60 days · 3 users.

| Field | What it is | Limits |
|-------|------------|--------|
| **Name** * | The customer's name; ↻ draws a random one. Their files are named after it. | Up to 64 characters in the form, no line breaks. Names need not be unique, but importing goes by name. |
| **Data allowance** | Traffic for the whole plan, across every interface, in MB, GB or TB. | Empty or 0 is unlimited, on an edit too: clearing it removes the limit. |
| **Users** | How many people the plan is for. Each gets a file of their own, and each file works on one device at a time. Raising it issues the missing files at once; lowering it removes the newest, so the oldest keeps working. | 0 to 50. Empty or 0 is one file with no device limit. A [reseller](/panel/operators) with a user limit must give 1 or more. |
| **Valid for** | How long the plan runs from now, in hours, days or months. On an edit the box shows the time left, and the hint under the tab reads *Counted from now, so saving restarts the countdown.* | Empty or 0 never expires, on an edit too. Saving a value starts the countdown again from now. |
| **On hold** (*Start when they first connect*) | The plan waits until the customer first connects, then runs for its length. The field above becomes **Expire days**: how long it runs once started. | A plan that waits needs a length. |
| **Speed limit** | A cap on the customer's download speed, in Mbit/s. Upload is not limited. | 0 is no limit. |
| **Renews** | Never, Daily, Weekly or Monthly. A plan that renews gets its traffic back each period; see [Renewing plans](#renewing-plans). | |
| **Telegram ID** | The customer's numeric Telegram user ID. With the [bot](/panel/telegram) on, they can ask it for their links and usage. | 0 is none. |
| **Bale ID** | The same for Bale: the customer's numeric Bale user ID, for the [Bale bot](/panel/telegram#the-bale-bot). | 0 is none. |
| **Note** | Anything to remember about them; it is searchable. | Up to 256 characters in the form. |
| **Groups** | Labels to sort customers by: a reseller, a region, a plan. Pick existing ones or type a new name. | A customer can be in several. |
| **Servers this customer can use** * | The interfaces the customer is on, with **Select all** and **Clear all**. Below it, how many addresses are left on the chosen interfaces. | At least one. A reseller sees only the interfaces they were given. |
| **Enabled** | Off creates the customer switched off, or keeps them off. | |

### Credentials

| Field | What it is | Limits |
|-------|------------|--------|
| **Replace a user's keys** | Editing only. One line per user, with a button for each kind of file the customer holds: **WireGuard**, and **OpenVPN**, **L2TP** or **PPTP** when the customer is on such an interface. It issues that one user new credentials for that one kind of file, at once; their other files, the other users and the link are untouched. What the old file held stops working within seconds. | |
| **Sign-in** | Shown when the customer is on a tunnel that signs in with a username and password: OpenVPN, L2TP/IPsec, IKEv2, OpenConnect or PPTP. its title names the kinds, such as **OpenVPN login** or **OpenVPN / IKEv2 login**. One row per user (User 1, User 2, …), each with a username and a password and ↻ to generate either. Empty fields are generated. On an edit the rows start with the current usernames, and a blank password keeps the current one. The same sign-in works on every such tunnel the customer is on, is carried inside that user's file where the protocol allows, and is shown on the subscription page, masked for L2TP, PPTP, IKEv2 and OpenConnect until a copy button fetches it. | Username 3 to 48 characters of letters, digits and `- _ . @`, unique per interface, and two users cannot share one. Password 6 to 64 characters, no spaces; for L2TP, also no quotes, `#` or backslash. |
| **Subscription ID** | The secret part of the customer's subscription link. Type one to keep a link a customer already has, or ↻ for a new one. Changing it stops the old link. | 8 to 64 characters: letters, digits, `-` and `_`; unique. |
| **Devices** | Editing only: the files the customer holds. Extra files are added and removed on the customer's page. | |

With no tunnel that signs in by username, the tab says WireGuard devices sign in with the keys the panel makes for each device, and there is nothing to set.

### Links

For an existing customer: the subscription link, to copy or open in a new tab. A new customer's link appears once the customer is created (*Links appear here once the customer is created.*). When subscriptions are switched off in *Settings*, the tab says *Subscriptions are switched off under Settings.* The files themselves are in **Client Information**, the ⓘ button on the row.

### Transfer

Shown to the owner and to an admin. **Belongs to** picks the operator this customer is counted under, with **Count past usage too**. Saving the form with another operator hands the customer over in the same change, all or nothing. What a handover does is described [below](#handing-customers-to-another-operator).

## Handing customers to another operator

An **operator** is anyone who signs in to the panel to sell: the owner, an admin or a reseller (see [Resellers](/panel/operators)). A customer can be handed to another admin or reseller: one at a time from the **Transfer** tab of the client form, or a selection at once with **more → Move to operator**.

**Who may:** the owner, any customer to any admin or reseller, or back to themselves; an admin, only within their own tree, between themselves and the resellers they created. A reseller hands nothing on.

- **The receiver** is picked from a searchable list. Each operator carries a tag with their role, *Panel administrator* or *Reseller*, and you can search by name or role.
- **The preview** says what will happen before anything does: how many customers move, how many users it takes from the receiver, and how many servers are added and removed. Receiving a customer is a sale to the receiver, so their users are taken and their [sales rules](/panel/operators#sales-rules) apply; without the users, the move is refused.
- **Count past usage too:** off, only what the customers use from now on counts against the receiver's traffic. On, what they used before the move counts too.
- **Servers:** the customers are put on the receiver's servers, kept where the two overlap, added where they were missing, and taken off the ones the receiver does not sell. Handed to the owner, or to an admin who sells every server, they keep what they have.
- **Groups:** they leave the giver's groups, so the giver no longer sees them anywhere.

Their link, keys, passwords, plan and history are not touched, so nobody is cut off by a move.

### Move customers, step by step

1. Tick the customers on the Clients page.
1. Open **more → Move to operator**.
1. In **Belongs to**, search for the receiver by name or role.
1. Read the preview: *N customers move*, *takes N users from …*, *servers: A added, R removed*.
1. Decide on **Count past usage too**, then press **Move**.

If the receiver has too few users free, the move is refused with how many it needs, and nothing changes.

## The customer page

Click a customer's name to open their own page. It shows their state, traffic, allowance, users, renewal and end date, with **Enable/Disable**, **Reset Traffic** and **Delete**, and then their **Devices** as a grid: a row for each user and a column for each server.

- The row says whether the user is online now, or when they were last seen. Online is read from the panel's live sessions, on every protocol and node, the same way the customer list decides it.
- Each cell is that user's file on that server: whether it is connected now, its address, its QR code and its download. A dash means the user has no file there.
- **Add** issues an extra file with the name you give it, such as *Phone* or *laptop*, on every interface the customer is on. A customer can hold at most 64 files.
- The delete button at the end of a row removes that user from every server at once. Their files stop working, their addresses go back to the pool, and the customer's other users are kept.
- **Download all** saves every file in one zip.

## Add Bulk

**more → Add Bulk** creates up to 200 customers in one go, each with their own keys, files and subscription link, all on the same plan.

| Field | What it is |
|-------|------------|
| **Quantity** | 1 to 200. |
| **Name method** | **Random**: a random handle each. **Prefix + number**: your prefix with a running number from **Start from** (`shop1 … shop50`). **Prefix + random + postfix**: your prefix, a random handle and your postfix. An example of the first and last name is shown as you type. The prefix and postfix together are at most 48 characters. |
| The plan | Data allowance, Users, Valid for or On hold, Speed limit, Renews, Groups, the interfaces and Enabled, as in the client form and the same for every customer created. |

If one cannot be created, those made before it are kept, and the message says how many were.

## Renewing a customer, step by step

1. Find the customer: click the **Expired** or **Out of data** tile on Overview, or use **Filter → Status**.
1. Press ✎ and give **Valid for** a new length, or a larger **Data allowance**. Or press **Reset Traffic** to give back the same allowance.
1. Save. A customer cut off for time or traffic is back within a tick; nothing needs to be sent to them, because their files and link have not changed.

For many at once, tick them and use **more → Add or remove time** or **Add or remove traffic**.

## Statuses

| Status | Meaning |
|--------|---------|
| **Active** | The plan is running. |
| **Disabled** | Switched off by hand. |
| **Out of data** | The allowance is used. The panel switches the customer off within a tick, and more traffic, a reset or a renewal brings them back at once. |
| **Expired** | The end date has passed. The panel switches the customer off within a tick, and more time brings them back at once. |

Anything but Active has its files taken out of every server; nothing is deleted.

Two more states come from outside the customer: **On hold**, a plan waiting for its first connection, and **Paused**, when the reseller who sold it is switched off, past their term or out of traffic. A paused customer comes back by themselves when their reseller does, if their own switch is on; see [Resellers](/panel/operators#switching-one-off).

::: warning Delete cannot be undone
Deleting a customer removes their files, addresses and usage at once. To stop someone temporarily, switch them off instead: their files and link come back exactly as they were when you switch them on.
:::

## Renewing plans

A plan with **Renews** set to Daily, Weekly or Monthly gets its traffic back at the start of every period: what the customer used goes to zero, and a customer cut off for running out is back on at once. The allowance, the end date and the switch are not touched, so a plan that renews monthly and ends in three months renews twice and then ends. A switched-off customer's usage is renewed too, and they stay off.

Periods are counted from the last renewal or the last time the traffic was reset. Before the first, they count from when the plan started (its first connection, for a plan that waited) or was created. A renewal keeps the plan's own day: a plan sold on the 10th renews on the 10th, even if the panel was off that day, and the renewal is applied within a minute of it.

## Start on first use

A plan can be sold as "30 days from the first connection" instead of a fixed date. Switch on **On hold** and give **Expire days**. Until the customer connects, the state reads **On hold** and the duration shows the days in blue. At the first connection the countdown begins and the end date appears.

## Users and devices

A plan is for a number of **users**, one by default. Each user gets a file of their own, `Roya.conf` for a plan of one and `Roya-user-1.conf`, `Roya-user-2.conf`… for more, on every interface the customer is on, and each file works on **one device at a time**. A two-user plan is two one-user plans that share an allowance and an end date.

The limit is enforced live, across every server. Every 2 seconds the panel looks at which files have traffic moving and where it comes from. A file used from two places at once, its address flipping back and forth, is over its one device; more files live than the plan has users is over the plan. Either way, the newest is **held off for two minutes**: a WireGuard device is removed and comes back by itself when the hold ends, and a session on a tunnel that signs in is ended. A phone moving from Wi-Fi to mobile data changes address once and is not held. Behind a relay, where every device arrives from one address, the port the relay gives each connection tells them apart. The log says `connection limit reached; device held off`, with the customer, the file and until when.

## Device files

A file is named after the customer: `Hossein.conf` or `Hossein.ovpn` for a customer with one, `Hossein-laptop.conf` when they hold several, in whatever script the name is written. A WireGuard app takes the tunnel's name from the file and allows 15 characters, so a `.conf` name is shortened to fit.

## Sign-ins

OpenVPN, L2TP/IPsec, IKEv2, OpenConnect and PPTP sign in with a username and a password rather than a key, and each user of a plan signs in as themselves. The API takes the sign-ins as `openvpnUsers: [{username, password}, …]`, in the plan's order of users; the older `openvpnUsername` / `openvpnPassword` pair still sets user 1.

## New keys, and the link on its own

**New keys and link** on a row replaces everything: every file and the subscription link. To replace one user's file on its own, use **Replace a user's keys** on the client form's Credentials tab. To change only where the files are fetched from, change the **Subscription ID**: that stops the old link, but a file that leaked keeps working until its keys are replaced.

From the API: `POST /api/clients/{id}/rotate-keys`, with `accountIds` to replace only the named files. A password that changes also ends the session that signed in with it, so the change takes effect now rather than at the next reconnect.
