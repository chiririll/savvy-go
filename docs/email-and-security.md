# Email and security

Server settings live in `config.toml`, see [Deployment](deployment.md#configuration).

## Email

Everything works without a mail server: reset and invitation links are shown for you to copy and send. With one, Go Savvy emails them. Some things need it, see [how invitations are made](spaces.md#invitations).

Set it up in **Administration → System → Email**, or in `[mailer]` in `config.toml`.

**In the panel:**

- Turn on **Send email** to show the server fields.
- **Test connection** connects and signs in with the values in the form, saved or not, and sends nothing.
- **Save** runs the same test first and keeps the settings only if it passes. It writes the file and applies at once. Switching mail off is saved without a test.
- **Send test email** checks the saved connection and sends a message to you.
- Leave the password field empty to keep the stored password; clear it on purpose to remove it. The panel never shows it.
- If `config.toml` is read-only, the form is locked: edit the file and restart.

**In the file:**

```toml
[mailer]
enabled = true
host = "smtp.example.com"
port = 587
protocol = "starttls"
user = "savvy@example.com"
password = "app-password"
from = "Go Savvy <savvy@example.com>"
```

| `protocol`           | Port | Connection |
|----------------------|------|------------|
| `starttls` (default) | 587  | Starts plain, upgrades to TLS. Never falls back to plain text. |
| `smtps`              | 465  | TLS from the first byte. |
| `smtp`               | 25   | No encryption. Only for a trusted relay on the same host or network. |

- The TLS certificate is checked. `skip_verify = true` accepts any, for self-signed certificates.
- `user` and `password` are optional: leave `user` empty for a relay without login. The password is plain text in the file, so make the file readable by the application only.
- `timeout` is seconds to wait for the server (default 10).
- A configuration that cannot work (empty host, bad port, a `user` without a password) is refused in the panel with the field at fault. In the file it does not stop the server: mail is switched off, the log says why, and the Email page shows the problem.

**The emails.** Password links, email confirmation and invitations are HTML emails with a plain-text copy. Each has a button, the raw link below it, a note that it can be ignored if unexpected, and the date the link is valid until (UTC). The logo is sent inside the email, so opening it makes no request to any server.

**Language.** English and Russian. Whoever sends a password link or an invitation picks the language of that one email in **Email language**; it starts as their interface language and is not saved on the account. Confirmation emails use the interface language of the person who asked. An unknown language falls back to English.

With mail working and `app_url` set:

- **Administration → Users → Email a reset link** sends a one-time password link. Not offered for yourself, for SSO-only users, or when password sign-in is off. **Reset password** still shows a link to copy.
- **Administration → Users → New user** (no password) can email the set-password link. With email confirmation on, emailing is the only option.
- **Space → Settings** invitations by email send the link to that address only. The inviter never sees it.

## Email confirmation

An address becomes confirmed when:

- the user opens the link in a confirmation email (valid 7 days). If a different user is signed in in that browser, the link is refused and stays valid for its owner;
- they register from an invitation **email**, or set their password through an emailed link. A link you copy and hand over proves nothing about the mailbox, so it never confirms;
- they sign in through SSO and the provider reports the address as verified;
- a server admin uses **Mark email as confirmed** in **Administration → Users**.

Changing a user's address clears the mark.

By default nothing depends on this. With **Administration → System → Require email confirmation** on, users with an unconfirmed address see only a "confirm your email" page with a resend button, and their API tokens are blocked. The first admin starts unconfirmed too.

- **Safe to enable.** It can be turned on only when mail and `app_url` work and your own address is confirmed. Turning it off is always possible.
- **Restoring a backup** brings the setting back as it was. If it is on and all admins are unconfirmed, nobody can pass the page until mail works and someone confirms, or you restore a backup where it is off.
- **Links** are random tokens stored hashed. A link works once, a newer one replaces the older, and changing the address ends it.

### Invitation cooldown

Any space admin can make the server email an address by inviting it. To prevent mailbox flooding, an address cannot be invited again for 1–2 hours after an invitation to it was revoked or expired, in any space. A server admin can end the wait early in **Administration → System → Invitation cooldown**, for one address or all.

## Password links

A link that sets a password works once, and a newer link for the same user replaces the older.

| Kind       | For | Valid |
|------------|-----|-------|
| Invitation | an account with no password yet (**New user** without a password) | 7 days |
| Reset      | an account with a password (**Reset password**, **Email a reset link**) | 1 hour, set `reset_ttl` in minutes |

```toml
[security]
reset_ttl = 60
```

- **A reset link** signs the user out everywhere and **deletes all their API tokens**, including connected MCP apps. Changing your own password in **Settings** signs out your other sessions but keeps your tokens.
- **Keep links out of logs.** The token is part of the link's address. Pages send `Referrer-Policy: no-referrer`, so browsers do not leak it, but a reverse proxy logs full addresses by default: leave `/set-password/` and `/api/auth/password/` out of its access log, or redact them.
- Passwords are at least 8 characters everywhere.

## Sign-in rate limits

These routes are throttled: sign-in, second factor, passkey sign-in, first-run registration and the bootstrap password check, password reset links, invitation links and email confirmation links. Over the limit they answer `429` with a `Retry-After` header (seconds).

| Key | Default | Limit |
|-----|---------|-------|
| `ip_rate_limit` | `10` | attempts per minute from one client address, over all these routes together |
| `account_rate_limit` | `5` | sign-in attempts per minute against one email address from any address (ignoring case and surrounding spaces), right password or not |

```toml
[security]
ip_rate_limit = 10
account_rate_limit = 5
```

- `0` turns a limit off; a negative number stops the server at start.
- Counters live in memory and reset on restart.
- The client address comes from `X-Forwarded-For`. Behind a proxy that does not set it, all users share the proxy's address and the first limit. See [Behind a reverse proxy](deployment.md#behind-a-reverse-proxy).

## Two-factor lockout

- **5 tries per sign-in.** After the password step, the fifth wrong code (authenticator or recovery) ends the sign-in, and the user enters the password again.
- **Lockout across sign-ins.** After **10 wrong codes in a row**, the account gets no two-factor sign-in for **1 minute**. Each further wrong code doubles the wait, up to **1 hour**. Meanwhile sign-in answers "Too many wrong verification codes" (`429`). A right code clears the count. Not configurable.
- **Each code works once.** The next authenticator code must come from a later 30-second step, so after signing in, wait for a new code before the next step that asks for one (such as turning 2FA off). Recovery codes are used up by their first success and stored as SHA-256 hashes.
