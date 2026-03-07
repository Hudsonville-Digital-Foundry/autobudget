import { addWeeks, addMonths, isWithinInterval, getDaysInMonth } from "date-fns"

export type BillFrequency =
  | "weekly"
  | "bi-weekly"
  | "semi-monthly"
  | "monthly"
  | "quarterly"
  | "semi-annual"
  | "annual"

export type PayrollFrequency =
  | "weekly"
  | "bi-weekly"
  | "semi-monthly"
  | "monthly"

export const BILL_PERIODS_PER_YEAR: Record<BillFrequency, number> = {
  weekly: 52,
  "bi-weekly": 26,
  "semi-monthly": 24,
  monthly: 12,
  quarterly: 4,
  "semi-annual": 2,
  annual: 1,
}

export const PAYROLL_PERIODS_PER_YEAR: Record<PayrollFrequency, number> = {
  weekly: 52,
  "bi-weekly": 26,
  "semi-monthly": 24,
  monthly: 12,
}

export function getAnnualAmount(
  amount: number,
  frequency: BillFrequency
): number {
  return amount * BILL_PERIODS_PER_YEAR[frequency]
}

export type ProjectionEntry = {
  date: Date
  type: "deposit" | "bill"
  description: string
  amount: number // positive = credit, negative = debit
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

  const deposits = generatePayDates(nextPayDate, payrollFrequency, endDate).map(
    (date) => ({
      date,
      type: "deposit" as const,
      description: "Direct Deposit",
      amount: ddAmount,
    })
  )

  const billEvents = bills
    .filter((b) => b.isActive)
    .flatMap((bill) => {
      return generateBillDates(bill, nextPayDate, endDate).map((date) => ({
        date,
        type: "bill" as const,
        description: bill.name,
        amount: -bill.amount,
      }))
    })

  const events = [...deposits, ...billEvents].sort(
    (a, b) => a.date.getTime() - b.date.getTime()
  )

  let balance = startingBalance
  return events.map((event) => {
    balance += event.amount
    return { ...event, balance, isShortfall: balance < 0 }
  })
}

function generatePayDates(
  first: Date,
  frequency: PayrollFrequency,
  end: Date
): Date[] {
  const dates: Date[] = []
  let current = new Date(first)
  while (current <= end) {
    dates.push(new Date(current))
    switch (frequency) {
      case "weekly":
        current = addWeeks(current, 1)
        break
      case "bi-weekly":
        current = addWeeks(current, 2)
        break
      case "semi-monthly":
        current =
          current.getUTCDate() < 15
            ? new Date(
                Date.UTC(current.getUTCFullYear(), current.getUTCMonth(), 15)
              )
            : new Date(
                Date.UTC(current.getUTCFullYear(), current.getUTCMonth() + 1, 1)
              )
        break
      case "monthly":
        current = addMonths(current, 1)
        break
    }
  }
  return dates
}

function generateBillDates(
  bill: FullBillInput,
  start: Date,
  end: Date
): Date[] {
  const dates: Date[] = []
  const months = getMonthsInRange(start, end)

  for (const { year, month } of months) {
    if (bill.dueMonths !== null && !bill.dueMonths.includes(month)) continue

    const maxDay = getDaysInMonth(new Date(Date.UTC(year, month - 1)))
    const day = Math.min(bill.dueDay, maxDay)
    const date = new Date(Date.UTC(year, month - 1, day))

    if (date >= start && date <= end) dates.push(date)
  }
  return dates
}

export type BillInput = {
  amount: number
  frequency: BillFrequency
  isActive: boolean
}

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

    const months = getMonthsInRange(periodStart, periodEnd)

    for (const { year, month } of months) {
      if (bill.dueMonths !== null && !bill.dueMonths.includes(month)) continue

      const maxDay = getDaysInMonth(new Date(Date.UTC(year, month - 1)))
      const day = Math.min(bill.dueDay, maxDay)
      const dueDate = new Date(Date.UTC(year, month - 1, day))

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

function getMonthsInRange(
  start: Date,
  end: Date
): { year: number; month: number }[] {
  const months: { year: number; month: number }[] = []
  let current = new Date(
    Date.UTC(start.getUTCFullYear(), start.getUTCMonth(), 1)
  )
  const endMonth = new Date(
    Date.UTC(end.getUTCFullYear(), end.getUTCMonth(), 1)
  )

  while (current <= endMonth) {
    months.push({
      year: current.getUTCFullYear(),
      month: current.getUTCMonth() + 1,
    })
    current = new Date(
      Date.UTC(current.getUTCFullYear(), current.getUTCMonth() + 1, 1)
    )
  }
  return months
}

export function calculateMonthlyTotal(bills: BillInput[]): number {
  return bills
    .filter(b => b.isActive)
    .reduce((sum, b) => sum + (b.amount * BILL_PERIODS_PER_YEAR[b.frequency]) / 12, 0)
}

export function calculateDDAmount(
  bills: BillInput[],
  payrollFrequency: PayrollFrequency,
  bufferContributionPerPaycheck: number = 0
): number {
  const annualTotal = bills
    .filter((b) => b.isActive)
    .reduce(
      (sum, bill) => sum + getAnnualAmount(bill.amount, bill.frequency),
      0
    )
  const periods = PAYROLL_PERIODS_PER_YEAR[payrollFrequency]
  return annualTotal / periods + bufferContributionPerPaycheck
}
