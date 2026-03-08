import Link from 'next/link'
import { getUserBills } from '@/app/actions/bills'
import { getPayrollSettings } from '@/app/actions/payroll'
import { getBufferGoal } from '@/app/actions/buffer'
import { getGoals } from '@/app/actions/savings-goals'
import { calculateDDAmount, getUpcomingBills, calculateMonthlyTotal, calculateAccruedEscrow, roundUpDD } from '@/lib/budget'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Progress } from '@/components/ui/progress'
import { Button } from '@/components/ui/button'
import { Settings, ArrowRight, CheckCircle2, Info, ShieldCheck } from 'lucide-react'
import { TooltipHint } from '@/components/tooltip-hint'
import { addWeeks, addMonths } from 'date-fns'
import type { PayrollFrequency, BillFrequency } from '@/lib/budget'

function getNextPayDate(settings: { frequency: string; nextPayDate: string }): Date {
  const today = new Date()
  let date = new Date(settings.nextPayDate)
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
  const [rawBills, settings, bufferGoal, goals] = await Promise.all([
    getUserBills(),
    getPayrollSettings(),
    getBufferGoal(),
    getGoals(),
  ])

  if (!settings) {
    return (
      <div className="flex flex-col items-center justify-center gap-4 py-24 text-center">
        <h1 className="text-2xl font-bold tracking-tight">Welcome to Autobudget</h1>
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
  const goalsContribution = goals.reduce((sum, g) => sum + Number(g.contributionPerPaycheck), 0)
  const totalContribution = bufferContribution + goalsContribution
  const roundUp = settings.ddRoundUp ?? 0
  const rawDDAmount = calculateDDAmount(billInputs, settings.frequency as PayrollFrequency, totalContribution)
  const ddAmount = roundUpDD(rawDDAmount, roundUp)

  const netPaycheck = settings.netPaycheck ? Number(settings.netPaycheck) : null
  const spendingMoney = netPaycheck !== null ? netPaycheck - ddAmount : null

  // Forecasting: treat draft bills as active to compute what-if DD
  const draftBills = rawBills.filter(b => b.isDraft)
  const forecastedDDAmount = draftBills.length > 0
    ? roundUpDD(
        calculateDDAmount(
          rawBills.map(b => ({
            amount: Number(b.amount),
            frequency: b.frequency as BillFrequency,
            isActive: b.isActive || b.isDraft, // include drafts
          })),
          settings.frequency as PayrollFrequency,
          totalContribution,
        ),
        roundUp,
      )
    : null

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

  const bufferCurrentBalance = bufferGoal ? Number(bufferGoal.currentBalance) : 0
  const monthlyTotal = calculateMonthlyTotal(billInputs)
  const bufferGoalAmount = bufferGoal
    ? bufferGoal.goalType === 'flat'
      ? Number(bufferGoal.goalValue)
      : Number(bufferGoal.goalValue) * monthlyTotal
    : 0

  const now = new Date()
  const today = new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate()))
  const accruedEscrow = calculateAccruedEscrow(fullBillInputs, today)
  const trueBufferBalance = Math.max(0, bufferCurrentBalance - accruedEscrow)

  const bufferProgress = bufferGoalAmount > 0
    ? Math.min((trueBufferBalance / bufferGoalAmount) * 100, 100)
    : 0
  const periodsToGoal = bufferGoal && bufferContribution > 0
    ? Math.ceil((bufferGoalAmount - trueBufferBalance) / bufferContribution)
    : null

  const PERIODS_LABEL: Record<string, string> = {
    weekly: 'week', 'bi-weekly': 'paycheck', 'semi-monthly': 'paycheck', monthly: 'month'
  }

  const notifications: { type: 'success' | 'info'; message: string }[] = []

  if (bufferGoalAmount > 0 && trueBufferBalance >= bufferGoalAmount) {
    notifications.push({ type: 'success', message: 'Bills Buffer goal reached! Consider pausing contributions or increasing your goal.' })
  }

  for (const goal of goals) {
    if (Number(goal.currentBalance) >= Number(goal.targetAmount)) {
      notifications.push({ type: 'success', message: `Savings goal "${goal.name}" is complete!` })
    }
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Dashboard</h1>
        <p className="text-sm text-muted-foreground">Your Bills account at a glance.</p>
      </div>

      {notifications.length > 0 && (
        <div className="space-y-2">
          {notifications.map((n, i) => (
            <div key={i} className={`rounded-lg p-3 text-sm font-medium flex items-start gap-2 ${
              n.type === 'success'
                ? 'bg-green-50 text-green-700 border border-green-200 dark:bg-green-950/20 dark:text-green-400 dark:border-green-900'
                : 'bg-blue-50 text-blue-700 border border-blue-200 dark:bg-blue-950/20 dark:text-blue-400 dark:border-blue-900'
            }`}>
              {n.type === 'success'
                ? <CheckCircle2 className="size-4 mt-0.5 shrink-0" />
                : <Info className="size-4 mt-0.5 shrink-0" />}
              {n.message}
            </div>
          ))}
        </div>
      )}

      <Card className="border-primary/20 bg-gradient-to-br from-primary/5 to-primary/10 border-t-2 border-t-primary">
        <CardHeader>
          <CardDescription className="flex items-center">
            Recommended direct deposit to Bills account
            <TooltipHint>
              How much to split to a separate Bills-only bank account each paycheck.
              It covers all your recurring bills spread evenly across your pay periods,
              plus your buffer contribution.
            </TooltipHint>
          </CardDescription>
          <CardTitle className="text-4xl font-financial font-bold text-primary">
            ${ddAmount.toFixed(2)}
            <span className="text-lg font-normal text-muted-foreground ml-2">
              per {PERIODS_LABEL[settings.frequency]}
            </span>
          </CardTitle>
        </CardHeader>
        <CardContent className="text-sm text-muted-foreground">
          Based on {rawBills.filter(b => b.isActive).length} active bills
          {bufferContribution > 0 && ` + $${bufferContribution.toFixed(2)} buffer`}
          {goalsContribution > 0 && ` + $${goalsContribution.toFixed(2)} savings goals`}
        </CardContent>
      </Card>

      {spendingMoney !== null && (
        <Card className="bg-muted/30">
          <CardHeader>
            <CardDescription>Estimated spending money per {PERIODS_LABEL[settings.frequency]}</CardDescription>
            <CardTitle className="text-2xl font-financial font-semibold">
              ${spendingMoney.toFixed(2)}
            </CardTitle>
          </CardHeader>
          <CardContent className="text-sm text-muted-foreground">
            Net paycheck ${netPaycheck!.toFixed(2)} − DD split ${ddAmount.toFixed(2)}
          </CardContent>
        </Card>
      )}

      {forecastedDDAmount !== null && (
        <Card className="border-dashed border-blue-300 dark:border-blue-700">
          <CardHeader>
            <CardTitle className="text-base text-blue-700 dark:text-blue-400">Forecasting Mode</CardTitle>
            <CardDescription>
              {draftBills.length} draft bill{draftBills.length !== 1 ? 's' : ''} — what-if scenario
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-1">
            <p className="font-financial text-xl font-semibold">
              ${forecastedDDAmount.toFixed(2)}{' '}
              <span className="text-sm font-normal text-muted-foreground">
                / {PERIODS_LABEL[settings.frequency]}
              </span>
            </p>
            <p className="text-sm text-muted-foreground">
              +${(forecastedDDAmount - ddAmount).toFixed(2)} over current DD split if you add{' '}
              {draftBills.map(b => b.name).join(', ')}
            </p>
            <p className="text-xs text-muted-foreground">
              <Link href="/app/bills" className="underline underline-offset-2">Manage draft bills →</Link>
            </p>
          </CardContent>
        </Card>
      )}

      <div className="grid gap-6 md:grid-cols-2">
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
                  <li key={`${bill.id}-${bill.dueDate.toISOString()}`} className="flex items-center justify-between text-sm py-2 -mx-2 px-2 rounded-sm hover:bg-muted/50 transition-colors">
                    <div>
                      <p className="font-medium">{bill.name}</p>
                      <p className="text-muted-foreground">
                        Due {bill.dueDate.toLocaleDateString('en-US', { month: 'short', day: 'numeric' })}
                      </p>
                    </div>
                    <span className="font-financial font-medium">${bill.amount.toFixed(2)}</span>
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

        {bufferGoal ? (
          <Card className="border-amber-200 bg-amber-50 dark:border-amber-900 dark:bg-amber-950/20">
            <CardHeader>
              <div className="flex items-center gap-2">
                <CardTitle className="text-base flex items-center gap-1">
                  Bills Buffer
                  <TooltipHint>
                    A sinking fund builds a cushion so unexpected bill changes or missed
                    paychecks don&apos;t overdraw your Bills account. Aim for 1–3 months of bills.
                  </TooltipHint>
                </CardTitle>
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
                  ${trueBufferBalance.toFixed(2)} saved
                  {accruedEscrow >= 0.01 && (
                    <span className="text-xs ml-1">(after ${accruedEscrow.toFixed(2)} earmarked for bills)</span>
                  )}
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
              <div className="size-12 rounded-full bg-muted flex items-center justify-center">
                <ShieldCheck className="size-6 text-muted-foreground" />
              </div>
              <div className="space-y-1">
                <p className="text-sm font-medium">No buffer goal set</p>
                <p className="text-xs text-muted-foreground">Build a safety cushion for your Bills account.</p>
              </div>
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
