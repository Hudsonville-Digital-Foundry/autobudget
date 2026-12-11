# Autobudget 2

Bills that pay themselves. Autobudget 2 runs a separate bills account the way a mortgage servicer runs an escrow account: tell it when your household gets paid and what you owe, and it works out one number, how much to move to the bills account each payday so every bill and goal is covered on time, even the ones that come once or twice a year.

- **Set-asides.** Every bill and goal, with its amount and how often it's due.
- **One number per paycheck.** Several people and pay schedules in one household, with shared bills split by income or evenly.
- **Catch-up, spread out.** Starting late or coming up short? The shortfall is spread over the paychecks before the bill that needs it.
- **A cushion.** One month of bills by default, built over six paychecks.
- **Payday check-in.** Enter the balance; the plan starts from the real number and tells you if you're on track, ahead, or catching up.
- **Single sign-on.** Optional sign-in through Pocket ID or another OpenID Connect provider.
- **AI connections.** An MCP server with tools for Claude to check status, run reports, and make changes.

Read [how it works](docs/how-it-works.md), [self-hosting](docs/self-hosting.md), and [AI connections](docs/ai.md).

## Why "2"

Autobudget 2 is a fresh start on the same idea. The first Autobudget (spring 2026) was a hosted Next.js app. It asked for payroll first and opened on an empty dashboard, assumed every budget started the year fully funded, counted weekly bills once a month while counting weekly paychecks every week, and never stored the account balance, so it couldn't tell you whether you were on track. This version starts from the bills, spreads catch-up over the paychecks before each due date, keeps all the math in `budget/` in whole cents, and checks itself against the real balance on payday. `autobudget import:old-app` brings an account across from the first version.

## Quick start

```sh
docker compose up -d
```

Then open http://localhost:8000. Autobudget uses SQLite by default and PostgreSQL if you point `DATABASE_URL` at it.

## Development

Autobudget is built on [Laravel for Go](https://go.laravel.com) with Inertia, React, and Tailwind.

```sh
cp .env.example .env && go run . key:generate
npm install && npm run build
go run . migrate && go run . db:seed   # optional sample household: demo@autobudget.test / password
go run . serve
```

Tests: `DATABASE_URL=sqlite:storage/test.sqlite go test ./...` (CI also runs them on PostgreSQL), `npm run types:check`, `npm run check`.

## License

AGPL-3.0. A [Hudsonville Digital Foundry](https://hudsonvilledigital.com) project.
