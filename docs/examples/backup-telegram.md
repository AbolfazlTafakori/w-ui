---
description: "Every scheduled backup delivered to your Telegram, encrypted, so a dead server is an inconvenience and not a loss."
---

# Backups to Telegram

This walkthrough makes the panel's Telegram bot send you a backup on a schedule, so a copy of every customer and key always sits off the server. If the server dies, you restore from the chat.

A **Telegram bot** is an account a program controls. You create one with Telegram's **@BotFather**, which gives you its **token** (the bot's password). Your **chat id** is the number that identifies your own Telegram account.

## Steps

1. **Create a bot.** In Telegram, open **@BotFather**, send `/newbot`, choose a name and a username ending in `bot`. Copy the token it gives you (like `123456789:AA…`).
2. **Find your chat id.** Send any message to **@userinfobot**; it replies with your id (a number).
3. **Start your bot.** Open your new bot in Telegram and press **Start**, so it is allowed to message you.
4. **Connect it to the panel.** **Settings → Telegram Bot**: switch on **Enable Telegram Bot**, paste the token, enter your id in **Admin Chat ID**, and **Save**. The bot starts within fifteen seconds; press **Send Test Message** and check that it arrives.
5. **Encrypt the archives.** **Settings → Backups → Backup password**: at least 10 characters, then **Save**. Write the password down somewhere else.
6. **Schedule the backup.** **Settings → Telegram Bot → Backup**: switch on **Automatic backup** and set **When to send** (every few hours, every day at a time, or every week on a day; in the panel's time zone). Daily at a quiet hour suits most. **Save**.

## Check it worked

Press **💾 DB backup** in the bot's menu: an archive arrives in the chat at once, named `….tar.gz.enc` when encrypted. A backup that falls due while the panel is off is sent as soon as it is back.

## Restoring from the chat

Download the archive from Telegram, then follow [Backup and restore](/operations/backup-restore#restoring): **Overview → Backup & Restore → Choose a file**, or on the server `w-ui backup` → **2. Restore from a backup**. On a new server, set the same backup password first.

::: warning
The archive holds every customer's credentials. Keep the chat yours alone, and set the backup password: until you do, the panel's security warnings and every archive's caption in the chat say the archives are not encrypted.
:::

More in [Telegram bot](/panel/telegram#automatic-backup).
