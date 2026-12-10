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
| `SEED_DEMO_DATA` | `false` | Loads a sample household on first start (`demo@autobudget.test`, password `password`). |

## Behind a reverse proxy

Terminate TLS at the proxy, point it at port 8000, and set `APP_URL` to the https address and `TRUSTED_PROXIES` to the proxy's network. Health checks can use `/up`.

## Backups

On SQLite, back up the volume, or copy the database with `sqlite3 storage/app/autobudget.sqlite ".backup backup.sqlite"` while the app runs. On PostgreSQL, use `pg_dump`.

## Running from source

```sh
cp .env.example .env
go run . key:generate
npm install && npm run build
go run . migrate
go run . serve
```
