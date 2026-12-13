# Self-hosting

Autobudget is one Go binary with its pages compiled in. It stores everything in SQLite by default, so a single container and a volume are enough.

## Docker

```sh
docker compose up -d
```

Open http://localhost:8000. The first visit sets up your household and its first login. After that, the setup screen is closed unless `AUTOBUDGET_OPEN_SIGNUPS=true`.

The image is `ghcr.io/hudsonville-digital-foundry/autobudget:main`, rebuilt on every push to `main`. The container keeps its database and app key in `/app/storage`, so keep that volume.

## Settings

| Variable | Default | What it does |
| --- | --- | --- |
| `APP_URL` | `http://localhost:8000` | The address people use. Links and OAuth for AI connections use it. |
| `APP_KEY` | generated into the volume | Encrypts sessions. Set it yourself if the volume might not survive a redeploy. |
| `DATABASE_URL` | `sqlite:storage/app/autobudget.sqlite` | A SQLite file, or `postgres://user:password@host/autobudget` for PostgreSQL. |
| `TRUSTED_PROXIES` | empty | The reverse proxy's addresses or networks, so the app sees https. |
| `AUTOBUDGET_MCP_URL` | empty | A second address that serves only the AI connection endpoints, for claude.ai while the app stays private. See [AI connections](ai.md). |
| `AUTOBUDGET_OPEN_SIGNUPS` | `false` | Lets anyone with the address set up another household. |
| `AUTOBUDGET_OIDC_ISSUER` | empty | Turns on single sign-on. See below. |
| `AUTOBUDGET_RATE_BENCHMARKS` | `true` | Fetches public loan and card rates from FRED weekly. `false` uses the rates bundled with the release. See [Debts](debts.md). |
| `MAIL_MAILER` | `log` | `smtp` sends the optional payday email and password reset links. `log` only writes email to the log. See below. |
| `SEED_DEMO_DATA` | `false` | Loads a sample household on first start (`demo@autobudget.test`, password `password`). |

## Single sign-on with Pocket ID

Autobudget can sign people in through [Pocket ID](https://pocket-id.org) or any other OpenID Connect provider. Password sign-in keeps working alongside it.

1. In Pocket ID, add an OIDC client named Autobudget with the callback URL `https://<your Autobudget address>/login/sso/callback`. Leave PKCE on.
2. Set these on Autobudget and restart it:

    | Variable | Example |
    | --- | --- |
    | `AUTOBUDGET_OIDC_NAME` | `Pocket ID` (the sign-in button says "Sign in with Pocket ID") |
    | `AUTOBUDGET_OIDC_ISSUER` | `https://id.example.com` |
    | `AUTOBUDGET_OIDC_CLIENT_ID` | the client ID Pocket ID shows |
    | `AUTOBUDGET_OIDC_CLIENT_SECRET` | the client secret, or empty for a public client |

Single sign-on only signs in logins that already exist; it never creates a household or a login. The first time someone signs in, Autobudget matches them to a login by email address, but only when the provider says the address is verified (in Pocket ID, an admin turns on verified emails under Application Configuration). Anyone can also link their login from **Settings** while signed in with their password. After that, the provider's account ID is what matches, so changing the email address in either place doesn't matter. Unlinking is in **Settings** too.

## Passwords

Anyone signed in can change their password in **Settings**, which signs them out on their other devices. It asks for the current password, unless they signed in or confirmed with single sign-on in the last 15 minutes. So someone who only signs in with Pocket ID can pick **Confirm with Pocket ID** under the password form and set one without knowing the old one.

When the app can send email (`MAIL_MAILER` set to `smtp`, as below), the sign-in page also offers **Forgot your password?**, which emails a link that works for an hour. With the default `log` mailer the link isn't offered; someone else in the household can remove and re-add the login with a new password instead.

## Payday email

Direct-deposit splits normally do the work, so the payday email is off unless a person turns it on in **Settings**. When it's on, it goes out on the morning of a payday (7 a.m. in the household's time zone) only if that payday needs a hand: money to transfer yourself, money needed now, or a direct-deposit split to change. The app sends it from its own clock while `serve` runs, so no scheduler or worker is needed. To send it, set:

| Variable | Example |
| --- | --- |
| `AUTOBUDGET_RATE_BENCHMARKS` | `true` | Fetches public loan and card rates from FRED weekly. `false` uses the rates bundled with the release. See [Debts](debts.md). |
| `MAIL_MAILER` | `smtp` |
| `MAIL_FROM_ADDRESS` | `budget@example.com` |
| `MAIL_FROM_NAME` | `Autobudget` |
| `MAIL_SMTP_HOST` | `smtp.sendgrid.net` |
| `MAIL_SMTP_PORT` | `587` (STARTTLS), or `465` with `MAIL_SMTP_ENCRYPTION=tls` |
| `MAIL_SMTP_USERNAME` | `apikey` for SendGrid |
| `MAIL_SMTP_PASSWORD` | the SendGrid API key |

`autobudget payday:email` sends any that are due right now, which is handy for a test. It never sends the same budget's email twice in a day.

## Bank sync

Bank sync through SimpleFIN needs nothing to set up on the server. Each person connects their own bank in **Settings > Bank sync**, and `serve` syncs every few hours. The access SimpleFIN hands back is stored encrypted with the app key. `autobudget bank:sync` syncs any connection that's due now.

## Moving from the first Autobudget

`autobudget import:old-app` copies one account from the first Autobudget (the Next.js app on Neon) into a budget here. It reads the old database directly and changes nothing there.

1. Set `OLD_APP_DATABASE_URL` to the old database's connection string from Neon (`postgresql://...?sslmode=require`).
2. Run `autobudget import:old-app --email you@example.com` to see what it would do. Nothing is saved yet.
3. Add `--write` to import. `--into` picks a different login here by email, and `--budget` a budget other than the login's first.

What comes across:

| Old app | Here |
| --- | --- |
| Paycheck | A member with the same schedule and take-home pay, named by first name. If the budget already has a member with that name, it's reused. |
| Active bills | Bills on their real schedule: weekly and every-two-weeks bills now repeat that often, which the old app counted only once a month. A twice-a-month bill becomes two monthly bills half a month apart. |
| Savings goals | A goal for what's left, due on the payday when the old per-paycheck amount would have reached it. Finished goals are left out. |
| Buffer | The cushion. One month of bills stays automatic; other amounts are fixed. |

Paused and draft bills, bills with no amount, payment history, and the round-up setting are left out. The old app never stored the account balance, so check in once afterward or link the account in Bank sync. Running the import again skips anything the budget already has by name.

## Behind a reverse proxy

Terminate TLS at the proxy, point it at port 8000, and set `APP_URL` to the https address and `TRUSTED_PROXIES` to the proxy's network. Health checks can use `/up`.

## Backups

On SQLite, `autobudget backup /path/to/copy.sqlite` (in the container, `docker compose exec app autobudget backup /app/storage/app/backup.sqlite`) writes a complete copy while the app runs, for your backup tool to pick up. Back up the copy and the app key, not the live database file. On PostgreSQL, use `pg_dump`.

## Running from source

```sh
cp .env.example .env
go run . key:generate
npm install && npm run build
go run . migrate
go run . serve
```
