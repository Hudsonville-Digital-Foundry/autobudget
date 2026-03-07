'use server'

import { db } from '@/db'
import { bills } from '@/db/schema'
import { auth } from '@/lib/auth'
import { headers } from 'next/headers'
import { eq, and } from 'drizzle-orm'
import { revalidatePath } from 'next/cache'
import { BillFrequency } from '@/lib/budget'

async function requireUser() {
  const session = await auth.api.getSession({ headers: await headers() })
  if (!session?.user) throw new Error('Unauthorized')
  return session.user
}

export type BillFormData = {
  name: string
  biller?: string
  amount: string // numeric as string (from form inputs)
  frequency: BillFrequency
  dueDay: number
  dueMonths?: number[] | null
  startDate: string // ISO date string
  notes?: string | null
  category?: string | null
  isDraft?: boolean
}

export async function getUserBills() {
  const user = await requireUser()
  return db.select().from(bills).where(eq(bills.userId, user.id))
}

export async function createBill(data: BillFormData) {
  const user = await requireUser()

  await db.insert(bills).values({
    userId: user.id,
    name: data.name,
    biller: data.biller ?? null,
    amount: data.amount,
    frequency: data.frequency,
    dueDay: data.dueDay,
    dueMonths: data.dueMonths ?? null,
    startDate: data.startDate,
    notes: data.notes ?? null,
    category: data.category ?? null,
    isDraft: data.isDraft ?? false,
    isActive: data.isDraft ? false : true,
  })

  revalidatePath('/app')
  revalidatePath('/app/bills')
}

export async function updateBill(id: string, data: Partial<BillFormData> & { isActive?: boolean; isDraft?: boolean }) {
  const user = await requireUser()

  await db
    .update(bills)
    .set({
      ...(data.name !== undefined && { name: data.name }),
      ...(data.biller !== undefined && { biller: data.biller }),
      ...(data.amount !== undefined && { amount: data.amount }),
      ...(data.frequency !== undefined && { frequency: data.frequency }),
      ...(data.dueDay !== undefined && { dueDay: data.dueDay }),
      ...(data.dueMonths !== undefined && { dueMonths: data.dueMonths }),
      ...(data.startDate !== undefined && { startDate: data.startDate }),
      ...(data.notes !== undefined && { notes: data.notes }),
      ...(data.category !== undefined && { category: data.category }),
      ...(data.isActive !== undefined && { isActive: data.isActive }),
      ...(data.isDraft !== undefined && { isDraft: data.isDraft }),
    })
    .where(and(eq(bills.id, id), eq(bills.userId, user.id)))

  revalidatePath('/app')
  revalidatePath('/app/bills')
}

export async function deleteBill(id: string) {
  const user = await requireUser()
  await db.delete(bills).where(and(eq(bills.id, id), eq(bills.userId, user.id)))
  revalidatePath('/app')
  revalidatePath('/app/bills')
}

export type BulkBillRow = {
  name: string
  amount: string
  frequency: BillFrequency
  dueDay: number
  startDate: string
}

export async function bulkCreateBills(rows: BulkBillRow[]) {
  const user = await requireUser()
  if (!rows.length) return
  await db.insert(bills).values(
    rows.map(r => ({
      userId: user.id,
      name: r.name,
      amount: r.amount,
      frequency: r.frequency,
      dueDay: r.dueDay,
      startDate: r.startDate,
      isActive: true,
    }))
  )
  revalidatePath('/app/bills')
  revalidatePath('/app')
}
