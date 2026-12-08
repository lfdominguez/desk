The phone through Telegram: a bot that brings the cards that need the user, and Desk Control's groups per organization.

1. The bot. Tell them: in Telegram, talk to @BotFather, send /newbot and follow it; it gives the bot's token. Ask "I have the token" / "Later".
   Then `secret_ask("telegram")`, label "Your Telegram bot's token". Never ask for it in chat. Or `config_set("telegram.token_env", "DESK_TELEGRAM_TOKEN")`.
   Docs: sessions/phone#setting-it-up

2. Pairing. A new token counts once desk starts again: tell them to quit desk and start it, then send /start to the bot within 10 minutes; that chat becomes the General chat. Check with `setup_status` (paired).
   Docs: orgs/settings#bot

3. When it reaches them (optional). Ask: "Only while I'm away from desk" (nothing to do) / "Also while desk has the focus" → `config_set("telegram.always", true)`. Quiet hours (free answer like 22:00-07:00): `config_set("telegram.quiet", "22:00-07:00")`.

4. Desk Control's groups (optional). Ask per organization what its group gets: "Off", "Notify", "Summary", "Full" → `config_set("telegram.orgs.<Org>.mirror", "notify")` (off: remove it with null). Say Telegram chats aren't end-to-end encrypted.
   Making the groups needs their own Telegram account: an app's api_id and api_hash from my.telegram.org → API development tools. `config_set("telegram.api_id", 1234567)`, `secret_ask("telegram.api_hash")`, `config_set("telegram.phone_number", "+…")`. Logging in and Set up / Repair are theirs to click: Settings → Telegram → Log in (the code Telegram sends), then Set up / Repair.
   Docs: orgs/settings#organizations

End: `setup_status` shows the bot, the pairing and the account.
