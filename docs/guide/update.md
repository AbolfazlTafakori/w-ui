---
description: "Update W-UI in place without losing data or disconnecting WireGuard customers, try the dev build, go back to an earlier version, uninstall safely, and where backups live."
---

# Updating and uninstalling

This page explains how to move W-UI to a newer version, what an update keeps and what it checks, how to try the rolling development build, how to go back to an earlier release, and how to remove the panel without losing your customers' data by mistake.

## Update

There are four ways, and they all do the same thing:

| Way | How |
|-----|-----|
| The menu | Run `w-ui` and choose **2. Update**, then confirm |
| One command | `w-ui update` |
| Without the menu | `bash <(curl -fsSL https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/update.sh)` |
| From the panel | The panel's **Update** button (the panel downloads and checks the release; `wui-update.path` installs it as root) |

### What an update does

1. Finds the latest release with a build for your architecture and shows `installed:` and `available:`.
2. Downloads it and checks it against the release's `SHA256SUMS`. A mismatch stops the update.
3. Checks the release's **signature** with the key built into your installed panel. A build this project did not sign is refused: `signature check failed: the download is not a build this project signed`. An older panel that cannot check signatures says so and relies on the checksum.
4. Replaces `/usr/local/bin/wui` and the `w-ui` command, refreshes the helper units, makes sure L2TP/IPsec and the proxy cores are installed (left off until used), installs the agent units of the [proxy inbounds](/panel/proxies#on-the-server), and restarts the panel.
5. Prints the panel's settings and an **Access URL**.

### What it keeps

**It asks nothing.** The port, the URL path, the certificate, the database, the administrator, your settings, customers and keys all stay. `/etc/wui/install-result.env` is left as the install wrote it, and no new API token is made.

WireGuard customers stay connected through the restart: their tunnels are kernel objects, and the panel restarts only an interface whose configuration actually changed.

Two things are put right if missing, because a panel should not be without them:

- **No certificate:** a red **NO SSL CERTIFICATE DETECTED** box appears and the same certificate question as the installer is asked (see [Certificates](/guide/certificates)). Without a terminal it tells you to use `w-ui` → 20 later.
- **A URL path that is missing or shorter than 4 characters:** a new random one is set and printed (`a new one is set: /…/`). Write it down.

## The dev build

`w-ui update-dev`, or menu item **3. Update to the dev channel (latest commit)**, installs the rolling `dev-latest` build of the latest commit, to try a fix before it is released. Your data is kept. The same without the menu:

```bash
WUI_UPDATE_TAG=dev-latest bash <(curl -fsSL https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/update.sh)
```

Go back to a stable release with a normal update.

## Updating only the menu

Menu item **4. Update this menu** replaces the `w-ui` script with the one published for your installed version (or `main` if there is none). Run `w-ui` again afterwards.

## Going back to an earlier version

1. Run `w-ui legacy`, or menu item **5. Install an older version**.
2. At `Enter the panel version (like 1.4.0):` type the version, with or without `v`.

Or directly: `bash <(curl -fsSL …/update.sh) v1.2.0`.

Going back to a release before 3.0 first takes down what 3.0 runs beside the panel: the L2TP agent, with any L2TP, IKEv2, PPTP or OpenConnect tunnel it carries, and the firewall helper. An older release has neither. Customers on WireGuard and OpenVPN are unaffected.

## Uninstall

::: danger
Uninstalling removes the panel **and every tunnel it runs**. Customers lose their connection.
:::

There are two ways, and they differ in what they delete:

| Command | Removes | Keeps |
|---------|---------|-------|
| `w-ui uninstall`, or menu **6. Uninstall** (asks first, default no) | The service, the certificate renewal timer, the binary, `/etc/wui` and `/var/lib/wui` | `/var/backups/wui` |
| Installer `--uninstall` | The service and its helper units, the proxy agents and engine units included, the binary and the `w-ui` command | The database in `/var/lib/wui`, and `/var/backups/wui` |
| Installer `--purge` | Everything `--uninstall` removes, plus `/var/lib/wui`, `/etc/wui` and the `wui` user | `/var/backups/wui` |

Whenever the data is deleted, a copy of the database and every key is first written to `/root/wui-last-copy-<date>-<time>.tar.gz` (mode 600). An uninstall typed on the wrong server is a mistake you can undo: install again and restore that archive ([Backup and restore](/operations/backup-restore)).

WireGuard, OpenVPN, strongSwan, xl2tpd and nftables stay installed, because other things on the server may use them.

To install again later:

```bash
bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh)
```

## Backups

The panel takes its own backups into `/var/backups/wui`, outside the data directory on purpose, so removing the panel never removes them. Set how often and how many from the overview: **Backup & Restore → All backups →**, then *Take a backup every* and *Keep*. **Settings → Telegram Bot → Backup** sends backups to Telegram on a schedule of its own.

From the shell, `w-ui backup` makes or restores one. An archive is a consistent snapshot: the database is never read as a file while it is being written. See [Backup and restore](/operations/backup-restore).

## If an update fails

| Message | What to do |
|---------|-----------|
| `W-UI is not installed on this machine; run install.sh instead` | Use the [installer](/guide/install) |
| `no release … with a build for <arch> was found` | Check the version you typed, or GitHub access from the server |
| `could not fetch the installer library from GitHub` | The server cannot reach GitHub; check its network or DNS |
| `Could not download … from GitHub. Nothing was changed; check the server's connection and try again.` | `w-ui update` could not download the script. Nothing was run; try again |
| `The update did not finish; the reason is above.` | The update failed and the command ends with an error. Fix the reason printed above it |
| `the panel did not come back — see: journalctl -u wui -n 50 --no-pager` | Read the log; going back with `w-ui legacy` to the version you had is safe |
