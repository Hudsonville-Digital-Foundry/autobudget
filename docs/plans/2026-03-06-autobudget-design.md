# Autobudget — MVP Design

**Date:** 2026-03-06

## Concept

Autobudget is built around the two-account budgeting method:

- **Bills account** — receives a fixed direct deposit split each paycheck; all recurring bills auto-debit from here
- **Spend account** — receives the remainder for everyday discretionary spending

The app's core job is to tell the user exactly how much to configure their direct deposit split to the Bills account, and to give them visibility into upcoming bills and long-term account health.

---

## Features

### 1. Bill Management
CRUD for recurring bills. Each bill has:
- Name, biller
- Amount
- Frequency: weekly / bi-weekly / semi-monthly / monthly / quarterly / semi-annual / annual
- Due day (1–31)
- Due month (nullable — only for non-monthly bills, e.g. "Jan, Apr, Jul, Oct" for quarterly)
- Start date
- Active/inactive toggle

### 2. DD Calculator
Calculates the recommended direct deposit amount to the Bills account based on the user's payroll schedule. All bills are normalized to an annual cost, summed, then divided by payroll periods per year.

| Payroll Frequency | Periods/Year |
|---|---|
| Weekly | 52 |
| Bi-weekly | 26 |
| Semi-monthly | 24 |
| Monthly | 12 |

**Formula:**
```
Annual Bill Total = Σ (bill.amount × occurrences_per_year)
DD Amount = Annual Bill Total ÷ payroll_periods_per_year
```

Buffer contribution per paycheck is added to the DD amount.

### 3. Upcoming Bills View
Shows which bills fall within the current and next pay period, surfaced on the dashboard.

### 4. Buffer / Sinking Fund
A savings goal to build up a cushion in the Bills account. Displayed as a distinct item in the bills list (visually differentiated with a badge/color).

- Goal type: flat dollar amount OR X months of total monthly bills (computed dynamically)
- Contribution: flat amount per paycheck (adds to DD calculation)
- Tracks: current balance (manually entered), % progress toward goal, projected completion date
- One buffer goal per user

### 5. Escrow Calculator (Stateless)
A one-off projection tool. User enters:
- Current Bills account balance
- Optionally, a pending bill change or DD amount change

The app simulates the account balance forward by alternating:
- **+** DD deposit on each pay date
- **−** Bill payment on each bill's due date

Flags any future date where the balance goes negative (shortfall). No persistence — results are not saved.

---

## Data Model

### `bills`
| Column | Type | Notes |
|---|---|---|
| id | text PK | |
| userId | text FK → user | |
| name | text | |
| biller | text | nullable |
| amount | numeric | |
| frequency | enum | weekly/bi-weekly/semi-monthly/monthly/quarterly/semi-annual/annual |
| dueDay | integer | 1–31 |
| dueMonth | integer[] | nullable; months bill is due (1-based) |
| startDate | date | |
| isActive | boolean | default true |
| createdAt | timestamp | |
| updatedAt | timestamp | |

### `payroll_settings`
| Column | Type | Notes |
|---|---|---|
| id | text PK | |
| userId | text FK → user | unique |
| frequency | enum | weekly/bi-weekly/semi-monthly/monthly |
| nextPayDate | date | |
| createdAt | timestamp | |
| updatedAt | timestamp | |

### `buffer_goals`
| Column | Type | Notes |
|---|---|---|
| id | text PK | |
| userId | text FK → user | unique |
| goalType | enum | flat/months |
| goalValue | numeric | dollar amount or number of months |
| contributionPerPaycheck | numeric | |
| currentBalance | numeric | manually entered |
| createdAt | timestamp | |
| updatedAt | timestamp | |

Auth tables (user, session, account, verification) are already scaffolded via Better Auth.

---

## Routes

```
/(marketing)
  /                          Landing page (+ future: /pricing, /about)

/(auth)
  /sign-in                   Sign in
  /sign-up                   Sign up

/(app)
  /app                       Dashboard — DD amount, upcoming bills, buffer card
  /app/bills/new             Add bill
  /app/bills/[id]/edit       Edit bill
  /app/settings              Payroll frequency + next pay date
  /app/escrow                Escrow calculator (stateless)
```

---

## Tech Stack

Already scaffolded:
- **Next.js 16** (App Router, Turbopack), React 19, TypeScript
- **Tailwind CSS v4**, shadcn/ui, lucide-react
- **Drizzle ORM** + **Neon** (Postgres)
- **Better Auth** (auth already wired, migrations run)

---

## Out of Scope for MVP

- Plaid integration (real-time account balance)
- Push/email alerts for upcoming bills or shortfalls
- Multiple buffer goals
- Bill payment tracking / reconciliation
- Shared household / multi-user collaboration
- Mobile app
