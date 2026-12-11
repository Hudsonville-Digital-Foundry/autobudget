# Contributing to Autobudget

Thanks for helping. Autobudget is a [Laravel for Go](https://laravel.com/go) app with an Inertia, React, and TypeScript frontend. [AGENTS.md](AGENTS.md) describes the layout and the rules, and the README's "Development" section gets it running.

## Issues

- A bug report helps most with what you did, what you expected, and what happened instead, plus your version (the image tag or commit) and whether you use SQLite or PostgreSQL.
- If a number looks wrong, include the set-asides, pay schedules, and balance that produce it (made up is fine).
- Autobudget stays small on purpose: no categories and no transaction tracking in the core. A feature request that keeps it simple has the best chance.

## Pull requests

- Keep a pull request to one change, and open an issue first for anything large.
- Read [docs/how-it-works.md](docs/how-it-works.md) before changing the math. All of it lives in `budget/`, in whole cents, with table-driven tests.
- Run the checks CI runs: `gofmt -l .`, `go vet ./...`, `go test ./...` on SQLite (`DATABASE_URL=sqlite:storage/test.sqlite`) and, if you touch raw SQL, on PostgreSQL too, then `npm run types:check` and `npm run check`.
- Every change a person can make in the UI has an AI tool in `tools/`, named `<area>_<verb>`. `tests/feature/tool_coverage_test.go` fails when a route that changes something has no tool.
- Copy is plain: set-aside, cushion, catch-up, on track. No em dashes.
- Update the page under `docs/` that describes what you changed.

## AI-assisted contributions

Most of Autobudget is written with AI coding agents, and contributions made that way are welcome. You're responsible for what you send: read the diff, run the checks, and say in the pull request if an agent wrote most of it.

## Security issues

Don't open a public issue for a vulnerability. [SECURITY.md](SECURITY.md) explains how to report one privately.

## License

By contributing, you agree that your contribution is licensed under the AGPL-3.0 ([LICENSE](LICENSE)), the same as the rest of Autobudget.
