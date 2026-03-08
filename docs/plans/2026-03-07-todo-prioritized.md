# TODO Prioritized Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Address all items in `docs/TODO.md` ordered by priority: bugs first, pure-codebase features second, Plaid-dependent features last.

**Architecture:** Next.js App Router + Server Actions, Drizzle ORM + Neon Postgres, Better Auth, Vitest for unit tests, Cypress for e2e. Core budget math lives in `src/lib/budget.ts` as pure functions. UI is shadcn/ui + Tailwind v4.

**Tech Stack:** Next.js, React 19, TypeScript, Tailwind v4, shadcn/ui, Drizzle ORM, Vitest, Cypress, date-fns

---

## Phase 1: Bugs

### Task 1: Fix $NaN in Bills Buffer goal (months mode)

**Root cause:** `src/app/app/page.tsx:93` uses `PAYROLL_PERIODS_PER_YEAR` with bill frequencies. Bill-only frequencies (`quarterly`, `semi-annual`, `annual`) don't exist in `PAYROLL_PERIODS_PER_YEAR`, so the lookup returns `undefined` and the arithmetic produces `NaN`. Fix: use `BILL_PERIODS_PER_YEAR` (already exported from `src/lib/budget.ts`).

**Files:**
- Modify: `src/app/app/page.tsx`
- Modify: `src/lib/budget.test.ts`

**Step 1: Write a failing unit test for the monthly-total calculation**

In `src/lib/budget.test.ts`, add:

```typescript
import { describe, it, expect } from 'vitest'
import { calculateMonthlyTotal } from '@/lib/budget'

describe('calculateMonthlyTotal', () => {
  it('returns correct total for mixed bill frequencies including quarterly', () => {
    const bills = [
      { amount: 100, frequency: 'monthly' as const, isActive: true },
      { amount: 300, frequency: 'quarterly' as const, isActive: true },  // 300*4/12 = 100/mo
      { amount: 1200, frequency: 'annual' as const, isActive: true },   // 1200*1/12 = 100/mo
    ]
    expect(calculateMonthlyTotal(bills)).toBeCloseTo(300)
  })

  it('ignores inactive bills', () => {
    const bills = [
      { amount: 100, frequency: 'monthly' as const, isActive: true },
      { amount: 9999, frequency: 'monthly' as const, isActive: false },
    ]
    expect(calculateMonthlyTotal(bills)).toBeCloseTo(100)
  })
})
```

**Step 2: Run test to verify it fails**

```bash
bun test src/lib/budget.test.ts
```
Expected: FAIL — `calculateMonthlyTotal is not exported`

**Step 3: Add `calculateMonthlyTotal` to `src/lib/budget.ts`**

Add at the bottom of `src/lib/budget.ts`:

```typescript
export function calculateMonthlyTotal(bills: BillInput[]): number {
  return bills
    .filter(b => b.isActive)
    .reduce((sum, b) => sum + (b.amount * BILL_PERIODS_PER_YEAR[b.frequency]) / 12, 0)
}
```

**Step 4: Run tests to verify they pass**

```bash
bun test src/lib/budget.test.ts
```
Expected: PASS

**Step 5: Update `src/app/app/page.tsx` to use the new function**

Replace the import line at the top:
```typescript
import { calculateDDAmount, getUpcomingBills, PAYROLL_PERIODS_PER_YEAR } from '@/lib/budget'
```
with:
```typescript
import { calculateDDAmount, getUpcomingBills, calculateMonthlyTotal } from '@/lib/budget'
```

Replace lines 91–93 (the `monthlyTotal` calculation):
```typescript
// OLD — buggy: uses PAYROLL_PERIODS_PER_YEAR with bill frequencies
const monthlyTotal = billInputs
  .filter(b => b.isActive)
  .reduce((sum, b) => sum + b.amount * PAYROLL_PERIODS_PER_YEAR[b.frequency as PayrollFrequency] / 12, 0)
```
with:
```typescript
const monthlyTotal = calculateMonthlyTotal(billInputs)
```

Also remove the now-unused `PayrollFrequency` import if it's only used in that cast. Check the rest of the file — it's also used in the `calculateDDAmount` call, so keep it.

**Step 6: Verify**

Start dev server and set buffer goal type to "X months of monthly bills". Confirm goal amount shows a real dollar value, not `$NaN`.

**Step 7: Commit**

```bash
git add src/lib/budget.ts src/lib/budget.test.ts src/app/app/page.tsx
git commit -m "fix: buffer goal NaN — use BILL_PERIODS_PER_YEAR for monthly total calculation"
```

---

### Task 2: Fix Bills Buffer progress ignoring escrow balance

**Root cause:** `bufferCurrentBalance` on the dashboard is the raw bills account balance (`bufferGoal.currentBalance`). This includes money that's "spoken for" by upcoming bills (the accrued escrow). Progress toward the buffer goal should only count the portion above escrow obligations.

**Escrow concept:** Each bill accrues money toward itself every day. For a $120/mo bill due on the 15th, by the 8th you've accrued $120 × (8/30) ≈ $32. That $32 is "earmarked" for the bill and shouldn't count as buffer savings. Total escrow = sum of all bills' daily accrual.

**Files:**
- Modify: `src/lib/budget.ts`
- Modify: `src/lib/budget.test.ts`
- Modify: `src/app/app/page.tsx`

**Step 1: Write failing unit tests for `calculateAccruedEscrow`**

In `src/lib/budget.test.ts`, add:

```typescript
import { calculateAccruedEscrow } from '@/lib/budget'

describe('calculateAccruedEscrow', () => {
  it('calculates accrued amount for a monthly bill mid-period', () => {
    // Bill due on the 15th for $300, today is the 8th (7 days into 30-day period)
    const today = new Date(Date.UTC(2026, 1, 8)) // Feb 8
    const bills: FullBillInput[] = [{
      id: '1', name: 'Rent', amount: 300, frequency: 'monthly',
      dueDay: 15, dueMonths: null, isActive: true,
    }]
    const escrow = calculateAccruedEscrow(bills, today)
    // Days since last due (Jan 15 to Feb 8 = 24 days), period = ~31 days (Jan has 31)
    // accrued = 300 * (24 / 31) ≈ 232.26
    expect(escrow).toBeGreaterThan(200)
    expect(escrow).toBeLessThan(300)
  })

  it('returns 0 for inactive bills', () => {
    const today = new Date(Date.UTC(2026, 1, 8))
    const bills: FullBillInput[] = [{
      id: '1', name: 'Ignored', amount: 500, frequency: 'monthly',
      dueDay: 1, dueMonths: null, isActive: false,
    }]
    expect(calculateAccruedEscrow(bills, today)).toBe(0)
  })

  it('handles annual bills correctly', () => {
    // Annual bill of $1200 due June 1, today is Dec 1 (6 months = 184/365 elapsed)
    const today = new Date(Date.UTC(2026, 11, 1)) // Dec 1
    const bills: FullBillInput[] = [{
      id: '1', name: 'Insurance', amount: 1200, frequency: 'annual',
      dueDay: 1, dueMonths: [6], isActive: true,
    }]
    const escrow = calculateAccruedEscrow(bills, today)
    // Elapsed: Jun 1 to Dec 1 = 183 days; period = 365 days
    // accrued = 1200 * (183/365) ≈ 601
    expect(escrow).toBeGreaterThan(550)
    expect(escrow).toBeLessThan(650)
  })
})
```

**Step 2: Run tests to verify they fail**

```bash
bun test src/lib/budget.test.ts
```
Expected: FAIL — `calculateAccruedEscrow is not exported`

**Step 3: Implement `calculateAccruedEscrow` in `src/lib/budget.ts`**

Add after `calculateMonthlyTotal`:

```typescript
/**
 * Returns the total accrued escrow obligation across all active bills as of `today`.
 * Each bill's accrual = amount × (days_elapsed_since_last_due / days_in_that_period).
 * This represents money in the bills account that's "spoken for" by upcoming bills.
 */
export function calculateAccruedEscrow(bills: FullBillInput[], today: Date): number {
  return bills
    .filter(b => b.isActive)
    .reduce((sum, bill) => {
      const lastDue = getLastDueDate(bill, today)
      const nextDue = getNextDueDate(bill, today)
      if (!lastDue || !nextDue) return sum

      const periodDays =
        (nextDue.getTime() - lastDue.getTime()) / (1000 * 60 * 60 * 24)
      const elapsedDays =
        (today.getTime() - lastDue.getTime()) / (1000 * 60 * 60 * 24)

      const fraction = periodDays > 0 ? Math.min(elapsedDays / periodDays, 1) : 0
      return sum + bill.amount * fraction
    }, 0)
}

/** Most recent due date at or before today */
function getLastDueDate(bill: FullBillInput, today: Date): Date | null {
  // Walk backwards through candidate due dates up to 2 years
  const candidates: Date[] = []
  const start = addMonths(today, -25)
  const months = getMonthsInRange(start, today)

  for (const { year, month } of months) {
    if (bill.dueMonths !== null && !bill.dueMonths.includes(month)) continue
    const maxDay = getDaysInMonth(new Date(Date.UTC(year, month - 1)))
    const day = Math.min(bill.dueDay, maxDay)
    const date = new Date(Date.UTC(year, month - 1, day))
    if (date <= today) candidates.push(date)
  }

  return candidates.length > 0 ? candidates[candidates.length - 1] : null
}

/** Next due date strictly after today */
function getNextDueDate(bill: FullBillInput, today: Date): Date | null {
  const end = addMonths(today, 25)
  const months = getMonthsInRange(today, end)

  for (const { year, month } of months) {
    if (bill.dueMonths !== null && !bill.dueMonths.includes(month)) continue
    const maxDay = getDaysInMonth(new Date(Date.UTC(year, month - 1)))
    const day = Math.min(bill.dueDay, maxDay)
    const date = new Date(Date.UTC(year, month - 1, day))
    if (date > today) return date
  }

  return null
}
```

**Step 4: Run tests to verify they pass**

```bash
bun test src/lib/budget.test.ts
```
Expected: PASS

**Step 5: Update dashboard to compute and display escrow-adjusted buffer**

In `src/app/app/page.tsx`, add the escrow import:
```typescript
import { calculateDDAmount, getUpcomingBills, calculateMonthlyTotal, calculateAccruedEscrow } from '@/lib/budget'
```

After the `fullBillInputs` definition (around line 87), add:
```typescript
const today = new Date()
const accruedEscrow = calculateAccruedEscrow(fullBillInputs, today)
const trueBufferBalance = Math.max(0, bufferCurrentBalance - accruedEscrow)
```

Then update `bufferProgress` and `periodsToGoal` to use `trueBufferBalance` instead of `bufferCurrentBalance`:
```typescript
const bufferProgress = bufferGoalAmount > 0
  ? Math.min((trueBufferBalance / bufferGoalAmount) * 100, 100)
  : 0
const periodsToGoal = bufferGoal && bufferContribution > 0
  ? Math.ceil((bufferGoalAmount - trueBufferBalance) / bufferContribution)
  : null
```

Update the display text (around line 181) to clarify the adjustment:
```tsx
<span className="text-muted-foreground">
  ${trueBufferBalance.toFixed(2)} saved
  {accruedEscrow > 0 && (
    <span className="text-xs ml-1">(after ${accruedEscrow.toFixed(0)} escrow)</span>
  )}
</span>
```

**Step 6: Verify**

In dev: set a current balance and a buffer goal in "months" mode. Confirm the progress bar and "saved" amount reflect the escrow-adjusted value.

**Step 7: Commit**

```bash
git add src/lib/budget.ts src/lib/budget.test.ts src/app/app/page.tsx
git commit -m "fix: subtract accrued bill escrow from buffer progress calculation"
```

---

## Phase 2: Bill Form UX Improvements

### Task 3: Auto-set months when frequency is quarterly

**Context:** When editing a bill set to quarterly frequency, if the user manually picks one due month (e.g., March = 3), the other quarterly months (6, 9, 12) should auto-populate. Same logic for semi-annual (every 6 months).

**Files:**
- Modify: `src/components/bill-form.tsx`

**Step 1: Read the current bill-form.tsx**

Read `src/components/bill-form.tsx` fully to understand the current month-selection UI before touching it.

**Step 2: Locate the month selection and frequency change handler**

Find where `frequency` is stored in form state and where `dueMonths` is set.

**Step 3: Add auto-fill logic on month selection**

When a month is toggled and frequency is `quarterly`, set the full set of 4 evenly-spaced months anchored to the selected month:

```typescript
function getAutoMonths(selectedMonth: number, frequency: BillFrequency): number[] {
  if (frequency === 'quarterly') {
    // 4 months, 3 apart, wrapping around year
    return [0, 3, 6, 9].map(offset => ((selectedMonth - 1 + offset) % 12) + 1).sort((a, b) => a - b)
  }
  if (frequency === 'semi-annual') {
    return [selectedMonth, ((selectedMonth - 1 + 6) % 12) + 1].sort((a, b) => a - b)
  }
  return [selectedMonth]
}
```

Call `getAutoMonths` when the user clicks a month checkbox and frequency is quarterly or semi-annual, replacing the entire `dueMonths` selection with the computed set.

**Step 4: Test manually**

- Set frequency to quarterly, click March → months should become [3, 6, 9, 12]
- Set frequency to semi-annual, click February → months should become [2, 8]
- Set frequency to monthly → clicking months should work independently (no auto-fill)

**Step 5: Commit**

```bash
git add src/components/bill-form.tsx
git commit -m "feat: auto-set quarterly/semi-annual months when one month is selected"
```

---

### Task 4: Warn when too many months selected for frequency

**Context:** Show a validation warning in the bill form when the number of selected months doesn't match the expected count for the chosen frequency (e.g., 5 months selected for quarterly, 3 months for bi-annually).

**Files:**
- Modify: `src/components/bill-form.tsx`

**Step 1: Define expected month counts**

```typescript
const EXPECTED_MONTH_COUNT: Partial<Record<BillFrequency, number>> = {
  quarterly: 4,
  'semi-annual': 2,
  annual: 1,
}
```

**Step 2: Add inline warning below the month selector**

After the month checkboxes, add:

```tsx
{(() => {
  const expected = EXPECTED_MONTH_COUNT[frequency]
  if (expected && dueMonths.length > 0 && dueMonths.length !== expected) {
    return (
      <p className="text-sm text-amber-600 dark:text-amber-400">
        {frequency === 'quarterly' && `Quarterly bills typically occur 4 times per year. You have ${dueMonths.length} selected.`}
        {frequency === 'semi-annual' && `Semi-annual bills typically occur 2 times per year. You have ${dueMonths.length} selected.`}
        {frequency === 'annual' && `Annual bills occur once per year. You have ${dueMonths.length} selected.`}
      </p>
    )
  }
  return null
})()}
```

**Step 3: Test manually**

- Quarterly with 3 months → warning appears
- Quarterly with 4 months → no warning
- Semi-annual with 3 months → warning appears

**Step 4: Commit**

```bash
git add src/components/bill-form.tsx
git commit -m "feat: warn when selected month count doesn't match bill frequency"
```

---

## Phase 3: Bills List Improvements

### Task 5: Sorting and filtering on the bills list

**Context:** The bills list at `/app/bills` shows all bills in insertion order. Add client-side controls to sort by name, amount, or frequency, and filter by active/inactive status.

**Files:**
- Modify: `src/app/app/bills/page.tsx`

**Step 1: Read bills/page.tsx to understand the current structure**

**Step 2: Convert to a client component with sort/filter state**

The bills data is fetched server-side. Extract the data-fetching to a server component wrapper that passes bills as props to a `'use client'` `BillsList` component.

Create the server shell at top of the page:
```tsx
// Server component — fetches and passes data
export default async function BillsPage() {
  const bills = await getUserBills()
  return <BillsList bills={bills} />
}
```

Add `'use client'` `BillsList` component in the same file below:
```tsx
'use client'
function BillsList({ bills: initialBills }: { bills: Bill[] }) {
  const [sortBy, setSortBy] = useState<'name' | 'amount' | 'frequency'>('name')
  const [sortDir, setSortDir] = useState<'asc' | 'desc'>('asc')
  const [filterActive, setFilterActive] = useState<'all' | 'active' | 'inactive'>('all')

  const filtered = initialBills
    .filter(b =>
      filterActive === 'all' ? true :
      filterActive === 'active' ? b.isActive :
      !b.isActive
    )
    .sort((a, b) => {
      let cmp = 0
      if (sortBy === 'name') cmp = a.name.localeCompare(b.name)
      else if (sortBy === 'amount') cmp = Number(a.amount) - Number(b.amount)
      else if (sortBy === 'frequency') cmp = a.frequency.localeCompare(b.frequency)
      return sortDir === 'asc' ? cmp : -cmp
    })

  // render controls + filtered list
}
```

**Step 3: Add sort/filter controls above the bill list**

```tsx
<div className="flex gap-3 items-center flex-wrap">
  <Select value={filterActive} onValueChange={(v) => setFilterActive(v as typeof filterActive)}>
    <SelectTrigger className="w-36"><SelectValue /></SelectTrigger>
    <SelectContent>
      <SelectItem value="all">All bills</SelectItem>
      <SelectItem value="active">Active only</SelectItem>
      <SelectItem value="inactive">Inactive only</SelectItem>
    </SelectContent>
  </Select>

  <Select value={sortBy} onValueChange={(v) => setSortBy(v as typeof sortBy)}>
    <SelectTrigger className="w-36"><SelectValue /></SelectTrigger>
    <SelectContent>
      <SelectItem value="name">Sort by name</SelectItem>
      <SelectItem value="amount">Sort by amount</SelectItem>
      <SelectItem value="frequency">Sort by frequency</SelectItem>
    </SelectContent>
  </Select>

  <Button variant="ghost" size="sm" onClick={() => setSortDir(d => d === 'asc' ? 'desc' : 'asc')}>
    {sortDir === 'asc' ? '↑ Asc' : '↓ Desc'}
  </Button>
</div>
```

**Step 4: Test manually**

- Sort by amount descending → largest bills first
- Filter to active only → inactive bills hidden
- Combine filter + sort → works together

**Step 5: Commit**

```bash
git add src/app/app/bills/page.tsx
git commit -m "feat: add sort and filter controls to bills list"
```

---

## Phase 4: Bill Notes and Categories

### Task 6: Add notes and category fields to bills

**Context:** Bills should support an optional freeform notes field and an optional category string (e.g., "Insurance", "Utilities", "Subscriptions").

**Files:**
- Create: `src/db/migrations/` (new migration file — use `bun drizzle-kit generate`)
- Modify: `src/db/schema/bills.ts`
- Modify: `src/app/actions/bills.ts`
- Modify: `src/components/bill-form.tsx`
- Modify: `src/app/app/bills/page.tsx`

**Step 1: Update the Drizzle schema**

In `src/db/schema/bills.ts`, add two fields to the `bills` table:
```typescript
notes: text("notes"),
category: text("category"),
```

**Step 2: Generate and apply migration**

```bash
bun drizzle-kit generate
bun drizzle-kit migrate
```

Verify the new columns exist in the DB.

**Step 3: Update the bills action types**

In `src/app/actions/bills.ts`, wherever `NewBill` data is constructed for insert/update, ensure `notes` and `category` are passed through from form data.

**Step 4: Add fields to the bill form**

In `src/components/bill-form.tsx`, add below the existing amount/frequency fields:

```tsx
<div className="space-y-2">
  <Label htmlFor="category">Category (optional)</Label>
  <Input id="category" name="category" placeholder="e.g. Utilities, Insurance"
    defaultValue={bill?.category ?? ''} />
</div>
<div className="space-y-2">
  <Label htmlFor="notes">Notes (optional)</Label>
  <textarea id="notes" name="notes" className="w-full rounded-md border px-3 py-2 text-sm"
    rows={2} placeholder="Any notes about this bill"
    defaultValue={bill?.notes ?? ''} />
</div>
```

**Step 5: Display category badge on bills list**

In the bills list, if `bill.category` is set, display it as a `<Badge variant="secondary">` next to the bill name.

**Step 6: Test manually**

- Create a bill with category "Utilities" and notes "Check meter reading"
- Verify they appear in the list and are editable

**Step 7: Commit**

```bash
git add src/db/schema/bills.ts src/db/migrations/ src/app/actions/bills.ts src/components/bill-form.tsx src/app/app/bills/page.tsx
git commit -m "feat: add notes and category fields to bills"
```

---

## Phase 5: Settings Enhancements

### Task 7: Save net paycheck amount for spending estimate

**Context:** Allow users to enter their net take-home pay per paycheck. The dashboard can then show an estimated "spending money" per period = net paycheck − DD split to bills account.

**Files:**
- Modify: `src/db/schema/payroll.ts`
- Create: new migration
- Modify: `src/app/actions/payroll.ts`
- Modify: `src/app/app/settings/page.tsx`
- Modify: `src/app/app/page.tsx`

**Step 1: Read `src/db/schema/payroll.ts`** to understand current schema.

**Step 2: Add `netPaycheck` column to payroll settings**

```typescript
netPaycheck: numeric("net_paycheck", { precision: 10, scale: 2 }),
```

**Step 3: Generate and apply migration**

```bash
bun drizzle-kit generate && bun drizzle-kit migrate
```

**Step 4: Add field to settings page**

In `src/app/app/settings/page.tsx`, add to the payroll form:
```tsx
<div className="space-y-2">
  <Label htmlFor="netPaycheck">Net Paycheck Amount ($) <span className="text-muted-foreground">(optional)</span></Label>
  <Input id="netPaycheck" name="netPaycheck" type="number" step="0.01" min="0"
    placeholder="Your take-home pay per paycheck"
    defaultValue={settings?.netPaycheck ?? ''} />
</div>
```

**Step 5: Display spending estimate on dashboard**

In `src/app/app/page.tsx`, after computing `ddAmount`, add:
```typescript
const netPaycheck = settings.netPaycheck ? Number(settings.netPaycheck) : null
const spendingMoney = netPaycheck !== null ? netPaycheck - ddAmount : null
```

Add a secondary display below the main DD card:
```tsx
{spendingMoney !== null && (
  <Card>
    <CardHeader>
      <CardDescription>Estimated spending money per {PERIODS_LABEL[settings.frequency]}</CardDescription>
      <CardTitle className="text-2xl font-mono font-semibold">
        ${spendingMoney.toFixed(2)}
      </CardTitle>
    </CardHeader>
    <CardContent className="text-sm text-muted-foreground">
      Net paycheck ${netPaycheck!.toFixed(2)} − DD split ${ddAmount.toFixed(2)}
    </CardContent>
  </Card>
)}
```

**Step 6: Commit**

```bash
git add src/db/schema/payroll.ts src/db/migrations/ src/app/actions/payroll.ts src/app/app/settings/page.tsx src/app/app/page.tsx
git commit -m "feat: add net paycheck field and spending estimate to dashboard"
```

---

### Task 8: Round-up savings toggle in DD calculation

**Context:** Add a setting to round up the DD amount to the nearest dollar (or $5 or $10 increment). This acts like the Acorns model — every paycheck slightly over-contributes, building a buffer automatically.

**Files:**
- Modify: `src/db/schema/payroll.ts`
- Create: new migration
- Modify: `src/app/actions/payroll.ts`
- Modify: `src/lib/budget.ts`
- Modify: `src/lib/budget.test.ts`
- Modify: `src/app/app/settings/page.tsx`
- Modify: `src/app/app/page.tsx`

**Step 1: Write unit tests for round-up logic**

In `src/lib/budget.test.ts`:
```typescript
import { roundUpDD } from '@/lib/budget'

describe('roundUpDD', () => {
  it('rounds up to nearest dollar', () => {
    expect(roundUpDD(245.33, 1)).toBe(246)
  })
  it('rounds up to nearest $5', () => {
    expect(roundUpDD(243.01, 5)).toBe(245)
  })
  it('rounds up to nearest $10', () => {
    expect(roundUpDD(241.01, 10)).toBe(250)
  })
  it('does not change exact amounts', () => {
    expect(roundUpDD(250, 10)).toBe(250)
  })
})
```

**Step 2: Run tests to verify they fail**

```bash
bun test src/lib/budget.test.ts
```

**Step 3: Implement `roundUpDD` in `src/lib/budget.ts`**

```typescript
export function roundUpDD(amount: number, increment: number): number {
  return Math.ceil(amount / increment) * increment
}
```

**Step 4: Run tests to verify they pass**

```bash
bun test src/lib/budget.test.ts
```

**Step 5: Add `ddRoundUp` column to payroll schema**

```typescript
ddRoundUp: integer("dd_round_up").default(0), // 0 = off, 1 = $1, 5 = $5, 10 = $10
```

Generate and apply migration.

**Step 6: Add round-up selector to settings page**

```tsx
<div className="space-y-2">
  <Label htmlFor="ddRoundUp">Round Up DD to Nearest</Label>
  <Select name="ddRoundUp" defaultValue={String(settings?.ddRoundUp ?? 0)}>
    <SelectTrigger><SelectValue /></SelectTrigger>
    <SelectContent>
      <SelectItem value="0">No rounding</SelectItem>
      <SelectItem value="1">Nearest $1</SelectItem>
      <SelectItem value="5">Nearest $5</SelectItem>
      <SelectItem value="10">Nearest $10</SelectItem>
    </SelectContent>
  </Select>
</div>
```

**Step 7: Apply round-up on dashboard**

In `src/app/app/page.tsx`:
```typescript
const roundUp = settings.ddRoundUp ?? 0
const ddAmount = roundUp > 0
  ? roundUpDD(calculateDDAmount(billInputs, settings.frequency as PayrollFrequency, bufferContribution), roundUp)
  : calculateDDAmount(billInputs, settings.frequency as PayrollFrequency, bufferContribution)
```

**Step 8: Commit**

```bash
git add src/lib/budget.ts src/lib/budget.test.ts src/db/schema/payroll.ts src/db/migrations/ src/app/actions/payroll.ts src/app/app/settings/page.tsx src/app/app/page.tsx
git commit -m "feat: add round-up savings toggle to DD calculation"
```

---

## Phase 6: Bills List UX

### Task 9: Bulk-add bills via multi-row table form

**Context:** Allow users to add multiple bills at once from a table-style UI — each row is a new bill with name, amount, frequency, and due day. This improves onboarding for users with many bills.

**Files:**
- Create: `src/app/app/bills/bulk/page.tsx`
- Modify: `src/app/app/bills/page.tsx` (add "Bulk Add" button)
- Modify: `src/app/actions/bills.ts` (add `bulkCreateBills`)

**Step 1: Add `bulkCreateBills` server action**

In `src/app/actions/bills.ts`:
```typescript
export async function bulkCreateBills(bills: NewBill[]) {
  const user = await requireUser()
  if (!bills.length) return
  await db.insert(billsTable).values(
    bills.map(b => ({ ...b, userId: user.id }))
  )
  revalidatePath('/app/bills')
  revalidatePath('/app')
}
```

**Step 2: Create the bulk-add page**

`src/app/app/bills/bulk/page.tsx`:

```tsx
'use client'
import { useState } from 'react'
import { useRouter } from 'next/navigation'
import { bulkCreateBills } from '@/app/actions/bills'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'

type RowData = { name: string; amount: string; frequency: string; dueDay: string }
const emptyRow = (): RowData => ({ name: '', amount: '', frequency: 'monthly', dueDay: '1' })

export default function BulkAddPage() {
  const router = useRouter()
  const [rows, setRows] = useState<RowData[]>([emptyRow(), emptyRow(), emptyRow()])

  function updateRow(i: number, field: keyof RowData, value: string) {
    setRows(r => r.map((row, idx) => idx === i ? { ...row, [field]: value } : row))
  }

  async function handleSubmit() {
    const valid = rows.filter(r => r.name && r.amount && Number(r.amount) > 0)
    if (!valid.length) return
    await bulkCreateBills(valid.map(r => ({
      name: r.name,
      amount: r.amount,
      frequency: r.frequency as any,
      dueDay: Number(r.dueDay),
      startDate: new Date().toISOString().slice(0, 10),
      isActive: true,
    })))
    router.push('/app/bills')
  }

  return (
    <div className="space-y-4 max-w-3xl">
      <h1 className="text-2xl font-semibold">Bulk Add Bills</h1>
      <p className="text-sm text-muted-foreground">Fill in rows — blank rows are ignored.</p>

      <div className="space-y-2">
        {rows.map((row, i) => (
          <div key={i} className="grid grid-cols-4 gap-2">
            <Input placeholder="Bill name" value={row.name}
              onChange={e => updateRow(i, 'name', e.target.value)} />
            <Input placeholder="Amount" type="number" step="0.01" value={row.amount}
              onChange={e => updateRow(i, 'amount', e.target.value)} />
            <Select value={row.frequency} onValueChange={v => updateRow(i, 'frequency', v)}>
              <SelectTrigger><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="weekly">Weekly</SelectItem>
                <SelectItem value="bi-weekly">Bi-weekly</SelectItem>
                <SelectItem value="monthly">Monthly</SelectItem>
                <SelectItem value="quarterly">Quarterly</SelectItem>
                <SelectItem value="semi-annual">Semi-annual</SelectItem>
                <SelectItem value="annual">Annual</SelectItem>
              </SelectContent>
            </Select>
            <Input placeholder="Due day" type="number" min="1" max="31" value={row.dueDay}
              onChange={e => updateRow(i, 'dueDay', e.target.value)} />
          </div>
        ))}
      </div>

      <div className="flex gap-3">
        <Button variant="outline" onClick={() => setRows(r => [...r, emptyRow()])}>+ Add Row</Button>
        <Button onClick={handleSubmit}>Save All Bills</Button>
      </div>
    </div>
  )
}
```

**Step 3: Add "Bulk Add" link to bills page header**

**Step 4: Test manually**

- Fill 3 rows, leave 2 blank → only 3 created
- Click "+ Add Row" → new empty row appears

**Step 5: Commit**

```bash
git add src/app/app/bills/bulk/page.tsx src/app/actions/bills.ts src/app/app/bills/page.tsx
git commit -m "feat: bulk-add bills via multi-row table form"
```

---

## Phase 7: Tooltips

### Task 10: Add explanatory tooltips to key dashboard and settings terms

**Context:** Terms like "Direct Deposit Split", "Bills Buffer", "Escrow Calculator", and "Sinking Fund" need inline explanation for new users.

**Files:**
- Modify: `src/app/app/page.tsx`
- Modify: `src/app/app/settings/page.tsx`

**Step 1: Verify shadcn Tooltip is already installed**

Check `src/components/ui/tooltip.tsx` exists (it does per git status). If not: `bunx shadcn@latest add tooltip`

**Step 2: Add tooltip to "Direct Deposit" label on dashboard**

Wrap the CardDescription with a Tooltip:
```tsx
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'

// In the DD card:
<TooltipProvider>
  <Tooltip>
    <TooltipTrigger asChild>
      <CardDescription className="cursor-help underline decoration-dotted">
        Recommended direct deposit to Bills account
      </CardDescription>
    </TooltipTrigger>
    <TooltipContent className="max-w-xs">
      This is how much to split to a separate Bills-only bank account each paycheck.
      It covers all your recurring bills spread evenly across your pay periods.
    </TooltipContent>
  </Tooltip>
</TooltipProvider>
```

**Step 3: Add tooltip to "Bills Buffer / Sinking Fund" card**

Explain the sinking fund concept:
```
A sinking fund builds a cushion so unexpected bill changes or missed paychecks don't overdraw your Bills account. Aim for 1–3 months of bills.
```

**Step 4: Add tooltip to "Goal Type" in settings**

Explain "X months of monthly bills":
```
Sets your target buffer as a multiple of your average monthly bill total. 2 months means you want 2× your average monthly bills saved as a cushion.
```

**Step 5: Commit**

```bash
git add src/app/app/page.tsx src/app/app/settings/page.tsx
git commit -m "feat: add explanatory tooltips to dashboard and settings key terms"
```

---

## Phase 8: Forecasting Mode

### Task 11: Draft-bill forecasting mode

**Context:** Allow users to add "draft" bills — bills that aren't real yet (like a new streaming service or car payment you're considering). Show the DD impact with and without draft bills. Uses the existing `isActive` flag concept plus a new `isDraft` state.

**Files:**
- Modify: `src/db/schema/bills.ts`
- Create: new migration
- Modify: `src/app/actions/bills.ts`
- Modify: `src/components/bill-form.tsx`
- Modify: `src/app/app/page.tsx`

**Step 1: Add `isDraft` column to bills schema**

```typescript
isDraft: boolean("is_draft").default(false).notNull(),
```

Generate and apply migration.

**Step 2: Add a "Draft" toggle to the bill form**

A checkbox: "This is a draft / hypothetical bill". When checked, the bill is saved with `isDraft: true` and `isActive: false`.

**Step 3: Filter out draft bills in DD calculation by default**

`calculateDDAmount` already filters `isActive` bills. Since drafts have `isActive: false`, they're excluded by default.

**Step 4: Add forecasting toggle to dashboard**

Add a "Preview with drafts" toggle button. When enabled:
- Fetch draft bills separately
- Show a second "Forecasted DD" amount that includes drafts alongside active bills
- Show the delta: "+$X if you add these bills"

```tsx
{draftBills.length > 0 && (
  <Card className="border-dashed border-blue-300">
    <CardHeader>
      <CardTitle className="text-base">Forecasting Mode</CardTitle>
      <CardDescription>{draftBills.length} draft bill(s) — what-if scenario</CardDescription>
    </CardHeader>
    <CardContent>
      <p className="font-mono text-xl">${forecastedDD.toFixed(2)} <span className="text-sm text-muted-foreground">/ {PERIODS_LABEL[settings.frequency]}</span></p>
      <p className="text-sm text-muted-foreground mt-1">
        +${(forecastedDD - ddAmount).toFixed(2)} over current DD split
      </p>
    </CardContent>
  </Card>
)}
```

**Step 5: Commit**

```bash
git add src/db/schema/bills.ts src/db/migrations/ src/app/actions/bills.ts src/components/bill-form.tsx src/app/app/page.tsx
git commit -m "feat: add draft bill forecasting mode to dashboard"
```

---

## Phase 9: Additional Savings Goals

### Task 12: Configurable savings goals (vacation, debt payoff, etc.)

**Context:** Beyond the bills buffer, users want to track discrete savings goals with a name, target amount, current balance, and monthly contribution. Each goal adds to the DD split.

**Files:**
- Create: `src/db/schema/savings-goals.ts`
- Modify: `src/db/schema/index.ts`
- Create: new migration
- Create: `src/app/actions/savings-goals.ts`
- Create: `src/app/app/goals/page.tsx`
- Modify: `src/app/app/page.tsx` (show total goals contribution in DD)
- Modify: `src/components/app-sidebar.tsx` (add Goals nav link)

**Step 1: Create `savings-goals` schema**

```typescript
// src/db/schema/savings-goals.ts
import { pgTable, text, numeric, timestamp } from 'drizzle-orm/pg-core'
import { user } from './auth'

export const savingsGoals = pgTable('savings_goals', {
  id: text('id').primaryKey().$defaultFn(() => crypto.randomUUID()),
  userId: text('user_id').notNull().references(() => user.id, { onDelete: 'cascade' }),
  name: text('name').notNull(),
  targetAmount: numeric('target_amount', { precision: 10, scale: 2 }).notNull(),
  currentBalance: numeric('current_balance', { precision: 10, scale: 2 }).default('0').notNull(),
  contributionPerPaycheck: numeric('contribution_per_paycheck', { precision: 10, scale: 2 }).notNull(),
  createdAt: timestamp('created_at').defaultNow().notNull(),
})
```

**Step 2: Export from `src/db/schema/index.ts`**

**Step 3: Generate and apply migration**

**Step 4: Create CRUD server actions** (`getGoals`, `upsertGoal`, `deleteGoal`)

**Step 5: Create `/app/app/goals/page.tsx`** with a list of goals and a form to add/edit each one. Each goal shows: name, progress bar, current / target, contribution per paycheck, and a delete button.

**Step 6: Include total goals contribution in DD split**

On dashboard, sum `contributionPerPaycheck` across all goals and add to `calculateDDAmount` call alongside `bufferContribution`.

**Step 7: Add "Goals" link to sidebar**

**Step 8: Commit**

```bash
git add src/db/schema/ src/db/migrations/ src/app/actions/savings-goals.ts src/app/app/goals/ src/app/app/page.tsx src/components/app-sidebar.tsx
git commit -m "feat: add configurable savings goals with per-paycheck contributions"
```

---

## Phase 10: Notification System

### Task 13: In-app notification system for key events

**Context:** Notify users when: (a) a savings goal is met, (b) a bill amount changes (tracked via history), (c) the buffer goal is reached. Start with in-app toast/banner notifications rather than email.

**Approach:** Keep it simple — on each dashboard load, evaluate conditions and render inline alert banners. No background jobs needed.

**Files:**
- Modify: `src/app/app/page.tsx`

**Step 1: Add notification checks on dashboard render**

After fetching all data, compute a list of active notifications:
```typescript
const notifications: { type: 'success' | 'info'; message: string }[] = []

// Buffer goal reached
if (bufferGoalAmount > 0 && trueBufferBalance >= bufferGoalAmount) {
  notifications.push({ type: 'success', message: 'Bills Buffer goal reached! Consider pausing contributions or increasing your goal.' })
}

// Savings goals met
for (const goal of savingsGoals) {
  if (Number(goal.currentBalance) >= Number(goal.targetAmount)) {
    notifications.push({ type: 'success', message: `Savings goal "${goal.name}" is complete!` })
  }
}
```

**Step 2: Render notification banners at top of dashboard**

```tsx
{notifications.length > 0 && (
  <div className="space-y-2">
    {notifications.map((n, i) => (
      <div key={i} className={`rounded-lg p-3 text-sm font-medium ${
        n.type === 'success'
          ? 'bg-green-50 text-green-700 border border-green-200 dark:bg-green-950/20 dark:text-green-400 dark:border-green-900'
          : 'bg-blue-50 text-blue-700 border border-blue-200 dark:bg-blue-950/20 dark:text-blue-400 dark:border-blue-900'
      }`}>
        {n.message}
      </div>
    ))}
  </div>
)}
```

**Step 3: Commit**

```bash
git add src/app/app/page.tsx
git commit -m "feat: add in-app notification banners for goal completions"
```

---

## Phase 11: Variable Bill Payment Tracking

### Task 14: Track payment history for variable bills

**Context:** Bills like electricity and water vary month to month. Add a payment history table so users can record actual amounts paid. Use history to compute a rolling average and update the bill's "effective amount" for DD calculation.

**Files:**
- Create: `src/db/schema/bill-payments.ts`
- Modify: `src/db/schema/index.ts`
- Create: new migration
- Create: `src/app/actions/bill-payments.ts`
- Create: `src/app/app/bills/[id]/payments/page.tsx`
- Modify: `src/app/app/bills/[id]/edit/page.tsx` (link to payment history)
- Modify: `src/lib/budget.ts` (rolling average helper)

**Step 1: Create `bill_payments` schema**

```typescript
export const billPayments = pgTable('bill_payments', {
  id: text('id').primaryKey().$defaultFn(() => crypto.randomUUID()),
  billId: text('bill_id').notNull().references(() => bills.id, { onDelete: 'cascade' }),
  userId: text('user_id').notNull().references(() => user.id, { onDelete: 'cascade' }),
  paidDate: date('paid_date').notNull(),
  amount: numeric('amount', { precision: 10, scale: 2 }).notNull(),
  createdAt: timestamp('created_at').defaultNow().notNull(),
})
```

**Step 2: Add rolling average helper to `budget.ts`**

```typescript
export function rollingAverage(amounts: number[], periods: number = 6): number {
  const recent = amounts.slice(-periods)
  if (!recent.length) return 0
  return recent.reduce((s, n) => s + n, 0) / recent.length
}
```

Write unit tests for this first.

**Step 3: Create payment history UI**

`/app/bills/[id]/payments` — shows a list of past payments (date + amount) and a form to log a new one. Shows the rolling 6-month average prominently.

**Step 4: Show rolling average on bill edit page**

If a bill has ≥ 3 payments, show: "Rolling 6-month average: $X.XX — consider updating your bill amount."

**Step 5: Commit**

```bash
git add src/db/schema/ src/db/migrations/ src/app/actions/bill-payments.ts src/app/app/bills/ src/lib/budget.ts src/lib/budget.test.ts
git commit -m "feat: add bill payment tracking and rolling average for variable bills"
```

---

## Phase 12: Navigation Refactor

### Task 15: Convert sidebar to top navigation

**Context:** The current left sidebar layout uses horizontal space. A top navigation bar with the same links would save screen real estate, especially on smaller screens and mobile.

**Files:**
- Create: `src/components/top-nav.tsx`
- Modify: `src/app/app/layout.tsx`
- Modify: `src/components/app-sidebar.tsx` (can be removed or kept for mobile)

**Step 1: Read `src/app/app/layout.tsx` and `src/components/app-sidebar.tsx`**

**Step 2: Create `src/components/top-nav.tsx`**

A horizontal nav with: logo/brand left, links center (Dashboard, Bills, Goals, Escrow), user menu right. Use the existing shadcn components.

**Step 3: Update `src/app/app/layout.tsx`**

Replace the sidebar layout with a top-nav layout:
```tsx
<div className="min-h-screen flex flex-col">
  <TopNav />
  <main className="flex-1 container mx-auto py-6 px-4">
    {children}
  </main>
</div>
```

**Step 4: Test all pages render correctly without layout breakage**

**Step 5: Commit**

```bash
git add src/components/top-nav.tsx src/app/app/layout.tsx
git commit -m "feat: convert to top navigation layout"
```

---

## Phase 13: Marketing Page

### Task 16: "The Method" marketing page

**Context:** A public-facing page that explains the two-account budgeting method: how separating Bills from Spending accounts puts your budget on autopilot. Lives at the marketing route group.

**Files:**
- Modify: `src/app/(marketing)/page.tsx`

**Step 1: Read `src/app/(marketing)/page.tsx`** to see what's currently there.

**Step 2: Build out the content**

Key sections:
1. Hero — "Put your budget on autopilot"
2. The Method — two-account system explanation
3. How it works — step-by-step (set up bills → get DD amount → split paycheck → done)
4. Why it works — psychology of separation, automatic savings
5. CTA — Sign up

**Step 3: Commit**

```bash
git add src/app/(marketing)/page.tsx
git commit -m "feat: build out The Method marketing page"
```

---

## Phase 14: Household Sharing

### Task 17: Multi-user household sharing

**Context:** Allow users to invite a household partner to share the same bills, settings, and dashboard. Both users see the same data.

This is the most complex feature and requires:
- A `households` table linking multiple users
- Changing all `userId` queries to `householdId`
- An invite flow (email-based via Better Auth)

**Step 1: Design the data model**

```
households { id, createdAt }
household_members { householdId, userId, role: 'owner' | 'member', joinedAt }
```

**Step 2: Migrate all per-user data to per-household**

- `bills.userId` → `bills.householdId`
- `payroll_settings.userId` → `payroll_settings.householdId`
- `buffer_goals.userId` → `buffer_goals.householdId`
- All server actions must resolve `householdId` from the session user

**Step 3: Add invite flow**

- Settings page: "Invite household member" form (email input)
- Use Better Auth's invitation mechanism or a custom `household_invites` table
- Accept link via email sends user to join page

**Step 4: Commit incrementally** — schema first, then data migration, then invite UI

> Note: Coordinate with Better Auth docs for multi-user session handling. This task will likely take multiple sessions.

---

## Phase 15: Plaid Integration (Deprioritized)

### Task 18: Link Bills account via Plaid for real-time balance and escrow

**Context:** Replace the manually-entered Bills account balance with a live balance pulled from Plaid. Use Plaid transaction data to automatically detect bill payments and update escrow calculations.

**Prerequisites:**
- Plaid developer account and API keys
- `PLAID_CLIENT_ID`, `PLAID_SECRET` environment variables

**Key steps (high-level — requires Plaid implementation plan when ready):**
1. Install `plaid` Node SDK
2. Create Plaid Link flow — `src/app/app/settings/plaid-link.tsx`
3. Store Plaid `access_token` and `item_id` in DB (encrypted)
4. Create a `/api/plaid/webhook` route for real-time updates
5. Replace `bufferGoal.currentBalance` with live Plaid balance
6. Parse transactions to detect bill payments and log them automatically

> Defer until Plaid account is set up. All prior tasks are independent of this.

---

## Summary: Priority Order

| Priority | Task | Complexity | Dependency |
|----------|------|------------|------------|
| P1 | Fix $NaN buffer goal | XS | None |
| P1 | Fix escrow balance in buffer progress | S | None |
| P2 | Auto-set months for quarterly bills | S | None |
| P2 | Warn on mismatched month count | XS | None |
| P2 | Sorting and filtering bills | S | None |
| P2 | Bill notes and categories | S | DB migration |
| P3 | Net paycheck / spending estimate | S | DB migration |
| P3 | Round-up savings toggle | S | DB migration |
| P3 | Bulk-add bills | M | None |
| P3 | Tooltips | XS | None |
| P4 | Forecasting mode (draft bills) | M | DB migration |
| P4 | Additional savings goals | M | DB migration |
| P4 | Notification banners | S | Savings goals |
| P4 | Variable bill payment tracking | M | DB migration |
| P5 | Navigation refactor | M | None |
| P5 | Marketing page | M | None |
| P5 | Household sharing | XL | Auth refactor |
| P6 | Plaid integration | XL | Plaid account |
