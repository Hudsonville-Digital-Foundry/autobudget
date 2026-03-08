import Link from 'next/link'
import { getUserBills } from '@/app/actions/bills'
import { Button } from '@/components/ui/button'
import { Plus } from 'lucide-react'
import { BillsListClient } from './_components/BillsListClient'

export default async function BillsPage() {
  const bills = await getUserBills()

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Bills</h1>
          <p className="text-sm text-muted-foreground">All recurring bills in your Bills account.</p>
        </div>
        <div className="flex gap-2">
          <Button variant="outline" asChild>
            <Link href="/app/bills/bulk">Bulk Add</Link>
          </Button>
          <Button asChild>
            <Link href="/app/bills/new">
              <Plus className="size-4" />
              Add Bill
            </Link>
          </Button>
        </div>
      </div>

      <BillsListClient bills={bills} />
    </div>
  )
}
