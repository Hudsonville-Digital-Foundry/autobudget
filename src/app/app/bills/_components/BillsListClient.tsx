'use client'

import { useState } from 'react'
import Link from 'next/link'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Pencil } from 'lucide-react'
import type { getUserBills } from '@/app/actions/bills'

type Bill = Awaited<ReturnType<typeof getUserBills>>[number]

type SortField = 'name' | 'amount' | 'frequency'
type FilterStatus = 'all' | 'active' | 'inactive'

const FREQUENCY_LABELS: Record<string, string> = {
  weekly: 'Weekly',
  'bi-weekly': 'Bi-weekly',
  'semi-monthly': 'Semi-monthly',
  monthly: 'Monthly',
  quarterly: 'Quarterly',
  'semi-annual': 'Semi-annual',
  annual: 'Annual',
}

export function BillsListClient({ bills: initialBills }: { bills: Bill[] }) {
  const [sortField, setSortField] = useState<SortField>('name')
  const [sortDir, setSortDir] = useState<'asc' | 'desc'>('asc')
  const [filterStatus, setFilterStatus] = useState<FilterStatus>('all')

  const filtered = initialBills
    .filter(b => {
      if (filterStatus === 'active') return b.isActive
      if (filterStatus === 'inactive') return !b.isActive
      return true
    })
    .sort((a, b) => {
      let cmp = 0
      if (sortField === 'name') cmp = a.name.localeCompare(b.name)
      else if (sortField === 'amount') cmp = Number(a.amount) - Number(b.amount)
      else if (sortField === 'frequency') cmp = a.frequency.localeCompare(b.frequency)
      return sortDir === 'asc' ? cmp : -cmp
    })

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap gap-3 items-center">
        <Select value={filterStatus} onValueChange={v => setFilterStatus(v as FilterStatus)}>
          <SelectTrigger className="w-36">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">All bills</SelectItem>
            <SelectItem value="active">Active only</SelectItem>
            <SelectItem value="inactive">Inactive only</SelectItem>
          </SelectContent>
        </Select>

        <Select value={sortField} onValueChange={v => setSortField(v as SortField)}>
          <SelectTrigger className="w-40">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="name">Sort by name</SelectItem>
            <SelectItem value="amount">Sort by amount</SelectItem>
            <SelectItem value="frequency">Sort by frequency</SelectItem>
          </SelectContent>
        </Select>

        <Button
          variant="ghost"
          size="sm"
          onClick={() => setSortDir(d => (d === 'asc' ? 'desc' : 'asc'))}
        >
          {sortDir === 'asc' ? '↑ Asc' : '↓ Desc'}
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
          {filtered.length === 0 && (
            <TableRow>
              <TableCell colSpan={6} className="text-center text-muted-foreground py-12">
                {initialBills.length === 0
                  ? 'No bills yet. Add your first bill to get started.'
                  : 'No bills match the current filter.'}
              </TableCell>
            </TableRow>
          )}
          {filtered.map(bill => (
            <TableRow key={bill.id} className={!bill.isActive ? 'opacity-50' : ''}>
              <TableCell>
                <div className="flex items-center gap-2">
                  <span className="font-medium">{bill.name}</span>
                  {bill.category && (
                    <Badge variant="secondary" className="text-xs">{bill.category}</Badge>
                  )}
                </div>
              </TableCell>
              <TableCell className="text-muted-foreground">{bill.biller ?? '—'}</TableCell>
              <TableCell>{FREQUENCY_LABELS[bill.frequency]}</TableCell>
              <TableCell className="text-right font-financial">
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
