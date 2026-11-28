---
description: "Take the panel, its customers and its keys to another server without reissuing a single config."
---

# Move the panel to another server

This walkthrough moves a panel, with every customer, key and account, to a new server. Because the interfaces' keys and ports live in the database, a restored panel is the same panel to every customer: nobody needs a new config file, only, at most, a new address.

## Steps

1. **Back up the old server.** **Overview → Backup & Restore → Download backup**, or on the server `w-ui backup` → **1. Create a backup**. Copy the file to your computer:

   ```bash
   scp root@OLD_IP:/var/backups/wui/wui-backup-* .
   ```

   If the archive is encrypted (`.enc`), have the backup password at hand.

2. **Install W-UI on the new server** as usual ([Install](/guide/install)). Its port, URL path and certificate are its own: a restore never changes how the panel is reached, so they do not have to match the old server's.

3. **Set the backup password** (encrypted archives only): on the new panel, **Settings → Backups → Backup password**, the same as the old one.

4. **Restore.** On the new panel, **Overview → Backup & Restore**, leave **Keep this server's addresses** as you want it (step 6), press **Choose a file**, pick the archive and confirm **Restore**. Or copy it over and run `w-ui backup` → **2. Restore from a backup**. The panel checks the archive, saves what is there now, restarts on the restored data, and the page reloads once it is back.

5. **Sign in with the old server's administrator**: the accounts come from the archive.

6. **Addresses.** **Keep this server's addresses** is on by default: each tunnel keeps the endpoint this server already has. On a fresh new server with no tunnels yet, the archive's endpoints stay. Then:
   - if customers' configs carry a **domain**, point its DNS record at the new address;
   - if they carry the **old IP**, edit each interface's **Endpoint** (and each host on the Hosts page) to the new address. Customers re-fetch through their subscription link.

7. **Certificate.** The new server keeps its own. If customers reach the subscription through a domain, issue a certificate for it here ([A certificate for a domain](/examples/ssl-domain)); for the IP, see [A certificate for the IP](/examples/ssl-ip).

8. **Open the tunnel ports** in the new server's firewall and the provider's ([Ports and firewall](/operations/ports-firewall)).

## Check it worked

- The Customers page shows the same customers and usage.
- `wg show` on the new server lists the same peers' public keys.
- A customer's device connects (after the DNS change, or after refreshing the subscription), and its handshake appears in the panel.

::: warning
Do not unpack the archive by hand. Its paths are relative to the data directory, so `tar … -C /` puts the database where the panel never looks, and it skips the checks and the clean-up a restore does.
:::

The old server can stay up during the switch. Both enforce the same limits from the same data, and a customer on either is counted on that one. Shut it down once customers have moved.
