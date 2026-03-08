'use client'

import { useState } from 'react'
import { getUserBills } from '@/app/actions/bills'
import { getPayrollSettings } from '@/app/actions/payroll'
import { projectBalance, calculateDDAmount, type ProjectionEntry, type BillFrequency, type PayrollFrequency } from '@/lib/budget'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { AlertTriangle } from 'lucide-react'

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
        <h1 className="text-2xl font-bold tracking-tight">Escrow Calculator</h1>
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
                    <div className="flex items-center gap-4 font-financial">
                      <span className={entry.amount > 0 ? 'text-primary' : 'text-destructive'}>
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
