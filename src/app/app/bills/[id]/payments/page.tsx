import { notFound } from 'next/navigation'
import Link from 'next/link'
import { getUserBills } from '@/app/actions/bills'
import { getPaymentsForBill, logPayment, deletePayment } from '@/app/actions/bill-payments'
import { rollingAverage } from '@/lib/budget'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { ArrowLeft } from 'lucide-react'

export default async function PaymentHistoryPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params
  const [bills, payments] = await Promise.all([getUserBills(), getPaymentsForBill(id)])
  const bill = bills.find(b => b.id === id)
  if (!bill) notFound()

  const amounts = payments.map(p => Number(p.amount))
  const avg = rollingAverage(amounts, 6)

  return (
    <div className="space-y-6 max-w-lg">
      <div>
        <Link href={`/app/bills/${id}/edit`} className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground mb-2">
          <ArrowLeft className="size-3" /> Back to edit
        </Link>
        <h1 className="text-2xl font-bold tracking-tight">Payment History</h1>
        <p className="text-sm text-muted-foreground">{bill.name}</p>
      </div>

      {payments.length >= 1 && (
        <div className="rounded-sm bg-card p-4 space-y-1">
          <p className="text-sm font-medium">Rolling 6-month average</p>
          <p className="text-2xl font-financial font-semibold">${avg.toFixed(2)}</p>
          {payments.length >= 3 && Math.abs(avg - Number(bill.amount)) > 1 && (
            <p className="text-xs text-primary">
              Your bill is set to ${Number(bill.amount).toFixed(2)} — consider updating it to match the average.
            </p>
          )}
        </div>
      )}

      <div className="space-y-2">
        <h2 className="text-base font-semibold">Log a Payment</h2>
        <form
          action={async (formData: FormData) => {
            'use server'
            await logPayment(id, formData.get('paidDate') as string, formData.get('amount') as string)
          }}
          className="flex gap-2 items-end"
        >
          <div className="space-y-1">
            <Label className="text-xs">Date</Label>
            <Input name="paidDate" type="date" defaultValue={new Date().toISOString().slice(0, 10)} required />
          </div>
          <div className="space-y-1">
            <Label className="text-xs">Amount ($)</Label>
            <Input name="amount" type="number" step="0.01" min="0" placeholder="0.00" required className="w-28" />
          </div>
          <Button type="submit">Log</Button>
        </form>
      </div>

      {payments.length > 0 ? (
        <div className="space-y-2">
          <h2 className="text-base font-semibold">History</h2>
          <ul className="space-y-1 rounded-sm">
            {[...payments].reverse().map(p => (
              <li key={p.id} className="flex items-center justify-between px-4 py-3 text-sm rounded-sm hover:bg-surface-bright transition-colors">
                <span className="text-muted-foreground">
                  {new Date(p.paidDate).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric', timeZone: 'UTC' })}
                </span>
                <span className="font-financial font-medium">${Number(p.amount).toFixed(2)}</span>
                <form action={async () => {
                  'use server'
                  await deletePayment(p.id)
                }}>
                  <Button type="submit" variant="ghost" size="sm" className="text-muted-foreground hover:text-destructive h-auto py-0 text-xs">
                    Remove
                  </Button>
                </form>
              </li>
            ))}
          </ul>
        </div>
      ) : (
        <p className="text-sm text-muted-foreground">No payments logged yet.</p>
      )}
    </div>
  )
}
