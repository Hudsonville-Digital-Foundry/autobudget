'use client'

import { useState } from 'react'
import { useRouter } from 'next/navigation'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import type { BillFormData } from '@/app/actions/bills'
import type { BillFrequency } from '@/lib/budget'

const NEEDS_DUE_MONTHS: BillFrequency[] = ['quarterly', 'semi-annual', 'annual']
const ALL_MONTHS = [
  { value: 1, label: 'January' }, { value: 2, label: 'February' },
  { value: 3, label: 'March' },   { value: 4, label: 'April' },
  { value: 5, label: 'May' },     { value: 6, label: 'June' },
  { value: 7, label: 'July' },    { value: 8, label: 'August' },
  { value: 9, label: 'September'},{ value: 10, label: 'October' },
  { value: 11, label: 'November'},{ value: 12, label: 'December' },
]

const EXPECTED_MONTH_COUNT: Partial<Record<string, number>> = {
  quarterly: 4,
  'semi-annual': 2,
  annual: 1,
}

function getAutoMonths(selectedMonth: number, frequency: string): number[] {
  if (frequency === 'quarterly') {
    return [0, 3, 6, 9]
      .map(offset => ((selectedMonth - 1 + offset) % 12) + 1)
      .sort((a, b) => a - b)
  }
  if (frequency === 'semi-annual') {
    return [selectedMonth, ((selectedMonth - 1 + 6) % 12) + 1]
      .sort((a, b) => a - b)
  }
  return [selectedMonth]
}

type Props = {
  defaultValues?: Partial<BillFormData & { isActive: boolean; isDraft: boolean }>
  onSubmit: (data: BillFormData & { isActive?: boolean; isDraft?: boolean }) => Promise<void>
  submitLabel: string
}

export function BillForm({ defaultValues, onSubmit, submitLabel }: Props) {
  const router = useRouter()
  const [frequency, setFrequency] = useState<BillFrequency>(defaultValues?.frequency ?? 'monthly')
  const [selectedMonths, setSelectedMonths] = useState<number[]>(defaultValues?.dueMonths ?? [])
  const [isDraft, setIsDraft] = useState(defaultValues?.isDraft ?? false)
  const [loading, setLoading] = useState(false)

  const needsDueMonths = NEEDS_DUE_MONTHS.includes(frequency)

  function toggleMonth(month: number) {
    if (frequency === 'quarterly' || frequency === 'semi-annual') {
      setSelectedMonths(getAutoMonths(month, frequency))
      return
    }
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
      notes: (form.get('notes') as string) || null,
      category: (form.get('category') as string) || null,
      isDraft,
    })

    router.push('/app/bills')
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-6 max-w-md">
      <fieldset className="space-y-4 border-b border-border/50 pb-5">
        <legend className="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-2">
          Bill Info
        </legend>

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
      </fieldset>

      <fieldset className="space-y-4 border-b border-border/50 pb-5">
        <legend className="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-2">
          Schedule
        </legend>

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
            {(() => {
              const expected = EXPECTED_MONTH_COUNT[frequency]
              if (!expected) return null
              if (selectedMonths.length === 0) return null
              if (selectedMonths.length === expected) return null
              const label =
                frequency === 'quarterly' ? 'Quarterly bills occur 4 times per year' :
                frequency === 'semi-annual' ? 'Semi-annual bills occur 2 times per year' :
                'Annual bills occur once per year'
              return (
                <p className="text-sm text-amber-600 dark:text-amber-400">
                  {label}. You have {selectedMonths.length} selected.
                </p>
              )
            })()}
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
      </fieldset>

      <fieldset className="space-y-4">
        <legend className="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-2">
          Organization
        </legend>

        <div className="space-y-2">
          <Label htmlFor="category">Category <span className="text-muted-foreground text-xs">(optional)</span></Label>
          <Input
            id="category"
            name="category"
            placeholder="e.g. Utilities, Insurance, Subscriptions"
            defaultValue={defaultValues?.category ?? ''}
          />
        </div>

        <div className="space-y-2">
          <Label htmlFor="notes">Notes <span className="text-muted-foreground text-xs">(optional)</span></Label>
          <Textarea
            id="notes"
            name="notes"
            rows={2}
            placeholder="Any notes about this bill"
            defaultValue={defaultValues?.notes ?? ''}
          />
        </div>

        <div className="flex items-start gap-3 pt-1">
          <Checkbox
            id="isDraft"
            checked={isDraft}
            onCheckedChange={checked => setIsDraft(checked === true)}
          />
          <div className="grid gap-0.5 leading-none">
            <Label htmlFor="isDraft" className="cursor-pointer font-normal">
              Draft / hypothetical bill
            </Label>
            <p className="text-xs text-muted-foreground">
              Draft bills are excluded from your DD calculation but shown in forecasting mode.
            </p>
          </div>
        </div>
      </fieldset>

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
