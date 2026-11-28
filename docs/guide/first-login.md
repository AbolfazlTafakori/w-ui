---
description: "Find your credentials, open the panel, change the port, path and administrator, turn on two-factor authentication, and know what protects the sign-in form."
---

# First login

After the install, your first job is to sign in and **secure the panel**, before you put a customer on it. This page shows where to find the address and credentials, how to open the panel, how to change the port, the URL path and the administrator account, how to turn on two-factor authentication, and what protects the sign-in form against password guessing.

## Find the address and credentials

The panel's address has three parts:

```text
https://<address-or-domain>:<port>/<path>/
```

- **address or domain**: your server's IP address, or the domain the certificate was issued for;
- **port**: the panel port the installer chose;
- **path**: the secret URL path. Nothing outside it answers, not even the sign-in page.

The installer printed all of them, and wrote them to a file only root can read:

```bash [/etc/wui/install-result.env  (mode 600)]
WUI_USERNAME=…
WUI_PASSWORD=…
WUI_PANEL_PORT=…
WUI_WEB_BASE_PATH=…
WUI_ACCESS_URL=…
WUI_API_TOKEN=…
WUI_SUB_PORT=…
WUI_SUB_URL=…
WUI_DB_TYPE=sqlite
```

If you lost them, either of these shows the port, the path and the **Access URL** again (not the password):

```bash
w-ui              # menu → 11 (Show current settings)
w-ui settings     # the same, without the menu
```

If the panel has no certificate, `w-ui settings` offers to get one for the IP address on the spot.

::: warning
There is no default `admin` / `admin` to change, because both are generated. If you passed `--username admin --password …` to the installer for convenience, change them now.
:::

## Sign in

1. Open the **Access URL** in a browser. Type it exactly, including the trailing `/` path.
2. Enter the username and password.
3. With a 6-day IP certificate or a domain certificate the browser shows a padlock. On plain HTTP it warns you: use HTTPS before you go further (`w-ui` → 20).

A wrong username or password gets **Incorrect username or password.** Nothing says which of the two was wrong.

## Change the port and the path

A port that is not the usual one and a long random **path** keep the panel off scanners' lists. Both are random from the start. To change them:

| Change | From the server | In the panel |
|--------|-----------------|--------------|
| Path | `w-ui` → **8. Reset the URL path** makes a new random 18-character path and restarts the panel | **Settings → General → URI Path** |
| Port | `w-ui` → **10. Change the port**: type 1–65535, then restart | **Settings → General → Listen Port** |

Both take effect at the next restart. Write down the new address first, and if your provider has a firewall, open the new port there before you restart.

### A port for the owner alone

**Settings → General → Owner's own port** (or the installer's `--owner-port`) gives you, the owner, a second port. Admins and resellers then sign in on the panel port, where your owner pages are not. Empty or `0` means one port for everybody. It applies at the next start.

## Change the administrator

- **From the server:** `w-ui` → **7. Reset username and password**. Confirm, then type a username and a password, or press Enter for a random 10-character name and a random 18-character password. It then asks *Do you want to disable currently configured two-factor authentication?*: answer `y` if you have lost your authenticator. The new values are printed once.
- **Directly:** `wui admin reset --username NAME` prints a newly generated password once.
- **In the panel:** **Settings → Authentication → Admin credentials**.

Changing the password signs out every session.

## Two-factor authentication

Two-factor authentication (2FA) asks for a six-digit code from your phone after the password, so a stolen password alone is not enough.

1. Install an authenticator app on your phone, such as Google Authenticator, Aegis or 1Password.
2. In the panel, open **Settings → Authentication → Two-factor authentication** and press **Enable 2FA**.
3. Scan the QR code with the app.
4. Type one code from the app to confirm.

From then on the sign-in page asks for the code **only after the password was right**, so the form never reveals which accounts have two-factor on. A wrong code gets the same **Incorrect username or password.**

Turning 2FA off asks for a code or your password, so a lost phone does not lock you out while you still know the password. If both are lost, `w-ui` → 7 resets the account from the server; answer `y` to the two-factor question.

## What protects the sign-in form

| Protection | What it does |
|------------|--------------|
| Throttling | Five free attempts per address and per account, then a wait of 30 seconds that doubles with each failure, up to 15 minutes. A record left quiet for an hour is forgotten. |
| One error message | A wrong name, password or code all get the same message. |
| fail2ban | The installer sets it up to watch the panel's log; repeat offenders are banned. Manage it from `w-ui` → **22. Connection limit**. |
| Sessions | 12 hours by default (**Settings → General → Session Duration**); all end when the password changes. |
| The path | Nothing outside it answers, the sign-in page included. |

## Next

- [First tunnel, first customer](/guide/first-steps)
- [Security](/operations/security)
