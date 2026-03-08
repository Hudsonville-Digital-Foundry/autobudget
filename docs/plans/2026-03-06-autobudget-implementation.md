# Autobudget MVP Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a two-account budgeting app that calculates the correct direct deposit split to a Bills account based on recurring bills and payroll schedule.

**Architecture:** Next.js App Router with Server Actions for mutations, Drizzle ORM + Neon Postgres for data, Better Auth for auth (already wired). Core budget math lives in a pure calculation library (`src/lib/budget.ts`) tested with Vitest. UI is built with shadcn/ui components on top of Tailwind v4.

**Tech Stack:** Next.js 16, React 19, TypeScript, Tailwind v4, shadcn/ui, Drizzle ORM, Neon Postgres, Better Auth, Vitest, date-fns

---

## Task 1: Install Vitest + date-fns

**Files:**
- Create: `vitest.config.ts`
- Modify: `package.json` (scripts)

**Step 1: Install dependencies**

```bash
bun add -d vitest @vitest/ui
bun add date-fns
```

**Step 2: Create vitest config**

```typescript
// vitest.config.ts
import { defineConfig } from 'vitest/config'
import path from 'path'

export default defineConfig({
  test: {
    environment: 'node',
    globals: true,
  },
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
})
```

**Step 3: Add test script to package.json**

Add to the `"scripts"` object in `package.json`:
```json
"test": "vitest run",
"test:watch": "vitest"
```

**Step 4: Verify**

```bash
bun test
```
Expected: "No test files found" (not an error — no tests yet)

**Step 5: Commit**

```bash
git add vitest.config.ts package.json bun.lock
git commit -m "chore: add vitest and date-fns"
```

---

## Task 2: Database Schema — Bills Table

**Files:**
- Create: `src/db/schema/bills.ts`

**Step 1: Create the schema file**

```typescript
// src/db/schema/bills.ts
import {
  pgTable, pgEnum, text, numeric, integer, boolean, date, timestamp
} from "drizzle-orm/pg-core"
import { user } from "./auth"

export const billFrequencyEnum = pgEnum("bill_frequency", [
  "weekly", "bi-weekly", "semi-monthly", "monthly",
  "quarterly", "semi-annual", "annual",
])

export const bills = pgTable("bills", {
  id: text("id").primaryKey().$defaultFn(() => crypto.randomUUID()),
  userId: text("user_id").notNull().references(() => user.id, { onDelete: "cascade" }),
  name: text("name").notNull(),
  biller: text("biller"),
  amount: numeric("amount", { precision: 10, scale: 2 }).notNull(),
  frequency: billFrequencyEnum("frequency").notNull(),
  dueDay: integer("due_day").notNull(), // 1–31, day of month payment is due
  dueMonths: integer("due_months").array(), // null = every applicable period; [1,4,7,10] = Jan/Apr/Jul/Oct
  startDate: date("start_date").notNull(),
  isActive: boolean("is_active").default(true).notNull(),
  createdAt: timestamp("created_at").defaultNow().notNull(),
  updatedAt: timestamp("updated_at").defaultNow().$onUpdate(() => new Date()).notNull(),
})

export type Bill = typeof bills.$inferSelect
export type NewBill = typeof bills.$inferInsert
```

**Step 2: Commit**

```bash
git add src/db/schema/bills.ts
git commit -m "feat: add bills schema"
```

---

## Task 3: Database Schema — Payroll Settings + Buffer Goals

**Files:**
- Create: `src/db/schema/payroll.ts`

**Step 1: Create the schema file**

```typescript
// src/db/schema/payroll.ts
import {
  pgTable, pgEnum, text, numeric, date, timestamp
} from "drizzle-orm/pg-core"
import { user } from "./auth"

export const payrollFrequencyEnum = pgEnum("payroll_frequency", [
  "weekly", "bi-weekly", "semi-monthly", "monthly",
])

export const bufferGoalTypeEnum = pgEnum("buffer_goal_type", ["flat", "months"])

export const payrollSettings = pgTable("payroll_settings", {
  id: text("id").primaryKey().$defaultFn(() => crypto.randomUUID()),
  userId: text("user_id").notNull().unique().references(() => user.id, { onDelete: "cascade" }),
  frequency: payrollFrequencyEnum("frequency").notNull(),
  nextPayDate: date("next_pay_date").notNull(),
  createdAt: timestamp("created_at").defaultNow().notNull(),
  updatedAt: timestamp("updated_at").defaultNow().$onUpdate(() => new Date()).notNull(),
})

export const bufferGoals = pgTable("buffer_goals", {
  id: text("id").primaryKey().$defaultFn(() => crypto.randomUUID()),
  userId: text("user_id").notNull().unique().references(() => user.id, { onDelete: "cascade" }),
  goalType: bufferGoalTypeEnum("goal_type").notNull(), // "flat" = dollar amount, "months" = X months of bills
  goalValue: numeric("goal_value", { precision: 10, scale: 2 }).notNull(),
  contributionPerPaycheck: numeric("contribution_per_paycheck", { precision: 10, scale: 2 }).notNull(),
  currentBalance: numeric("current_balance", { precision: 10, scale: 2 }).default("0").notNull(),
  createdAt: timestamp("created_at").defaultNow().notNull(),
  updatedAt: timestamp("updated_at").defaultNow().$onUpdate(() => new Date()).notNull(),
})

export type PayrollSettings = typeof payrollSettings.$inferSelect
export type NewPayrollSettings = typeof payrollSettings.$inferInsert
export type BufferGoal = typeof bufferGoals.$inferSelect
export type NewBufferGoal = typeof bufferGoals.$inferInsert
```

**Step 2: Commit**

```bash
git add src/db/schema/payroll.ts
git commit -m "feat: add payroll settings and buffer goal schema"
```

---

## Task 4: Update Schema Index + Run Migration

**Files:**
- Modify: `src/db/schema/index.ts`

**Step 1: Export new schemas**

```typescript
// src/db/schema/index.ts
export * from './auth'
export * from './bills'
export * from './payroll'
```

**Step 2: Generate migration**

```bash
bun run db:generate
```
Expected: creates a new `.sql` file in `src/db/migrations/`

**Step 3: Apply migration**

```bash
bun run db:migrate
```
Expected: "migrations applied successfully" (or similar from drizzle-kit)

**Step 4: Commit**

```bash
git add src/db/schema/index.ts src/db/migrations/
git commit -m "feat: apply bills, payroll, and buffer schema migration"
```

---

## Task 5: Core Calculation Library — Types + Annual Normalization

**Files:**
- Create: `src/lib/budget.ts`
- Create: `src/lib/budget.test.ts`

**Step 1: Write the failing tests**

```typescript
// src/lib/budget.test.ts
import { describe, it, expect } from 'vitest'
import { getAnnualAmount, BILL_PERIODS_PER_YEAR } from './budget'

describe('getAnnualAmount', () => {
  it('returns amount × 12 for monthly bills', () => {
    expect(getAnnualAmount(100, 'monthly')).toBe(1200)
  })

  it('returns amount × 26 for bi-weekly bills', () => {
    expect(getAnnualAmount(318, 'bi-weekly')).toBe(8268)
  })

  it('returns amount × 4 for quarterly bills', () => {
    expect(getAnnualAmount(364.36, 'quarterly')).toBeCloseTo(1457.44)
  })

  it('returns amount × 1 for annual bills', () => {
    expect(getAnnualAmount(235, 'annual')).toBe(235)
  })

  it('returns amount × 2 for semi-annual bills', () => {
    expect(getAnnualAmount(100, 'semi-annual')).toBe(200)
  })

  it('returns amount × 52 for weekly bills', () => {
    expect(getAnnualAmount(50, 'weekly')).toBe(2600)
  })

  it('returns amount × 24 for semi-monthly bills', () => {
    expect(getAnnualAmount(50, 'semi-monthly')).toBe(1200)
  })
})
```

**Step 2: Run test to confirm failure**

```bash
bun test
```
Expected: FAIL — "Cannot find module './budget'"

**Step 3: Implement**

```typescript
// src/lib/budget.ts
export type BillFrequency =
  | 'weekly' | 'bi-weekly' | 'semi-monthly' | 'monthly'
  | 'quarterly' | 'semi-annual' | 'annual'

export type PayrollFrequency = 'weekly' | 'bi-weekly' | 'semi-monthly' | 'monthly'

export const BILL_PERIODS_PER_YEAR: Record<BillFrequency, number> = {
  weekly: 52,
  'bi-weekly': 26,
  'semi-monthly': 24,
  monthly: 12,
  quarterly: 4,
  'semi-annual': 2,
  annual: 1,
}

export const PAYROLL_PERIODS_PER_YEAR: Record<PayrollFrequency, number> = {
  weekly: 52,
  'bi-weekly': 26,
  'semi-monthly': 24,
  monthly: 12,
}

export function getAnnualAmount(amount: number, frequency: BillFrequency): number {
  return amount * BILL_PERIODS_PER_YEAR[frequency]
}
```

**Step 4: Run tests to confirm pass**

```bash
bun test
```
Expected: 7 passed

**Step 5: Commit**

```bash
git add src/lib/budget.ts src/lib/budget.test.ts
git commit -m "feat: add bill frequency normalization"
```

---

## Task 6: Core Calculation Library — DD Amount

**Files:**
- Modify: `src/lib/budget.ts`
- Modify: `src/lib/budget.test.ts`

**Step 1: Write failing tests**

Add to `src/lib/budget.test.ts`:

```typescript
import { calculateDDAmount } from './budget'

describe('calculateDDAmount', () => {
  const bills = [
    { amount: 2866.75, frequency: 'monthly' as BillFrequency, isActive: true },   // mortgage
    { amount: 197.96,  frequency: 'monthly' as BillFrequency, isActive: true },   // cellular
    { amount: 318,     frequency: 'bi-weekly' as BillFrequency, isActive: true }, // debt mgmt
    { amount: 235,     frequency: 'annual' as BillFrequency, isActive: true },    // zoo membership
    { amount: 100,     frequency: 'monthly' as BillFrequency, isActive: false },  // inactive
  ]

  it('calculates bi-weekly DD amount excluding inactive bills', () => {
    // Annual: (2866.75 * 12) + (197.96 * 12) + (318 * 26) + (235 * 1)
    //       = 34401 + 2375.52 + 8268 + 235 = 45279.52
    // Per bi-weekly: 45279.52 / 26 = 1741.52...
    const result = calculateDDAmount(bills, 'bi-weekly', 0)
    expect(result).toBeCloseTo(1741.52, 0)
  })

  it('adds buffer contribution per paycheck', () => {
    const withBuffer = calculateDDAmount(bills, 'bi-weekly', 100)
    const withoutBuffer = calculateDDAmount(bills, 'bi-weekly', 0)
    expect(withBuffer - withoutBuffer).toBeCloseTo(100)
  })

  it('returns 0 when all bills are inactive', () => {
    const inactiveBills = bills.map(b => ({ ...b, isActive: false }))
    expect(calculateDDAmount(inactiveBills, 'bi-weekly', 0)).toBe(0)
  })

  it('calculates monthly DD amount', () => {
    const monthlyBills = [{ amount: 1200, frequency: 'monthly' as BillFrequency, isActive: true }]
    expect(calculateDDAmount(monthlyBills, 'monthly', 0)).toBe(1200)
  })
})
```

Also add the import at top of test file:
```typescript
import { getAnnualAmount, calculateDDAmount, BILL_PERIODS_PER_YEAR, BillFrequency } from './budget'
```

**Step 2: Run tests to confirm failure**

```bash
bun test
```
Expected: FAIL — "calculateDDAmount is not a function"

**Step 3: Implement**

Add to `src/lib/budget.ts`:

```typescript
export type BillInput = {
  amount: number
  frequency: BillFrequency
  isActive: boolean
}

export function calculateDDAmount(
  bills: BillInput[],
  payrollFrequency: PayrollFrequency,
  bufferContributionPerPaycheck: number = 0
): number {
  const annualTotal = bills
    .filter(b => b.isActive)
    .reduce((sum, bill) => sum + getAnnualAmount(bill.amount, bill.frequency), 0)
  const periods = PAYROLL_PERIODS_PER_YEAR[payrollFrequency]
  return annualTotal / periods + bufferContributionPerPaycheck
}
```

**Step 4: Run tests**

```bash
bun test
```
Expected: all passing

**Step 5: Commit**

```bash
git add src/lib/budget.ts src/lib/budget.test.ts
git commit -m "feat: add DD amount calculation"
```

---

## Task 7: Core Calculation Library — Upcoming Bills

**Files:**
- Modify: `src/lib/budget.ts`
- Modify: `src/lib/budget.test.ts`

**Step 1: Write failing tests**

Add to `src/lib/budget.test.ts`:

```typescript
import { getUpcomingBills, UpcomingBill, FullBillInput } from './budget'

describe('getUpcomingBills', () => {
  const periodStart = new Date('2026-03-01')
  const periodEnd = new Date('2026-03-14') // bi-weekly period

  const monthlyBill: FullBillInput = {
    id: '1', name: 'Mortgage', amount: 2866.75,
    frequency: 'monthly', dueDay: 1, dueMonths: null, isActive: true,
  }
  const quarterlyBill: FullBillInput = {
    id: '2', name: 'Water', amount: 364.36,
    frequency: 'quarterly', dueDay: 6, dueMonths: [1, 4, 7, 10], isActive: true,
  }
  const annualBill: FullBillInput = {
    id: '3', name: 'Zoo', amount: 235,
    frequency: 'annual', dueDay: 15, dueMonths: [6], isActive: true,
  }

  it('includes a monthly bill whose due day falls in the period', () => {
    const result = getUpcomingBills([monthlyBill], periodStart, periodEnd)
    expect(result).toHaveLength(1)
    expect(result[0].name).toBe('Mortgage')
    expect(result[0].dueDate).toEqual(new Date('2026-03-01'))
  })

  it('includes a quarterly bill due in the period month', () => {
    // Water is due on day 6 of Jan/Apr/Jul/Oct — March is NOT a due month
    const result = getUpcomingBills([quarterlyBill], periodStart, periodEnd)
    expect(result).toHaveLength(0)
  })

  it('includes a quarterly bill when period includes a due month', () => {
    const aprilStart = new Date('2026-04-01')
    const aprilEnd = new Date('2026-04-14')
    const result = getUpcomingBills([quarterlyBill], aprilStart, aprilEnd)
    expect(result).toHaveLength(1)
    expect(result[0].dueDate).toEqual(new Date('2026-04-06'))
  })

  it('excludes inactive bills', () => {
    const inactive = { ...monthlyBill, isActive: false }
    const result = getUpcomingBills([inactive], periodStart, periodEnd)
    expect(result).toHaveLength(0)
  })

  it('excludes bills whose due day falls outside the period', () => {
    const lateBill: FullBillInput = {
      ...monthlyBill, dueDay: 20
    }
    const result = getUpcomingBills([lateBill], periodStart, periodEnd)
    expect(result).toHaveLength(0)
  })
})
```

**Step 2: Run tests to confirm failure**

```bash
bun test
```
Expected: FAIL

**Step 3: Implement**

Add to `src/lib/budget.ts`:

```typescript
import { addDays, isWithinInterval, getDaysInMonth } from 'date-fns'

export type FullBillInput = BillInput & {
  id: string
  name: string
  dueDay: number
  dueMonths: number[] | null
}

export type UpcomingBill = {
  id: string
  name: string
  amount: number
  dueDate: Date
  frequency: BillFrequency
}

export function getUpcomingBills(
  bills: FullBillInput[],
  periodStart: Date,
  periodEnd: Date
): UpcomingBill[] {
  const result: UpcomingBill[] = []

  for (const bill of bills) {
    if (!bill.isActive) continue

    // Walk each month that overlaps with the period
    const months = getMonthsInRange(periodStart, periodEnd)

    for (const { year, month } of months) {
      // Check if this bill is due in this month
      if (bill.dueMonths !== null && !bill.dueMonths.includes(month)) continue

      // Clamp dueDay to valid range for this month
      const maxDay = getDaysInMonth(new Date(year, month - 1))
      const day = Math.min(bill.dueDay, maxDay)
      const dueDate = new Date(year, month - 1, day)

      if (isWithinInterval(dueDate, { start: periodStart, end: periodEnd })) {
        result.push({
          id: bill.id,
          name: bill.name,
          amount: bill.amount,
          dueDate,
          frequency: bill.frequency,
        })
      }
    }
  }

  return result.sort((a, b) => a.dueDate.getTime() - b.dueDate.getTime())
}

function getMonthsInRange(start: Date, end: Date): { year: number; month: number }[] {
  const months: { year: number; month: number }[] = []
  let current = new Date(start.getFullYear(), start.getMonth(), 1)
  const endMonth = new Date(end.getFullYear(), end.getMonth(), 1)

  while (current <= endMonth) {
    months.push({ year: current.getFullYear(), month: current.getMonth() + 1 })
    current = new Date(current.getFullYear(), current.getMonth() + 1, 1)
  }
  return months
}
```

**Step 4: Run tests**

```bash
bun test
```
Expected: all passing

**Step 5: Commit**

```bash
git add src/lib/budget.ts src/lib/budget.test.ts
git commit -m "feat: add upcoming bills calculation"
```

---

## Task 8: Core Calculation Library — Escrow Projection

**Files:**
- Modify: `src/lib/budget.ts`
- Modify: `src/lib/budget.test.ts`

**Step 1: Write failing tests**

Add to `src/lib/budget.test.ts`:

```typescript
import { projectBalance, ProjectionEntry } from './budget'

describe('projectBalance', () => {
  const bills: FullBillInput[] = [
    {
      id: '1', name: 'Rent', amount: 1000,
      frequency: 'monthly', dueDay: 1, dueMonths: null, isActive: true,
    },
  ]

  // Bi-weekly payroll, $500/paycheck DD, starting balance $200
  // Pay dates: Jan 1, Jan 15, Feb 1, ...
  const nextPayDate = new Date('2026-01-01')

  it('starts at the provided balance', () => {
    const entries = projectBalance(200, bills, 'bi-weekly', nextPayDate, 500, 1)
    expect(entries[0].balance).toBeGreaterThanOrEqual(0)
  })

  it('adds DD amount on pay dates', () => {
    const entries = projectBalance(0, bills, 'bi-weekly', nextPayDate, 500, 1)
    const payEntry = entries.find(e => e.type === 'deposit')
    expect(payEntry).toBeDefined()
    expect(payEntry!.amount).toBe(500)
  })

  it('subtracts bill on due date', () => {
    const entries = projectBalance(2000, bills, 'bi-weekly', nextPayDate, 500, 1)
    const billEntry = entries.find(e => e.type === 'bill')
    expect(billEntry).toBeDefined()
    expect(billEntry!.amount).toBe(-1000)
  })

  it('flags shortfall when balance goes negative', () => {
    // $0 start, $100/paycheck, $1000 bill on day 1
    const entries = projectBalance(0, bills, 'bi-weekly', nextPayDate, 100, 1)
    const shortfall = entries.find(e => e.isShortfall)
    expect(shortfall).toBeDefined()
  })

  it('does not flag shortfall when balance stays positive', () => {
    // $5000 start, plenty of runway
    const entries = projectBalance(5000, bills, 'bi-weekly', nextPayDate, 500, 1)
    expect(entries.some(e => e.isShortfall)).toBe(false)
  })
})
```

**Step 2: Run tests to confirm failure**

```bash
bun test
```
Expected: FAIL

**Step 3: Implement**

Add to `src/lib/budget.ts`:

```typescript
import { addDays, addWeeks, addMonths } from 'date-fns'

export type ProjectionEntry = {
  date: Date
  type: 'deposit' | 'bill'
  description: string
  amount: number      // positive = credit, negative = debit
  balance: number
  isShortfall: boolean
}

export function projectBalance(
  startingBalance: number,
  bills: FullBillInput[],
  payrollFrequency: PayrollFrequency,
  nextPayDate: Date,
  ddAmount: number,
  months: number = 12
): ProjectionEntry[] {
  const endDate = addMonths(nextPayDate, months)

  // Generate deposit events
  const deposits = generatePayDates(nextPayDate, payrollFrequency, endDate).map(date => ({
    date, type: 'deposit' as const, description: 'Direct Deposit', amount: ddAmount,
  }))

  // Generate bill events
  const billEvents = bills
    .filter(b => b.isActive)
    .flatMap(bill => {
      return generateBillDates(bill, nextPayDate, endDate).map(date => ({
        date, type: 'bill' as const, description: bill.name, amount: -bill.amount,
      }))
    })

  // Merge and sort
  const events = [...deposits, ...billEvents].sort((a, b) => a.date.getTime() - b.date.getTime())

  // Walk through, compute running balance
  let balance = startingBalance
  return events.map(event => {
    balance += event.amount
    return { ...event, balance, isShortfall: balance < 0 }
  })
}

function generatePayDates(first: Date, frequency: PayrollFrequency, end: Date): Date[] {
  const dates: Date[] = []
  let current = new Date(first)
  while (current <= end) {
    dates.push(new Date(current))
    switch (frequency) {
      case 'weekly':       current = addWeeks(current, 1); break
      case 'bi-weekly':    current = addWeeks(current, 2); break
      case 'semi-monthly':
        // 1st and 15th of each month
        current = current.getDate() < 15
          ? new Date(current.getFullYear(), current.getMonth(), 15)
          : new Date(current.getFullYear(), current.getMonth() + 1, 1)
        break
      case 'monthly':      current = addMonths(current, 1); break
    }
  }
  return dates
}

function generateBillDates(bill: FullBillInput, start: Date, end: Date): Date[] {
  const dates: Date[] = []
  const months = getMonthsInRange(start, end)

  for (const { year, month } of months) {
    if (bill.dueMonths !== null && !bill.dueMonths.includes(month)) continue

    const maxDay = getDaysInMonth(new Date(year, month - 1))
    const day = Math.min(bill.dueDay, maxDay)
    const date = new Date(year, month - 1, day)

    if (date >= start && date <= end) dates.push(date)
  }
  return dates
}
```

**Step 4: Run tests**

```bash
bun test
```
Expected: all passing

**Step 5: Commit**

```bash
git add src/lib/budget.ts src/lib/budget.test.ts
git commit -m "feat: add escrow projection calculation"
```

---

## Task 9: Server Actions — Payroll Settings

**Files:**
- Create: `src/app/actions/payroll.ts`

**Step 1: Create the file**

```typescript
// src/app/actions/payroll.ts
'use server'

import { db } from '@/db'
import { payrollSettings } from '@/db/schema'
import { auth } from '@/lib/auth'
import { headers } from 'next/headers'
import { eq } from 'drizzle-orm'
import { revalidatePath } from 'next/cache'

async function requireUser() {
  const session = await auth.api.getSession({ headers: await headers() })
  if (!session?.user) throw new Error('Unauthorized')
  return session.user
}

export async function getPayrollSettings() {
  const user = await requireUser()
  const [settings] = await db
    .select()
    .from(payrollSettings)
    .where(eq(payrollSettings.userId, user.id))
  return settings ?? null
}

export async function upsertPayrollSettings(data: {
  frequency: 'weekly' | 'bi-weekly' | 'semi-monthly' | 'monthly'
  nextPayDate: string // ISO date string YYYY-MM-DD
}) {
  const user = await requireUser()

  await db
    .insert(payrollSettings)
    .values({ userId: user.id, ...data })
    .onConflictDoUpdate({
      target: payrollSettings.userId,
      set: { frequency: data.frequency, nextPayDate: data.nextPayDate },
    })

  revalidatePath('/app')
  revalidatePath('/app/settings')
}
```

**Step 2: Commit**

```bash
git add src/app/actions/payroll.ts
git commit -m "feat: add payroll settings server actions"
```

---

## Task 10: Server Actions — Bills CRUD

**Files:**
- Create: `src/app/actions/bills.ts`

**Step 1: Create the file**

```typescript
// src/app/actions/bills.ts
'use server'

import { db } from '@/db'
import { bills } from '@/db/schema'
import { auth } from '@/lib/auth'
import { headers } from 'next/headers'
import { eq, and } from 'drizzle-orm'
import { revalidatePath } from 'next/cache'
import { BillFrequency } from '@/lib/budget'

async function requireUser() {
  const session = await auth.api.getSession({ headers: await headers() })
  if (!session?.user) throw new Error('Unauthorized')
  return session.user
}

export type BillFormData = {
  name: string
  biller?: string
  amount: string // numeric as string (from form inputs)
  frequency: BillFrequency
  dueDay: number
  dueMonths?: number[] | null
  startDate: string // ISO date string
}

export async function getUserBills() {
  const user = await requireUser()
  return db.select().from(bills).where(eq(bills.userId, user.id))
}

export async function createBill(data: BillFormData) {
  const user = await requireUser()

  await db.insert(bills).values({
    userId: user.id,
    name: data.name,
    biller: data.biller ?? null,
    amount: data.amount,
    frequency: data.frequency,
    dueDay: data.dueDay,
    dueMonths: data.dueMonths ?? null,
    startDate: data.startDate,
    isActive: true,
  })

  revalidatePath('/app')
  revalidatePath('/app/bills')
}

export async function updateBill(id: string, data: Partial<BillFormData> & { isActive?: boolean }) {
  const user = await requireUser()

  await db
    .update(bills)
    .set({
      ...(data.name !== undefined && { name: data.name }),
      ...(data.biller !== undefined && { biller: data.biller }),
      ...(data.amount !== undefined && { amount: data.amount }),
      ...(data.frequency !== undefined && { frequency: data.frequency }),
      ...(data.dueDay !== undefined && { dueDay: data.dueDay }),
      ...(data.dueMonths !== undefined && { dueMonths: data.dueMonths }),
      ...(data.startDate !== undefined && { startDate: data.startDate }),
      ...(data.isActive !== undefined && { isActive: data.isActive }),
    })
    .where(and(eq(bills.id, id), eq(bills.userId, user.id)))

  revalidatePath('/app')
  revalidatePath('/app/bills')
}

export async function deleteBill(id: string) {
  const user = await requireUser()
  await db.delete(bills).where(and(eq(bills.id, id), eq(bills.userId, user.id)))
  revalidatePath('/app')
  revalidatePath('/app/bills')
}
```

**Step 2: Commit**

```bash
git add src/app/actions/bills.ts
git commit -m "feat: add bills CRUD server actions"
```

---

## Task 11: Server Actions — Buffer Goal

**Files:**
- Create: `src/app/actions/buffer.ts`

**Step 1: Create the file**

```typescript
// src/app/actions/buffer.ts
'use server'

import { db } from '@/db'
import { bufferGoals } from '@/db/schema'
import { auth } from '@/lib/auth'
import { headers } from 'next/headers'
import { eq } from 'drizzle-orm'
import { revalidatePath } from 'next/cache'

async function requireUser() {
  const session = await auth.api.getSession({ headers: await headers() })
  if (!session?.user) throw new Error('Unauthorized')
  return session.user
}

export async function getBufferGoal() {
  const user = await requireUser()
  const [goal] = await db.select().from(bufferGoals).where(eq(bufferGoals.userId, user.id))
  return goal ?? null
}

export async function upsertBufferGoal(data: {
  goalType: 'flat' | 'months'
  goalValue: string
  contributionPerPaycheck: string
  currentBalance: string
}) {
  const user = await requireUser()

  await db
    .insert(bufferGoals)
    .values({ userId: user.id, ...data })
    .onConflictDoUpdate({
      target: bufferGoals.userId,
      set: data,
    })

  revalidatePath('/app')
}

export async function updateBufferBalance(currentBalance: string) {
  const user = await requireUser()

  await db
    .update(bufferGoals)
    .set({ currentBalance })
    .where(eq(bufferGoals.userId, user.id))

  revalidatePath('/app')
}
```

**Step 2: Commit**

```bash
git add src/app/actions/buffer.ts
git commit -m "feat: add buffer goal server actions"
```

---

## Task 12: Middleware — Protect /app Routes

**Files:**
- Create: `src/middleware.ts`

**Step 1: Create the middleware**

```typescript
// src/middleware.ts
import { NextRequest, NextResponse } from 'next/server'
import { auth } from '@/lib/auth'

export async function middleware(request: NextRequest) {
  const session = await auth.api.getSession({ headers: request.headers })
  const { pathname } = request.nextUrl

  const isAppRoute = pathname.startsWith('/app')
  const isAuthRoute = pathname.startsWith('/sign-in') || pathname.startsWith('/sign-up')

  if (isAppRoute && !session) {
    return NextResponse.redirect(new URL('/sign-in', request.url))
  }

  if (isAuthRoute && session) {
    return NextResponse.redirect(new URL('/app', request.url))
  }

  return NextResponse.next()
}

export const config = {
  matcher: ['/app/:path*', '/sign-in', '/sign-up'],
}
```

**Step 2: Commit**

```bash
git add src/middleware.ts
git commit -m "feat: add auth middleware for app route protection"
```

---

## Task 13: Install shadcn Components

**Step 1: Install all needed shadcn components at once**

```bash
bunx shadcn add card input label select badge progress separator table sidebar form
```

This will scaffold components into `src/components/ui/`.

**Step 2: Commit**

```bash
git add src/components/
git commit -m "chore: add shadcn ui components"
```

---

## Task 14: Auth Pages — Sign In + Sign Up

**Files:**
- Create: `src/app/(auth)/sign-in/page.tsx`
- Create: `src/app/(auth)/sign-up/page.tsx`

**Step 1: Create sign-in page**

```tsx
// src/app/(auth)/sign-in/page.tsx
'use client'

import { useState } from 'react'
import { useRouter } from 'next/navigation'
import Link from 'next/link'
import { authClient } from '@/lib/auth-client'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card'

export default function SignInPage() {
  const router = useRouter()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    setLoading(true)
    setError('')

    const { error } = await authClient.signIn.email({ email, password })

    if (error) {
      setError(error.message ?? 'Sign in failed')
      setLoading(false)
    } else {
      router.push('/app')
    }
  }

  return (
    <div className="flex min-h-svh items-center justify-center p-6">
      <Card className="w-full max-w-sm">
        <CardHeader>
          <CardTitle>Sign in to Autobudget</CardTitle>
          <CardDescription>Enter your email and password below.</CardDescription>
        </CardHeader>
        <form onSubmit={handleSubmit}>
          <CardContent className="space-y-4">
            {error && <p className="text-sm text-destructive">{error}</p>}
            <div className="space-y-2">
              <Label htmlFor="email">Email</Label>
              <Input id="email" type="email" value={email} onChange={e => setEmail(e.target.value)} required />
            </div>
            <div className="space-y-2">
              <Label htmlFor="password">Password</Label>
              <Input id="password" type="password" value={password} onChange={e => setPassword(e.target.value)} required />
            </div>
          </CardContent>
          <CardFooter className="flex-col gap-3">
            <Button type="submit" className="w-full" disabled={loading}>
              {loading ? 'Signing in…' : 'Sign in'}
            </Button>
            <p className="text-sm text-muted-foreground">
              Don&apos;t have an account?{' '}
              <Link href="/sign-up" className="text-foreground underline">Sign up</Link>
            </p>
          </CardFooter>
        </form>
      </Card>
    </div>
  )
}
```

**Step 2: Create sign-up page**

```tsx
// src/app/(auth)/sign-up/page.tsx
'use client'

import { useState } from 'react'
import { useRouter } from 'next/navigation'
import Link from 'next/link'
import { authClient } from '@/lib/auth-client'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card'

export default function SignUpPage() {
  const router = useRouter()
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    setLoading(true)
    setError('')

    const { error } = await authClient.signUp.email({ name, email, password })

    if (error) {
      setError(error.message ?? 'Sign up failed')
      setLoading(false)
    } else {
      router.push('/app')
    }
  }

  return (
    <div className="flex min-h-svh items-center justify-center p-6">
      <Card className="w-full max-w-sm">
        <CardHeader>
          <CardTitle>Create your account</CardTitle>
          <CardDescription>Start managing your Bills account today.</CardDescription>
        </CardHeader>
        <form onSubmit={handleSubmit}>
          <CardContent className="space-y-4">
            {error && <p className="text-sm text-destructive">{error}</p>}
            <div className="space-y-2">
              <Label htmlFor="name">Name</Label>
              <Input id="name" value={name} onChange={e => setName(e.target.value)} required />
            </div>
            <div className="space-y-2">
              <Label htmlFor="email">Email</Label>
              <Input id="email" type="email" value={email} onChange={e => setEmail(e.target.value)} required />
            </div>
            <div className="space-y-2">
              <Label htmlFor="password">Password</Label>
              <Input id="password" type="password" value={password} onChange={e => setPassword(e.target.value)} required minLength={8} />
            </div>
          </CardContent>
          <CardFooter className="flex-col gap-3">
            <Button type="submit" className="w-full" disabled={loading}>
              {loading ? 'Creating account…' : 'Create account'}
            </Button>
            <p className="text-sm text-muted-foreground">
              Already have an account?{' '}
              <Link href="/sign-in" className="text-foreground underline">Sign in</Link>
            </p>
          </CardFooter>
        </form>
      </Card>
    </div>
  )
}
```

**Step 3: Verify dev server loads both pages**

```bash
bun dev
```
Visit `http://localhost:3000/sign-up` and `http://localhost:3000/sign-in` — both should render without errors.

**Step 4: Commit**

```bash
git add src/app/(auth)/
git commit -m "feat: add sign-in and sign-up pages"
```

---

## Task 15: App Layout — Sidebar Navigation

**Files:**
- Create: `src/components/app-sidebar.tsx`
- Modify: `src/app/(app)/layout.tsx`

**Step 1: Create sidebar component**

```tsx
// src/components/app-sidebar.tsx
'use client'

import Link from 'next/link'
import { usePathname, useRouter } from 'next/navigation'
import { LayoutDashboard, ListChecks, Settings, Calculator, LogOut } from 'lucide-react'
import { authClient } from '@/lib/auth-client'
import {
  Sidebar, SidebarContent, SidebarFooter, SidebarGroup, SidebarGroupContent,
  SidebarMenu, SidebarMenuButton, SidebarMenuItem, SidebarHeader,
} from '@/components/ui/sidebar'

const navItems = [
  { href: '/app',          label: 'Dashboard',  icon: LayoutDashboard },
  { href: '/app/bills',    label: 'Bills',       icon: ListChecks },
  { href: '/app/escrow',   label: 'Escrow Calc', icon: Calculator },
  { href: '/app/settings', label: 'Settings',    icon: Settings },
]

export function AppSidebar() {
  const pathname = usePathname()
  const router = useRouter()

  async function handleSignOut() {
    await authClient.signOut()
    router.push('/sign-in')
  }

  return (
    <Sidebar>
      <SidebarHeader className="p-4">
        <span className="text-lg font-semibold tracking-tight">Autobudget</span>
      </SidebarHeader>
      <SidebarContent>
        <SidebarGroup>
          <SidebarGroupContent>
            <SidebarMenu>
              {navItems.map(item => (
                <SidebarMenuItem key={item.href}>
                  <SidebarMenuButton asChild isActive={pathname === item.href}>
                    <Link href={item.href}>
                      <item.icon className="size-4" />
                      {item.label}
                    </Link>
                  </SidebarMenuButton>
                </SidebarMenuItem>
              ))}
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
      </SidebarContent>
      <SidebarFooter>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton onClick={handleSignOut}>
              <LogOut className="size-4" />
              Sign out
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarFooter>
    </Sidebar>
  )
}
```

**Step 2: Update app layout**

```tsx
// src/app/(app)/layout.tsx
import { SidebarProvider, SidebarInset, SidebarTrigger } from '@/components/ui/sidebar'
import { AppSidebar } from '@/components/app-sidebar'
import { Separator } from '@/components/ui/separator'

export default function AppLayout({ children }: { children: React.ReactNode }) {
  return (
    <SidebarProvider>
      <AppSidebar />
      <SidebarInset>
        <header className="flex h-14 items-center gap-2 border-b px-4">
          <SidebarTrigger className="-ml-1" />
          <Separator orientation="vertical" className="h-4" />
        </header>
        <main className="flex-1 p-6">
          {children}
        </main>
      </SidebarInset>
    </SidebarProvider>
  )
}
```

**Step 3: Verify layout renders**

```bash
bun dev
```
Sign in, then visit `http://localhost:3000/app` — sidebar should appear.

**Step 4: Commit**

```bash
git add src/components/app-sidebar.tsx src/app/(app)/layout.tsx
git commit -m "feat: add app layout with sidebar navigation"
```

---

## Task 16: Settings Page — Payroll Configuration

**Files:**
- Create: `src/app/(app)/app/settings/page.tsx`

**Step 1: Create the page**

```tsx
// src/app/(app)/app/settings/page.tsx
import { getPayrollSettings, upsertPayrollSettings } from '@/app/actions/payroll'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'

export default async function SettingsPage() {
  const settings = await getPayrollSettings()

  async function saveSettings(formData: FormData) {
    'use server'
    await upsertPayrollSettings({
      frequency: formData.get('frequency') as 'weekly' | 'bi-weekly' | 'semi-monthly' | 'monthly',
      nextPayDate: formData.get('nextPayDate') as string,
    })
  }

  return (
    <div className="max-w-lg space-y-6">
      <div>
        <h1 className="text-2xl font-semibold">Settings</h1>
        <p className="text-muted-foreground text-sm">Configure your payroll schedule.</p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Payroll Schedule</CardTitle>
          <CardDescription>
            This determines how often you receive a paycheck and how we calculate your direct deposit split.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form action={saveSettings} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="frequency">Pay Frequency</Label>
              <Select name="frequency" defaultValue={settings?.frequency ?? 'bi-weekly'}>
                <SelectTrigger id="frequency">
                  <SelectValue placeholder="Select frequency" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="weekly">Weekly</SelectItem>
                  <SelectItem value="bi-weekly">Bi-weekly (every 2 weeks)</SelectItem>
                  <SelectItem value="semi-monthly">Semi-monthly (1st & 15th)</SelectItem>
                  <SelectItem value="monthly">Monthly</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-2">
              <Label htmlFor="nextPayDate">Next Pay Date</Label>
              <Input
                id="nextPayDate"
                name="nextPayDate"
                type="date"
                defaultValue={settings?.nextPayDate ?? ''}
                required
              />
            </div>

            <Button type="submit">Save Settings</Button>
          </form>
        </CardContent>
      </Card>
    </div>
  )
}
```

**Step 2: Verify**

Visit `http://localhost:3000/app/settings` — form renders with selects. Save settings, refresh, values persist.

**Step 3: Commit**

```bash
git add src/app/(app)/app/settings/
git commit -m "feat: add settings page with payroll configuration"
```

---

## Task 17: Bills List Page

**Files:**
- Create: `src/app/(app)/app/bills/page.tsx`

**Step 1: Create the page**

```tsx
// src/app/(app)/app/bills/page.tsx
import Link from 'next/link'
import { getUserBills, deleteBill, updateBill } from '@/app/actions/bills'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import {
  Table, TableBody, TableCell, TableHead, TableHeader, TableRow,
} from '@/components/ui/table'
import { Plus, Pencil } from 'lucide-react'

const FREQUENCY_LABELS: Record<string, string> = {
  weekly: 'Weekly', 'bi-weekly': 'Bi-weekly', 'semi-monthly': 'Semi-monthly',
  monthly: 'Monthly', quarterly: 'Quarterly', 'semi-annual': 'Semi-annual', annual: 'Annual',
}

export default async function BillsPage() {
  const bills = await getUserBills()

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold">Bills</h1>
          <p className="text-sm text-muted-foreground">All recurring bills in your Bills account.</p>
        </div>
        <Button asChild>
          <Link href="/app/bills/new">
            <Plus className="size-4" />
            Add Bill
          </Link>
        </Button>
      </div>

      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Name</TableHead>
            <TableHead>Biller</TableHead>
            <TableHead>Frequency</TableHead>
            <TableHead className="text-right">Amount</TableHead>
            <TableHead>Status</TableHead>
            <TableHead />
          </TableRow>
        </TableHeader>
        <TableBody>
          {bills.length === 0 && (
            <TableRow>
              <TableCell colSpan={6} className="text-center text-muted-foreground py-12">
                No bills yet. Add your first bill to get started.
              </TableCell>
            </TableRow>
          )}
          {bills.map(bill => (
            <TableRow key={bill.id} className={!bill.isActive ? 'opacity-50' : ''}>
              <TableCell className="font-medium">{bill.name}</TableCell>
              <TableCell className="text-muted-foreground">{bill.biller ?? '—'}</TableCell>
              <TableCell>{FREQUENCY_LABELS[bill.frequency]}</TableCell>
              <TableCell className="text-right font-mono">
                ${Number(bill.amount).toFixed(2)}
              </TableCell>
              <TableCell>
                <Badge variant={bill.isActive ? 'default' : 'secondary'}>
                  {bill.isActive ? 'Active' : 'Paused'}
                </Badge>
              </TableCell>
              <TableCell className="text-right">
                <Button variant="ghost" size="icon" asChild>
                  <Link href={`/app/bills/${bill.id}/edit`}>
                    <Pencil className="size-4" />
                  </Link>
                </Button>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  )
}
```

**Step 2: Verify**

Visit `http://localhost:3000/app/bills` — table renders (empty state if no bills yet).

**Step 3: Commit**

```bash
git add src/app/(app)/app/bills/page.tsx
git commit -m "feat: add bills list page"
```

---

## Task 18: Add Bill Page

**Files:**
- Create: `src/app/(app)/app/bills/new/page.tsx`
- Create: `src/components/bill-form.tsx`

**Step 1: Create shared bill form component**

```tsx
// src/components/bill-form.tsx
'use client'

import { useState } from 'react'
import { useRouter } from 'next/navigation'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import type { BillFormData } from '@/app/actions/bills'
import type { BillFrequency } from '@/lib/budget'

// Months that need a dueMonths selection (non-monthly/non-weekly)
const NEEDS_DUE_MONTHS: BillFrequency[] = ['quarterly', 'semi-annual', 'annual']
const ALL_MONTHS = [
  { value: 1, label: 'January' }, { value: 2, label: 'February' },
  { value: 3, label: 'March' },   { value: 4, label: 'April' },
  { value: 5, label: 'May' },     { value: 6, label: 'June' },
  { value: 7, label: 'July' },    { value: 8, label: 'August' },
  { value: 9, label: 'September'},{ value: 10, label: 'October' },
  { value: 11, label: 'November'},{ value: 12, label: 'December' },
]

type Props = {
  defaultValues?: Partial<BillFormData & { isActive: boolean }>
  onSubmit: (data: BillFormData & { isActive?: boolean }) => Promise<void>
  submitLabel: string
}

export function BillForm({ defaultValues, onSubmit, submitLabel }: Props) {
  const router = useRouter()
  const [frequency, setFrequency] = useState<BillFrequency>(defaultValues?.frequency ?? 'monthly')
  const [selectedMonths, setSelectedMonths] = useState<number[]>(defaultValues?.dueMonths ?? [])
  const [loading, setLoading] = useState(false)

  const needsDueMonths = NEEDS_DUE_MONTHS.includes(frequency)

  function toggleMonth(month: number) {
    setSelectedMonths(prev =>
      prev.includes(month) ? prev.filter(m => m !== month) : [...prev, month]
    )
  }

  async function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setLoading(true)
    const form = new FormData(e.currentTarget)

    await onSubmit({
      name: form.get('name') as string,
      biller: form.get('biller') as string || undefined,
      amount: form.get('amount') as string,
      frequency,
      dueDay: parseInt(form.get('dueDay') as string),
      dueMonths: needsDueMonths ? selectedMonths : null,
      startDate: form.get('startDate') as string,
    })

    router.push('/app/bills')
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-4 max-w-md">
      <div className="space-y-2">
        <Label htmlFor="name">Bill Name</Label>
        <Input id="name" name="name" defaultValue={defaultValues?.name} required />
      </div>

      <div className="space-y-2">
        <Label htmlFor="biller">Biller <span className="text-muted-foreground">(optional)</span></Label>
        <Input id="biller" name="biller" defaultValue={defaultValues?.biller ?? ''} />
      </div>

      <div className="space-y-2">
        <Label htmlFor="amount">Amount ($)</Label>
        <Input id="amount" name="amount" type="number" step="0.01" min="0"
          defaultValue={defaultValues?.amount} required />
      </div>

      <div className="space-y-2">
        <Label htmlFor="frequency">Frequency</Label>
        <Select value={frequency} onValueChange={v => setFrequency(v as BillFrequency)}>
          <SelectTrigger id="frequency">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="weekly">Weekly</SelectItem>
            <SelectItem value="bi-weekly">Bi-weekly</SelectItem>
            <SelectItem value="semi-monthly">Semi-monthly</SelectItem>
            <SelectItem value="monthly">Monthly</SelectItem>
            <SelectItem value="quarterly">Quarterly</SelectItem>
            <SelectItem value="semi-annual">Semi-annual</SelectItem>
            <SelectItem value="annual">Annual</SelectItem>
          </SelectContent>
        </Select>
      </div>

      {needsDueMonths && (
        <div className="space-y-2">
          <Label>Due Months</Label>
          <div className="flex flex-wrap gap-2">
            {ALL_MONTHS.map(m => (
              <button
                key={m.value}
                type="button"
                onClick={() => toggleMonth(m.value)}
                className={`rounded-md px-3 py-1 text-sm border transition-colors ${
                  selectedMonths.includes(m.value)
                    ? 'bg-primary text-primary-foreground border-primary'
                    : 'border-border hover:bg-muted'
                }`}
              >
                {m.label.slice(0, 3)}
              </button>
            ))}
          </div>
        </div>
      )}

      <div className="space-y-2">
        <Label htmlFor="dueDay">Due Day of Month</Label>
        <Input id="dueDay" name="dueDay" type="number" min="1" max="31"
          defaultValue={defaultValues?.dueDay} required />
      </div>

      <div className="space-y-2">
        <Label htmlFor="startDate">Start Date</Label>
        <Input id="startDate" name="startDate" type="date"
          defaultValue={defaultValues?.startDate} required />
      </div>

      <div className="flex gap-3 pt-2">
        <Button type="submit" disabled={loading}>
          {loading ? 'Saving…' : submitLabel}
        </Button>
        <Button type="button" variant="outline" onClick={() => router.back()}>
          Cancel
        </Button>
      </div>
    </form>
  )
}
```

**Step 2: Create add bill page**

```tsx
// src/app/(app)/app/bills/new/page.tsx
import { createBill } from '@/app/actions/bills'
import { BillForm } from '@/components/bill-form'

export default function NewBillPage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold">Add Bill</h1>
        <p className="text-sm text-muted-foreground">Add a new recurring bill to your Bills account.</p>
      </div>
      <BillForm onSubmit={createBill} submitLabel="Add Bill" />
    </div>
  )
}
```

**Step 3: Verify**

Visit `http://localhost:3000/app/bills/new`. Fill out and submit — bill should appear in `/app/bills`.

**Step 4: Commit**

```bash
git add src/components/bill-form.tsx src/app/(app)/app/bills/new/
git commit -m "feat: add bill creation form"
```

---

## Task 19: Edit Bill Page

**Files:**
- Create: `src/app/(app)/app/bills/[id]/edit/page.tsx`

**Step 1: Create the page**

```tsx
// src/app/(app)/app/bills/[id]/edit/page.tsx
import { notFound } from 'next/navigation'
import { getUserBills, updateBill, deleteBill } from '@/app/actions/bills'
import { BillForm } from '@/components/bill-form'
import { Button } from '@/components/ui/button'
import { redirect } from 'next/navigation'

export default async function EditBillPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params
  const bills = await getUserBills()
  const bill = bills.find(b => b.id === id)
  if (!bill) notFound()

  async function handleUpdate(data: Parameters<typeof updateBill>[1]) {
    'use server'
    await updateBill(id, data)
    redirect('/app/bills')
  }

  async function handleDelete() {
    'use server'
    await deleteBill(id)
    redirect('/app/bills')
  }

  async function handleToggleActive() {
    'use server'
    await updateBill(id, { isActive: !bill.isActive })
    redirect('/app/bills')
  }

  return (
    <div className="space-y-6">
      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-2xl font-semibold">Edit Bill</h1>
          <p className="text-sm text-muted-foreground">{bill.name}</p>
        </div>
        <div className="flex gap-2">
          <form action={handleToggleActive}>
            <Button type="submit" variant="outline">
              {bill.isActive ? 'Pause Bill' : 'Resume Bill'}
            </Button>
          </form>
          <form action={handleDelete}>
            <Button type="submit" variant="destructive">Delete</Button>
          </form>
        </div>
      </div>

      <BillForm
        defaultValues={{
          name: bill.name,
          biller: bill.biller ?? undefined,
          amount: bill.amount,
          frequency: bill.frequency as any,
          dueDay: bill.dueDay,
          dueMonths: bill.dueMonths ?? undefined,
          startDate: bill.startDate,
        }}
        onSubmit={handleUpdate}
        submitLabel="Save Changes"
      />
    </div>
  )
}
```

**Step 2: Verify**

Click the edit icon on a bill — form pre-fills with bill data. Save, delete, and pause/resume all work.

**Step 3: Commit**

```bash
git add src/app/(app)/app/bills/
git commit -m "feat: add bill edit page with delete and toggle"
```

---

## Task 20: Dashboard Page

**Files:**
- Create: `src/app/(app)/app/page.tsx`

**Step 1: Create the dashboard**

```tsx
// src/app/(app)/app/page.tsx
import Link from 'next/link'
import { getUserBills } from '@/app/actions/bills'
import { getPayrollSettings } from '@/app/actions/payroll'
import { getBufferGoal } from '@/app/actions/buffer'
import { calculateDDAmount, getUpcomingBills, PAYROLL_PERIODS_PER_YEAR } from '@/lib/budget'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Progress } from '@/components/ui/progress'
import { Button } from '@/components/ui/button'
import { Settings, ArrowRight } from 'lucide-react'
import { addWeeks, addMonths } from 'date-fns'
import type { PayrollFrequency, BillFrequency } from '@/lib/budget'

function getNextPayDate(settings: { frequency: string; nextPayDate: string }): Date {
  const next = new Date(settings.nextPayDate)
  const today = new Date()
  // Advance nextPayDate until it's in the future
  let date = next
  while (date <= today) {
    switch (settings.frequency) {
      case 'weekly':       date = addWeeks(date, 1); break
      case 'bi-weekly':    date = addWeeks(date, 2); break
      case 'semi-monthly':
        date = date.getDate() < 15
          ? new Date(date.getFullYear(), date.getMonth(), 15)
          : new Date(date.getFullYear(), date.getMonth() + 1, 1)
        break
      case 'monthly':      date = addMonths(date, 1); break
    }
  }
  return date
}

function getPayPeriodEnd(start: Date, frequency: string): Date {
  switch (frequency) {
    case 'weekly':       return addWeeks(start, 1)
    case 'bi-weekly':    return addWeeks(start, 2)
    case 'semi-monthly': return start.getDate() < 15
        ? new Date(start.getFullYear(), start.getMonth(), 15)
        : addMonths(new Date(start.getFullYear(), start.getMonth(), 1), 1)
    case 'monthly':      return addMonths(start, 1)
    default:             return addWeeks(start, 2)
  }
}

export default async function DashboardPage() {
  const [rawBills, settings, bufferGoal] = await Promise.all([
    getUserBills(),
    getPayrollSettings(),
    getBufferGoal(),
  ])

  if (!settings) {
    return (
      <div className="flex flex-col items-center justify-center gap-4 py-24 text-center">
        <h1 className="text-2xl font-semibold">Welcome to Autobudget</h1>
        <p className="text-muted-foreground max-w-sm">
          Start by configuring your payroll schedule so we can calculate your direct deposit split.
        </p>
        <Button asChild>
          <Link href="/app/settings">
            <Settings className="size-4" />
            Set Up Payroll
          </Link>
        </Button>
      </div>
    )
  }

  const billInputs = rawBills.map(b => ({
    amount: Number(b.amount),
    frequency: b.frequency as BillFrequency,
    isActive: b.isActive,
  }))

  const bufferContribution = bufferGoal ? Number(bufferGoal.contributionPerPaycheck) : 0
  const ddAmount = calculateDDAmount(billInputs, settings.frequency as PayrollFrequency, bufferContribution)

  // Upcoming bills for current pay period
  const periodStart = getNextPayDate(settings)
  const periodEnd = getPayPeriodEnd(periodStart, settings.frequency)
  const fullBillInputs = rawBills.map(b => ({
    id: b.id,
    name: b.name,
    amount: Number(b.amount),
    frequency: b.frequency as BillFrequency,
    dueDay: b.dueDay,
    dueMonths: b.dueMonths ?? null,
    isActive: b.isActive,
  }))
  const upcoming = getUpcomingBills(fullBillInputs, periodStart, periodEnd)

  // Buffer progress
  const bufferCurrentBalance = bufferGoal ? Number(bufferGoal.currentBalance) : 0
  const monthlyTotal = billInputs
    .filter(b => b.isActive)
    .reduce((sum, b) => sum + b.amount * PAYROLL_PERIODS_PER_YEAR[b.frequency as PayrollFrequency] / 12, 0)
  const bufferGoalAmount = bufferGoal
    ? bufferGoal.goalType === 'flat'
      ? Number(bufferGoal.goalValue)
      : Number(bufferGoal.goalValue) * monthlyTotal
    : 0
  const bufferProgress = bufferGoalAmount > 0 ? Math.min((bufferCurrentBalance / bufferGoalAmount) * 100, 100) : 0
  const periodsToGoal = bufferGoal && bufferContribution > 0
    ? Math.ceil((bufferGoalAmount - bufferCurrentBalance) / bufferContribution)
    : null

  const PERIODS_LABEL: Record<string, string> = {
    weekly: 'week', 'bi-weekly': 'paycheck', 'semi-monthly': 'paycheck', monthly: 'month'
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold">Dashboard</h1>
        <p className="text-sm text-muted-foreground">Your Bills account at a glance.</p>
      </div>

      {/* DD Amount Card */}
      <Card className="border-primary/20 bg-primary/5">
        <CardHeader>
          <CardDescription>Recommended direct deposit to Bills account</CardDescription>
          <CardTitle className="text-4xl font-mono font-bold text-primary">
            ${ddAmount.toFixed(2)}
            <span className="text-lg font-normal text-muted-foreground ml-2">
              per {PERIODS_LABEL[settings.frequency]}
            </span>
          </CardTitle>
        </CardHeader>
        <CardContent className="text-sm text-muted-foreground">
          Based on {rawBills.filter(b => b.isActive).length} active bills
          {bufferContribution > 0 && ` + $${bufferContribution.toFixed(2)} buffer contribution`}
        </CardContent>
      </Card>

      <div className="grid gap-6 md:grid-cols-2">
        {/* Upcoming Bills */}
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Upcoming Bills</CardTitle>
            <CardDescription>Due in your next pay period</CardDescription>
          </CardHeader>
          <CardContent>
            {upcoming.length === 0 ? (
              <p className="text-sm text-muted-foreground">No bills due this pay period.</p>
            ) : (
              <ul className="space-y-3">
                {upcoming.map(bill => (
                  <li key={`${bill.id}-${bill.dueDate.toISOString()}`} className="flex items-center justify-between text-sm">
                    <div>
                      <p className="font-medium">{bill.name}</p>
                      <p className="text-muted-foreground">
                        Due {bill.dueDate.toLocaleDateString('en-US', { month: 'short', day: 'numeric' })}
                      </p>
                    </div>
                    <span className="font-mono font-medium">${bill.amount.toFixed(2)}</span>
                  </li>
                ))}
              </ul>
            )}
            <Button variant="link" className="mt-3 px-0 h-auto" asChild>
              <Link href="/app/bills">
                View all bills <ArrowRight className="size-3 ml-1" />
              </Link>
            </Button>
          </CardContent>
        </Card>

        {/* Buffer Progress */}
        {bufferGoal ? (
          <Card className="border-amber-200 bg-amber-50 dark:border-amber-900 dark:bg-amber-950/20">
            <CardHeader>
              <div className="flex items-center gap-2">
                <CardTitle className="text-base">Bills Buffer</CardTitle>
                <Badge variant="outline" className="text-amber-700 border-amber-300 dark:text-amber-400">
                  Sinking Fund
                </Badge>
              </div>
              <CardDescription>
                Goal: ${bufferGoalAmount.toFixed(2)}
                {bufferGoal.goalType === 'months' && ` (${bufferGoal.goalValue} months of bills)`}
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-3">
              <Progress value={bufferProgress} className="h-2" />
              <div className="flex justify-between text-sm">
                <span className="text-muted-foreground">
                  ${bufferCurrentBalance.toFixed(2)} saved
                </span>
                <span className="font-medium">{Math.round(bufferProgress)}%</span>
              </div>
              {periodsToGoal !== null && periodsToGoal > 0 && (
                <p className="text-xs text-muted-foreground">
                  ~{periodsToGoal} paychecks to goal at ${bufferContribution.toFixed(2)}/paycheck
                </p>
              )}
              {bufferProgress >= 100 && (
                <p className="text-sm font-medium text-green-600 dark:text-green-400">
                  Buffer goal reached!
                </p>
              )}
            </CardContent>
          </Card>
        ) : (
          <Card className="border-dashed">
            <CardContent className="flex flex-col items-center justify-center gap-3 py-12 text-center">
              <p className="text-sm text-muted-foreground">No buffer goal set.</p>
              <Button variant="outline" size="sm" asChild>
                <Link href="/app/settings">Set Up Buffer</Link>
              </Button>
            </CardContent>
          </Card>
        )}
      </div>
    </div>
  )
}
```

**Step 2: Verify**

Visit `http://localhost:3000/app` — DD amount displays correctly, upcoming bills populate, buffer card shows.

**Step 3: Commit**

```bash
git add src/app/(app)/app/page.tsx
git commit -m "feat: add dashboard with DD amount, upcoming bills, and buffer card"
```

---

## Task 21: Buffer Goal Setup (in Settings)

**Files:**
- Modify: `src/app/(app)/app/settings/page.tsx`

**Step 1: Add buffer goal section to settings page**

Add this import and section to the existing settings page (after the payroll card):

```tsx
// Add to imports
import { getBufferGoal, upsertBufferGoal } from '@/app/actions/buffer'

// Add inside the page component, after fetching settings:
const bufferGoal = await getBufferGoal()

// After the payroll Card, add:
<Card>
  <CardHeader>
    <CardTitle>Bills Buffer Goal</CardTitle>
    <CardDescription>
      Build a cushion in your Bills account. The contribution amount is added to your DD split.
    </CardDescription>
  </CardHeader>
  <CardContent>
    <form action={async (formData: FormData) => {
      'use server'
      await upsertBufferGoal({
        goalType: formData.get('goalType') as 'flat' | 'months',
        goalValue: formData.get('goalValue') as string,
        contributionPerPaycheck: formData.get('contributionPerPaycheck') as string,
        currentBalance: formData.get('currentBalance') as string,
      })
    }} className="space-y-4">
      <div className="space-y-2">
        <Label htmlFor="goalType">Goal Type</Label>
        <Select name="goalType" defaultValue={bufferGoal?.goalType ?? 'months'}>
          <SelectTrigger id="goalType">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="months">X months of monthly bills</SelectItem>
            <SelectItem value="flat">Flat dollar amount</SelectItem>
          </SelectContent>
        </Select>
      </div>
      <div className="space-y-2">
        <Label htmlFor="goalValue">Goal Value</Label>
        <Input id="goalValue" name="goalValue" type="number" step="0.01" min="0"
          placeholder="e.g. 6 for 6 months, or 10000 for flat"
          defaultValue={bufferGoal?.goalValue ?? ''} required />
      </div>
      <div className="space-y-2">
        <Label htmlFor="contributionPerPaycheck">Contribution per Paycheck ($)</Label>
        <Input id="contributionPerPaycheck" name="contributionPerPaycheck" type="number" step="0.01" min="0"
          defaultValue={bufferGoal?.contributionPerPaycheck ?? ''} required />
      </div>
      <div className="space-y-2">
        <Label htmlFor="currentBalance">Current Bills Account Balance ($)</Label>
        <Input id="currentBalance" name="currentBalance" type="number" step="0.01" min="0"
          defaultValue={bufferGoal?.currentBalance ?? '0'} required />
      </div>
      <Button type="submit">Save Buffer Goal</Button>
    </form>
  </CardContent>
</Card>
```

**Step 2: Verify**

Fill out the buffer form in settings. Dashboard should now show the buffer card with progress.

**Step 3: Commit**

```bash
git add src/app/(app)/app/settings/page.tsx
git commit -m "feat: add buffer goal configuration to settings"
```

---

## Task 22: Escrow Calculator Page

**Files:**
- Create: `src/app/(app)/app/escrow/page.tsx`

**Step 1: Create the page**

```tsx
// src/app/(app)/app/escrow/page.tsx
'use client'

import { useState } from 'react'
import { getUserBills } from '@/app/actions/bills'
import { getPayrollSettings } from '@/app/actions/payroll'
import { projectBalance, ProjectionEntry, BillFrequency, PayrollFrequency } from '@/lib/budget'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { AlertTriangle } from 'lucide-react'

// This page is a client component that fetches data then runs the projection in-browser
// to keep it stateless (no server persistence needed).
export default function EscrowPage() {
  return <EscrowCalculator />
}

function EscrowCalculator() {
  const [balance, setBalance] = useState('')
  const [months, setMonths] = useState('12')
  const [overrideDD, setOverrideDD] = useState('')
  const [entries, setEntries] = useState<ProjectionEntry[] | null>(null)
  const [loading, setLoading] = useState(false)

  async function handleCalculate() {
    if (!balance) return
    setLoading(true)

    const [rawBills, settings] = await Promise.all([
      getUserBills(),
      getPayrollSettings(),
    ])

    if (!settings) {
      alert('Please configure your payroll settings first.')
      setLoading(false)
      return
    }

    const fullBills = rawBills
      .filter(b => b.isActive)
      .map(b => ({
        id: b.id, name: b.name,
        amount: Number(b.amount),
        frequency: b.frequency as BillFrequency,
        dueDay: b.dueDay,
        dueMonths: b.dueMonths ?? null,
        isActive: true,
      }))

    // Calculate current DD (reuse existing logic)
    const { calculateDDAmount } = await import('@/lib/budget')
    const autoDD = calculateDDAmount(
      fullBills.map(b => ({ amount: b.amount, frequency: b.frequency, isActive: true })),
      settings.frequency as PayrollFrequency
    )
    const ddAmount = overrideDD ? Number(overrideDD) : autoDD

    const nextPayDate = new Date(settings.nextPayDate)
    const result = projectBalance(
      Number(balance),
      fullBills,
      settings.frequency as PayrollFrequency,
      nextPayDate,
      ddAmount,
      Number(months)
    )

    setEntries(result)
    setLoading(false)
  }

  const shortfalls = entries?.filter(e => e.isShortfall) ?? []

  return (
    <div className="space-y-6 max-w-2xl">
      <div>
        <h1 className="text-2xl font-semibold">Escrow Calculator</h1>
        <p className="text-sm text-muted-foreground">
          Project your Bills account balance forward to catch future shortfalls.
        </p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Projection Settings</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="balance">Current Bills Account Balance ($)</Label>
            <Input id="balance" type="number" step="0.01" value={balance}
              onChange={e => setBalance(e.target.value)} placeholder="e.g. 1500.00" />
          </div>
          <div className="space-y-2">
            <Label htmlFor="overrideDD">
              Override DD Amount ($) <span className="text-muted-foreground">(leave blank to use calculated amount)</span>
            </Label>
            <Input id="overrideDD" type="number" step="0.01" value={overrideDD}
              onChange={e => setOverrideDD(e.target.value)} placeholder="Optional" />
          </div>
          <div className="space-y-2">
            <Label htmlFor="months">Months to Project</Label>
            <Input id="months" type="number" min="1" max="36" value={months}
              onChange={e => setMonths(e.target.value)} />
          </div>
          <Button onClick={handleCalculate} disabled={!balance || loading}>
            {loading ? 'Calculating…' : 'Run Projection'}
          </Button>
        </CardContent>
      </Card>

      {entries && (
        <>
          {shortfalls.length > 0 ? (
            <div className="flex items-start gap-3 rounded-lg border border-destructive/50 bg-destructive/10 p-4">
              <AlertTriangle className="size-5 text-destructive mt-0.5 shrink-0" />
              <div>
                <p className="font-medium text-destructive">
                  {shortfalls.length} shortfall{shortfalls.length > 1 ? 's' : ''} detected
                </p>
                <p className="text-sm text-muted-foreground mt-1">
                  Your Bills account will go negative on{' '}
                  {shortfalls[0].date.toLocaleDateString('en-US', { month: 'long', day: 'numeric', year: 'numeric' })}.
                  Consider increasing your DD amount or adjusting bill dates.
                </p>
              </div>
            </div>
          ) : (
            <div className="rounded-lg border border-green-200 bg-green-50 dark:border-green-900 dark:bg-green-950/20 p-4">
              <p className="font-medium text-green-700 dark:text-green-400">
                No shortfalls over {months} months
              </p>
              <p className="text-sm text-muted-foreground mt-1">
                Your Bills account stays positive throughout the projection period.
              </p>
            </div>
          )}

          <Card>
            <CardHeader>
              <CardTitle className="text-base">Projection Timeline</CardTitle>
              <CardDescription>Showing first 30 events</CardDescription>
            </CardHeader>
            <CardContent>
              <div className="space-y-1 text-sm">
                {entries.slice(0, 30).map((entry, i) => (
                  <div key={i} className={`flex items-center justify-between py-1.5 border-b last:border-0 ${entry.isShortfall ? 'text-destructive' : ''}`}>
                    <div className="flex items-center gap-3">
                      <span className="text-muted-foreground w-24 shrink-0">
                        {entry.date.toLocaleDateString('en-US', { month: 'short', day: 'numeric' })}
                      </span>
                      <Badge variant={entry.type === 'deposit' ? 'default' : 'secondary'} className="text-xs">
                        {entry.type === 'deposit' ? 'Deposit' : 'Bill'}
                      </Badge>
                      <span>{entry.description}</span>
                    </div>
                    <div className="flex items-center gap-4 font-mono">
                      <span className={entry.amount > 0 ? 'text-green-600' : 'text-red-600'}>
                        {entry.amount > 0 ? '+' : ''}{entry.amount.toFixed(2)}
                      </span>
                      <span className={`w-20 text-right font-medium ${entry.balance < 0 ? 'text-destructive' : ''}`}>
                        ${entry.balance.toFixed(2)}
                      </span>
                    </div>
                  </div>
                ))}
              </div>
            </CardContent>
          </Card>
        </>
      )}
    </div>
  )
}
```

**Step 2: Verify**

Visit `http://localhost:3000/app/escrow`. Enter a balance and run projection — see timeline and shortfall warnings.

**Step 3: Commit**

```bash
git add src/app/(app)/app/escrow/
git commit -m "feat: add stateless escrow calculator page"
```

---

## Task 23: Marketing Landing Page

**Files:**
- Delete: `src/app/page.tsx` (scaffold placeholder)
- Create: `src/app/(marketing)/page.tsx`

**Step 1: Delete the root placeholder**

```bash
rm src/app/page.tsx
```

**Step 2: Create marketing landing page**

```tsx
// src/app/(marketing)/page.tsx
import Link from 'next/link'
import { Button } from '@/components/ui/button'
import { ArrowRight, DollarSign, ShieldCheck, TrendingUp } from 'lucide-react'

export default function LandingPage() {
  return (
    <div className="flex min-h-svh flex-col">
      {/* Nav */}
      <header className="border-b px-6 py-4 flex items-center justify-between">
        <span className="font-semibold text-lg">Autobudget</span>
        <div className="flex items-center gap-3">
          <Button variant="ghost" asChild>
            <Link href="/sign-in">Sign in</Link>
          </Button>
          <Button asChild>
            <Link href="/sign-up">Get started</Link>
          </Button>
        </div>
      </header>

      {/* Hero */}
      <main className="flex-1 flex flex-col items-center justify-center text-center px-6 py-24 gap-6">
        <h1 className="text-4xl sm:text-6xl font-bold tracking-tight max-w-2xl">
          Bills on autopilot.
          <span className="text-primary"> Spend without stress.</span>
        </h1>
        <p className="text-muted-foreground text-lg max-w-xl">
          Split your direct deposit between a Bills account and a Spend account.
          Autobudget calculates exactly how much to send so every bill is covered — automatically.
        </p>
        <Button size="lg" asChild>
          <Link href="/sign-up">
            Start for free <ArrowRight className="size-4 ml-1" />
          </Link>
        </Button>
      </main>

      {/* Features */}
      <section className="border-t px-6 py-16">
        <div className="mx-auto max-w-4xl grid sm:grid-cols-3 gap-8 text-center">
          <div className="flex flex-col items-center gap-3">
            <div className="size-10 rounded-full bg-primary/10 flex items-center justify-center">
              <DollarSign className="size-5 text-primary" />
            </div>
            <h3 className="font-medium">Exact DD Amount</h3>
            <p className="text-sm text-muted-foreground">
              Know precisely how much to direct deposit to your Bills account every paycheck.
            </p>
          </div>
          <div className="flex flex-col items-center gap-3">
            <div className="size-10 rounded-full bg-primary/10 flex items-center justify-center">
              <ShieldCheck className="size-5 text-primary" />
            </div>
            <h3 className="font-medium">Shortfall Protection</h3>
            <p className="text-sm text-muted-foreground">
              The escrow calculator projects your Bills account forward to catch gaps before they happen.
            </p>
          </div>
          <div className="flex flex-col items-center gap-3">
            <div className="size-10 rounded-full bg-primary/10 flex items-center justify-center">
              <TrendingUp className="size-5 text-primary" />
            </div>
            <h3 className="font-medium">Buffer Building</h3>
            <p className="text-sm text-muted-foreground">
              Set a savings goal to build a cushion in your Bills account and track your progress.
            </p>
          </div>
        </div>
      </section>

      <footer className="border-t px-6 py-6 text-center text-sm text-muted-foreground">
        © {new Date().getFullYear()} Autobudget
      </footer>
    </div>
  )
}
```

**Step 3: Verify**

Visit `http://localhost:3000` — landing page renders. `/sign-in` and `/sign-up` links work.

**Step 4: Commit**

```bash
git add src/app/(marketing)/page.tsx
git rm src/app/page.tsx
git commit -m "feat: add marketing landing page"
```

---

## Task 24: Final Verification

**Step 1: Run all tests**

```bash
bun test
```
Expected: all tests pass

**Step 2: Type check**

```bash
bun run typecheck
```
Expected: no errors

**Step 3: Build**

```bash
bun run build
```
Expected: build succeeds with no errors

**Step 4: End-to-end smoke test**

Walk through the full user journey:
1. Visit `/` — landing page loads
2. Click "Get started" — redirected to `/sign-up`
3. Create an account — redirected to `/app`
4. See "Set Up Payroll" prompt — click through to `/app/settings`
5. Set frequency to "Bi-weekly" + a next pay date — save
6. Go to `/app/bills/new` — add a few bills (monthly, quarterly, annual)
7. Return to `/app` — DD amount calculated, upcoming bills shown
8. Go to `/app/settings` — add a buffer goal
9. Return to `/app` — buffer card shows progress
10. Go to `/app/escrow` — enter balance, run projection — timeline shows, shortfalls flagged in red

**Step 5: Commit**

```bash
git commit --allow-empty -m "chore: verify MVP complete"
```
