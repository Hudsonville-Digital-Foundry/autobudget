'use client'

import { useState } from 'react'
import { useRouter } from 'next/navigation'
import { bulkCreateBills, type BulkBillRow } from '@/app/actions/bills'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { BillFrequency } from '@/lib/budget'

type RowData = {
  name: string
  amount: string
  frequency: BillFrequency
  dueDay: string
}

const emptyRow = (): RowData => ({
  name: '',
  amount: '',
  frequency: 'monthly',
  dueDay: '1',
})

export default function BulkAddPage() {
  const router = useRouter()
  const [rows, setRows] = useState<RowData[]>([emptyRow(), emptyRow(), emptyRow()])
  const [saving, setSaving] = useState(false)

  function updateRow(i: number, field: keyof RowData, value: string) {
    setRows(r => r.map((row, idx) => (idx === i ? { ...row, [field]: value } : row)))
  }

  function removeRow(i: number) {
    setRows(r => r.filter((_, idx) => idx !== i))
  }

  async function handleSubmit() {
    const today = new Date().toISOString().slice(0, 10)
    const valid: BulkBillRow[] = rows
      .filter(r => r.name.trim() && r.amount && Number(r.amount) > 0)
      .map(r => ({
        name: r.name.trim(),
        amount: r.amount,
        frequency: r.frequency,
        dueDay: Math.max(1, Math.min(31, Number(r.dueDay) || 1)),
        startDate: today,
      }))
    if (!valid.length) return
    setSaving(true)
    try {
      await bulkCreateBills(valid)
      router.push('/app/bills')
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="space-y-6 max-w-3xl">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Bulk Add Bills</h1>
        <p className="text-sm text-muted-foreground">Fill in each row — blank rows are ignored.</p>
      </div>

      <div className="space-y-2">
        <div className="grid grid-cols-[1fr_120px_160px_80px_32px] gap-2 text-xs font-medium text-muted-foreground px-1">
          <span>Bill name</span>
          <span>Amount</span>
          <span>Frequency</span>
          <span>Due day</span>
          <span />
        </div>

        {rows.map((row, i) => (
          <div key={i} className="grid grid-cols-[1fr_120px_160px_80px_32px] gap-2">
            <Input
              placeholder="e.g. Rent"
              value={row.name}
              onChange={e => updateRow(i, 'name', e.target.value)}
            />
            <Input
              placeholder="0.00"
              type="number"
              step="0.01"
              min="0"
              value={row.amount}
              onChange={e => updateRow(i, 'amount', e.target.value)}
            />
            <Select
              value={row.frequency}
              onValueChange={v => updateRow(i, 'frequency', v as BillFrequency)}
            >
              <SelectTrigger>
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
            <Input
              placeholder="1"
              type="number"
              min="1"
              max="31"
              value={row.dueDay}
              onChange={e => updateRow(i, 'dueDay', e.target.value)}
            />
            <Button
              variant="ghost"
              size="icon"
              className="text-muted-foreground hover:text-destructive"
              onClick={() => removeRow(i)}
              aria-label="Remove row"
            >
              ×
            </Button>
          </div>
        ))}
      </div>

      <div className="flex gap-3">
        <Button variant="outline" onClick={() => setRows(r => [...r, emptyRow()])}>
          + Add Row
        </Button>
        <Button onClick={handleSubmit} disabled={saving}>
          {saving ? 'Saving…' : 'Save All Bills'}
        </Button>
        <Button variant="ghost" onClick={() => router.push('/app/bills')} disabled={saving}>
          Cancel
        </Button>
      </div>
    </div>
  )
}
