# Autobudget

A budgeting app built around the **two-account method** — split your paycheck into a bills account and a spending account so you always know exactly what you can spend.

## How It Works

1. **Add your bills** — recurring expenses at any frequency (weekly through annual)
2. **Set your payroll** — pay frequency and next pay date
3. **Get your number** — the app calculates the exact direct deposit amount to cover all bills, spread evenly across paychecks
4. **Spend the rest** — everything left goes to your spending account, guilt-free

No bank connection required. Works with any pay schedule.

## Features

- **Direct deposit calculator** — converts all bill frequencies to a single per-paycheck amount
- **Bills management** — track recurring bills with notes, categories, and payment history
- **Escrow projection** — 12-month forward view of your bills account balance with shortfall warnings
- **Savings goals** — set targets with automatic per-paycheck contributions folded into your DD amount
- **Buffer tracking** — build a safety cushion in your bills account
- **Rolling averages** — track variable bills and get suggestions when your amount drifts
- **DD round-up** — optionally round your direct deposit to the nearest dollar for cleaner payroll setup
- **Dark mode** — full light/dark theme support

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Framework | Next.js 16 (App Router, Server Actions, Turbopack) |
| Language | TypeScript 5.9 |
| UI | shadcn/ui + Radix UI + Tailwind CSS 4 |
| Auth | Better Auth (email/password) |
| Database | PostgreSQL (Neon serverless) |
| ORM | Drizzle ORM |
| Testing | Vitest (unit) + Cypress (E2E/component) |
| Package Manager | Bun |

## Getting Started

### Prerequisites

- [Bun](https://bun.sh) (v1.0+)
- A [Neon](https://neon.tech) PostgreSQL database (or any PostgreSQL instance)

### Setup

```bash
# Clone and install
git clone https://github.com/michaelmcnees/autobudget.git
cd autobudget
bun install

# Configure environment
cp .env.example .env
# Edit .env with your values (see below)

# Set up database
bun run db:generate
bun run db:migrate

# Start dev server
bun run dev
```

Open [http://localhost:3000](http://localhost:3000).

### Environment Variables

```
DATABASE_URL=postgresql://...          # Neon or PostgreSQL connection string
BETTER_AUTH_SECRET=your-secret-here    # Auth secret (openssl rand -base64 32)
BETTER_AUTH_URL=http://localhost:3000   # Base URL for auth callbacks
```

## Scripts

| Command | Description |
|---------|-------------|
| `bun run dev` | Start dev server with Turbopack |
| `bun run build` | Production build |
| `bun run start` | Start production server |
| `bun run test` | Run unit tests |
| `bun run test:watch` | Run tests in watch mode |
| `bun run cy:run` | Run Cypress E2E tests |
| `bun run cy:open` | Open Cypress test runner |
| `bun run db:generate` | Generate Drizzle migrations from schema |
| `bun run db:migrate` | Apply database migrations |
| `bun run db:studio` | Open Drizzle Studio (database UI) |
| `bun run lint` | Run ESLint |
| `bun run format` | Format code with Prettier |
| `bun run typecheck` | TypeScript type checking |

## Project Structure

```
src/
  app/
    (auth)/           # Sign-in / sign-up pages
    (marketing)/      # Landing page
    app/              # Authenticated app
      bills/          # Bills CRUD, bulk import, payment history
      escrow/         # 12-month balance projection
      goals/          # Savings goals
      settings/       # Payroll configuration
      page.tsx        # Dashboard
    actions/          # Server actions (bills, payments, payroll, goals)
    api/              # API routes (auth)
  components/
    ui/               # shadcn/ui components
    bill-form.tsx     # Bill creation/edit form
    top-nav.tsx       # App navigation
  db/
    schema/           # Drizzle table definitions
    migrations/       # Generated SQL migrations
  lib/
    budget.ts         # Core calculation engine
    auth.ts           # Better Auth configuration
```

## License

Private — not open source.
