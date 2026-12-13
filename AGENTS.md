# Laravel for Go Application

This is a full-stack Laravel for Go application with an Inertia + React + TypeScript + Tailwind frontend.

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), middleware, database drivers, migrations, seeders, commands, and services.
- `routes/` — Route definitions (`web.go`, `api.go`, `channels.go`).
- `handlers/` — Request handler packages organized by resource.
- `budget/` — The budget math: pay schedules, due dates, steady transfers, catch-up, and the projection. Pure Go with table-driven tests, no database.
- `actions/` — Everything that changes a household (members, set-asides, cushion, check-ins, sign-ups), shared by handlers and AI tools.
- `models/` — Database models.
- `tools/` — The AI tools Claude and other MCP clients use. `mcp/` serves them over MCP with OAuth and personal tokens.
- `docker/`, `Dockerfile`, `docker-compose.yml` — The container image and a compose file for self-hosting. See `docs/self-hosting.md`.
- `commands/` — Console commands and scheduled tasks.
- `database/` — Migrations, seeders, and factories.
- `resources/js/pages/` — Inertia React page components.
- `tests/feature/` — Feature and direct component tests using `tests.New(t)`.

## Commands

- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Posts`)
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.

## Autobudget

This repository is Autobudget, a budgeting app that runs a household's bills account the way a mortgage servicer runs an escrow account. Everything the account pays for is a set-aside (a bill or a goal); the account also keeps one cushion. From each member's pay schedule, the app works out what to move to the bills account each payday, spreads any shortfall over the paychecks before the due date that needs it, and reports whether the account is on track, ahead, or short. Read `docs/how-it-works.md` before changing the math.

- Keep it simple. One household per sign-up, several members (paychecks) and logins per household. No categories: spending is matched to set-asides only, never sorted into categories. Bank sync (`simplefin/`, `actions/banks.go`) keeps balances current through check-ins and keeps recent transactions, which people match to set-asides (`actions/spending.go`, `docs/spending.md`). With a household's own Claude API key, Claude suggests matches and rules that a person accepts (`claude/`, `actions/claude.go`); it never matches anything on its own. The math never reads transactions: it only gets what matched spending already took out of a budget's own account toward each due date (`budget.SetAside.Paid`).
- The math lives in `budget/` and nothing else does math: handlers, tools, and pages call `budget.Calculate` through `actions.PlanFor` and show what it returns. Amounts are integer cents (`budget.Cents`) everywhere in Go and in page props; forms and AI tools take dollars as decimal strings and convert with `actions.Cents`.
- Every change a person can make in the UI has an AI tool in `tools/`, named `<area>_<verb>` (areas: budget, budgets, cards, loans, debts, accounts, setasides, checkins, members, cushion, todos, spending). `tests/feature/tool_coverage_test.go` fails when a route that changes something has no tool listed in `toolsFor` (or a reason in `withoutTools`).
- SQLite is the default database and PostgreSQL is supported. Tests run on both in CI: `DATABASE_URL=sqlite:storage/test.sqlite go test ./...` and `DATABASE_URL=postgres://... go test ./...`. Raw SQL must work on both.
- Copy rules for anything a person reads: plain words (set-aside, cushion, catch-up, on track), no em dashes, no "not X, but Y" phrasing.

Docs live in `docs/*.md`; start each with one `# Heading` and link between them as `other.md`. The landing page and docs site lives in `site/` (Astro with Starlight, served by the Cloudflare Worker in `site/wrangler.toml`); it renders `docs/*.md`, so add a new doc to the sidebar in `site/astro.config.mjs` too. Autobudget is open source under the AGPL-3.0.
