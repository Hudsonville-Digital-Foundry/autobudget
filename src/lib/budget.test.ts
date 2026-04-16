import { describe, it, expect } from 'vitest'
import { getAnnualAmount, calculateDDAmount, getUpcomingBills, projectBalance, calculateMonthlyTotal, calculateAccruedEscrow, calculateTrueBuffer, roundUpDD, rollingAverage, rollForwardPayDate, BILL_PERIODS_PER_YEAR, BillFrequency, FullBillInput } from './budget'

describe('rollingAverage', () => {
  it('returns average of all values when count <= periods', () => {
    expect(rollingAverage([100, 200, 300], 6)).toBeCloseTo(200)
  })

  it('returns average of last N values when count > periods', () => {
    expect(rollingAverage([50, 50, 100, 200, 300, 400, 500], 3)).toBeCloseTo(400)
  })

  it('returns 0 for empty array', () => {
    expect(rollingAverage([], 6)).toBe(0)
  })

  it('handles single value', () => {
    expect(rollingAverage([250], 6)).toBe(250)
  })
})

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

describe('calculateAccruedEscrow', () => {
  it('calculates accrued amount for a monthly bill mid-period', () => {
    // Bill due on the 15th for $300/mo, today is Feb 8
    // Last due = Jan 15, next due = Feb 15
    // Elapsed: Jan 15 → Feb 8 = 24 days; period = Jan 15 → Feb 15 = 31 days
    // accrued = 300 * (24 / 31) ≈ 232.26
    const today = new Date(Date.UTC(2026, 1, 8)) // Feb 8 2026
    const bills: FullBillInput[] = [{
      id: '1', name: 'Rent', amount: 300, frequency: 'monthly',
      dueDay: 15, dueMonths: null, isActive: true,
    }]
    const escrow = calculateAccruedEscrow(bills, today)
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

  it('returns 0 for empty bills array', () => {
    expect(calculateAccruedEscrow([], new Date())).toBe(0)
  })

  it('accrues full amount when bill is due exactly today', () => {
    // Bill due on the 8th, today is the 8th
    const today = new Date(Date.UTC(2026, 1, 8)) // Feb 8 2026
    const bills: FullBillInput[] = [{
      id: '1', name: 'Due Today', amount: 300, frequency: 'monthly',
      dueDay: 8, dueMonths: null, isActive: true,
    }]
    const escrow = calculateAccruedEscrow(bills, today)
    // Should be the full $300 since it's due right now
    expect(escrow).toBeCloseTo(300, 0)
  })
})

describe('calculateTrueBuffer', () => {
  const bills: FullBillInput[] = [
    { id: '1', name: 'Rent', amount: 1000, frequency: 'monthly', dueDay: 1, dueMonths: null, isActive: true },
  ]

  it('returns minimum projected balance as true buffer', () => {
    // $1500 balance, $1000 rent on 1st, $500 bi-weekly deposits
    // Today Jan 28, next pay Feb 6 — rent hits Feb 1 before next deposit
    // Feb 1: -1000 → 500, Feb 6: +500 → 1000, ... min = 500
    const today = new Date(Date.UTC(2026, 0, 28))
    const nextPayDate = new Date(Date.UTC(2026, 1, 6))
    const result = calculateTrueBuffer(1500, bills, 'bi-weekly', nextPayDate, 500, today)
    expect(result.trueBuffer).toBe(500)
    expect(result.earmarked).toBe(1000)
  })

  it('returns 0 buffer when balance goes negative', () => {
    const today = new Date(Date.UTC(2026, 0, 2))
    const nextPayDate = new Date(Date.UTC(2026, 0, 15))
    // $100 balance, $1000 rent, tiny deposits — will go negative
    const result = calculateTrueBuffer(100, bills, 'bi-weekly', nextPayDate, 50, today)
    expect(result.trueBuffer).toBe(0)
  })

  it('returns full balance as buffer when no bills', () => {
    const today = new Date(Date.UTC(2026, 0, 2))
    const nextPayDate = new Date(Date.UTC(2026, 0, 9))
    const result = calculateTrueBuffer(500, [], 'bi-weekly', nextPayDate, 100, today)
    expect(result.trueBuffer).toBe(500)
    expect(result.earmarked).toBe(0)
  })
})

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
  it('does not change an already-exact amount', () => {
    expect(roundUpDD(250, 10)).toBe(250)
  })
  it('returns amount unchanged when increment is 0', () => {
    expect(roundUpDD(245.33, 0)).toBe(245.33)
  })
})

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

  it('rolls stale nextPayDate forward past today before projecting', () => {
    // Stored anchor is in the past; projection must start at the next occurrence >= today.
    const today = new Date('2026-04-14')
    const staleAnchor = new Date('2026-03-12')
    const entries = projectBalance(1000, bills, 'bi-weekly', staleAnchor, 500, 1, today)
    const firstDeposit = entries.find(e => e.type === 'deposit')
    expect(firstDeposit).toBeDefined()
    expect(firstDeposit!.date.getTime()).toBeGreaterThanOrEqual(today.getTime())
  })
})

describe('rollForwardPayDate', () => {
  it('returns anchor unchanged when anchor is today or future', () => {
    const today = new Date('2026-04-14')
    const anchor = new Date('2026-04-20')
    expect(rollForwardPayDate(anchor, 'bi-weekly', today).getTime()).toBe(anchor.getTime())
  })

  it('advances bi-weekly past today', () => {
    const today = new Date('2026-04-14')
    const anchor = new Date('2026-03-12')
    const result = rollForwardPayDate(anchor, 'bi-weekly', today)
    // 3/12 → 3/26 → 4/9 → 4/23 (first >= 4/14)
    expect(result.toISOString().slice(0, 10)).toBe('2026-04-23')
  })

  it('advances monthly past today', () => {
    const today = new Date(Date.UTC(2026, 3, 14))
    const anchor = new Date(Date.UTC(2026, 0, 5))
    const result = rollForwardPayDate(anchor, 'monthly', today)
    expect(result.getTime()).toBeGreaterThanOrEqual(today.getTime())
    // First >= Apr 14 when anchored on the 5th is May 5.
    expect(result.getUTCMonth()).toBe(4)
  })
})
