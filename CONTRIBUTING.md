# Contributing to Autobudget

Thanks for helping. Autobudget is a [Laravel for Go](https://laravel.com/go) app with an Inertia, React, and TypeScript frontend. [AGENTS.md](AGENTS.md) describes the layout and the rules, and the README's "Development" section gets it running.

## Bugs and ideas

Issues are turned off. Send a pull request instead, written by you or your agent:

- **A bug:** a failing test that shows it is the best report, with the fix if you have one. Say what you did, what you expected, and what happened, plus your version and how you run it.
- **A small idea:** a pull request that makes the change and says what you were trying to get done.
- **A large idea:** start a [discussion](https://github.com/Hudsonville-Digital-Foundry/autobudget/discussions) first, so we can talk it through before anyone writes it.

If a number looks wrong, a failing test in `budget/` with the set-asides, pay schedules, and balance that produce it (made up is fine) is the fastest route to a fix. Autobudget stays small on purpose: no categories and no transaction tracking in the core, so ideas that keep it simple have the best chance.

## Pull requests

- Keep a pull request to one change.
- Read [docs/how-it-works.md](docs/how-it-works.md) before changing the math. All of it lives in `budget/`, in whole cents, with table-driven tests.
- Run the checks CI runs: `gofmt -l .`, `go vet ./...`, `go test ./...` on SQLite (`DATABASE_URL=sqlite:storage/test.sqlite`) and, if you touch raw SQL, on PostgreSQL too, then `npm run types:check` and `npm run check`.
- Every change a person can make in the UI has an AI tool in `tools/`, named `<area>_<verb>`. `tests/feature/tool_coverage_test.go` fails when a route that changes something has no tool.
- Copy is plain: set-aside, cushion, catch-up, on track. No em dashes.
- Update the page under `docs/` that describes what you changed.

## AI-assisted contributions

Most of Autobudget is written with AI coding agents, and contributions made that way are welcome. You're responsible for what you send: read the diff, run the checks, and say in the pull request if an agent wrote most of it.

## Security problems

Don't open a public pull request or discussion about a vulnerability. [SECURITY.md](SECURITY.md) explains how to report one privately.

## License

By contributing, you agree that your contribution is licensed under the AGPL-3.0 ([LICENSE](LICENSE)), the same as the rest of Autobudget.
