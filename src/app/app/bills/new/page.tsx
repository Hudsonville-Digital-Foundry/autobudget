import { createBill } from '@/app/actions/bills'
import { BillForm } from '@/components/bill-form'

export default function NewBillPage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Add Bill</h1>
        <p className="text-sm text-muted-foreground">Add a new recurring bill to your Bills account.</p>
      </div>
      <BillForm onSubmit={createBill} submitLabel="Add Bill" />
    </div>
  )
}
