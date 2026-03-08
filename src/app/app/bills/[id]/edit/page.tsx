import { notFound, redirect } from 'next/navigation'
import Link from 'next/link'
import { getUserBills, updateBill, deleteBill } from '@/app/actions/bills'
import { getPaymentsForBill } from '@/app/actions/bill-payments'
import { rollingAverage } from '@/lib/budget'
import { BillForm } from '@/components/bill-form'
import { Button } from '@/components/ui/button'

export default async function EditBillPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params
  const [bills, payments] = await Promise.all([getUserBills(), getPaymentsForBill(id)])
  const bill = bills.find(b => b.id === id)
  if (!bill) notFound()
  // bill is defined past this point; TypeScript needs the assertion below
  const definedBill = bill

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
    await updateBill(id, { isActive: !definedBill.isActive })
    redirect('/app/bills')
  }

  const avg = payments.length >= 3 ? rollingAverage(payments.map(p => Number(p.amount)), 6) : null

  return (
    <div className="space-y-6">
      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Edit Bill</h1>
          <p className="text-sm text-muted-foreground">{definedBill.name}</p>
        </div>
        <div className="flex gap-2">
          <form action={handleToggleActive}>
            <Button type="submit" variant="outline">
              {definedBill.isActive ? 'Pause Bill' : 'Resume Bill'}
            </Button>
          </form>
          <form action={handleDelete}>
            <Button type="submit" variant="destructive">Delete</Button>
          </form>
        </div>
      </div>

      {avg !== null && Math.abs(avg - Number(definedBill.amount)) > 1 && (
        <div className="rounded-lg border border-amber-200 bg-amber-50 dark:border-amber-900 dark:bg-amber-950/20 p-3 text-sm text-amber-700 dark:text-amber-400">
          Rolling 6-month average: <span className="font-financial font-semibold">${avg.toFixed(2)}</span> — consider updating your bill amount.
        </div>
      )}

      <div className="text-sm">
        <Link href={`/app/bills/${id}/payments`} className="underline underline-offset-2 text-muted-foreground hover:text-foreground">
          {payments.length > 0 ? `View payment history (${payments.length})` : 'Log payment history'}
        </Link>
      </div>

      <BillForm
        defaultValues={{
          name: definedBill.name,
          biller: definedBill.biller ?? undefined,
          amount: definedBill.amount,
          frequency: definedBill.frequency as any,
          dueDay: definedBill.dueDay,
          dueMonths: definedBill.dueMonths ?? undefined,
          startDate: definedBill.startDate,
        }}
        onSubmit={handleUpdate}
        submitLabel="Save Changes"
      />
    </div>
  )
}
