---
description: "Labels on customers, such as a reseller, a region, a plan or a batch, for filtering the customer list and acting on everyone with a label at once."
---

# Groups

This page covers **Groups**: what a group is, the figures and table on the page, every item of a group's menu, how groups appear on the Clients page, how resellers' groups are kept apart, and the API.

A group is a label on customers: a reseller's batch, a region, a plan tier, a trial. Use it to filter the customer list, and to act on everyone carrying the label at once: extend them, top them up, reset them, or switch them on or off.

A group holds a name and a note, nothing else. It gives its members no plan of its own, and a customer put into a group keeps their own allowance, end date and users.

A customer can be in **several groups**, say a reseller's, a region's and a plan tier's, so the groups' counts can add up to more than the number of customers.

::: tip Example
You sell a summer promotion to 40 people. Put them all in a group named `summer`. In August, open the group's menu and choose **Extend validity** with 7 days: all 40 get a week more, each counted from their own end date.
:::

## Create a group and fill it, step by step

1. Press **Add group**, type a **Group** name and, if you like, a **Note**, and save.
1. Open the group's ☰ menu and choose **Add customers to group**.
1. Search, tick the customers, and press **Save**.

You can also do it from the Clients page: tick customers and choose **more → Add to group**, or type a new group name straight into a customer's **Groups** box.

::: tip Name rules
A group name is trimmed of spaces at the ends and is at most **64 characters**. Names are matched **without regard to case**, so `Trial` and `trial` are the same group; the first spelling you used is the one kept. Create a second group with a name that only differs in case and the panel refuses it: *a group called "trial" already exists*. A name over the limit is refused with *group names are limited to 64 characters*.
:::

## Extend or top up a batch, step by step

1. Open the group's ☰ menu.
1. For more time, choose **Extend validity**, type a number into **Days to add**, and save. Every member with time left keeps it; anyone already past their date is counted from today and switched back on.
1. For more data, choose **Set allowance**, type a number of GB (leave it empty for unlimited), and save. Anyone who was out of data and now has room is switched back on.
1. To start the month over without touching the allowance, choose **Reset usage**: every member's counter goes back to zero.

Each action reports how many customers it changed (*Applied — N*). Actions that act on members are greyed out while the group has nobody in it.

## The strip

| Figure | What it is |
|--------|------------|
| **Groups** | How many groups exist. |
| **Grouped clients** | How many customers are in at least one group. |
| **Up / Down** | What the grouped customers have sent and received. |
| **Traffic** | The two together. |

## The table

**Add group** creates an empty group with a **Group** name and an optional **Note**. A group can exist before anyone is in it.

| Column | What it shows |
|--------|---------------|
| **Actions** | ☰ opens the group's menu; ✎ renames it. |
| **Group** | The name. Click it to open the Clients page filtered to this group. |
| **Customers** | How many customers carry it. |
| **Upload** / **Download** | What its members have sent and received. |
| **Traffic used** | The two together. |

## The group menu

Items that act on members are greyed out while the group is empty. The items below the line cannot be undone.

| Item | What it does |
|------|--------------|
| **Extend validity** | Adds **Days to add** to each member's own end date, so anyone with time left keeps it. Anyone already past their date is counted from today and is back on. Members with no end date, on a plan that never ends or one waiting for its first connection, are left alone. A negative number takes days away. |
| **Set allowance** | Gives every member the same allowance, in GB; empty means unlimited. Anyone who was out of data and now has room is back on. |
| **Reset usage** | Sets every member's used traffic back to zero. Anyone out of data is back on. |
| **Enable** / **Disable** | Switches every member on or off. A plan that has ended is cut off again within a tick: it needs more traffic or time, not the switch. |
| **Add customers to group** | A list of the customers not in the group, with search. Tick them and **Save**. |
| **Rename group** | Asks for a **New name**. Renaming onto a group that already exists merges the two. |
| **Take customers out** | A list of the members, with search. Tick them and **Save**. They leave this group only and keep their others. |
| **Dissolve group** | Takes everyone out of the group and leaves it empty. The customers are kept. |
| **Delete all clients** | Deletes every customer in the group, with all their files. This deletes the people, not just the label. |
| **Delete group** | Removes the group. Its customers are kept and simply lose this label. |

The three items below the line each ask first, so a slip of the pointer lands on the separator, not on a delete:

- **Take customers out** and **Dissolve group** confirm with *Everyone is taken out of it and the group is emptied* — reversible, since the customers are kept.
- **Delete all clients** opens **Delete every customer in this group?** and, because it removes paying customers rather than a label, makes you **type the group's name** before the button turns on. It warns that it deletes their configurations and their usage and cannot be undone.
- **Delete group** confirms with *The group is removed. The customers in it are not*, and reports how many customers were ungrouped.

::: danger Delete all clients deletes people
**Delete all clients** deletes every customer in the group and every file they hold, and cannot be undone. To remove only the label, use **Delete group** or **Dissolve group**.
:::

## Groups on the Clients page

- The **Groups** column shows a customer's first group, and *+N* for the rest. Click one to filter the list to it.
- The client form's **Groups** box is a picker. Choose groups that exist, or type a new name and press Enter, or pick *Add "name"*, to start one on the spot. The × on a chip takes the customer out of that group only.
- **more → Add to group** and **more → Ungroup** act on the selected customers. **Groups** in the filter panel narrows the list to any of the chosen groups.

## Resellers

A [reseller](/panel/operators) has groups of their own. Names are unique per operator, so two resellers can each have a "trial" group without seeing each other's.

Every customer a reseller creates is also put in the group the owner named for that reseller. The reseller never sees that group and cannot rename it, delete it or take a customer out of it, so filtering by it tells the owner whose customers these are.

## From the API

A customer carries `groups`, a list. The older `group` field still works and means a list of one. `POST /api/groups/assign` takes `{group, ids, remove}`.
