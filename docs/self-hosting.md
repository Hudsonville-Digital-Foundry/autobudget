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
| `AUTOBUDGET_OPEN_SIGNUPS` | `false` | Lets anyone with the address set up another household. |
| `AUTOBUDGET_OIDC_ISSUER` | empty | Turns on single sign-on. See below. |
| `MAIL_MAILER` | `log` | `smtp` sends the optional payday email. `log` only writes it to the log. See below. |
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

## Payday email

Direct-deposit splits normally do the work, so the payday email is off unless a person turns it on in **Settings**. When it's on, it goes out on the morning of a payday (7 a.m. in the household's time zone) only if that payday needs a hand: money to move yourself, money needed now, or a direct-deposit split to change. The app sends it from its own clock while `serve` runs, so no scheduler or worker is needed. To send it, set:

| Variable | Example |
| --- | --- |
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
