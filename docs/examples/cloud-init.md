---
description: "Install without a terminal, from cloud-init, a provisioning script or a fleet tool, and pick the result up from a file."
---

# Unattended install with cloud-init

This walkthrough installs W-UI with no questions asked, from **cloud-init** (the script box most cloud providers offer as "user data" when you create a server), and shows where to find the address, password and API token afterwards.

Every question the installer asks has a flag or an environment variable, and `-y` asks nothing: what is not given takes its default.

## Steps

1. **Write the user data.** When creating the server, paste into the provider's **User data** / **cloud-init** box:

   ```yaml [cloud-config]
   #cloud-config
   runcmd:
     - >
       WUI_SSL_MODE=ip WUI_ADMIN_USER=ops
       bash -c "bash <(curl -Ls https://raw.githubusercontent.com/AbolfazlTafakori/w-ui/main/install.sh) --port 2053 -y"
   ```

   This gets an IP certificate, names the administrator `ops`, puts the panel on port 2053 and generates the password.

2. **Create the server** and wait a few minutes for the install to finish. Port 80 must be open in the provider's firewall for the certificate.

3. **Read the result.** SSH in and run:

   ```bash
   . /etc/wui/install-result.env
   echo "$WUI_ACCESS_URL"   # https://203.0.113.9:2053/aBcDeFgHiJkLmNoPqR/
   echo "$WUI_USERNAME $WUI_PASSWORD"
   ```

4. **Check it is up** with the API token the install issued:

   ```bash
   curl -s -H "Authorization: Bearer $WUI_API_TOKEN" "${WUI_ACCESS_URL}api/system" | head -c 200
   ```

   A JSON answer means the panel is running. Then open `WUI_ACCESS_URL` in a browser and sign in.

5. Store the password somewhere safe and delete the file: `rm /etc/wui/install-result.env`.

## The result file

`/etc/wui/install-result.env` is written once, by the install (mode 600, root only); an update leaves it as it was.

| Variable | What |
|---|---|
| `WUI_USERNAME`, `WUI_PASSWORD` | The administrator. |
| `WUI_PANEL_PORT`, `WUI_WEB_BASE_PATH` | Port and URL path. |
| `WUI_ACCESS_URL` | The full address to open. |
| `WUI_API_TOKEN` | An API token named `installer`. |
| `WUI_SUB_PORT`, `WUI_SUB_URL` | The subscription service. |
| `WUI_DB_TYPE` | `sqlite` or `postgres`. |

## Inputs

| Variable | Flag | Meaning |
|---|---|---|
| `WUI_SSL_MODE=ip` | `--ip-cert [addr]` | A six-day certificate for the server's address. |
| `WUI_DOMAIN` | `--domain` | A certificate for this domain (its `A` record must already point here). |
| `WUI_SERVER_IP` | `--ip-cert addr` | The address to certify, if detection would pick the wrong one. |
| `WUI_ADMIN_USER` | `--username` | Administrator name (default `admin`). |
| `WUI_ADMIN_PASSWORD` | `--password` | Administrator password (default: generated). |
| `WUI_ENABLE_FAIL2BAN=false` | | Skip the fail2ban setup. |
| | `--port`, `--sub-port` | Panel and subscription ports (default: random). |
| | `--db postgres` | PostgreSQL instead of SQLite. |

::: warning
With `-y` and neither a domain nor `WUI_SSL_MODE=ip`, the panel serves plain HTTP. Always give one of them unless a proxy handles TLS.
:::

For every flag, see [Install → Unattended](/guide/install#unattended-installs-flags-and-environment).
