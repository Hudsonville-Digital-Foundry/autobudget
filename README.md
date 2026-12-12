# Autobudget 2

Bills that pay themselves. Autobudget 2 runs a separate bills account the way a mortgage servicer runs an escrow account: tell it when your household gets paid and what you owe, and it works out one number, how much to move to the bills account each payday so every bill and goal is covered on time, even the ones that come once or twice a year.

![The Autobudget home screen: next payday's transfer, the balance in the bills account with its cushion, and a payday check-in](site/src/assets/shots/home-escrow.webp)

Website and docs: https://autobudget.hudsonvilledigital.com. Self-hosted with Docker, SQLite by default. Open source under the AGPL-3.0.

- **Set-asides.** Every bill and goal, with its amount and how often it's due.
- **One number per paycheck.** Several people and pay schedules in one household, with shared bills split by income or evenly.
- **Catch-up, spread out.** Starting late or coming up short? The shortfall is spread over the paychecks before the bill that needs it.
- **A cushion.** One month of bills by default, built over six paychecks.
- **Payday check-in.** Enter the balance; the plan starts from the real number and tells you if you're on track, ahead, or catching up.
- **Single sign-on.** Optional sign-in through Pocket ID or another OpenID Connect provider.
- **AI connections.** An MCP server with tools for Claude to check status, run reports, and make changes.

Read [how it works](docs/how-it-works.md), [self-hosting](docs/self-hosting.md), and [AI connections](docs/ai.md), or the same pages on the [docs site](https://autobudget.hudsonvilledigital.com/docs/).

## Why "2"

Autobudget 2 is a fresh start on the same idea. The first Autobudget (spring 2026) was a hosted Next.js app. It asked for payroll first and opened on an empty dashboard, assumed every budget started the year fully funded, counted weekly bills once a month while counting weekly paychecks every week, and never stored the account balance, so it couldn't tell you whether you were on track. This version starts from the bills, spreads catch-up over the paychecks before each due date, keeps all the math in `budget/` in whole cents, and checks itself against the real balance on payday. `autobudget import:old-app` brings an account across from the first version.

## Quick start

```sh
docker compose up -d
```

Then open http://localhost:8000. Autobudget uses SQLite by default and PostgreSQL if you point `DATABASE_URL` at it. [Self-hosting](docs/self-hosting.md) covers settings, a reverse proxy, the payday email, bank sync, single sign-on, and backups.

## Development

Autobudget is built on [Laravel for Go](https://laravel.com/go) with Inertia, React, and Tailwind.

```sh
cp .env.example .env && go run . key:generate
npm install && npm run build
go run . migrate && go run . db:seed   # optional sample household: demo@autobudget.test / password
go run . serve
```

Tests: `DATABASE_URL=sqlite:storage/test.sqlite go test ./...` (CI also runs them on PostgreSQL), `npm run types:check`, `npm run check`.

## How it's built

Autobudget is written with a lot of help from AI coding agents, mostly [Claude Code](https://claude.com/claude-code). A person decides what gets built, tries each change, and merges every pull request. The budget math in `budget/` has table-driven tests, and CI runs the full suite on SQLite and PostgreSQL for each pull request. If something in the code looks odd, a pull request that fixes it is welcome.

## Contributing and security

Issues are turned off. Send a pull request for bugs and small changes, written by you or your agent, and start a [discussion](https://github.com/Hudsonville-Digital-Foundry/autobudget/discussions) for anything big enough to talk over first. [CONTRIBUTING.md](CONTRIBUTING.md) explains how. Report a vulnerability privately as [SECURITY.md](SECURITY.md) describes, never in a public pull request.

## License

Autobudget is open source under the [GNU Affero General Public License v3.0](LICENSE) (AGPL-3.0). Copyright 2026 [Hudsonville Digital Foundry](https://hudsonvilledigital.com).

You can use, copy, change, and host it. If you change it and let people use your changed copy over a network, offer them its source code under the same license.
